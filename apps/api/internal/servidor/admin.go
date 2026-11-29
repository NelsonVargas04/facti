package servidor

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"facti/api/internal/arca"
	"facti/api/internal/datos"
)

// GET /api/admin/report: métricas globales para el portal de administración (admin-portal).
// Sin sesión de usuario: se protege con "Authorization: Bearer <ADMIN_REPORT_TOKEN>".
// Devuelve conteos e importes agregados y, para el dueño, email, nombre y plan de los últimos usuarios
// y de los más activos (hasta 10 por lista). Nunca CUIT, domicilio ni datos fiscales.
func (s *Servidor) reporteAdmin(w http.ResponseWriter, r *http.Request) error {
	if s.adminToken == "" {
		return &ConfiguracionError{Mensaje: "Falta ADMIN_REPORT_TOKEN para el reporte de administración."}
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(token), []byte(s.adminToken)) != 1 {
		return errSinSesion
	}
	d, err := s.datos(r.Context())
	if err != nil {
		return err
	}
	m, err := d.MetricasAdmin(r.Context(), s.hoyAR().Format("2006-01-02"))
	if err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}
	u, err := d.UsuariosAdmin(r.Context(), s.hoyAR().Format("2006-01-02"), 10)
	if err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}

	// Homologación de ARCA = staging; producción = production.
	entorno := "staging"
	if s.entorno == arca.Produccion {
		entorno = "production"
	}
	uso := map[string]any{"activeUsers": m.CuentasActivas}
	if m.BytesBase > 0 {
		uso["storageMb"] = m.BytesBase / (1 << 20)
	}
	w.Header().Set("Cache-Control", "no-store")
	responderJSON(w, http.StatusOK, map[string]any{
		"environments": map[string]any{
			entorno: map[string]any{"version": s.version, "lastDeployAt": s.inicio.UTC().Format(time.RFC3339)},
		},
		"usage": uso,
		"billing": map[string]any{
			"currency":        "ARS",
			"revenueMonth":    m.CobradoMes,
			"mrr":             m.MRR,
			"openInvoices":    m.PagosPendientes,
			"overdueInvoices": m.PagosRechazados,
		},
		"costs": []any{},
		"users": map[string]any{
			"total":        m.Cuentas,
			"newThisMonth": u.NuevosMes,
			"recent":       usuariosJSON(u.Recientes),
			"active":       usuariosJSON(u.Activos),
		},
		"metrics": []map[string]any{
			{"label": "Cuentas", "value": m.Cuentas},
			{"label": "Con CUIT cargado", "value": m.CuentasConCuit},
			{"label": "Pro", "value": m.CuentasPro},
			{"label": "Comprobantes del mes", "value": m.ComprobantesMes},
			{"label": "Comprobantes (30 días)", "value": m.Comprobantes30d},
		},
	})
	return nil
}

// usuariosJSON: email, nombre y plan para que el dueño sepa quién usa Facti. Nunca CUIT ni datos fiscales.
func usuariosJSON(us []datos.UsuarioAdmin) []map[string]any {
	out := make([]map[string]any, 0, len(us))
	for _, u := range us {
		out = append(out, map[string]any{
			"email":        u.Email,
			"name":         u.Nombre,
			"plan":         string(u.Plan),
			"createdAt":    u.CreadaEn.UTC().Format(time.RFC3339),
			"lastActiveAt": u.UltimaFactura,
			"activity30d":  u.Comprobantes30d,
		})
	}
	return out
}
