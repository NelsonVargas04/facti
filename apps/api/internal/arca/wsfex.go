package arca

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// WSFEX: Factura E (exportación). Manual del desarrollador WSFEXv1 de ARCA.
// Es otro web service, con su propio servicio en el WSAA ("wsfex") y su propia numeración.

const nsWsfex = "http://ar.gov.afip.dif.fexv1/"

// Tipos de exportación (FEXGetPARAM_Tipo_Expo).
const (
	ExpoBienes    = 1
	ExpoServicios = 2
	ExpoOtros     = 4
)

// Idiomas del comprobante (FEXGetPARAM_Idiomas).
const (
	IdiomaEspanol   = 1
	IdiomaIngles    = 2
	IdiomaPortugues = 3
)

// UnidadUnidades es "unidades" en la tabla de unidades de medida (FEXGetPARAM_UMed).
const UnidadUnidades = 7

// MonedasExportacion: código ISO que usa la web → código de moneda de ARCA (FEXGetPARAM_MON).
var MonedasExportacion = map[string]string{
	"USD": "DOL",
	"EUR": "060",
}

// ItemExportacion es una línea de la Factura E.
type ItemExportacion struct {
	Codigo         string
	Descripcion    string
	Cantidad       float64
	Unidad         int // si es cero, unidades
	PrecioUnitario float64
	Bonificacion   float64
	Total          float64
}

// NuevaFacturaE a autorizar con FEXAuthorize.
type NuevaFacturaE struct {
	PuntoVenta int
	Fecha      time.Time // si es cero, hoy
	TipoExpo   int       // si es cero, servicios
	// Destino del comprobante (código de país de FEXGetPARAM_DST_pais).
	PaisDestino int
	Cliente     string
	Domicilio   string
	// Al menos uno de los dos: el ID impositivo del cliente en su país, o el CUIT genérico del país (FEXGetPARAM_DST_CUIT).
	IdImpositivo    string
	CuitPaisCliente string
	MonedaID        string // código de ARCA, por ejemplo DOL
	Cotizacion      float64
	ImporteTotal    float64
	FormaPago       string
	Idioma          int       // si es cero, español
	FechaPago       time.Time // obligatoria en servicios
	Observaciones   string
	Items           []ItemExportacion
}

// ValidarE revisa la Factura E antes de mandarla.
func ValidarE(c NuevaFacturaE) error {
	if c.PuntoVenta <= 0 {
		return &Error{Mensaje: "Falta el punto de venta de exportación"}
	}
	if c.PaisDestino <= 0 {
		return &Error{Mensaje: "Falta el país de destino"}
	}
	if strings.TrimSpace(c.Cliente) == "" {
		return &Error{Mensaje: "Falta el nombre del cliente"}
	}
	if strings.TrimSpace(c.IdImpositivo) == "" && strings.TrimSpace(c.CuitPaisCliente) == "" {
		return &Error{Mensaje: "Falta el ID impositivo del cliente o el CUIT del país"}
	}
	if c.MonedaID == "" || c.Cotizacion <= 0 {
		return &Error{Mensaje: "Faltan la moneda y la cotización"}
	}
	if len(c.Items) == 0 {
		return &Error{Mensaje: "La factura tiene que tener al menos un ítem"}
	}
	suma := 0.0
	for _, it := range c.Items {
		suma += it.Total
	}
	if math.Abs(suma-c.ImporteTotal) > 0.01 {
		return &Error{Mensaje: fmt.Sprintf("El total (%.2f) no coincide con la suma de ítems (%.2f)", c.ImporteTotal, suma)}
	}
	if c.ImporteTotal <= 0 {
		return &Error{Mensaje: "El total debe ser mayor a cero"}
	}
	tipo := c.TipoExpo
	if tipo == 0 {
		tipo = ExpoServicios
	}
	if tipo != ExpoBienes && c.FechaPago.IsZero() {
		return &Error{Mensaje: "En la exportación de servicios hay que indicar la fecha de pago"}
	}
	return nil
}

