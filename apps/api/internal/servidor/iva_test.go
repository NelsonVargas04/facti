package servidor

import (
	"context"
	"strings"
	"testing"

	"facti/api/internal/datos"
)

// comoInscripto deja a Lucía como responsable inscripta (emite A, B y M).
func comoInscripto(t *testing.T, e *entorno) {
	t.Helper()
	if _, err := e.mem.ActualizarPerfil(context.Background(), 1, datos.Perfil{Nombre: "FERNANDEZ LUCIA", Condicion: "responsable_inscripto"}); err != nil {
		t.Fatal(err)
	}
}

const facturaA = `{
	"letra": "A",
	"receptor": {"docTipo": 80, "docNro": "30-50001091-2", "condicionIvaReceptorId": 1, "nombre": "ESTUDIO LUMEN SRL", "condicion": "responsable_inscripto"},
	"concepto": 1, "fecha": "2026-10-12", "condicionVenta": "Transferencia bancaria",
	"items": [
		{"descripcion": "Monitor", "cantidad": 2, "unidad": "unidades", "precioUnitario": 100000, "alicuota": 21},
		{"descripcion": "Libro", "cantidad": 1, "unidad": "unidades", "precioUnitario": 20000, "alicuota": 10.5}
	]
}`

func TestFacturaADiscriminaIVA(t *testing.T) {
	e := nuevoEntorno(t, nil)
	comoInscripto(t, e)
	res, j := e.pedir(t, "POST", "/facturas", facturaA)
	// Neto 220.000; IVA 42.000 (21% de 200.000) + 2.100 (10,5% de 20.000) = 44.100; total 264.100.
	if res.StatusCode != 200 || j["letra"] != "A" || j["tipo"] != 1.0 || j["total"] != 264100.0 {
		t.Fatalf("emitir A: %d %v", res.StatusCode, j)
	}
	x, _ := e.arca.ultimoCAE.Load().(string)
	for _, want := range []string{"<ar:CbteTipo>1</ar:CbteTipo>", "<ar:ImpNeto>220000.00</ar:ImpNeto>", "<ar:ImpIVA>44100.00</ar:ImpIVA>",
		"<ar:Id>5</ar:Id><ar:BaseImp>200000.00</ar:BaseImp><ar:Importe>42000.00</ar:Importe>",
		"<ar:Id>4</ar:Id><ar:BaseImp>20000.00</ar:BaseImp><ar:Importe>2100.00</ar:Importe>"} {
		if !strings.Contains(x, want) {
			t.Errorf("al pedido a ARCA le falta %s\n%s", want, x)
		}
	}
	_, r := e.pedir(t, "GET", "/comprobantes/1", "")
	c, _ := r["comprobante"].(map[string]any)
	if c["neto"] != 220000.0 || c["iva"] != 44100.0 || c["sigla"] != "A" {
		t.Errorf("guardada: %v", c)
	}
	items, _ := c["items"].([]any)
	if it, _ := items[0].(map[string]any); it["alicuota"] != 21.0 {
		t.Errorf("ítem sin alícuota: %v", items)
	}

	// Nota de crédito A por el total.
	res, j = e.pedir(t, "POST", "/comprobantes/1/nota-credito", "")
	if res.StatusCode != 200 || j["tipo"] != 3.0 || j["total"] != 264100.0 {
		t.Fatalf("nota de crédito A: %d %v", res.StatusCode, j)
	}
}

func TestFacturaBConIVAIncluido(t *testing.T) {
	e := nuevoEntorno(t, nil)
	comoInscripto(t, e)
	cuerpo := `{"letra": "B", "receptor": {"docTipo": 99, "docNro": "0", "condicionIvaReceptorId": 5, "nombre": "Consumidor final"},
		"concepto": 1, "fecha": "2026-10-12", "items": [{"descripcion": "Silla", "cantidad": 1, "precioUnitario": 12100, "alicuota": 21}]}`
	res, j := e.pedir(t, "POST", "/facturas", cuerpo)
	if res.StatusCode != 200 || j["tipo"] != 6.0 || j["total"] != 12100.0 {
		t.Fatalf("emitir B: %d %v", res.StatusCode, j)
	}
	x, _ := e.arca.ultimoCAE.Load().(string)
	if !strings.Contains(x, "<ar:ImpNeto>10000.00</ar:ImpNeto>") || !strings.Contains(x, "<ar:ImpIVA>2100.00</ar:ImpIVA>") {
		t.Errorf("B con IVA incluido mal separado:\n%s", x)
	}
	// Nota de crédito B parcial: lleva la alícuota de la factura.
	res, j = e.pedir(t, "POST", "/comprobantes/1/nota-credito", `{"importe": 6050}`)
	if res.StatusCode != 200 || j["tipo"] != 8.0 || j["total"] != 6050.0 {
		t.Fatalf("nota de crédito B parcial: %d %v", res.StatusCode, j)
	}
}

func TestLetraSegunCondicion(t *testing.T) {
	e := nuevoEntorno(t, nil)
	// Monotributista: no puede emitir A.
	if res, j := e.pedir(t, "POST", "/facturas", facturaA); res.StatusCode != 422 || j["error"] != "letra_no_corresponde" {
		t.Fatalf("monotributista con A: %d %v", res.StatusCode, j)
	}
	comoInscripto(t, e)
	// Inscripto: no emite C, ni B a un inscripto, ni A a un consumidor final, y la A pide alícuota.
	casos := map[string]string{
		"C a inscripto":   facturaLumen,
		"B a inscripto":   strings.Replace(facturaA, `"letra": "A"`, `"letra": "B"`, 1),
		"A a cons. final": strings.Replace(facturaA, `"condicionIvaReceptorId": 1`, `"condicionIvaReceptorId": 5`, 1),
	}
	for nombre, cuerpo := range casos {
		if res, j := e.pedir(t, "POST", "/facturas", cuerpo); res.StatusCode != 422 || j["error"] != "letra_no_corresponde" {
			t.Errorf("%s: %d %v", nombre, res.StatusCode, j)
		}
	}
	sinAlicuota := strings.Replace(facturaA, `, "alicuota": 21}`, `}`, 1)
	if res, j := e.pedir(t, "POST", "/facturas", sinAlicuota); res.StatusCode != 400 || j["error"] != "alicuota_invalida" {
		t.Errorf("sin alícuota: %d %v", res.StatusCode, j)
	}
	if n := e.arca.ultimo.Load(); n != 0 {
		t.Errorf("no tenía que llegar nada a ARCA (%d)", n)
	}
}
