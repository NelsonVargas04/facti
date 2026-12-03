package datos

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Memoria implementa Datos en memoria, con el mismo comportamiento que Postgres. Es para tests.
type Memoria struct {
	mu           sync.Mutex
	cuentas      []Cuenta
	usuarios     map[string]int64 // usuario de Supabase → id de cuenta
	clientes     []delaCuenta[Cliente]
	comprobantes []delaCuenta[Comprobante]
	solicitudes  []Solicitud
	externos     []delaCuenta[externoGuardado]
	// suscripciones a Pro (una por cuenta) y sus cobros.
	suscripciones map[int64]Suscripcion
	pagosFacti    []delaCuenta[PagoFacti]
	// facturas recurrentes
	recurrentes      []delaCuenta[Recurrente]
	ultimaRecurrente int64
	// link privado del calendario, por cuenta
	tokensCal map[int64]string
	// lo facturado antes de Facti, por cuenta
	previas map[int64]FacturacionPrevia
	// certificado de ARCA propio, por cuenta
	certificados map[int64]Certificado
	ahora        func() time.Time
}

type delaCuenta[T any] struct {
	cuentaID int64
	v        T
}

func NuevaMemoria() *Memoria { return &Memoria{ahora: time.Now, usuarios: map[string]int64{}} }

func (m *Memoria) Cerrar() {}

func (m *Memoria) CuentaDeUsuario(_ context.Context, usuarioID, email string, puntoVenta int) (Cuenta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.usuarios[usuarioID]; ok {
		c := &m.cuentas[id-1]
		c.Email = email
		return m.vigente(*c), nil
	}
	c := Cuenta{ID: int64(len(m.cuentas) + 1), Email: email, PuntoVenta: puntoVenta, Plan: PlanGratis, CreadaEn: m.ahora()}
	m.cuentas = append(m.cuentas, c)
	m.usuarios[usuarioID] = c.ID
	return c, nil
}

func (m *Memoria) AsignarCuit(_ context.Context, cuentaID int64, cuit string, p Perfil) (Cuenta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.cuentas {
		if c.Cuit == cuit && c.ID != cuentaID {
			return Cuenta{}, ErrCuitEnUso
		}
	}
	if cuentaID < 1 || int(cuentaID) > len(m.cuentas) {
		return Cuenta{}, ErrNoEncontrado
	}
	c := &m.cuentas[cuentaID-1]
	c.Cuit, c.Nombre, c.Domicilio, c.Condicion, c.Categoria = cuit, p.Nombre, p.Domicilio, p.Condicion, p.Categoria
	return m.vigente(*c), nil
}

func (m *Memoria) ActualizarPerfil(_ context.Context, cuentaID int64, p Perfil) (Cuenta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cuentas {
		if m.cuentas[i].ID == cuentaID {
			c := &m.cuentas[i]
			c.Nombre, c.Domicilio, c.Condicion, c.Categoria = p.Nombre, p.Domicilio, p.Condicion, p.Categoria
			return m.vigente(*c), nil
		}
	}
	return Cuenta{}, ErrNoEncontrado
}

func (m *Memoria) AsignarPuntoVenta(_ context.Context, cuentaID int64, puntoVenta int) (Cuenta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cuentas {
		if m.cuentas[i].ID == cuentaID {
			m.cuentas[i].PuntoVenta = puntoVenta
			return m.vigente(m.cuentas[i]), nil
		}
	}
	return Cuenta{}, ErrNoEncontrado
}

// CambiarPlan es solo para tests (todavía no hay pagos).
func (m *Memoria) CambiarPlan(cuentaID int64, plan Plan) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cuentas {
		if m.cuentas[i].ID == cuentaID {
			m.cuentas[i].Plan = plan
		}
	}
}

