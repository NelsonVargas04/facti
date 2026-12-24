package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"facti/api/internal/arca"
	"facti/api/internal/servidor"
)

func wsfex(cl *servidor.ClientesArca) *arca.Wsfex {
	return arca.NuevoWsfex(cl.Cfg, cl.Tickets, cl.CuitEmisor)
}

// probarFex: solo consultas, no emite nada.
func probarFex(ctx context.Context, cl *servidor.ClientesArca) {
	w := wsfex(cl)
	fmt.Println("Entorno:", cl.Cfg.Entorno)
	est, err := w.Estado(ctx)
	if err != nil {
		salir(err)
	}
	fmt.Printf("WSFEX: app %s · base %s · auth %s\n", est.App, est.DB, est.Auth)
	pvs, err := w.PuntosDeVenta(ctx)
	if err != nil {
		salir(err)
	}
	fmt.Println("Puntos de venta de exportación:")
	mostrar(pvs)
	for _, pv := range pvs {
		n, err := w.UltimoAutorizado(ctx, pv.Numero)
		if err != nil {
			salir(err)
		}
		fmt.Printf("  pv %d: última Factura E %d\n", pv.Numero, n)
	}
	id, err := w.UltimoID(ctx)
	if err != nil {
		salir(err)
	}
	fmt.Println("Último Id:", id)
	mons, err := w.Monedas(ctx)
	if err != nil {
		salir(err)
	}
	for _, m := range mons {
		if m.Codigo == "DOL" || m.Codigo == "060" {
			fmt.Printf("Moneda %s: %s\n", m.Codigo, m.Descripcion)
		}
	}
	for _, mon := range []string{"DOL", "060"} {
		v, f, err := w.Cotizacion(ctx, mon)
		if err != nil {
			salir(err)
		}
		fmt.Printf("Cotización %s: %.4f (%s)\n", mon, v, f)
	}
	ps, err := w.Paises(ctx)
	if err != nil {
		salir(err)
	}
	fmt.Printf("Países: %d\n", len(ps))
	for _, p := range ps {
		if strings.Contains(p.Descripcion, "ESTADOS UNIDOS") || strings.Contains(p.Descripcion, "ESPA") {
			fmt.Printf("  %s %s\n", p.Codigo, p.Descripcion)
		}
	}
	cs, err := w.CuitsPaises(ctx)
	if err != nil {
		salir(err)
	}
	fmt.Printf("CUIT de países: %d\n", len(cs))
	for _, p := range cs {
		if strings.Contains(p.Descripcion, "ESTADOS UNIDOS") {
			fmt.Printf("  %s %s\n", p.Codigo, p.Descripcion)
		}
	}
}

func facturaE(ctx context.Context, cl *servidor.ClientesArca) {
	if cl.Cfg.Entorno != arca.Homologacion {
		fmt.Fprintln(os.Stderr, "Este comando de prueba solo corre en homologación.")
		os.Exit(1)
	}
	w := wsfex(cl)
	pv := cl.PuntoVenta
	if pvs, err := w.PuntosDeVenta(ctx); err == nil && len(pvs) > 0 {
		pv = pvs[0].Numero
	}
	ctz, _, err := w.Cotizacion(ctx, "DOL")
	if err != nil {
		salir(err)
	}
	hoy := time.Now().In(arca.HoraArgentina)
	res, err := w.Emitir(ctx, arca.NuevaFacturaE{
		PuntoVenta: pv, Fecha: hoy, PaisDestino: 212, Cliente: "Acme Inc", Domicilio: "1 Main St, New York",
		IdImpositivo: "12-3456789", MonedaID: "DOL", Cotizacion: ctz, ImporteTotal: 100,
		FormaPago: "Transferencia", FechaPago: hoy.AddDate(0, 0, 10),
		Items: []arca.ItemExportacion{{Descripcion: "Desarrollo de software - diciembre 2026", Cantidad: 1, PrecioUnitario: 100, Total: 100}},
	})
	if err != nil {
		salir(err)
	}
	if !res.Aprobado {
		fmt.Fprintln(os.Stderr, "ARCA rechazó la Factura E:")
		mostrar(map[string]any{"errores": res.Errores, "observaciones": res.Observaciones, "respuesta": res.Respuesta})
		os.Exit(1)
	}
	fmt.Printf("Factura E %05d-%08d autorizada ✔ CAE %s (vence %s), cotización %.4f\n", pv, res.Numero, res.CAE, arca.DeFechaArca(res.VencimientoCAE), ctz)
	if len(res.Observaciones) > 0 {
		mostrar(res.Observaciones)
	}
}
