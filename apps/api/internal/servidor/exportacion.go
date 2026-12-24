package servidor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"facti/api/internal/arca"
	"facti/api/internal/datos"
)

// Factura E (exportación de servicios) con WSFEX. Tiene su propia numeración, su punto de venta
// ("Factura Electrónica de Exportación - Web Services") y la cotización oficial de ARCA del día.

// condIvaExterior es "Cliente del exterior" en la tabla de condición frente al IVA del receptor.
const condIvaExterior = 9

// datosExportacion: lo que la Factura E pide además del cliente y los ítems.
type datosExportacion struct {
	Pais         int    `json:"pais"`       // código de país de ARCA (FEXGetPARAM_DST_pais)
	PaisNombre   string `json:"paisNombre"` // para el PDF y la lista
	IdImpositivo string `json:"idImpositivo"`
	Moneda       string `json:"moneda"` // USD o EUR
	FormaPago    string `json:"formaPago"`
	FechaPago    string `json:"fechaPago"` // AAAA-MM-DD; si falta, la fecha de emisión
	Idioma       int    `json:"idioma"`    // 1 español, 2 inglés, 3 portugués
}

// emitirE emite una Factura E y la guarda. La cotización es siempre la oficial de ARCA.
func (s *Servidor) emitirE(w http.ResponseWriter, r *http.Request, body nuevaFactura) error {
	ex := body.Exportacion
	if ex == nil || body.Receptor == nil || len(body.Items) == 0 {
		return pedidoInvalido("datos_invalidos", "Faltan el cliente del exterior, el país o los ítems de la Factura E.")
	}
	monedaID, ok := arca.MonedasExportacion[strings.ToUpper(strings.TrimSpace(ex.Moneda))]
	if !ok {
		return pedidoInvalido("moneda_invalida", "Por ahora la Factura E se hace en dólares (USD) o euros (EUR).")
	}
	nombre := strings.TrimSpace(body.Receptor.Nombre)
	if nombre == "" || ex.Pais <= 0 {
		return pedidoInvalido("datos_invalidos", "Cargá el nombre de tu cliente y el país de destino.")
	}
	idImp := strings.TrimSpace(ex.IdImpositivo)
	if idImp == "" {
		return pedidoInvalido("falta_id_impositivo", "Cargá el ID impositivo de tu cliente (Tax ID, EIN o VAT). Si no lo sabés, pediselo: ARCA lo pide en la Factura E.")
	}
	ahora := s.ahora()
	fecha, err := parseFecha(body.Fecha, ahora)
	if err != nil {
		return pedidoInvalido("fecha_invalida", "La fecha tiene que tener el formato AAAA-MM-DD.")
	}
	fechaPago := fecha
	if ex.FechaPago != "" {
		if fechaPago, err = parseFecha(ex.FechaPago, ahora); err != nil {
			return pedidoInvalido("fecha_invalida", "La fecha de pago tiene que tener el formato AAAA-MM-DD.")
		}
	}

	items := make([]datos.Item, len(body.Items))
	itemsArca := make([]arca.ItemExportacion, len(body.Items))
	total := 0.0
	for i, it := range body.Items {
		if it.Cantidad == nil || it.PrecioUnitario == nil || *it.Cantidad <= 0 || *it.PrecioUnitario <= 0 || strings.TrimSpace(it.Descripcion) == "" {
			return pedidoInvalido("datos_invalidos", "Completá la descripción, la cantidad y el precio de cada ítem.")
		}
		sub := math.Round(*it.Cantidad**it.PrecioUnitario*100) / 100
		desc := strings.TrimSpace(it.Descripcion)
		items[i] = datos.Item{Descripcion: desc, Cantidad: *it.Cantidad, Unidad: it.Unidad, PrecioUnitario: *it.PrecioUnitario, Subtotal: sub}
		itemsArca[i] = arca.ItemExportacion{Descripcion: desc, Cantidad: *it.Cantidad, PrecioUnitario: *it.PrecioUnitario, Total: sub}
		total += sub
	}
	total = math.Round(total*100) / 100

	d, cuenta, cl, err := s.emisor(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	if lim := limitesDe(cuenta.Plan); lim != nil {
		desde, hasta := mes(fecha.In(arca.HoraArgentina))
		uso, err := d.Uso(ctx, cuenta.ID, desde, hasta)
		if err != nil {
			return &BaseDatosError{Mensaje: err.Error()}
		}
		if uso.Exportacion >= lim.Exportacion {
			return &errorPedido{
				estado: http.StatusForbidden, codigo: "limite_plan",
				mensaje: fmt.Sprintf("Ya emitiste %s de tu plan Gratis este mes. Pasate a Pro para hacer todas las que necesites.", plural(lim.Exportacion, "la Factura E", "las %d Facturas E")),
				extra:   map[string]any{"uso": uso, "limites": lim},
			}
		}
	}

	fex, err := cl.WsfexDeCuenta(ctx, d, cuenta)
	if err != nil {
		return err
	}
	pv, err := s.puntoVentaE(ctx, fex, cuenta, cl.Cfg.Entorno)
	if err != nil {
		return sinPermisoFex(err)
	}
	ctz, _, err := fex.Cotizacion(ctx, monedaID)
	if err != nil {
		return sinPermisoFex(err)
	}
	formaPago := strings.TrimSpace(ex.FormaPago)
	if formaPago == "" {
		formaPago = "Transferencia"
	}
	res, err := fex.Emitir(ctx, arca.NuevaFacturaE{
		PuntoVenta: pv, Fecha: fecha, PaisDestino: ex.Pais, Cliente: nombre,
		Domicilio: strings.TrimSpace(body.Receptor.Domicilio), IdImpositivo: idImp,
		MonedaID: monedaID, Cotizacion: ctz, ImporteTotal: total, FormaPago: formaPago,
		Idioma: ex.Idioma, FechaPago: fechaPago, Items: itemsArca,
	})
	if err != nil {
		return err
	}
	if !res.Aprobado || res.CAE == "" {
		return &errorPedido{
			estado: http.StatusUnprocessableEntity, codigo: "rechazada", mensaje: "ARCA no autorizó la Factura E.",
			extra: map[string]any{"observaciones": res.Observaciones, "errores": res.Errores},
		}
	}

	fechaISO := arca.DeFechaArca(arca.AFechaArca(fecha))
	cuitEmisor, _ := strconv.ParseInt(cuenta.Cuit, 10, 64)
	codAut, _ := strconv.ParseInt(res.CAE, 10, 64)
	out := facturaEmitida{
		Aprobado: true, Letra: "E", Tipo: arca.FacturaE, PuntoVenta: pv, Numero: res.Numero, CAE: res.CAE,
		Total: total, Fecha: fechaISO, Moneda: monedaID, Cotizacion: ctz,
		QR: arca.URLDelQR(arca.DatosQR{
			Fecha: fechaISO, Cuit: cuitEmisor, PtoVta: pv, TipoCmp: arca.FacturaE, NroCmp: res.Numero,
			Importe: total, Moneda: monedaID, Ctz: ctz, TipoCodAut: "E", CodAut: codAut,
		}),
		Observaciones: res.Observaciones,
	}
	if res.VencimientoCAE != "" {
		out.VencimientoCAE = arca.DeFechaArca(res.VencimientoCAE)
	}
	comp := datos.Comprobante{
		Tipo: arca.FacturaE, PuntoVenta: pv, Numero: res.Numero, Fecha: fechaISO,
		Concepto: arca.ConceptoServicios, Moneda: monedaID, Cotizacion: ctz, Total: total, Neto: total,
		CAE: res.CAE, CAEVto: out.VencimientoCAE, QR: out.QR, CondicionVenta: formaPago,
		FechaPago: arca.DeFechaArca(arca.AFechaArca(fechaPago)),
		Receptor: datos.Receptor{
			DocTipo: 0, DocNro: idImp, Nombre: nombre, CondicionIvaID: condIvaExterior, Condicion: "exterior",
			Domicilio: strings.TrimSpace(body.Receptor.Domicilio), Email: strings.TrimSpace(body.Receptor.Email),
			Pais: ex.Pais, PaisNombre: strings.TrimSpace(ex.PaisNombre),
		},
		Cobro: datos.Pendiente, Items: items, Respuesta: res.Respuesta,
	}
	ctxGuardar, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancelar()
	if err := d.GuardarComprobante(ctxGuardar, cuenta.ID, &comp); err != nil {
		completo, _ := json.Marshal(comp)
		s.log.Error("factura E autorizada sin guardar", "error", err, "comprobante", string(completo), "respuesta", res.Respuesta)
		return &errorPedido{
			estado: http.StatusInternalServerError, codigo: "no_guardado",
			mensaje: fmt.Sprintf("ARCA autorizó la Factura E %05d-%08d (CAE %s), pero no pudimos guardarla en Facti. No la vuelvas a emitir: ya es válida.", pv, res.Numero, res.CAE),
			extra:   map[string]any{"factura": out},
		}
	}
	out.ID = comp.ID
	responderJSON(w, http.StatusOK, out)
	return nil
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return uno
	}
	return fmt.Sprintf(varios, n)
}

