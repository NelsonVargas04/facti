package servidor

import "testing"

// Antes de emitir: cómo quedarías con la factura nueva.
func TestSimularFactura(t *testing.T) {
	e := nuevoEntorno(t, nil)
	for _, q := range []string{"", "?monto=abc", "?monto=-1"} {
		if res, j := e.pedir(t, "GET", "/monotributo/simular"+q, ""); res.StatusCode != 400 || j["error"] != "monto_invalido" {
			t.Errorf("%q: %d %v", q, res.StatusCode, j)
		}
	}
	if res, j := e.pedir(t, "PUT", "/cuenta/facturacion-previa", `{"total": 30000000}`); res.StatusCode != 200 {
		t.Fatalf("previa: %d %v", res.StatusCode, j)
	}
	res, j := e.pedir(t, "GET", "/monotributo/simular?monto=1500000", "")
	if res.StatusCode != 200 || j["ingresos"] != 31500000.0 || j["letra"] == "" || j["titulo"] == "" {
		t.Fatalf("simular: %d %v", res.StatusCode, j)
	}
}
