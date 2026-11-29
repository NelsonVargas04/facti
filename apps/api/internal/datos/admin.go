package datos

import (
	"context"
	"slices"
	"strings"
	"time"

	"facti/api/internal/arca"
)

// MetricasAdmin son los números globales de Facti (todas las cuentas) para el portal de administración.
// No incluyen datos personales: solo conteos e importes agregados.
type MetricasAdmin struct {
	Cuentas         int // cuentas creadas
	CuentasConCuit  int // terminaron el onboarding
	CuentasPro      int // con Pro vigente (incluye las que dieron de baja y siguen hasta fin de mes)
	CuentasActivas  int // emitieron al menos un comprobante en los últimos 30 días
	ComprobantesMes int // emitidos en el mes en curso
	Comprobantes30d int
	// Cobros de Facti Pro en el mes en curso (Mercado Pago, en pesos).
	CobradoMes      float64
	PagosPendientes int
	PagosRechazados int
	// MRR: suma de lo que cobra por mes cada suscripción autorizada (en pesos).
	MRR float64
	// BytesBase: tamaño de las tablas del esquema facti (0 si no se puede medir).
	BytesBase int64
}

// UsuarioAdmin es lo mínimo para que el dueño vea quién usa Facti: sin CUIT, domicilio ni datos fiscales.
type UsuarioAdmin struct {
	Email    string
	Nombre   string
	Plan     Plan
	CreadaEn time.Time
	// UltimaFactura: fecha (AAAA-MM-DD) del último comprobante emitido, o "".
	UltimaFactura   string
	Comprobantes30d int
}

// UsuariosAdmin: altas del mes y dos listas cortas (los últimos registrados y los más activos).
type UsuariosAdmin struct {
	NuevosMes int
	Recientes []UsuarioAdmin
	Activos   []UsuarioAdmin
}

// Admin lee las métricas globales. La implementan Memoria y Postgres.
type Admin interface {
	// MetricasAdmin calcula las métricas al día hoy (AAAA-MM-DD, hora de Argentina).
	MetricasAdmin(ctx context.Context, hoy string) (MetricasAdmin, error)
	// UsuariosAdmin devuelve hasta `limite` usuarios por lista, al día hoy.
	UsuariosAdmin(ctx context.Context, hoy string, limite int) (UsuariosAdmin, error)
}

// rangoAdmin devuelve el primer día del mes y el día de hace 30 días (AAAA-MM-DD).
func rangoAdmin(hoy string) (inicioMes, hace30 string, err error) {
	d, err := time.ParseInLocation("2006-01-02", hoy, arca.HoraArgentina)
	if err != nil {
		return "", "", err
	}
	return d.Format("2006-01") + "-01", d.AddDate(0, 0, -30).Format("2006-01-02"), nil
}

// ---------- Memoria ----------

