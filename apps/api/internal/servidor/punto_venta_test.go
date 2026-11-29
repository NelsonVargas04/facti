package servidor

import (
	"testing"
	"time"

	"facti/api/internal/datos"
)

// Cada cuenta factura con su propio punto de venta de ARCA.
func TestPuntoVenta(t *testing.T) {
	e := &entorno{arca: &arcaSimulado{}, mem: datos.NuevaMemoria()}
	cl := e.arca.clientes(t)
	// Las cuentas nuevas arrancan con el 1, pero en ARCA el CUIT solo tiene habilitado el 3.
	e.h = Nuevo(Opciones{
		Arca: func() (*ClientesArca, error) { return cl, nil }, Datos: FijarDatos(e.mem), Auth: authFalso{},
		PuntoVenta: 1, Ahora: func() time.Time { return hoy }, Categorias: escalaFija{},
	})
	res, j := e.pedir(t, "PUT", "/cuenta/cuit", `{"cuit":"20-11111111-2"}`)
	if res.StatusCode != 200 || j["cuenta"].(map[string]any)["puntoVenta"] != 3.0 {
		t.Fatalf("al cargar el CUIT tendría que quedar el único habilitado (3): %d %v", res.StatusCode, j)
	}
	for _, pv := range []string{`{"puntoVenta": 7}`, `{"puntoVenta": 9}`} {
		if res, j := e.pedir(t, "PUT", "/cuenta/punto-venta", pv); res.StatusCode != 409 || j["error"] != "punto_venta_no_habilitado" {
			t.Errorf("%s: %d %v", pv, res.StatusCode, j)
		}
	}
	if res, _ := e.pedir(t, "PUT", "/cuenta/punto-venta", `{"puntoVenta": 0}`); res.StatusCode != 400 {
		t.Errorf("punto de venta 0: %d", res.StatusCode)
	}
	if res, j := e.pedir(t, "PUT", "/cuenta/punto-venta", `{"puntoVenta": 3}`); res.StatusCode != 200 || j["cuenta"].(map[string]any)["puntoVenta"] != 3.0 {
		t.Fatalf("elegir el 3: %d %v", res.StatusCode, j)
	}
	// Sin sesión, nada.
	if res, _ := pedir(t, e.h, "PUT", "/cuenta/punto-venta", `{"puntoVenta": 3}`); res.StatusCode != 401 {
		t.Errorf("sin sesión: %d", res.StatusCode)
	}
}