// errFex es el bloque de error de cada respuesta de WSFEX (ErrCode 0 = sin error).
type errFex struct {
	FEXErr struct {
		Code string `xml:"ErrCode"`
		Msg  string `xml:"ErrMsg"`
	} `xml:"FEXErr"`
	FEXEvents struct {
		Code string `xml:"EventCode"`
		Msg  string `xml:"EventMsg"`
	} `xml:"FEXEvents"`
}

func (e errFex) codigo() string { return strings.TrimSpace(e.FEXErr.Code) }

func (e errFex) lanzar(metodo string) error {
	c := e.codigo()
	if c == "" || c == "0" {
		return nil
	}
	msg := strings.TrimSpace(e.FEXErr.Msg)
	return &Error{
		Mensaje:  fmt.Sprintf("ARCA devolvió un error en %s: %s", metodo, msg),
		Detalles: []Detalle{{Codigo: c, Mensaje: msg}},
		Servicio: "WSFEX",
	}
}

// Wsfex es el cliente de WSFEX para un emisor.
type Wsfex struct {
	cfg        Config
	tickets    *CacheTickets
	cuitEmisor string
	candado    Candado
}

func NuevoWsfex(cfg Config, tickets *CacheTickets, cuitEmisor string) *Wsfex {
	return &Wsfex{cfg: cfg, tickets: tickets, cuitEmisor: cuitEmisor, candado: candadoDe(cfg)}
}

func (w *Wsfex) auth(ctx context.Context, extra string) (string, error) {
	ta, err := w.tickets.Obtener(ctx, ServicioExportacion)
	if err != nil {
		return "", err
	}
	return "<ar:Auth><ar:Token>" + ta.Token + "</ar:Token><ar:Sign>" + ta.Sign +
		"</ar:Sign><ar:Cuit>" + esc(w.cuitEmisor) + "</ar:Cuit>" + extra + "</ar:Auth>", nil
}

// llamar invoca un método de WSFEX y decodifica <metodo>Result en out.
func (w *Wsfex) llamar(ctx context.Context, metodo, interior string, out any) error {
	cuerpo, err := llamarSoap(ctx, w.cfg, pedidoSoap{
		url:      w.cfg.endpoints().WSFEX,
		accion:   nsWsfex + metodo,
		servicio: "WSFEX." + metodo,
		cuerpo:   "<ar:" + metodo + ` xmlns:ar="` + nsWsfex + `">` + interior + "</ar:" + metodo + ">",
	})
	if err != nil {
		return err
	}
	var resp struct {
		Resultado *struct {
			Interior []byte `xml:",innerxml"`
		} `xml:",any"`
	}
	if err := xmlUnmarshal(cuerpo, &resp); err != nil || resp.Resultado == nil {
		return &Error{Mensaje: "Respuesta vacía de " + metodo, Servicio: "WSFEX"}
	}
	envuelto := append(append([]byte("<r>"), resp.Resultado.Interior...), "</r>"...)
	if err := xmlUnmarshal(envuelto, out); err != nil {
		return &Error{Mensaje: "Respuesta inválida de " + metodo + ": " + err.Error(), Servicio: "WSFEX"}
	}
	if c, ok := out.(interface{ guardarCrudo([]byte) }); ok {
		c.guardarCrudo([]byte("<" + metodo + "Result>" + string(resp.Resultado.Interior) + "</" + metodo + "Result>"))
	}
	return nil
}

// Estado de los servidores de WSFEX. No requiere autenticación.
func (w *Wsfex) Estado(ctx context.Context) (EstadoServidores, error) {
	var r struct {
		App  string `xml:"AppServer"`
		DB   string `xml:"DbServer"`
		Auth string `xml:"AuthServer"`
	}
	if err := w.llamar(ctx, "FEXDummy", "", &r); err != nil {
		return EstadoServidores{}, err
	}
	return EstadoServidores{App: r.App, DB: r.DB, Auth: r.Auth}, nil
}

// UltimoAutorizado devuelve el número de la última Factura E del punto de venta.
func (w *Wsfex) UltimoAutorizado(ctx context.Context, puntoVenta int) (int64, error) {
	auth, err := w.auth(ctx, fmt.Sprintf("<ar:Pto_venta>%d</ar:Pto_venta><ar:Cbte_Tipo>%d</ar:Cbte_Tipo>", puntoVenta, FacturaE))
	if err != nil {
		return 0, err
	}
	var r struct {
		errFex
		Res struct {
			Nro int64 `xml:"Cbte_nro"`
		} `xml:"FEXResult_LastCMP"`
	}
	if err := w.llamar(ctx, "FEXGetLast_CMP", auth, &r); err != nil {
		return 0, err
	}
	if err := r.lanzar("FEXGetLast_CMP"); err != nil {
		return 0, err
	}
	return r.Res.Nro, nil
}

