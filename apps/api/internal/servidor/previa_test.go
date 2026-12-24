package servidor

import "testing"

// Lo facturado antes de Facti, escrito a mano: se suma a los topes y lo reemplaza el archivo.
func TestFacturacionPrevia(t *testing.T) {
	e := nuevoEntorno(t, nil)
	for _, cuerpo := range []string{`{}`, `{"total": -5}`, `{"total": "mucho"}`} {
		if res, j := e.pedir(t, "PUT", "/cuenta/facturacion-previa", cuerpo); res.StatusCode != 400 || j["error"] != "total_invalido" {
			t.Errorf("%s: %d %v", cuerpo, res.StatusCode, j)
		}
	}
	res, j := e.pedir(t, "PUT", "/cuenta/facturacion-previa", `{"total": 12000000}`)
	p, _ := j["previa"].(map[string]any)
	if res.StatusCode != 200 || p["total"] != 12000000.0 || p["desde"] == "" {
		t.Fatalf("guardar: %d %v", res.StatusCode, j)
	}
	_, j = e.pedir(t, "GET", "/monotributo/topes", "")
	if j["externo"] != 12000000.0 || j["previa"] == nil {
		t.Fatalf("topes con lo previo: %v", j)
	}
	porMes, _ := j["porMes"].([]any)
	if len(porMes) != 12 {
		t.Fatalf("meses: %v", porMes)
	}
	// Hoy es 22/10/2026: ARCA cuenta desde el 01/01, así que se reparte en 10 meses (enero a octubre).
	if m, _ := porMes[0].(map[string]any); m["externo"] != 0.0 {
		t.Errorf("noviembre 2025 queda afuera: %v", porMes[0])
	}
	if m, _ := porMes[2].(map[string]any); m["mes"] != "2026-01" || m["externo"] != 1200000.0 {
		t.Errorf("repartido parejo desde enero: %v", porMes[2])
	}
	if p["desde"] != "2026-01-01" {
		t.Errorf("desde: %v", p["desde"])
	}
	_, j = e.pedir(t, "GET", "/resumen", "")
	if u, _ := j["ultimos12Meses"].(map[string]any); u["facturado"] != 12000000.0 {
		t.Errorf("resumen: %v", j["ultimos12Meses"])
	}
	// Subir el archivo trae el detalle real y reemplaza lo escrito a mano.
	csv := "Fecha;Tipo;Punto de Venta;Número Desde;Moneda;Imp. Total\n10/08/2026;11 - Factura C;1;40;$;30.000.000,00\n"
	if res, j := e.pedir(t, "POST", "/comprobantes/importar", csv); res.StatusCode != 200 {
		t.Fatalf("importar: %d %v", res.StatusCode, j)
	}
	_, j = e.pedir(t, "GET", "/monotributo/topes", "")
	if j["externo"] != 30000000.0 || j["previa"] != nil {
		t.Errorf("después de importar: externo %v previa %v", j["externo"], j["previa"])
	}
	// Con 0 se borra.
	e.pedir(t, "PUT", "/cuenta/facturacion-previa", `{"total": 5}`)
	e.pedir(t, "PUT", "/cuenta/facturacion-previa", `{"total": 0}`)
	if _, j = e.pedir(t, "GET", "/monotributo/topes", ""); j["previa"] != nil {
		t.Errorf("borrar: %v", j["previa"])
	}
}