// sinPermisoFex traduce el "Computador no autorizado" del WSAA: el certificado todavía no tiene WSFEX.
func sinPermisoFex(err error) error {
	var e *arca.Error
	if errors.As(err, &e) {
		for _, d := range e.Detalles {
			if strings.Contains(d.Codigo, "notAuthorized") || strings.Contains(strings.ToLower(d.Mensaje), "no autorizado") {
				return &errorPedido{
					estado: http.StatusConflict, codigo: "wsfex_no_autorizado",
					mensaje: "Tu certificado todavía no puede hacer Factura E. En ARCA, en Administrador de Relaciones de Clave Fiscal, sumale a tu computador fiscal el servicio \"Facturación Electrónica de Exportación\" (wsfex), igual que hiciste con el de facturación.",
				}
			}
		}
	}
	return err
}

var errSinPuntoVentaE = &errorPedido{
	estado: http.StatusConflict, codigo: "sin_punto_venta_e",
	mensaje: "Para la Factura E necesitás un punto de venta de exportación. En ARCA, en Administración de puntos de venta y domicilios › Agregar, elegí \"Factura Electrónica de Exportación - Web Services\".",
}

// puntoVentaE: el primer punto de venta de exportación habilitado. En homologación ARCA no siempre
// tiene uno dado de alta: se usa el de la cuenta.
func (s *Servidor) puntoVentaE(ctx context.Context, fex *arca.Wsfex, cuenta datos.Cuenta, entorno arca.Entorno) (int, error) {
	pvs, err := fex.PuntosDeVenta(ctx)
	if err != nil {
		return 0, err
	}
	sort.Slice(pvs, func(i, j int) bool { return pvs[i].Numero < pvs[j].Numero })
	for _, p := range pvs {
		if !p.Bloqueado {
			return p.Numero, nil
		}
	}
	if entorno != arca.Produccion && cuenta.PuntoVenta > 0 {
		return cuenta.PuntoVenta, nil
	}
	return 0, errSinPuntoVentaE
}