func (m *Memoria) GuardarComprobante(_ context.Context, cuentaID int64, c *Comprobante) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.comprobantes {
		if x.cuentaID == cuentaID && x.v.Tipo == c.Tipo && x.v.PuntoVenta == c.PuntoVenta && x.v.Numero == c.Numero {
			return fmt.Errorf("guardar comprobante: el %d %s ya existe", c.Tipo, numeroDe(*c))
		}
	}
	r := c.Receptor
	if r.Identificado() {
		var cl *Cliente
		for i := range m.clientes {
			x := &m.clientes[i]
			if x.cuentaID == cuentaID && x.v.DocTipo == r.DocTipo && x.v.DocNro == r.DocNro {
				cl = &x.v
			}
		}
		if cl == nil {
			m.clientes = append(m.clientes, delaCuenta[Cliente]{cuentaID, Cliente{ID: int64(len(m.clientes) + 1), DocTipo: r.DocTipo, DocNro: r.DocNro}})
			cl = &m.clientes[len(m.clientes)-1].v
		}
		cl.CondicionIvaID = r.CondicionIvaID
		// Como en Postgres: un dato vacío no pisa el que ya estaba.
		for _, par := range [][2]*string{{&cl.Nombre, &r.Nombre}, {&cl.Condicion, &r.Condicion}, {&cl.Domicilio, &r.Domicilio}, {&cl.Email, &r.Email}} {
			if *par[1] != "" {
				*par[0] = *par[1]
			}
		}
		id := cl.ID
		c.ClienteID = &id
		completarReceptor(&c.Receptor, cl.Nombre, cl.Condicion, cl.Domicilio, cl.Email)
	}
	c.ID = int64(len(m.comprobantes) + 1)
	c.NumeroInterno = 1
	for _, x := range m.comprobantes {
		if x.cuentaID == cuentaID && x.v.NumeroInterno >= c.NumeroInterno {
			c.NumeroInterno = x.v.NumeroInterno + 1
		}
	}
	c.CreadoEn = m.ahora()
	completarSigla(c)
	guardado := *c
	guardado.Items = append([]Item(nil), c.Items...)
	m.comprobantes = append(m.comprobantes, delaCuenta[Comprobante]{cuentaID, guardado})
	return nil
}

func (m *Memoria) Comprobante(_ context.Context, cuentaID, id int64) (Comprobante, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.comprobantes {
		if x.v.ID == id && x.cuentaID == cuentaID {
			c := x.v
			c.Acreditado = m.acreditado(cuentaID, c.ID)
			if c.AsociadoID != nil {
				for _, a := range m.comprobantes {
					if a.cuentaID == cuentaID && a.v.ID == *c.AsociadoID {
						c.Asociado = &Referencia{ID: a.v.ID, Tipo: a.v.Tipo, Sigla: a.v.Sigla, PuntoVenta: a.v.PuntoVenta,
							Numero: a.v.Numero, Fecha: a.v.Fecha, Total: a.v.Total}
					}
				}
			}
			return c, nil
		}
	}
	return Comprobante{}, ErrNoEncontrado
}

// acreditado suma las notas de crédito que apuntan a la factura id (con el lock tomado).
func (m *Memoria) acreditado(cuentaID, id int64) float64 {
	var t float64
	for _, x := range m.comprobantes {
		if x.cuentaID == cuentaID && x.v.AsociadoID != nil && *x.v.AsociadoID == id {
			t += x.v.Total
		}
	}
	return t
}

func numeroDe(c Comprobante) string { return fmt.Sprintf("%05d-%08d", c.PuntoVenta, c.Numero) }

