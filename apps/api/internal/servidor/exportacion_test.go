package servidor

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"facti/api/internal/arca"
)

const facturaAcme = `{
	"letra": "E",
	"receptor": {"nombre": "Acme Inc", "domicilio": "1 Main St, New York", "email": "pagos@acme.com"},
	"concepto": 2,
	"fecha": "2026-10-22",
	"exportacion": {"pais": 212, "paisNombre": "Estados Unidos de America", "idImpositivo": "12-3456789",
		"moneda": "USD", "formaPago": "Transferencia", "fechaPago": "2026-10-30"},
	"items": [{"descripcion": "Desarrollo de software - octubre 2026", "cantidad": 1, "unidad": "unidades", "precioUnitario": 1500}]
}`

func TestFormularioFacturaE(t *testing.T) {
	e := nuevoEntorno(t, nil)
	res, j := e.pedir(t, "GET", "/arca/exportacion?moneda=USD", "")
	if res.StatusCode != 200 {
		t.Fatalf("GET /arca/exportacion: %d %v", res.StatusCode, j)
	}
	if j["puntoVenta"] != 4.0 {
		t.Errorf("punto de venta de exportación: %v", j["puntoVenta"])
	}
	ctz, _ := j["cotizacion"].(map[string]any)
	if ctz["valor"] != 1015.5 || ctz["fecha"] != "2026-10-23" || ctz["moneda"] != "USD" {
		t.Errorf("cotización: %v", ctz)
	}
	paises, _ := j["paises"].([]any)
	if len(paises) != 2 {
		t.Fatalf("países: %v", j["paises"])
	}
	// Ordenados y con mayúscula solo al principio de cada palabra.
	if p, _ := paises[0].(map[string]any); p["codigo"] != "410" || p["descripcion"] != "Alemania" {
		t.Errorf("primer país: %v", p)
	}
	if p, _ := paises[1].(map[string]any); p["descripcion"] != "Estados Unidos de America" {
		t.Errorf("segundo país: %v", p)
	}
}

func TestEmitirFacturaE(t *testing.T) {
	e := nuevoEntorno(t, nil)
	res, j := e.pedir(t, "POST", "/facturas", facturaAcme)
	if res.StatusCode != 200 {
		t.Fatalf("emitir Factura E: %d %v", res.StatusCode, j)
	}
	if j["letra"] != "E" || j["tipo"] != 19.0 || j["puntoVenta"] != 4.0 || j["numero"] != 1.0 || j["cae"] != "76555555555555" ||
		j["moneda"] != "DOL" || j["cotizacion"] != 1015.5 || j["total"] != 1500.0 {
		t.Fatalf("respuesta: %v", j)
	}
	pedido, _ := e.arca.ultimoFEX.Load().(string)
	for _, parte := range []string{"<ar:Moneda_ctz>1015.5</ar:Moneda_ctz>", "<ar:Dst_cmp>212</ar:Dst_cmp>", "<ar:Id_impositivo>12-3456789</ar:Id_impositivo>",
		"<ar:Fecha_pago>20261030</ar:Fecha_pago>", "<ar:Imp_total>1500.00</ar:Imp_total>", "<ar:Cuit>20111111112</ar:Cuit>"} {
		if !strings.Contains(pedido, parte) {
			t.Errorf("falta %q en FEXAuthorize", parte)
		}
	}

	// Queda guardada con la moneda, el país y el cliente del exterior.
	id := int64(j["id"].(float64))
	res, v := e.pedir(t, "GET", "/comprobantes/"+itoa(id), "")
	if res.StatusCode != 200 {
		t.Fatalf("ver Factura E: %d %v", res.StatusCode, v)
	}
	c, _ := v["comprobante"].(map[string]any)
	rec, _ := c["receptor"].(map[string]any)
	if c["sigla"] != "E" || c["moneda"] != "DOL" || c["fechaPago"] != "2026-10-30" || c["condicionVenta"] != "Transferencia" ||
		rec["pais"] != 212.0 || rec["paisNombre"] != "Estados Unidos de America" || rec["docNro"] != "12-3456789" || rec["nombre"] != "Acme Inc" {
		t.Errorf("comprobante guardado: %v", c)
	}
	// El cliente del exterior aparece en Clientes.
	if _, cl := e.pedir(t, "GET", "/clientes", ""); !strings.Contains(jsonDe(cl), "Acme Inc") {
		t.Errorf("el cliente del exterior tiene que quedar en Clientes: %v", cl)
	}

	// Plan Gratis: una Factura E por mes.
	res, j = e.pedir(t, "POST", "/facturas", facturaAcme)
	if res.StatusCode != 403 || j["error"] != "limite_plan" || !strings.Contains(j["mensaje"].(string), "la Factura E") {
		t.Errorf("segunda Factura E del mes en Gratis: %d %v", res.StatusCode, j)
	}
	// La Factura C sigue andando aparte.
	if res, j := e.pedir(t, "POST", "/facturas", facturaLumen); res.StatusCode != 200 || j["letra"] != "C" {
		t.Errorf("Factura C después de la E: %d %v", res.StatusCode, j)
	}
}

func TestFacturaEValida(t *testing.T) {
	e := nuevoEntorno(t, nil)
	casos := map[string]string{
		"falta_id_impositivo": strings.Replace(facturaAcme, `"idImpositivo": "12-3456789"`, `"idImpositivo": ""`, 1),
		"moneda_invalida":     strings.Replace(facturaAcme, `"moneda": "USD"`, `"moneda": "ARS"`, 1),
		"datos_invalidos":     strings.Replace(facturaAcme, `"pais": 212`, `"pais": 0`, 1),
	}
	for codigo, cuerpo := range casos {
		if res, j := e.pedir(t, "POST", "/facturas", cuerpo); res.StatusCode != 400 || j["error"] != codigo {
			t.Errorf("%s: %d %v", codigo, res.StatusCode, j)
		}
	}
	if n := e.arca.ultimoE.Load(); n != 0 {
		t.Errorf("no tendría que haber ido a ARCA: %d", n)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func jsonDe(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestSinPermisoFex(t *testing.T) {
	err := sinPermisoFex(&arca.Error{Mensaje: "Computador no autorizado a acceder al servicio", Detalles: []arca.Detalle{{Codigo: "ns1:coe.notAuthorized", Mensaje: "Computador no autorizado a acceder al servicio"}}})
	e, ok := err.(*errorPedido)
	if !ok || e.codigo != "wsfex_no_autorizado" || e.estado != 409 {
		t.Fatalf("se esperaba el aviso para autorizar wsfex: %v", err)
	}
}
