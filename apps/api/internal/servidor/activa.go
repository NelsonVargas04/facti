package servidor

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// GET /mantener-activa: el plan gratis de Supabase pausa el proyecto después de una semana sin
// actividad, y mientras está pausado nadie puede ingresar. Un cron diario (Vercel y GitHub Actions)
// llama a esta ruta, que hace una consulta a la base y un pedido HTTP a Supabase.
// Es pública y no devuelve datos; para que no se pueda abusar, toca Supabase como mucho cada 10 minutos.
type mantenerActiva struct {
	mu     sync.Mutex
	ultima time.Time
	res    map[string]any
}

const intervaloActiva = 10 * time.Minute

// pingeable lo implementa Postgres; la base en memoria de los tests no lo necesita.
type pingeable interface {
	Ping(ctx context.Context) error
}

func (s *Servidor) mantenerActiva(w http.ResponseWriter, r *http.Request) {
	s.activa.mu.Lock()
	defer s.activa.mu.Unlock()
	ahora := time.Now()
	if s.activa.res != nil && ahora.Sub(s.activa.ultima) < intervaloActiva {
		responderJSON(w, http.StatusOK, s.activa.res)
		return
	}
	ctx, cancelar := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancelar()

	res := map[string]any{"base": "sin_configurar", "supabase": "sin_configurar"}
	ok := true
	if d, err := s.datos(ctx); err != nil {
		res["base"], ok = "error", false
		s.log.Warn("mantener activa: base", "error", err)
	} else if p, sirve := d.(pingeable); sirve {
		if err := p.Ping(ctx); err != nil {
			res["base"], ok = "error", false
			s.log.Warn("mantener activa: base", "error", err)
		} else {
			res["base"] = "ok"
		}
	}
	if s.supabaseURL != "" {
		// El JWKS es público (no necesita clave) y pasa por la puerta HTTP de Supabase.
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.supabaseURL+"/auth/v1/.well-known/jwks.json", nil)
		if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != http.StatusOK {
			res["supabase"], ok = "error", false
			if err == nil {
				resp.Body.Close()
			}
			s.log.Warn("mantener activa: supabase", "error", err)
		} else {
			resp.Body.Close()
			res["supabase"] = "ok"
		}
	}
	res["ok"] = ok
	res["hora"] = ahora.UTC().Format(time.RFC3339)
	if !ok {
		// No se guarda: el próximo intento vuelve a probar.
		responderJSON(w, http.StatusServiceUnavailable, res)
		return
	}
	s.activa.ultima, s.activa.res = ahora, res
	responderJSON(w, http.StatusOK, res)
}