// UltimoID devuelve el último Id de pedido usado (cada FEXAuthorize lleva uno nuevo, mayor).
func (w *Wsfex) UltimoID(ctx context.Context) (int64, error) {
	auth, err := w.auth(ctx, "")
	if err != nil {
		return 0, err
	}
	var r struct {
		errFex
		Res struct {
			ID int64 `xml:"Id"`
		} `xml:"FEXResultGet"`
	}
	if err := w.llamar(ctx, "FEXGetLast_ID", auth, &r); err != nil {
		return 0, err
	}
	if err := r.lanzar("FEXGetLast_ID"); err != nil {
		return 0, err
	}
	return r.Res.ID, nil
}

// Cotizacion oficial de ARCA para una moneda (código de ARCA, por ejemplo DOL).
// Devuelve el valor y la fecha (AAAA-MM-DD).
func (w *Wsfex) Cotizacion(ctx context.Context, monedaID string) (float64, string, error) {
	auth, err := w.auth(ctx, "")
	if err != nil {
		return 0, "", err
	}
	var r struct {
		errFex
		Res struct {
			Ctz   string `xml:"Mon_ctz"`
			Fecha string `xml:"Fch_ctz"`
		} `xml:"FEXResultGet"`
	}
	if err := w.llamar(ctx, "FEXGetPARAM_Ctz", auth+"<ar:Mon_id>"+esc(monedaID)+"</ar:Mon_id>", &r); err != nil {
		return 0, "", err
	}
	if err := r.lanzar("FEXGetPARAM_Ctz"); err != nil {
		return 0, "", err
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(r.Res.Ctz), 64)
	if err != nil || v <= 0 {
		return 0, "", &Error{Mensaje: "ARCA no devolvió una cotización para " + monedaID, Servicio: "WSFEX"}
	}
	fecha := strings.TrimSpace(r.Res.Fecha)
	if len(fecha) == 8 {
		fecha = DeFechaArca(fecha)
	}
	return v, fecha, nil
}

// Parametro es un código con su descripción de las tablas de WSFEX.
type Parametro struct {
	Codigo      string `json:"codigo"`
	Descripcion string `json:"descripcion"`
}

// Paises de destino (FEXGetPARAM_DST_pais).
func (w *Wsfex) Paises(ctx context.Context) ([]Parametro, error) {
	var r struct {
		errFex
		Res struct {
			L []struct {
				Cod string `xml:"DST_Codigo"`
				Ds  string `xml:"DST_Ds"`
			} `xml:"ClsFEXResponse_DST_pais"`
		} `xml:"FEXResultGet"`
	}
	if err := w.param(ctx, "FEXGetPARAM_DST_pais", &r, &r.errFex); err != nil {
		return nil, err
	}
	out := make([]Parametro, 0, len(r.Res.L))
	for _, p := range r.Res.L {
		out = append(out, Parametro{Codigo: strings.TrimSpace(p.Cod), Descripcion: strings.TrimSpace(p.Ds)})
	}
	return out, nil
}

// CuitsPaises: CUIT genérico de cada país, para clientes sin ID impositivo (FEXGetPARAM_DST_CUIT).
func (w *Wsfex) CuitsPaises(ctx context.Context) ([]Parametro, error) {
	var r struct {
		errFex
		Res struct {
			L []struct {
				Cuit string `xml:"DST_CUIT"`
				Ds   string `xml:"DST_Ds"`
			} `xml:"ClsFEXResponse_DST_cuit"`
		} `xml:"FEXResultGet"`
	}
	if err := w.param(ctx, "FEXGetPARAM_DST_CUIT", &r, &r.errFex); err != nil {
		return nil, err
	}
	out := make([]Parametro, 0, len(r.Res.L))
	for _, p := range r.Res.L {
		out = append(out, Parametro{Codigo: strings.TrimSpace(p.Cuit), Descripcion: strings.TrimSpace(p.Ds)})
	}
	return out, nil
}

