package servidor

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"facti/api/internal/datos"
)

// datosConPing es la base en memoria con el Ping que tiene Postgres.
type datosConPing struct {
	*datos.Memoria
	pings *atomic.Int32
	err   error
}

func (d datosConPing) Ping(context.Context) error { d.pings.Add(1); return d.err }

func TestMantenerActiva(t *testing.T) {
	var pedidosSupabase atomic.Int32
	supa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/jwks.json" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		pedidosSupabase.Add(1)
		w.Write([]byte(`{"keys":[]}`))
	}))
	defer supa.Close()

	var pings atomic.Int32
	base := datosConPing{Memoria: datos.NuevaMemoria(), pings: &pings}
	h := Nuevo(Opciones{Datos: FijarDatos(base), SupabaseURL: supa.URL + "/", Categorias: escalaFija{}})

	pedir := func() (int, map[string]any) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/mantener-activa", nil))
		var j map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &j)
		return rec.Code, j
	}

	code, j := pedir()
	if code != 200 || j["ok"] != true || j["base"] != "ok" || j["supabase"] != "ok" {
		t.Fatalf("primer ping: %d %v", code, j)
	}
	// Un segundo pedido enseguida no vuelve a tocar Supabase (no se puede usar para cargarla).
	if code, _ := pedir(); code != 200 || pings.Load() != 1 || pedidosSupabase.Load() != 1 {
		t.Fatalf("segundo ping: %d, pings %d, supabase %d", code, pings.Load(), pedidosSupabase.Load())
	}

	// Si la base falla, responde 503 y no guarda el resultado.
	var pings2 atomic.Int32
	h2 := Nuevo(Opciones{Datos: FijarDatos(datosConPing{Memoria: datos.NuevaMemoria(), pings: &pings2, err: errors.New("pausada")}), Categorias: escalaFija{}})
	for range 2 {
		rec := httptest.NewRecorder()
		h2.ServeHTTP(rec, httptest.NewRequest("GET", "/mantener-activa", nil))
		if rec.Code != 503 {
			t.Fatalf("base caída: %d %s", rec.Code, rec.Body)
		}
	}
	if pings2.Load() != 2 {
		t.Errorf("con error tiene que reintentar: %d pings", pings2.Load())
	}
}
