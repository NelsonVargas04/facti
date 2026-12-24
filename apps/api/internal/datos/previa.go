package datos

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// FacturacionPrevia es lo que el usuario facturó antes de usar Facti (en la web de ARCA o con otra
// app), escrito por él tal cual se lo muestra ARCA en Monotributo. ARCA no lo da por web service.
// Se reparte parejo entre los meses de Desde a Hasta para sumarlo a los topes.
type FacturacionPrevia struct {
	Total     float64   `json:"total"`
	Desde     string    `json:"desde"` // AAAA-MM-DD
	Hasta     string    `json:"hasta"` // AAAA-MM-DD
	CargadaEn time.Time `json:"cargadaEn"`
}

// InicioPeriodoArca es desde cuándo cuenta ARCA lo facturado en el panel de Monotributo: los 12
// meses que cierran con el semestre en curso (para recategorizar en enero cuenta enero a diciembre;
// en julio, julio del año anterior a junio). Así lo muestra ARCA: "01/01/2026 al 23/12/2026".
func InicioPeriodoArca(dia time.Time) string {
	if dia.Month() >= time.July {
		return time.Date(dia.Year(), time.January, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	}
	return time.Date(dia.Year()-1, time.July, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

// PorMes reparte el total parejo entre los meses del período (AAAA-MM → pesos).
func (f FacturacionPrevia) PorMes() map[string]float64 {
	meses := mesesEntre(f.Desde, f.Hasta)
	out := map[string]float64{}
	if len(meses) == 0 || f.Total <= 0 {
		return out
	}
	parte := f.Total / float64(len(meses))
	for _, m := range meses {
		out[m] = parte
	}
	return out
}

// Previas guarda lo facturado antes de Facti (uno por cuenta).
type Previas interface {
	// GuardarFacturacionPrevia la crea o la reemplaza. Con total 0 la borra.
	GuardarFacturacionPrevia(ctx context.Context, cuentaID int64, f FacturacionPrevia) error
	// FacturacionPrevia devuelve nil si el usuario no la cargó.
	FacturacionPrevia(ctx context.Context, cuentaID int64) (*FacturacionPrevia, error)
}

func (m *Memoria) GuardarFacturacionPrevia(_ context.Context, cuentaID int64, f FacturacionPrevia) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.previas == nil {
		m.previas = map[int64]FacturacionPrevia{}
	}
	if f.Total <= 0 {
		delete(m.previas, cuentaID)
		return nil
	}
	f.CargadaEn = m.ahora()
	m.previas[cuentaID] = f
	return nil
}

func (m *Memoria) FacturacionPrevia(_ context.Context, cuentaID int64) (*FacturacionPrevia, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.previas[cuentaID]
	if !ok {
		return nil, nil
	}
	return &f, nil
}

func (p *Postgres) GuardarFacturacionPrevia(ctx context.Context, cuentaID int64, f FacturacionPrevia) error {
	if f.Total <= 0 {
		_, err := p.pool.Exec(ctx, `delete from facti.facturacion_previa where cuenta_id = $1`, cuentaID)
		return err
	}
	_, err := p.pool.Exec(ctx, `
		insert into facti.facturacion_previa (cuenta_id, total, desde, hasta)
		values ($1, $2, $3::date, $4::date)
		on conflict (cuenta_id) do update
		set total = excluded.total, desde = excluded.desde, hasta = excluded.hasta, cargada_en = now()`,
		cuentaID, f.Total, f.Desde, f.Hasta)
	return err
}

func (p *Postgres) FacturacionPrevia(ctx context.Context, cuentaID int64) (*FacturacionPrevia, error) {
	var f FacturacionPrevia
	var desde, hasta time.Time
	err := p.pool.QueryRow(ctx, `
		select total::float8, desde, hasta, cargada_en from facti.facturacion_previa where cuenta_id = $1`, cuentaID).
		Scan(&f.Total, &desde, &hasta, &f.CargadaEn)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	f.Desde, f.Hasta = desde.Format("2006-01-02"), hasta.Format("2006-01-02")
	return &f, nil
}
