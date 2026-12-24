package arca

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fexFalso simula WSFEX según el SOAPAction.
type fexFalso struct {
	mu       sync.Mutex
	pedidos  []string
	cuerpos  map[string]string
	responde func(metodo, cuerpo string) (string, bool)
}

func (a *fexFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	metodo := strings.TrimPrefix(strings.Trim(r.Header.Get("SOAPAction"), `"`), nsWsfex)
	b, _ := io.ReadAll(r.Body)
	a.mu.Lock()
	a.pedidos = append(a.pedidos, metodo)
	a.cuerpos[metodo] = string(b)
	a.mu.Unlock()
	res, ok := a.responde(metodo, string(b))
	if !ok {
		conn, _, _ := w.(http.Hijacker).Hijack()
		conn.Close()
		return
	}
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	io.WriteString(w, `<?xml version="1.0" encoding="utf-8"?><soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>`+
		`<`+metodo+`Response xmlns="http://ar.gov.afip.dif.fexv1/"><`+metodo+`Result>`+res+`</`+metodo+`Result></`+metodo+`Response></soap:Body></soap:Envelope>`)
}

const okFex = `<FEXErr><ErrCode>0</ErrCode><ErrMsg>OK</ErrMsg></FEXErr>`

func nuevoFexFalso(t *testing.T, responde func(metodo, cuerpo string) (string, bool)) (*Wsfex, *fexFalso) {
	t.Helper()
	falso := &fexFalso{cuerpos: map[string]string{}, responde: responde}
	srv := httptest.NewServer(falso)
	t.Cleanup(srv.Close)
	cfg := Config{Entorno: Homologacion, CuitCertificado: "20111111112", Endpoints: &Endpoints{WSFEX: srv.URL}, Timeout: 2 * time.Second}
	tickets := NuevaCacheTickets(cfg)
	tickets.login = func(_ context.Context, _ Config, s Servicio) (TicketAcceso, error) {
		if s != ServicioExportacion {
			t.Errorf("pidió ticket para %s, se esperaba wsfex", s)
		}
		return TicketAcceso{Token: "TOKEN", Sign: "SIGN", Expiracion: time.Now().Add(time.Hour).Format(time.RFC3339)}, nil
	}
	return NuevoWsfex(cfg, tickets, "20111111112"), falso
}

func facturaEPrueba() NuevaFacturaE {
	hoy := time.Date(2026, 12, 24, 12, 0, 0, 0, HoraArgentina)
	return NuevaFacturaE{
		PuntoVenta: 5, Fecha: hoy, PaisDestino: 212, Cliente: "Acme & Co", IdImpositivo: "12-3456789",
		MonedaID: "DOL", Cotizacion: 1015.5, ImporteTotal: 1500, FormaPago: "Transferencia", FechaPago: hoy.AddDate(0, 0, 10),
		Items: []ItemExportacion{{Descripcion: "Desarrollo - diciembre 2026", Cantidad: 1, PrecioUnitario: 1500, Total: 1500}},
	}
}

func TestEmitirFacturaE(t *testing.T) {
	w, falso := nuevoFexFalso(t, func(metodo, _ string) (string, bool) {
		switch metodo {
		case "FEXGetLast_CMP":
			return `<FEXResult_LastCMP><Cbte_nro>41</Cbte_nro></FEXResult_LastCMP>` + okFex, true
		case "FEXGetLast_ID":
			return `<FEXResultGet><Id>900</Id></FEXResultGet>` + okFex, true
		case "FEXAuthorize":
			return `<FEXResultAuth><Id>901</Id><Cbte_nro>42</Cbte_nro><Cae>76123456789012</Cae><Fch_venc_Cae>20270103</Fch_venc_Cae><Resultado>A</Resultado><Motivos_Obs></Motivos_Obs></FEXResultAuth>` + okFex, true
		}
		return "", false
	})
	res, err := w.Emitir(context.Background(), facturaEPrueba())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Aprobado || res.Numero != 42 || res.CAE != "76123456789012" || res.VencimientoCAE != "20270103" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	pedido := falso.cuerpos["FEXAuthorize"]
	for _, parte := range []string{
		"<ar:Id>901</ar:Id>", "<ar:Fecha_cbte>20261224</ar:Fecha_cbte>", "<ar:Cbte_Tipo>19</ar:Cbte_Tipo>",
		"<ar:Punto_vta>5</ar:Punto_vta>", "<ar:Cbte_nro>42</ar:Cbte_nro>", "<ar:Tipo_expo>2</ar:Tipo_expo>",
		"<ar:Permiso_existente></ar:Permiso_existente>", "<ar:Dst_cmp>212</ar:Dst_cmp>", "<ar:Cliente>Acme &amp; Co</ar:Cliente>",
		"<ar:Id_impositivo>12-3456789</ar:Id_impositivo>", "<ar:Moneda_Id>DOL</ar:Moneda_Id><ar:Moneda_ctz>1015.5</ar:Moneda_ctz>",
		"<ar:Imp_total>1500.00</ar:Imp_total>", "<ar:Pro_umed>7</ar:Pro_umed>", "<ar:Fecha_pago>20270103</ar:Fecha_pago>",
		"<ar:Cuit>20111111112</ar:Cuit>",
	} {
		if !strings.Contains(pedido, parte) {
			t.Errorf("falta %q en el pedido:\n%s", parte, pedido)
		}
	}
	if strings.Contains(pedido, "Cuit_pais_cliente") {
		t.Error("no tendría que mandar Cuit_pais_cliente si hay ID impositivo")
	}
	if !strings.Contains(falso.cuerpos["FEXGetLast_CMP"], "<ar:Pto_venta>5</ar:Pto_venta><ar:Cbte_Tipo>19</ar:Cbte_Tipo></ar:Auth>") {
		t.Errorf("FEXGetLast_CMP lleva el punto de venta dentro de Auth: %s", falso.cuerpos["FEXGetLast_CMP"])
	}
}

