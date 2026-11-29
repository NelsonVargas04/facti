package servidor

import (
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"facti/api/internal/arca"
)

// letraDe normaliza la letra pedida: vacía es C (monotributo y exentos). "" si no es válida.
func letraDe(s string) string {
	switch l := strings.ToUpper(strings.TrimSpace(s)); l {
	case "":
		return "C"
	case "A", "B", "C", "M":
		return l
	}
	return ""
}

func tipoFactura(letra string) int {
	switch letra {
	case "A":
		return arca.FacturaA
	case "B":
		return arca.FacturaB
	case "M":
		return arca.FacturaM
	}
	return arca.FacturaC
}

func tipoNotaCredito(letra string) int {
	switch letra {
	case "A":
		return arca.NotaCreditoA
	case "B":
		return arca.NotaCreditoB
	case "M":
		return arca.NotaCreditoM
	}
	return arca.NotaCreditoC
}

// idAlicuota: el Id de ARCA de una alícuota en % (0 si no existe).
func idAlicuota(porcentaje float64) int {
	return arca.AlicuotasIVA[strconv.FormatFloat(porcentaje, 'f', -1, 64)]
}

// calcularIVA arma neto, IVA y el detalle por alícuota. En la A y la M los importes son netos; en la B
// tienen el IVA incluido y se separa (base = total / (1 + alícuota)), así el total cierra exacto.
func calcularIVA(letra string, porAlicuota map[float64]float64) (neto, iva float64, detalle []arca.AlicuotaIva) {
	tasas := make([]float64, 0, len(porAlicuota))
	for a := range porAlicuota {
		tasas = append(tasas, a)
	}
	sort.Float64s(tasas)
	for _, a := range tasas {
		importe := math.Round(porAlicuota[a]*100) / 100
		var base, imp float64
		if letra == "B" {
			base = math.Round(importe/(1+a/100)*100) / 100
			imp = math.Round((importe-base)*100) / 100
		} else {
			base = importe
			imp = math.Round(base*a) / 100
		}
		neto += base
		iva += imp
		detalle = append(detalle, arca.AlicuotaIva{ID: idAlicuota(a), BaseImponible: base, Importe: imp})
	}
	return math.Round(neto*100) / 100, math.Round(iva*100) / 100, detalle
}

// Condiciones frente al IVA del receptor (RG 5616) que reciben Factura A (o M): responsable inscripto
// y monotributistas (A con la leyenda de la Ley 27.618).
var receptoresA = map[int]bool{1: true, 6: true, 13: true, 16: true}

// letraPermitida: el responsable inscripto emite A, B o M; el resto (monotributo, exento), C. La A y la M
// van a responsables inscriptos y monotributistas; la B, a consumidores finales, exentos y demás.
func letraPermitida(condicionEmisor, letra string, condicionReceptor int) error {
	ri := condicionEmisor == string(arca.ResponsableInscripto)
	switch {
	case !ri && letra != "C":
		return &errorPedido{estado: http.StatusUnprocessableEntity, codigo: "letra_no_corresponde",
			mensaje: "Según tu condición en ARCA emitís Factura C. Las A, B y M son para responsables inscriptos."}
	case ri && letra == "C":
		return &errorPedido{estado: http.StatusUnprocessableEntity, codigo: "letra_no_corresponde",
			mensaje: "Como responsable inscripto emitís Factura A, B o M, no C."}
	case (letra == "A" || letra == "M") && !receptoresA[condicionReceptor]:
		return &errorPedido{estado: http.StatusUnprocessableEntity, codigo: "letra_no_corresponde",
			mensaje: "La Factura " + letra + " es para clientes responsables inscriptos o monotributistas. A este cliente le corresponde la B."}
	case letra == "B" && receptoresA[condicionReceptor]:
		return &errorPedido{estado: http.StatusUnprocessableEntity, codigo: "letra_no_corresponde",
			mensaje: "A un responsable inscripto o monotributista le corresponde Factura A, no B."}
	}
	return nil
}