// Monedas habilitadas (FEXGetPARAM_MON).
func (w *Wsfex) Monedas(ctx context.Context) ([]Parametro, error) {
	var r struct {
		errFex
		Res struct {
			L []struct {
				ID string `xml:"Mon_Id"`
				Ds string `xml:"Mon_Ds"`
			} `xml:"ClsFEXResponse_Mon"`
		} `xml:"FEXResultGet"`
	}
	if err := w.param(ctx, "FEXGetPARAM_MON", &r, &r.errFex); err != nil {
		return nil, err
	}
	out := make([]Parametro, 0, len(r.Res.L))
	for _, m := range r.Res.L {
		out = append(out, Parametro{Codigo: strings.TrimSpace(m.ID), Descripcion: strings.TrimSpace(m.Ds)})
	}
	return out, nil
}

// PuntosDeVenta habilitados para Factura E (FEXGetPARAM_PtoVenta).
func (w *Wsfex) PuntosDeVenta(ctx context.Context) ([]PuntoVenta, error) {
	var r struct {
		errFex
		Res struct {
			L []struct {
				Nro       int    `xml:"Pve_Nro"`
				Bloqueado string `xml:"Pve_Bloqueado"`
				Baja      string `xml:"Pve_FchBaja"`
			} `xml:"ClsFEXResponse_PtoVenta"`
		} `xml:"FEXResultGet"`
	}
	if err := w.param(ctx, "FEXGetPARAM_PtoVenta", &r, &r.errFex); err != nil {
		return nil, err
	}
	out := []PuntoVenta{}
	for _, p := range r.Res.L {
		baja := strings.TrimSpace(p.Baja)
		if baja != "" && baja != "NULL" {
			continue
		}
		out = append(out, PuntoVenta{Numero: p.Nro, TipoEmision: "WSFEX", Bloqueado: strings.TrimSpace(p.Bloqueado) == "S"})
	}
	return out, nil
}

// param llama un FEXGetPARAM_* sin más datos que la autenticación.
// Si ARCA dice que la tabla está vacía, no es error.
func (w *Wsfex) param(ctx context.Context, metodo string, out any, e *errFex) error {
	auth, err := w.auth(ctx, "")
	if err != nil {
		return err
	}
	if err := w.llamar(ctx, metodo, auth, out); err != nil {
		return err
	}
	if strings.Contains(strings.ToLower(e.FEXErr.Msg), "no existen") {
		return nil
	}
	return e.lanzar(metodo)
}

// FacturaEConsultada es lo que devuelve FEXGetCMP.
type FacturaEConsultada struct {
	Numero         int64
	CAE            string
	VencimientoCAE string // AAAAMMDD
	Resultado      string
	Respuesta      string
}

// Consultar una Factura E. Devuelve nil si no existe.
func (w *Wsfex) Consultar(ctx context.Context, puntoVenta int, numero int64) (*FacturaEConsultada, error) {
	auth, err := w.auth(ctx, "")
	if err != nil {
		return nil, err
	}
	var r struct {
		errFex
		crudo
		Res struct {
			Nro       int64  `xml:"Cbte_nro"`
			Cae       string `xml:"Cae"`
			Vto       string `xml:"Fch_venc_Cae"`
			Resultado string `xml:"Resultado"`
		} `xml:"FEXResultGet"`
	}
	interior := auth + fmt.Sprintf("<ar:Cmp><ar:Cbte_tipo>%d</ar:Cbte_tipo><ar:Punto_vta>%d</ar:Punto_vta><ar:Cbte_nro>%d</ar:Cbte_nro></ar:Cmp>",
		FacturaE, puntoVenta, numero)
	if err := w.llamar(ctx, "FEXGetCMP", interior, &r); err != nil {
		return nil, err
	}
	if c := r.codigo(); c != "" && c != "0" {
		// 1020: el comprobante no existe.
		if c == "1020" || strings.Contains(strings.ToLower(r.FEXErr.Msg), "no existe") {
			return nil, nil
		}
		return nil, r.lanzar("FEXGetCMP")
	}
	if strings.TrimSpace(r.Res.Cae) == "" {
		return nil, nil
	}
	return &FacturaEConsultada{
		Numero: r.Res.Nro, CAE: strings.TrimSpace(r.Res.Cae), VencimientoCAE: strings.TrimSpace(r.Res.Vto),
		Resultado: strings.TrimSpace(r.Res.Resultado), Respuesta: string(r.xml),
	}, nil
}

