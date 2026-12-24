package servidor

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"facti/api/internal/arca"
	"facti/api/internal/cotizacion"
	"facti/api/internal/datos"
	"facti/api/internal/miscomprobantes"
	"facti/api/internal/monotributo"
)

// maxArchivo es el tamaño máximo del archivo de Mis Comprobantes (un año entero entra de sobra).
const maxArchivo = 4 << 20

// importarComprobantes recibe el archivo de "Mis Comprobantes – Emitidos" (CSV o Excel, en el cuerpo
// del pedido tal cual) y guarda los comprobantes emitidos fuera de Facti.
func (s *Servidor) importarComprobantes(w http.ResponseWriter, r *http.Request) error {
	// Primero la sesión: sin ella no se lee el archivo (que puede pesar varios MB).
	d, c, err := s.cuenta(r)
	if err != nil {
		return err
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxArchivo))
	if err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			return pedidoInvalido("archivo_grande", "El archivo pesa más de 4 MB. Bajá menos meses por vez (con 12 alcanza).")
		}
		return pedidoInvalido("archivo_invalido", "No pudimos leer el archivo.")
	}
	leido, err := miscomprobantes.Leer(b)
	if err != nil {
		return pedidoInvalido("archivo_invalido", err.Error())
	}
	imp, err := d.ImportarExternos(r.Context(), c.ID, leido.Comprobantes)
	if err != nil {
		return &BaseDatosError{Mensaje: "No se pudieron guardar los comprobantes: " + err.Error()}
	}
	// El archivo trae el detalle real: reemplaza al total escrito a mano (si no, se contaría dos veces).
	if imp.Nuevos > 0 {
		if err := d.GuardarFacturacionPrevia(r.Context(), c.ID, datos.FacturacionPrevia{}); err != nil {
			return &BaseDatosError{Mensaje: err.Error()}
		}
	}
	errores := leido.Errores
	if errores == nil {
		errores = []miscomprobantes.ErrorFila{}
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"leidos":      len(leido.Comprobantes),
		"importacion": imp,
		"errores":     errores,
	})
	return nil
}

// ingresos12 devuelve los ingresos de los últimos 12 meses (incluido el actual), del más viejo al actual.
func (s *Servidor) ingresos12(r *http.Request, d datos.Datos, cuentaID int64) ([]datos.IngresoMes, string, error) {
	ahora := s.ahora().In(arca.HoraArgentina)
	ini := time.Date(ahora.Year(), ahora.Month(), 1, 0, 0, 0, 0, arca.HoraArgentina).AddDate(0, -11, 0)
	_, hasta := mes(ahora)
	m, err := d.IngresosPorMes(r.Context(), cuentaID, ini.Format("2006-01-02"), hasta)
	if err != nil {
		return nil, "", &BaseDatosError{Mensaje: err.Error()}
	}
	// Lo facturado antes de Facti (escrito por el usuario) va repartido parejo entre sus meses; a medida
	// que esos meses salen de la ventana de 12, deja de contar solo.
	prev, err := d.FacturacionPrevia(r.Context(), cuentaID)
	if err != nil {
		return nil, "", &BaseDatosError{Mensaje: err.Error()}
	}
	if prev != nil {
		// El número de ARCA incluye lo que ya se facturó con Facti en ese período: se descuenta para
		// no contarlo dos veces.
		factiAntes, err := d.IngresosPorMes(r.Context(), cuentaID, prev.Desde, prev.Hasta)
		if err != nil {
			return nil, "", &BaseDatosError{Mensaje: err.Error()}
		}
		var yaEnFacti float64
		for _, x := range factiAntes {
			yaEnFacti += x.Facti
		}
		escala := 0.0
		if prev.Total > yaEnFacti && prev.Total > 0 {
			escala = (prev.Total - yaEnFacti) / prev.Total
		}
		porMes := prev.PorMes()
		for i := range m {
			m[i].Externo += porMes[m[i].Mes] * escala
		}
	}
	return m, ini.Format("2006-01-02"), nil
}