func (m *Memoria) ListarComprobantes(_ context.Context, cuentaID int64, f Filtro) (Pagina, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	q := strings.ToLower(strings.TrimSpace(f.Q))
	var lista []Comprobante
	for _, x := range m.comprobantes {
		c := x.v
		if x.cuentaID != cuentaID || (f.Desde != "" && c.Fecha < f.Desde) || (f.Hasta != "" && c.Fecha > f.Hasta) {
			continue
		}
		if f.Cobro != "" && c.Cobro != f.Cobro {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(c.Receptor.Nombre), q) && !strings.Contains(c.Receptor.DocNro, q) && !strings.Contains(numeroDe(c), q) &&
			!esNumeroInterno(q, c.NumeroInterno) {
			continue
		}
		c.Items = nil
		c.Acreditado = m.acreditado(cuentaID, c.ID)
		lista = append(lista, c)
	}
	menor := map[string]func(a, b Comprobante) bool{
		"antigua": func(a, b Comprobante) bool { return a.Fecha < b.Fecha || (a.Fecha == b.Fecha && a.ID < b.ID) },
		"cliente": func(a, b Comprobante) bool {
			return strings.ToLower(a.Receptor.Nombre) < strings.ToLower(b.Receptor.Nombre)
		},
		"numero": func(a, b Comprobante) bool { return numeroDe(a) < numeroDe(b) },
		"mayor":  func(a, b Comprobante) bool { return a.Total > b.Total },
		"menor":  func(a, b Comprobante) bool { return a.Total < b.Total },
	}[f.Orden]
	if menor == nil {
		menor = func(a, b Comprobante) bool { return a.Fecha > b.Fecha || (a.Fecha == b.Fecha && a.ID > b.ID) }
	}
	sort.SliceStable(lista, func(i, j int) bool { return menor(lista[i], lista[j]) })

	limite := f.Limite
	if limite <= 0 || limite > 200 {
		limite = 50
	}
	desde := min(max(f.Saltar, 0), len(lista))
	pag := Pagina{Total: len(lista), Comprobantes: []Comprobante{}}
	pag.Comprobantes = append(pag.Comprobantes, lista[desde:min(desde+limite, len(lista))]...)
	return pag, nil
}

func (m *Memoria) MarcarCobro(_ context.Context, cuentaID, id int64, cobro Cobro) (Comprobante, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.comprobantes {
		x := &m.comprobantes[i]
		if x.v.ID != id || x.cuentaID != cuentaID || x.v.Cobro == SinCobro {
			continue
		}
		x.v.Cobro = cobro
		x.v.CobradaEn = nil
		if cobro == Cobrada {
			t := m.ahora()
			x.v.CobradaEn = &t
		}
		return x.v, nil
	}
	return Comprobante{}, ErrNoEncontrado
}

func (m *Memoria) ListarClientes(_ context.Context, cuentaID int64, q string) ([]Cliente, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	q = strings.ToLower(strings.TrimSpace(q))
	out := []Cliente{}
	for _, cl := range m.clientes {
		if cl.cuentaID != cuentaID || (q != "" && !strings.Contains(strings.ToLower(cl.v.Nombre), q) && !strings.Contains(cl.v.DocNro, q)) {
			continue
		}
		c := cl.v
		for _, x := range m.comprobantes {
			if x.v.ClienteID == nil || *x.v.ClienteID != c.ID {
				continue
			}
			c.Comprobantes++
			if x.v.Moneda == "PES" {
				c.Facturado += x.v.Firmado()
				if x.v.Cobro == Pendiente {
					c.PorCobrar += x.v.Total
				}
			}
			c.Ultimo = max(c.Ultimo, x.v.Fecha)
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Ultimo > out[j].Ultimo })
	return out, nil
}

func (m *Memoria) delPeriodo(cuentaID int64, desde, hasta string, f func(Comprobante)) {
	for _, x := range m.comprobantes {
		if x.cuentaID == cuentaID && x.v.Fecha >= desde && x.v.Fecha <= hasta {
			f(x.v)
		}
	}
}