// Emitir toma el próximo número y pide el CAE de la Factura E.
// Un pedido a la vez por punto de venta; ante un corte, consulta antes de dar error.
func (w *Wsfex) Emitir(ctx context.Context, c NuevaFacturaE) (ResultadoCAE, error) {
	if err := ValidarE(c); err != nil {
		return ResultadoCAE{}, err
	}
	soltar, err := w.candado.Bloquear(ctx, fmt.Sprintf("emitir-%s-%s-%d-%d", w.cfg.Entorno, w.cuitEmisor, c.PuntoVenta, FacturaE))
	if err != nil {
		return ResultadoCAE{}, fmt.Errorf("no se pudo bloquear el punto de venta: %w", err)
	}
	defer soltar()

	ultimo, err := w.UltimoAutorizado(ctx, c.PuntoVenta)
	if err != nil {
		return ResultadoCAE{}, err
	}
	ultimoID, err := w.UltimoID(ctx)
	if err != nil {
		return ResultadoCAE{}, err
	}
	numero := ultimo + 1
	auth, err := w.auth(ctx, "")
	if err != nil {
		return ResultadoCAE{}, err
	}

	var r respuestaFex
	err = w.llamar(ctx, "FEXAuthorize", auth+ArmarSolicitudE(c, ultimoID+1, numero), &r)
	if err == nil {
		return r.resultado(numero), nil
	}
	var sinRespuesta *SinRespuestaError
	if !errors.As(err, &sinRespuesta) {
		return ResultadoCAE{}, err
	}
	existente, errConsulta := w.Consultar(context.WithoutCancel(ctx), c.PuntoVenta, numero)
	if errConsulta == nil && existente != nil && existente.CAE != "" {
		return ResultadoCAE{
			Aprobado: true, Numero: numero, CAE: existente.CAE, VencimientoCAE: existente.VencimientoCAE,
			Observaciones: []Detalle{}, Errores: []Detalle{}, Respuesta: existente.Respuesta,
		}, nil
	}
	return ResultadoCAE{}, err
}

type respuestaFex struct {
	errFex
	crudo
	Res struct {
		Cae       string `xml:"Cae"`
		Vto       string `xml:"Fch_venc_Cae"`
		Resultado string `xml:"Resultado"`
		Obs       string `xml:"Motivos_Obs"`
	} `xml:"FEXResultAuth"`
}

func (r respuestaFex) resultado(numero int64) ResultadoCAE {
	res := ResultadoCAE{Numero: numero, Observaciones: []Detalle{}, Errores: []Detalle{}, Respuesta: string(r.xml)}
	if c := r.codigo(); c != "" && c != "0" {
		res.Errores = append(res.Errores, Detalle{Codigo: c, Mensaje: strings.TrimSpace(r.FEXErr.Msg)})
	}
	if obs := strings.TrimSpace(r.Res.Obs); obs != "" {
		res.Observaciones = append(res.Observaciones, Detalle{Mensaje: obs})
	}
	res.Aprobado = strings.TrimSpace(r.Res.Resultado) == "A" && strings.TrimSpace(r.Res.Cae) != ""
	if res.Aprobado {
		res.CAE = strings.TrimSpace(r.Res.Cae)
		res.VencimientoCAE = strings.TrimSpace(r.Res.Vto)
	}
	return res
}

