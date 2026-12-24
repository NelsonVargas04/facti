package monotributo

import (
	"strings"
	"testing"
)

func TestSimularFactura(t *testing.T) {
	// D: tope 30.628.651,43. 2.200.000 x 12 = 26.400.000 (86%).
	tranquilo := Simular(parejo(1_000_000), Respaldo, "D", hoy, 500_000)
	if tranquilo.Nivel != "" || tranquilo.Letra != "D" || tranquilo.Porcentaje != 40.8 || !strings.Contains(tranquilo.Titulo, "usás el 40% del tope de la D") {
		t.Fatalf("tranquilo: %+v", tranquilo)
	}
	cerca := Simular(parejo(2_200_000), Respaldo, "D", hoy, 1_000_000)
	if cerca.Nivel != "info" || cerca.Falta != 3_228_651.43 || !strings.Contains(cerca.Titulo, "llegás al 89% del tope de la D") {
		t.Fatalf("cerca: %+v", cerca)
	}
	pasa := Simular(parejo(2_200_000), Respaldo, "D", hoy, 5_000_000)
	if pasa.Nivel != "aviso" || pasa.Corresponde != "E" || pasa.Falta >= 0 || !strings.Contains(pasa.Texto, "te tocaría la E") {
		t.Fatalf("pasa: %+v", pasa)
	}
	excl := Simular(parejo(9_000_000), Respaldo, "K", hoy, 1_000_000)
	if excl.Nivel != "peligro" || !strings.Contains(excl.Titulo, "exclusión") {
		t.Fatalf("exclusión: %+v", excl)
	}
	// Sin categoría en el padrón: compara con la que tenías por ingresos.
	sin := Simular(parejo(1_000_000), Respaldo, "", hoy, 0)
	if sin.Letra != "A" && sin.Letra != "B" {
		t.Fatalf("sin padrón: %+v", sin)
	}
}

func TestMesDeLaProyeccion(t *testing.T) {
	// Venía en 1,5 M por mes y los últimos 3 meses facturó 4 M: a ese ritmo pasa la D en unos meses.
	subiendo := make([]float64, 12)
	for i := range subiendo {
		subiendo[i] = 1_500_000
	}
	subiendo[8], subiendo[9], subiendo[10] = 4_000_000, 4_000_000, 4_000_000
	c := Analizar(subiendo, Respaldo, "D", hoy)
	p := c.Padron
	if p == nil || p.Letra != "D" || p.EnMeses == nil || p.Mes == "" {
		t.Fatalf("proyección sin mes: %+v", p)
	}
	if want := hoy.AddDate(0, *p.EnMeses, 0).Format("2006-01"); p.Mes != want {
		t.Fatalf("mes %s, se esperaba %s", p.Mes, want)
	}
	if Analizar(subiendo, Respaldo, "", hoy).Padron != nil {
		t.Fatal("sin categoría en el padrón no hay proyección de la tuya")
	}
}