func TestEmitirFacturaERechazada(t *testing.T) {
	w, _ := nuevoFexFalso(t, func(metodo, _ string) (string, bool) {
		switch metodo {
		case "FEXGetLast_CMP":
			return `<FEXResult_LastCMP><Cbte_nro>0</Cbte_nro></FEXResult_LastCMP>` + okFex, true
		case "FEXGetLast_ID":
			return `<FEXResultGet><Id>1</Id></FEXResultGet>` + okFex, true
		case "FEXAuthorize":
			return `<FEXResultAuth><Resultado>R</Resultado></FEXResultAuth><FEXErr><ErrCode>1564</ErrCode><ErrMsg>Moneda_ctz fuera de rango</ErrMsg></FEXErr>`, true
		}
		return "", false
	})
	res, err := w.Emitir(context.Background(), facturaEPrueba())
	if err != nil {
		t.Fatal(err)
	}
	if res.Aprobado || len(res.Errores) != 1 || res.Errores[0].Codigo != "1564" {
		t.Fatalf("se esperaba rechazo con el error de ARCA: %+v", res)
	}
}

func TestEmitirFacturaECorteConsultaAntes(t *testing.T) {
	w, falso := nuevoFexFalso(t, func(metodo, cuerpo string) (string, bool) {
		switch metodo {
		case "FEXGetLast_CMP":
			return `<FEXResult_LastCMP><Cbte_nro>7</Cbte_nro></FEXResult_LastCMP>` + okFex, true
		case "FEXGetLast_ID":
			return `<FEXResultGet><Id>30</Id></FEXResultGet>` + okFex, true
		case "FEXAuthorize":
			return "", false
		case "FEXGetCMP":
			if !strings.Contains(cuerpo, "<ar:Cbte_nro>8</ar:Cbte_nro>") {
				t.Errorf("consultó otro número: %s", cuerpo)
			}
			return `<FEXResultGet><Cbte_nro>8</Cbte_nro><Cae>76000000000008</Cae><Fch_venc_Cae>20270103</Fch_venc_Cae><Resultado>A</Resultado></FEXResultGet>` + okFex, true
		}
		return "", false
	})
	res, err := w.Emitir(context.Background(), facturaEPrueba())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Aprobado || res.Numero != 8 || res.CAE != "76000000000008" {
		t.Fatalf("tendría que recuperar el CAE con FEXGetCMP: %+v", res)
	}
	if n := strings.Count(strings.Join(falso.pedidos, ","), "FEXAuthorize"); n != 1 {
		t.Errorf("no tiene que reintentar FEXAuthorize (lo pidió %d veces)", n)
	}
}

func TestCotizacionYParametrosFex(t *testing.T) {
	w, _ := nuevoFexFalso(t, func(metodo, cuerpo string) (string, bool) {
		switch metodo {
		case "FEXGetPARAM_Ctz":
			if !strings.Contains(cuerpo, "<ar:Mon_id>DOL</ar:Mon_id>") {
				t.Errorf("falta la moneda: %s", cuerpo)
			}
			return `<FEXResultGet><Mon_ctz>1015.5</Mon_ctz><Fch_ctz>20261223</Fch_ctz></FEXResultGet>` + okFex, true
		case "FEXGetPARAM_DST_pais":
			return `<FEXResultGet><ClsFEXResponse_DST_pais><DST_Codigo>212</DST_Codigo><DST_Ds>ESTADOS UNIDOS</DST_Ds></ClsFEXResponse_DST_pais></FEXResultGet>` + okFex, true
		case "FEXGetPARAM_PtoVenta":
			return `<FEXResultGet><ClsFEXResponse_PtoVenta><Pve_Nro>5</Pve_Nro><Pve_Bloqueado>N</Pve_Bloqueado><Pve_FchBaja>NULL</Pve_FchBaja></ClsFEXResponse_PtoVenta>` +
				`<ClsFEXResponse_PtoVenta><Pve_Nro>6</Pve_Nro><Pve_Bloqueado>N</Pve_Bloqueado><Pve_FchBaja>20250101</Pve_FchBaja></ClsFEXResponse_PtoVenta></FEXResultGet>` + okFex, true
		}
		return "", false
	})
	ctx := context.Background()
	v, f, err := w.Cotizacion(ctx, "DOL")
	if err != nil || v != 1015.5 || f != "2026-12-23" {
		t.Fatalf("cotización: %v %v %v", v, f, err)
	}
	ps, err := w.Paises(ctx)
	if err != nil || len(ps) != 1 || ps[0].Codigo != "212" {
		t.Fatalf("países: %+v %v", ps, err)
	}
	pvs, err := w.PuntosDeVenta(ctx)
	if err != nil || len(pvs) != 1 || pvs[0].Numero != 5 {
		t.Fatalf("puntos de venta (sin los dados de baja): %+v %v", pvs, err)
	}
}

func TestValidarE(t *testing.T) {
	c := facturaEPrueba()
	c.ImporteTotal = 1400
	if ValidarE(c) == nil {
		t.Error("total distinto de la suma de ítems")
	}
	c = facturaEPrueba()
	c.IdImpositivo = ""
	if ValidarE(c) == nil {
		t.Error("sin ID impositivo ni CUIT del país")
	}
	c.CuitPaisCliente = "55000002126"
	if err := ValidarE(c); err != nil {
		t.Errorf("con CUIT del país alcanza: %v", err)
	}
	c = facturaEPrueba()
	c.FechaPago = time.Time{}
	if ValidarE(c) == nil {
		t.Error("servicios sin fecha de pago")
	}
}