// ArmarSolicitudE arma el <Cmp> de FEXAuthorize. El orden de los campos es el del manual.
func ArmarSolicitudE(c NuevaFacturaE, id, numero int64) string {
	fecha := c.Fecha
	if fecha.IsZero() {
		fecha = time.Now()
	}
	tipoExpo := c.TipoExpo
	if tipoExpo == 0 {
		tipoExpo = ExpoServicios
	}
	idioma := c.Idioma
	if idioma == 0 {
		idioma = IdiomaEspanol
	}
	cotiz := strconv.FormatFloat(c.Cotizacion, 'f', -1, 64)

	var b strings.Builder
	b.WriteString("<ar:Cmp>")
	fmt.Fprintf(&b, "<ar:Id>%d</ar:Id><ar:Fecha_cbte>%s</ar:Fecha_cbte><ar:Cbte_Tipo>%d</ar:Cbte_Tipo>", id, AFechaArca(fecha), FacturaE)
	fmt.Fprintf(&b, "<ar:Punto_vta>%d</ar:Punto_vta><ar:Cbte_nro>%d</ar:Cbte_nro><ar:Tipo_expo>%d</ar:Tipo_expo>", c.PuntoVenta, numero, tipoExpo)
	// Permiso de embarque: solo en bienes. En servicios va vacío.
	if tipoExpo == ExpoBienes {
		b.WriteString("<ar:Permiso_existente>N</ar:Permiso_existente>")
	} else {
		b.WriteString("<ar:Permiso_existente></ar:Permiso_existente>")
	}
	fmt.Fprintf(&b, "<ar:Dst_cmp>%d</ar:Dst_cmp>", c.PaisDestino)
	b.WriteString("<ar:Cliente>" + esc(strings.TrimSpace(c.Cliente)) + "</ar:Cliente>")
	if s := strings.TrimSpace(c.CuitPaisCliente); s != "" {
		b.WriteString("<ar:Cuit_pais_cliente>" + esc(s) + "</ar:Cuit_pais_cliente>")
	}
	b.WriteString("<ar:Domicilio_cliente>" + esc(strings.TrimSpace(c.Domicilio)) + "</ar:Domicilio_cliente>")
	if s := strings.TrimSpace(c.IdImpositivo); s != "" {
		b.WriteString("<ar:Id_impositivo>" + esc(s) + "</ar:Id_impositivo>")
	}
	b.WriteString("<ar:Moneda_Id>" + esc(c.MonedaID) + "</ar:Moneda_Id><ar:Moneda_ctz>" + cotiz + "</ar:Moneda_ctz>")
	b.WriteString("<ar:Imp_total>" + importe(c.ImporteTotal) + "</ar:Imp_total>")
	if s := strings.TrimSpace(c.Observaciones); s != "" {
		b.WriteString("<ar:Obs>" + esc(s) + "</ar:Obs>")
	}
	b.WriteString("<ar:Forma_pago>" + esc(strings.TrimSpace(c.FormaPago)) + "</ar:Forma_pago>")
	fmt.Fprintf(&b, "<ar:Idioma_cbte>%d</ar:Idioma_cbte>", idioma)
	b.WriteString("<ar:Items>")
	for _, it := range c.Items {
		u := it.Unidad
		if u == 0 {
			u = UnidadUnidades
		}
		b.WriteString("<ar:Item>")
		if it.Codigo != "" {
			b.WriteString("<ar:Pro_codigo>" + esc(it.Codigo) + "</ar:Pro_codigo>")
		}
		b.WriteString("<ar:Pro_ds>" + esc(strings.TrimSpace(it.Descripcion)) + "</ar:Pro_ds>")
		b.WriteString("<ar:Pro_qty>" + strconv.FormatFloat(it.Cantidad, 'f', -1, 64) + "</ar:Pro_qty>")
		fmt.Fprintf(&b, "<ar:Pro_umed>%d</ar:Pro_umed>", u)
		b.WriteString("<ar:Pro_precio_uni>" + strconv.FormatFloat(it.PrecioUnitario, 'f', -1, 64) + "</ar:Pro_precio_uni>")
		b.WriteString("<ar:Pro_bonificacion>" + importe(it.Bonificacion) + "</ar:Pro_bonificacion>")
		b.WriteString("<ar:Pro_total_item>" + importe(it.Total) + "</ar:Pro_total_item>")
		b.WriteString("</ar:Item>")
	}
	b.WriteString("</ar:Items>")
	if !c.FechaPago.IsZero() {
		b.WriteString("<ar:Fecha_pago>" + AFechaArca(c.FechaPago) + "</ar:Fecha_pago>")
	}
	b.WriteString("</ar:Cmp>")
	return b.String()
}