// paisesFex: la tabla de países de ARCA casi no cambia, se guarda un día.
var paisesFex struct {
	mu    sync.Mutex
	lista map[arca.Entorno][]arca.Parametro
	hasta map[arca.Entorno]time.Time
}

func (s *Servidor) paisesDeArca(ctx context.Context, fex *arca.Wsfex, entorno arca.Entorno) ([]arca.Parametro, error) {
	paisesFex.mu.Lock()
	defer paisesFex.mu.Unlock()
	if l, ok := paisesFex.lista[entorno]; ok && time.Now().Before(paisesFex.hasta[entorno]) {
		return l, nil
	}
	crudos, err := fex.Paises(ctx)
	if err != nil {
		return nil, err
	}
	l := make([]arca.Parametro, 0, len(crudos))
	for _, p := range crudos {
		if p.Codigo == "" || p.Descripcion == "" {
			continue
		}
		l = append(l, arca.Parametro{Codigo: p.Codigo, Descripcion: nombrePropio(p.Descripcion)})
	}
	sort.Slice(l, func(i, j int) bool { return sinTildes(l[i].Descripcion) < sinTildes(l[j].Descripcion) })
	if paisesFex.lista == nil {
		paisesFex.lista = map[arca.Entorno][]arca.Parametro{}
		paisesFex.hasta = map[arca.Entorno]time.Time{}
	}
	paisesFex.lista[entorno] = l
	paisesFex.hasta[entorno] = time.Now().Add(24 * time.Hour)
	return l, nil
}

// nombrePropio pasa "ESTADOS UNIDOS DE AMERICA" a "Estados Unidos de America".
func nombrePropio(s string) string {
	palabras := strings.Fields(strings.ToLower(s))
	for i, p := range palabras {
		if i > 0 && (p == "de" || p == "del" || p == "la" || p == "las" || p == "los" || p == "y" || p == "e") {
			continue
		}
		r := []rune(p)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		palabras[i] = string(r)
	}
	return strings.Join(palabras, " ")
}

func sinTildes(s string) string {
	return strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "Ñ", "N", "ñ", "n").Replace(s)
}

// arcaExportacion: lo que necesita el formulario de la Factura E (países, punto de venta y cotización del día).
// GET /arca/exportacion?moneda=USD
func (s *Servidor) arcaExportacion(w http.ResponseWriter, r *http.Request) error {
	d, cuenta, cl, err := s.emisor(r)
	if err != nil {
		return err
	}
	moneda := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("moneda")))
	if moneda == "" {
		moneda = "USD"
	}
	monedaID, ok := arca.MonedasExportacion[moneda]
	if !ok {
		return pedidoInvalido("moneda_invalida", "Por ahora la Factura E se hace en dólares (USD) o euros (EUR).")
	}
	fex, err := cl.WsfexDeCuenta(r.Context(), d, cuenta)
	if err != nil {
		return err
	}
	paises, err := s.paisesDeArca(r.Context(), fex, cl.Cfg.Entorno)
	if err != nil {
		return sinPermisoFex(err)
	}
	ctz, fechaCtz, err := fex.Cotizacion(r.Context(), monedaID)
	if err != nil {
		return sinPermisoFex(err)
	}
	out := map[string]any{
		"paises":     paises,
		"cotizacion": map[string]any{"moneda": moneda, "valor": ctz, "fecha": fechaCtz},
	}
	if pv, err := s.puntoVentaE(r.Context(), fex, cuenta, cl.Cfg.Entorno); err == nil {
		out["puntoVenta"] = pv
	} else {
		out["puntoVenta"] = nil
		out["avisoPuntoVenta"] = errSinPuntoVentaE.mensaje
	}
	responderJSON(w, http.StatusOK, out)
	return nil
}
