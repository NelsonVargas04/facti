package monotributo

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Simulacion dice cómo quedarías con una factura nueva, antes de emitirla.
type Simulacion struct {
	Monto      float64 `json:"monto"`      // en pesos
	Ingresos   float64 `json:"ingresos"`   // últimos 12 meses, con la factura
	Letra      string  `json:"letra"`      // categoría contra la que se compara (la del padrón o la de hecho)
	Tope       float64 `json:"tope"`       // tope de esa categoría
	Porcentaje float64 `json:"porcentaje"` // del tope, con la factura
	Falta      float64 `json:"falta"`      // lo que quedaría hasta el tope (negativo si te pasás)
	// Corresponde es la categoría que te tocaría por ingresos con la factura ("" si pasás la K).
	Corresponde string `json:"corresponde"`
	Nivel       string `json:"nivel"` // "" (tranquilo), info, aviso, peligro
	Titulo      string `json:"titulo"`
	Texto       string `json:"texto,omitempty"`
}

// Simular suma monto (en pesos) al mes actual y compara con el tope de tu categoría y el de exclusión.
func Simular(porMes []float64, escala Escala, categoriaPadron string, hoy time.Time, monto float64) Simulacion {
	s := Simulacion{Monto: redondear(monto)}
	for _, v := range porMes {
		s.Ingresos += v
	}
	antes := s.Ingresos
	s.Ingresos = redondear(s.Ingresos + monto)

	cats := escala.Categorias
	if len(cats) == 0 {
		return s
	}
	padron := strings.ToUpper(strings.TrimSpace(categoriaPadron))
	var ref, despues *Categoria
	for i := range cats {
		if cats[i].Letra == padron {
			ref = &cats[i]
		}
		if despues == nil && s.Ingresos <= cats[i].Tope {
			despues = &cats[i]
		}
	}
	if ref == nil { // sin categoría en el padrón: la que tenías por ingresos antes de la factura
		for i := range cats {
			if antes <= cats[i].Tope {
				ref = &cats[i]
				break
			}
		}
		if ref == nil {
			ref = &cats[len(cats)-1]
		}
	}
	s.Letra, s.Tope = ref.Letra, ref.Tope
	s.Falta = redondear(ref.Tope - s.Ingresos)
	s.Porcentaje = math.Round(s.Ingresos/ref.Tope*1000) / 10
	if despues != nil {
		s.Corresponde = despues.Letra
	}
	ex := ExclusionVigente(hoy.Format("2006-01-02"))
	recat := fechaLarga(proximaRecategorizacion(hoy))

	switch {
	case despues == nil:
		s.Nivel, s.Titulo = "peligro", "Con esta factura pasás el tope de la K"
		s.Texto = fmt.Sprintf("Quedarías en %s en 12 meses. Eso es causal de exclusión del monotributo: antes de emitirla, consultalo con un contador.", pesos(s.Ingresos))
	case s.Ingresos > ex.Monto:
		s.Nivel, s.Titulo = "peligro", "Con esta factura entrás en zona de exclusión"
		s.Texto = fmt.Sprintf("Quedarías en %s en 12 meses y ARCA puede excluirte con un tope de %s. Antes de emitirla, consultalo con un contador.", pesos(s.Ingresos), pesos(ex.Monto))
	case s.Ingresos > ref.Tope:
		s.Nivel, s.Titulo = "aviso", fmt.Sprintf("Con esta factura pasás el tope de la %s", ref.Letra)
		s.Texto = fmt.Sprintf("Quedarías en %s en 12 meses. En la recategorización (hasta el %s) te tocaría la %s: la cuota pasa de %s a %s por mes.",
			pesos(s.Ingresos), recat, despues.Letra, pesos(ref.CuotaServicios), pesos(despues.CuotaServicios))
	case s.Porcentaje >= 80:
		s.Nivel, s.Titulo = "info", fmt.Sprintf("Con esta factura llegás al %s%% del tope de la %s", porcentaje(s.Porcentaje), ref.Letra)
	default:
		s.Titulo = fmt.Sprintf("Con esta factura usás el %s%% del tope de la %s", porcentaje(s.Porcentaje), ref.Letra)
	}
	return s
}

// porcentaje sin decimales, salvo entre 99 y 100 (para no decir "100%" sin haber llegado).
func porcentaje(p float64) string {
	if p > 99 && p < 100 {
		return strings.Replace(fmt.Sprintf("%.1f", p), ".", ",", 1)
	}
	return fmt.Sprintf("%d", int(math.Floor(p)))
}