func (m *Memoria) Resumen(_ context.Context, cuentaID int64, desde, hasta string) (Resumen, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var r Resumen
	m.delPeriodo(cuentaID, desde, hasta, func(c Comprobante) {
		r.Emitidos++
		pesos := c.Moneda == "PES"
		if pesos {
			r.Facturado += c.Firmado()
		}
		switch c.Cobro {
		case Pendiente:
			r.Pendientes++
			if pesos {
				r.PorCobrar += c.Total
			}
		case Cobrada:
			r.Cobradas++
			if pesos {
				r.Cobrado += c.Total
			}
		}
	})
	return r, nil
}

func (m *Memoria) Uso(_ context.Context, cuentaID int64, desde, hasta string) (Uso, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var u Uso
	m.delPeriodo(cuentaID, desde, hasta, func(c Comprobante) {
		switch c.Tipo {
		case 1, 6, 11, 51:
			u.Facturas++
		case 19:
			u.Exportacion++
		}
	})
	return u, nil
}

var _ Datos = (*Memoria)(nil)

func (m *Memoria) GuardarSolicitud(_ context.Context, s *Solicitud) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.solicitudes {
		if o.Codigo == s.Codigo {
			return ErrCodigoRepetido
		}
	}
	s.ID = int64(len(m.solicitudes) + 1)
	s.CreadaEn = m.ahora()
	m.solicitudes = append(m.solicitudes, *s)
	return nil
}

// esNumeroInterno dice si la búsqueda es el número interno ("#0012", "#12" o "12").
func esNumeroInterno(q string, n int64) bool {
	v, err := strconv.ParseInt(strings.TrimPrefix(q, "#"), 10, 64)
	return err == nil && v == n
}

type externoGuardado struct {
	Externo
	importadoEn time.Time
}

func (m *Memoria) ImportarExternos(_ context.Context, cuentaID int64, ex []Externo) (Importacion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var r Importacion
	ahora := m.ahora()
siguiente:
	for _, e := range ex {
		for _, x := range m.comprobantes {
			if x.cuentaID == cuentaID && x.v.Tipo == e.Tipo && x.v.PuntoVenta == e.PuntoVenta && x.v.Numero == e.Numero {
				r.EnFacti++
				continue siguiente
			}
		}
		for _, x := range m.externos {
			if x.cuentaID == cuentaID && x.v.Tipo == e.Tipo && x.v.PuntoVenta == e.PuntoVenta && x.v.Numero == e.Numero {
				r.Repetidos++
				continue siguiente
			}
		}
		m.externos = append(m.externos, delaCuenta[externoGuardado]{cuentaID, externoGuardado{e, ahora}})
		r.Nuevos++
	}
	return r, nil
}

func (m *Memoria) EstadoExternos(_ context.Context, cuentaID int64) (EstadoExternos, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var e EstadoExternos
	for _, x := range m.externos {
		if x.cuentaID != cuentaID {
			continue
		}
		e.Cantidad++
		if e.Desde == "" || x.v.Fecha < e.Desde {
			e.Desde = x.v.Fecha
		}
		if x.v.Fecha > e.Hasta {
			e.Hasta = x.v.Fecha
		}
		if t := x.v.importadoEn; e.UltimaImportacion == nil || t.After(*e.UltimaImportacion) {
			e.UltimaImportacion = &t
		}
	}
	return e, nil
}

func (m *Memoria) IngresosPorMes(_ context.Context, cuentaID int64, desde, hasta string) ([]IngresoMes, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	meses := mesesEntre(desde, hasta)
	idx := map[string]int{}
	out := make([]IngresoMes, len(meses))
	for i, mm := range meses {
		out[i].Mes = mm
		idx[mm] = i
	}
	m.delPeriodo(cuentaID, desde, hasta, func(c Comprobante) {
		out[idx[c.Fecha[:7]]].Facti += pesosDe(c)
	})
	for _, x := range m.externos {
		if x.cuentaID == cuentaID && x.v.Fecha >= desde && x.v.Fecha <= hasta {
			out[idx[x.v.Fecha[:7]]].Externo += x.v.Pesos
		}
	}
	return out, nil
}
