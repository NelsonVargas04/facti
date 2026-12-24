package datos

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

// Las dos implementaciones tienen que comportarse igual. Postgres se prueba solo si hay
// TEST_DATABASE_URL (puede ser la de un proyecto de Supabase de prueba): usa un CUIT al azar
// para no mezclarse con otros datos.
func TestContrato(t *testing.T) {
	t.Run("memoria", func(t *testing.T) { probarContrato(t, NuevaMemoria()) })
	t.Run("postgres", func(t *testing.T) {
		url := os.Getenv("TEST_DATABASE_URL")
		if url == "" {
			t.Skip("TEST_DATABASE_URL no está definida")
		}
		ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelar()
		p, err := Conectar(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Cerrar()
		// Conectar dos veces no vuelve a aplicar las migraciones.
		p2, err := Conectar(ctx, url)
		if err != nil {
			t.Fatalf("segunda conexión: %v", err)
		}
		p2.Cerrar()
		probarContrato(t, p)
	})
}

func probarContrato(t *testing.T, d Datos) {
	ctx := context.Background()
	cuit := fmt.Sprintf("99%09d", rand.IntN(1_000_000_000))
	uuid := func() string {
		return fmt.Sprintf("%08x-%04x-4%03x-a%03x-%012x", rand.Uint32(), rand.IntN(1<<16), rand.IntN(1<<12), rand.IntN(1<<12), rand.Int64N(1<<48))
	}
	usuario := uuid()

	cuenta, err := d.CuentaDeUsuario(ctx, usuario, "lucia@ejemplo.com", 3)
	if err != nil {
		t.Fatal(err)
	}
	if cuenta.Cuit != "" || cuenta.Plan != PlanGratis || cuenta.Email != "lucia@ejemplo.com" || cuenta.PuntoVenta != 3 {
		t.Fatalf("cuenta nueva: %+v", cuenta)
	}
	if otra, _ := d.CuentaDeUsuario(ctx, usuario, "lucia@nuevo.com", 3); otra.ID != cuenta.ID || otra.Email != "lucia@nuevo.com" {
		t.Fatalf("el mismo usuario tiene que volver a su cuenta (con el email nuevo): %+v %+v", cuenta, otra)
	}
	if c, err := d.AsignarCuit(ctx, cuenta.ID, cuit, Perfil{Nombre: "FERNÁNDEZ LUCÍA", Condicion: "monotributo", Categoria: "C"}); err != nil || c.Cuit != cuit || c.Nombre != "FERNÁNDEZ LUCÍA" {
		t.Fatalf("asignar CUIT: %+v %v", c, err)
	}
	otraCuenta, _ := d.CuentaDeUsuario(ctx, uuid(), "otro@ejemplo.com", 1)
	if _, err := d.AsignarCuit(ctx, otraCuenta.ID, cuit, Perfil{}); err != ErrCuitEnUso {
		t.Errorf("dos cuentas no pueden tener el mismo CUIT: %v", err)
	}
	if c, err := d.ActualizarPerfil(ctx, cuenta.ID, Perfil{Nombre: "FERNANDEZ LUCIA", Condicion: "monotributo", Categoria: "D"}); err != nil || c.Categoria != "D" || c.Cuit != cuit {
		t.Fatalf("perfil: %+v %v", c, err)
	}

	lumen := Receptor{DocTipo: 80, DocNro: "30500010912", Nombre: "ESTUDIO LUMEN SRL", CondicionIvaID: 1, Condicion: "responsable_inscripto"}
	nuevo := func(tipo int, numero int64, fecha string, total float64, r Receptor, cobro Cobro) *Comprobante {
		return &Comprobante{
			Tipo: tipo, PuntoVenta: 3, Numero: numero, Fecha: fecha, Concepto: 2, Moneda: "PES", Cotizacion: 1,
			Total: total, Neto: total, CAE: "76419283746521", CAEVto: "2026-11-01", QR: "https://www.arca.gob.ar/fe/qr/?p=x",
			Receptor: r, Cobro: cobro, Respuesta: "<FECAESolicitarResult/>",
			Items: []Item{{Descripcion: "Diseño", Cantidad: 2, Unidad: "horas", PrecioUnitario: total / 2, Subtotal: total}},
		}
	}

	f1 := nuevo(11, 1, "2026-10-12", 85000, lumen, Pendiente)
	f1.Periodo = &Periodo{Desde: "2026-10-01", Hasta: "2026-10-31", VtoPago: "2026-10-24"}
	if err := d.GuardarComprobante(ctx, cuenta.ID, f1); err != nil {
		t.Fatal(err)
	}
	if f1.ID == 0 || f1.ClienteID == nil || f1.CreadoEn.IsZero() {
		t.Fatalf("GuardarComprobante tiene que completar ID, cliente y fecha: %+v", f1)
	}
	// Mismo cliente con el domicilio nuevo: no se duplica y el nombre vacío no pisa el anterior.
	conDomicilio := lumen
	conDomicilio.Nombre, conDomicilio.Domicilio = "", "Av. Corrientes 1234"
	f2 := nuevo(11, 2, "2026-10-20", 40000, conDomicilio, Pendiente)
	cf := nuevo(11, 3, "2026-09-30", 10000, Receptor{DocTipo: 99, DocNro: "0", CondicionIvaID: 5}, Pendiente)
	nc := nuevo(13, 1, "2026-10-21", 5000, lumen, SinCobro)
	for _, c := range []*Comprobante{f2, cf, nc} {
		if err := d.GuardarComprobante(ctx, cuenta.ID, c); err != nil {
			t.Fatal(err)
		}
	}
	if *f2.ClienteID != *f1.ClienteID || cf.ClienteID != nil {
		t.Errorf("clientes: f1=%v f2=%v cf=%v", *f1.ClienteID, *f2.ClienteID, cf.ClienteID)
	}
	if err := d.GuardarComprobante(ctx, cuenta.ID, nuevo(11, 1, "2026-10-12", 1, lumen, Pendiente)); err == nil {
		t.Error("no tiene que permitir el mismo tipo, punto de venta y número dos veces")
	}

	// Detalle
	got, err := d.Comprobante(ctx, cuenta.ID, f1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sigla != "C" || got.Fecha != "2026-10-12" || got.CAEVto != "2026-11-01" || got.Periodo == nil || got.Periodo.VtoPago != "2026-10-24" ||
		len(got.Items) != 1 || got.Items[0].Unidad != "horas" || got.Receptor.Nombre != "ESTUDIO LUMEN SRL" || got.Total != 85000 {
		t.Errorf("detalle: %+v", got)
	}
	if g, _ := d.Comprobante(ctx, cuenta.ID, nc.ID); g.Sigla != "NC" || g.Firmado() != -5000 {
		t.Errorf("nota de crédito: %+v", g)
	}
	if _, err := d.Comprobante(ctx, otraCuenta.ID, f1.ID); err != ErrNoEncontrado {
		t.Errorf("no tiene que ver comprobantes de otra cuenta: %v", err)
	}

	// Listado
	pag, err := d.ListarComprobantes(ctx, cuenta.ID, Filtro{})
	if err != nil || pag.Total != 4 || pag.Comprobantes[0].ID != nc.ID || pag.Comprobantes[0].Items != nil {
		t.Fatalf("listado: %+v %v", pag, err)
	}
	// Número interno: correlativo por cuenta, del 1 en adelante, en el orden en que se guardaron.
	if p, _ := d.ListarComprobantes(ctx, cuenta.ID, Filtro{Orden: "antigua"}); len(p.Comprobantes) == 4 {
		vistos := map[int64]bool{}
		for _, c := range p.Comprobantes {
			if c.NumeroInterno < 1 || c.NumeroInterno > 4 || vistos[c.NumeroInterno] {
				t.Errorf("número interno inválido o repetido: %d", c.NumeroInterno)
			}
			vistos[c.NumeroInterno] = true
		}
	}
	casos := []struct {
		f    Filtro
		want int
	}{
		{Filtro{Desde: "2026-10-01", Hasta: "2026-10-31"}, 3},
		{Filtro{Q: "lumen"}, 3},
		{Filtro{Q: "00003-00000002"}, 1},
		{Filtro{Q: "#2"}, 1},    // número interno
		{Filtro{Q: "#0002"}, 1}, // con los ceros, como se muestra
		{Filtro{Q: "305000"}, 3},
		{Filtro{Cobro: Pendiente}, 3},
		{Filtro{Limite: 2, Saltar: 3}, 1},
	}
	for _, c := range casos {
		p, err := d.ListarComprobantes(ctx, cuenta.ID, c.f)
		if err != nil {
			t.Fatal(err)
		}
		if p.Total != c.want && c.f.Limite == 0 {
			t.Errorf("%+v: total %d, se esperaba %d", c.f, p.Total, c.want)
		}
		if c.f.Limite > 0 && len(p.Comprobantes) != c.want {
			t.Errorf("%+v: %d en la página, se esperaba %d", c.f, len(p.Comprobantes), c.want)
		}
	}
	if p, _ := d.ListarComprobantes(ctx, cuenta.ID, Filtro{Orden: "mayor"}); p.Comprobantes[0].ID != f1.ID {
		t.Errorf("orden por mayor monto: %+v", p.Comprobantes[0])
	}

	// Cobros
	if c, err := d.MarcarCobro(ctx, cuenta.ID, f1.ID, Cobrada); err != nil || c.Cobro != Cobrada || c.CobradaEn == nil {
		t.Errorf("marcar cobrada: %+v %v", c, err)
	}
	if _, err := d.MarcarCobro(ctx, cuenta.ID, nc.ID, Cobrada); err != ErrNoEncontrado {
		t.Errorf("las notas de crédito no se cobran: %v", err)
	}
	if c, _ := d.MarcarCobro(ctx, cuenta.ID, f2.ID, Pendiente); c.CobradaEn != nil {
		t.Errorf("pendiente no tiene fecha de cobro: %+v", c)
	}

	// Clientes
	cls, err := d.ListarClientes(ctx, cuenta.ID, "")
	if err != nil || len(cls) != 1 {
		t.Fatalf("clientes: %+v %v", cls, err)
	}
	c := cls[0]
	if c.Nombre != "ESTUDIO LUMEN SRL" || c.Domicilio != "Av. Corrientes 1234" || c.Comprobantes != 3 ||
		c.Facturado != 120000 || c.PorCobrar != 40000 || c.Ultimo != "2026-10-21" {
		t.Errorf("cliente: %+v", c)
	}
	if cls, _ := d.ListarClientes(ctx, cuenta.ID, "nadie"); len(cls) != 0 {
		t.Errorf("búsqueda sin resultados: %+v", cls)
	}

	// Resumen y uso de octubre (la de septiembre no cuenta; la NC resta)
	r, err := d.Resumen(ctx, cuenta.ID, "2026-10-01", "2026-10-31")
	if err != nil {
		t.Fatal(err)
	}
	if r != (Resumen{Facturado: 120000, Emitidos: 3, PorCobrar: 40000, Pendientes: 1, Cobrado: 85000, Cobradas: 1}) {
		t.Errorf("resumen: %+v", r)
	}
	if u, _ := d.Uso(ctx, cuenta.ID, "2026-10-01", "2026-10-31"); u != (Uso{Facturas: 2}) {
		t.Errorf("uso (las notas no cuentan): %+v", u)
	}

	// Comprobantes de afuera (Mis Comprobantes): no se duplican ni repiten los de Facti, y suman por mes.
	externos := []Externo{
		{Fecha: "2026-08-10", Tipo: 11, PuntoVenta: 1, Numero: 40, NumeroHasta: 40, Moneda: "PES", Cotizacion: 1, Total: 300000, Pesos: 300000, Receptor: "WEB ARCA"},
		{Fecha: "2026-10-05", Tipo: 13, PuntoVenta: 1, Numero: 2, NumeroHasta: 2, Moneda: "PES", Cotizacion: 1, Total: 20000, Pesos: -20000},
		{Fecha: "2026-10-12", Tipo: 11, PuntoVenta: 3, Numero: 1, NumeroHasta: 1, Moneda: "PES", Cotizacion: 1, Total: 85000, Pesos: 85000}, // es f1, ya está en Facti
	}
	if imp, err := d.ImportarExternos(ctx, cuenta.ID, externos); err != nil || imp != (Importacion{Nuevos: 2, EnFacti: 1}) {
		t.Fatalf("importar: %+v %v", imp, err)
	}
	if imp, err := d.ImportarExternos(ctx, cuenta.ID, externos[:2]); err != nil || imp != (Importacion{Repetidos: 2}) {
		t.Fatalf("importar de nuevo: %+v %v", imp, err)
	}
	if e, err := d.EstadoExternos(ctx, cuenta.ID); err != nil || e.Cantidad != 2 || e.Desde != "2026-08-10" || e.Hasta != "2026-10-05" || e.UltimaImportacion == nil {
		t.Fatalf("estado de externos: %+v %v", e, err)
	}
	if e, _ := d.EstadoExternos(ctx, otraCuenta.ID); e.Cantidad != 0 {
		t.Errorf("otra cuenta no ve los externos: %+v", e)
	}
	ing, err := d.IngresosPorMes(ctx, cuenta.ID, "2026-08-01", "2026-10-31")
	if err != nil {
		t.Fatal(err)
	}
	// Octubre: lo de Facti (el mismo total del resumen) y -20000 de afuera. Septiembre: 10000.
	quiero := []IngresoMes{{Mes: "2026-08", Externo: 300000}, {Mes: "2026-09", Facti: 10000}, {Mes: "2026-10", Facti: r.Facturado, Externo: -20000}}
	if fmt.Sprint(ing) != fmt.Sprint(quiero) {
		t.Errorf("ingresos por mes: %+v, quería %+v", ing, quiero)
	}

	// Solicitudes del botón de arrepentimiento y de baja: con o sin sesión; el código no se repite.
	codigo := fmt.Sprintf("BAJ-%06d", rand.IntN(1_000_000))
	sol := &Solicitud{Codigo: codigo, Tipo: SolicitudBaja, Nombre: "Lucía Fernández", Email: "lucia@example.com", UsuarioID: usuario}
	if err := d.GuardarSolicitud(ctx, sol); err != nil || sol.ID == 0 || sol.CreadaEn.IsZero() {
		t.Fatalf("guardar solicitud: %v %+v", err, sol)
	}
	otra := &Solicitud{Codigo: codigo, Tipo: SolicitudArrepentimiento, Nombre: "Otra", Email: "otra@example.com"}
	if err := d.GuardarSolicitud(ctx, otra); !errors.Is(err, ErrCodigoRepetido) {
		t.Errorf("código repetido: %v", err)
	}
	otra.Codigo = codigo + "X"
	if err := d.GuardarSolicitud(ctx, otra); err != nil {
		t.Errorf("solicitud sin sesión: %v", err)
	}
}

func TestInicioPeriodoArca(t *testing.T) {
	casos := map[string]string{
		"2026-12-23": "2026-01-01", "2026-07-01": "2026-01-01", "2026-11-28": "2026-01-01",
		"2026-06-30": "2025-07-01", "2027-01-05": "2026-07-01",
	}
	for dia, want := range casos {
		d, _ := time.Parse("2006-01-02", dia)
		if got := InicioPeriodoArca(d); got != want {
			t.Errorf("%s: %s, quería %s", dia, got, want)
		}
	}
}
