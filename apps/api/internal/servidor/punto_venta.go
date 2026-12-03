package servidor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"facti/api/internal/arca"
	"facti/api/internal/datos"
)

// puntosHabilitados: los puntos de venta Web Services del CUIT que se pueden usar (no bloqueados).
func puntosHabilitados(pv []arca.PuntoVenta) []int {
	out := []int{}
	for _, p := range pv {
		if !p.Bloqueado {
			out = append(out, p.Numero)
		}
	}
	return out
}

// elegirPuntoVentaSolo: si en ARCA el CUIT tiene un solo punto de venta Web Services habilitado,
// queda elegido. Si ARCA no responde o todavía no delegó la facturación, no pasa nada: lo elige después.
func (s *Servidor) elegirPuntoVentaSolo(ctx context.Context, d datos.Datos, c datos.Cuenta) datos.Cuenta {
	if c.Cuit == "" {
		return c
	}
	cl, err := s.arca()
	if err != nil {
		return c
	}
	w, err := cl.WsfeDeCuenta(ctx, d, c)
	if err != nil {
		return c
	}
	pv, err := w.PuntosDeVenta(ctx)
	if err != nil {
		return c
	}
	if hab := puntosHabilitados(pv); len(hab) == 1 && hab[0] != c.PuntoVenta {
		if act, err := d.AsignarPuntoVenta(ctx, c.ID, hab[0]); err == nil {
			return act
		}
	}
	return c
}

// PUT /cuenta/punto-venta {"puntoVenta": 3}: tiene que ser uno de los Web Services de su CUIT en ARCA.
func (s *Servidor) asignarPuntoVenta(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		PuntoVenta int `json:"puntoVenta"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || body.PuntoVenta < 1 || body.PuntoVenta > 99998 {
		return pedidoInvalido("punto_venta_invalido", "Elegí un punto de venta válido.")
	}
	d, c, cl, err := s.emisor(r)
	if err != nil {
		return err
	}
	wsfe, err := cl.WsfeDeCuenta(r.Context(), d, c)
	if err != nil {
		return err
	}
	pv, err := wsfe.PuntosDeVenta(r.Context())
	if err != nil {
		return err
	}
	hab := puntosHabilitados(pv)
	ok := false
	for _, n := range hab {
		if n == body.PuntoVenta {
			ok = true
		}
	}
	// En homologación el CUIT de prueba puede no tener puntos de venta cargados: se acepta igual.
	if !ok && !(cl.Cfg.Entorno == arca.Homologacion && len(hab) == 0) {
		return &errorPedido{
			estado: http.StatusConflict, codigo: "punto_venta_no_habilitado",
			mensaje: fmt.Sprintf("El punto de venta %d no está habilitado para Web Services en tu ARCA. Creá uno de tipo \"Factura Electrónica – Monotributo – Web Services\" o elegí otro.", body.PuntoVenta),
		}
	}
	act, err := d.AsignarPuntoVenta(r.Context(), c.ID, body.PuntoVenta)
	if err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}
	responderJSON(w, http.StatusOK, map[string]any{"cuenta": act})
	return nil
}