// verTopes devuelve la facturación de 12 meses (con y sin Facti), la categoría que corresponde,
// cuánto falta para cada tope y las alertas.
func (s *Servidor) verTopes(w http.ResponseWriter, r *http.Request) error {
	d, c, err := s.cuenta(r)
	if err != nil {
		return err
	}
	porMes, desde, err := s.ingresos12(r, d, c.ID)
	if err != nil {
		return err
	}
	ext, err := d.EstadoExternos(r.Context(), c.ID)
	if err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}
	prev, err := d.FacturacionPrevia(r.Context(), c.ID)
	if err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}
	totales := make([]float64, len(porMes))
	var facti, externo float64
	for i, m := range porMes {
		totales[i] = m.Facti + m.Externo
		facti += m.Facti
		externo += m.Externo
	}
	escala := s.categorias.Escala(r.Context())
	// Dólar oficial del BCRA, para mostrar el margen en dólares (solo informativo).
	var dolar *cotizacion.Dolar
	if s.cotizador != nil {
		if dol, err := s.cotizador.Dolar(r.Context()); err == nil {
			dolar = &dol
		}
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"dolar":    dolar,
		"desde":    desde,
		"porMes":   porMes,
		"facti":    facti,
		"externo":  externo,
		"externos": ext,
		"previa":   prev,
		"analisis": monotributo.Analizar(totales, escala, c.Categoria, s.ahora().In(arca.HoraArgentina)),
		"escala":   map[string]any{"vigenteDesde": escala.VigenteDesde, "origen": escala.Origen},
	})
	return nil
}

// GET /monotributo/simular?monto=1500000: cómo quedarías con una factura de ese monto (en pesos),
// antes de emitirla.
func (s *Servidor) simularFactura(w http.ResponseWriter, r *http.Request) error {
	monto, err := strconv.ParseFloat(r.URL.Query().Get("monto"), 64)
	if err != nil || monto < 0 || monto > 1e13 || math.IsNaN(monto) {
		return pedidoInvalido("monto_invalido", "Pasá el monto de la factura en pesos.")
	}
	d, c, err := s.cuenta(r)
	if err != nil {
		return err
	}
	porMes, _, err := s.ingresos12(r, d, c.ID)
	if err != nil {
		return err
	}
	totales := make([]float64, len(porMes))
	for i, m := range porMes {
		totales[i] = m.Facti + m.Externo
	}
	escala := s.categorias.Escala(r.Context())
	responderJSON(w, http.StatusOK, monotributo.Simular(totales, escala, c.Categoria, s.ahora().In(arca.HoraArgentina), monto))
	return nil
}

// PUT /cuenta/facturacion-previa {"total": 20403504}: lo facturado en los últimos 12 meses antes de
// usar Facti, tal cual lo muestra ARCA en Monotributo. Con total 0 se borra.
func (s *Servidor) guardarFacturacionPrevia(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Total *float64 `json:"total"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || body.Total == nil ||
		*body.Total < 0 || *body.Total > 1e13 || math.IsNaN(*body.Total) {
		return pedidoInvalido("total_invalido", "Escribí cuánto facturaste, en pesos.")
	}
	d, c, err := s.cuenta(r)
	if err != nil {
		return err
	}
	// Es lo que ARCA muestra en "Comprobantes emitidos" hasta ayer: desde el inicio del período de
	// recategorización en curso (01/01 o 01/07), no desde hace 12 meses.
	ahora := s.ahora().In(arca.HoraArgentina)
	f := datos.FacturacionPrevia{
		Total: math.Round(*body.Total*100) / 100,
		Desde: datos.InicioPeriodoArca(ahora.AddDate(0, 0, -1)),
		Hasta: ahora.AddDate(0, 0, -1).Format("2006-01-02"),
	}
	if f.Hasta < f.Desde {
		f.Hasta = f.Desde
	}
	if err := d.GuardarFacturacionPrevia(r.Context(), c.ID, f); err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}
	prev, err := d.FacturacionPrevia(r.Context(), c.ID)
	if err != nil {
		return &BaseDatosError{Mensaje: err.Error()}
	}
	responderJSON(w, http.StatusOK, map[string]any{"previa": prev})
	return nil
}