func (m *Memoria) MetricasAdmin(_ context.Context, hoy string) (MetricasAdmin, error) {
	inicioMes, hace30, err := rangoAdmin(hoy)
	if err != nil {
		return MetricasAdmin{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	var r MetricasAdmin
	for _, c := range m.cuentas {
		r.Cuentas++
		if c.Cuit != "" {
			r.CuentasConCuit++
		}
		if m.vigente(c).Plan == PlanPro {
			r.CuentasPro++
		}
	}
	activas := map[int64]bool{}
	for _, x := range m.comprobantes {
		if x.v.Fecha >= inicioMes && x.v.Fecha <= hoy {
			r.ComprobantesMes++
		}
		if x.v.Fecha > hace30 && x.v.Fecha <= hoy {
			r.Comprobantes30d++
			activas[x.cuentaID] = true
		}
	}
	r.CuentasActivas = len(activas)
	for _, s := range m.suscripciones {
		if s.Estado == SuscripcionAutorizada {
			r.MRR += s.Importe
		}
	}
	for _, x := range m.pagosFacti {
		if x.v.Fecha < inicioMes || x.v.Fecha > hoy {
			continue
		}
		switch x.v.Estado {
		case "aprobado":
			r.CobradoMes += x.v.Importe
		case "pendiente":
			r.PagosPendientes++
		case "rechazado":
			r.PagosRechazados++
		}
	}
	return r, nil
}

// ---------- Postgres ----------

func (p *Postgres) MetricasAdmin(ctx context.Context, hoy string) (MetricasAdmin, error) {
	inicioMes, hace30, err := rangoAdmin(hoy)
	if err != nil {
		return MetricasAdmin{}, err
	}
	var r MetricasAdmin
	err = p.pool.QueryRow(ctx, `
		select
			(select count(*) from facti.cuentas),
			(select count(*) from facti.cuentas where cuit is not null and cuit <> ''),
			(select count(*) from facti.cuentas where plan = 'pro' or pro_hasta >= $1::date),
			(select count(distinct cuenta_id) from facti.comprobantes where fecha > $3::date and fecha <= $1::date),
			(select count(*) from facti.comprobantes where fecha >= $2::date and fecha <= $1::date),
			(select count(*) from facti.comprobantes where fecha > $3::date and fecha <= $1::date),
			(select coalesce(sum(importe), 0)::float8 from facti.pagos_facti
				where estado = 'aprobado' and fecha >= $2::date and fecha <= $1::date),
			(select count(*) from facti.pagos_facti where estado = 'pendiente' and fecha >= $2::date and fecha <= $1::date),
			(select count(*) from facti.pagos_facti where estado = 'rechazado' and fecha >= $2::date and fecha <= $1::date),
			(select coalesce(sum(importe), 0)::float8 from facti.suscripciones where estado = $4)`,
		hoy, inicioMes, hace30, SuscripcionAutorizada,
	).Scan(&r.Cuentas, &r.CuentasConCuit, &r.CuentasPro, &r.CuentasActivas, &r.ComprobantesMes, &r.Comprobantes30d,
		&r.CobradoMes, &r.PagosPendientes, &r.PagosRechazados, &r.MRR)
	if err != nil {
		return r, err
	}
	// El tamaño es opcional: si el usuario de la base no puede leerlo, se informa 0.
	_ = p.pool.QueryRow(ctx, `
		select coalesce(sum(pg_total_relation_size(c.oid)), 0)::bigint
		from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'facti' and c.relkind = 'r'`).Scan(&r.BytesBase)
	return r, nil
}

// ---------- Usuarios (Memoria) ----------

func (m *Memoria) UsuariosAdmin(_ context.Context, hoy string, limite int) (UsuariosAdmin, error) {
	inicioMes, hace30, err := rangoAdmin(hoy)
	if err != nil {
		return UsuariosAdmin{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	ultima := map[int64]string{}
	en30 := map[int64]int{}
	for _, x := range m.comprobantes {
		if x.v.Fecha > ultima[x.cuentaID] {
			ultima[x.cuentaID] = x.v.Fecha
		}
		if x.v.Fecha > hace30 && x.v.Fecha <= hoy {
			en30[x.cuentaID]++
		}
	}
	var r UsuariosAdmin
	todos := make([]UsuarioAdmin, 0, len(m.cuentas))
	for _, c := range m.cuentas {
		if c.CreadaEn.In(arca.HoraArgentina).Format("2006-01-02") >= inicioMes {
			r.NuevosMes++
		}
		todos = append(todos, UsuarioAdmin{
			Email: c.Email, Nombre: c.Nombre, Plan: m.vigente(c).Plan, CreadaEn: c.CreadaEn,
			UltimaFactura: ultima[c.ID], Comprobantes30d: en30[c.ID],
		})
	}
	recientes := slices.Clone(todos)
	slices.SortStableFunc(recientes, func(a, b UsuarioAdmin) int { return b.CreadaEn.Compare(a.CreadaEn) })
	r.Recientes = recientes[:min(limite, len(recientes))]

	activos := slices.DeleteFunc(slices.Clone(todos), func(u UsuarioAdmin) bool { return u.UltimaFactura == "" })
	slices.SortStableFunc(activos, func(a, b UsuarioAdmin) int {
		if c := strings.Compare(b.UltimaFactura, a.UltimaFactura); c != 0 {
			return c
		}
		return b.Comprobantes30d - a.Comprobantes30d
	})
	r.Activos = activos[:min(limite, len(activos))]
	return r, nil
}

// ---------- Usuarios (Postgres) ----------

func (p *Postgres) UsuariosAdmin(ctx context.Context, hoy string, limite int) (UsuariosAdmin, error) {
	inicioMes, hace30, err := rangoAdmin(hoy)
	if err != nil {
		return UsuariosAdmin{}, err
	}
	var r UsuariosAdmin
	if err := p.pool.QueryRow(ctx,
		`select count(*) from facti.cuentas where (creada_en at time zone 'America/Argentina/Buenos_Aires')::date >= $1::date`,
		inicioMes).Scan(&r.NuevosMes); err != nil {
		return r, err
	}
	const base = `
		select c.email, c.nombre,
			case when c.plan = 'gratis' and c.pro_hasta >= ` + hoyArgentina + ` then 'pro' else c.plan end,
			c.creada_en,
			coalesce(to_char(max(co.fecha), 'YYYY-MM-DD'), ''),
			count(co.id) filter (where co.fecha > $2::date and co.fecha <= $3::date)
		from facti.cuentas c
		left join facti.comprobantes co on co.cuenta_id = c.id
		group by c.id`
	if r.Recientes, err = p.usuarios(ctx, base+` order by c.creada_en desc limit $1`, limite, hace30, hoy); err != nil {
		return r, err
	}
	if r.Activos, err = p.usuarios(ctx, base+` having max(co.fecha) is not null
		order by max(co.fecha) desc, count(co.id) desc limit $1`, limite, hace30, hoy); err != nil {
		return r, err
	}
	return r, nil
}

func (p *Postgres) usuarios(ctx context.Context, sql string, args ...any) ([]UsuarioAdmin, error) {
	rows, err := p.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UsuarioAdmin{}
	for rows.Next() {
		var u UsuarioAdmin
		if err := rows.Scan(&u.Email, &u.Nombre, &u.Plan, &u.CreadaEn, &u.UltimaFactura, &u.Comprobantes30d); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
