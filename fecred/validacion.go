package fecred

import (
	"fmt"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
)

// monedaPesos es el código de los pesos en la tabla de monedas de ARCA.
const monedaPesos = "PES"

// errores junta los problemas de un pedido.
type errores []common.ValidationErrorDetail

func (e *errores) add(field string, value any, format string, args ...any) {
	*e = append(*e, common.ValidationErrorDetail{Field: field, Message: field + ": " + fmt.Sprintf(format, args...), Value: value})
}

// sinRepetir controla que los ítems de una lista no repitan el código. validacion
// es la del manual de WSFECRED.
func sinRepetir[T any](e *errores, lista, campo string, validacion int, items []T, codigo func(T) int) {
	vistos := map[int]bool{}
	for i, item := range items {
		c := codigo(item)
		if vistos[c] {
			e.add(fmt.Sprintf("%s[%d].%s", lista, i, campo), c, "código repetido (%d)", validacion)
		}
		vistos[c] = true
	}
}

func reglasMotivos(motivos []MotivoRechazo) reglas {
	return func(errs *[]common.ValidationErrorDetail) {
		sinRepetir((*errores)(errs), "motivos", "codMotivo", 3001, motivos, func(m MotivoRechazo) int { return m.CodMotivo })
	}
}

func reglasFormasCancelacion(formas []CodigoDescripcion) reglas {
	return func(errs *[]common.ValidationErrorDetail) {
		sinRepetir((*errores)(errs), "formasCancelacion", "codigo", 4002, formas, func(f CodigoDescripcion) int { return f.Codigo })
	}
}

// reglas controla el orden de las fechas. f puede ser nil.
func (f *FiltroFecha) reglas(errs *[]common.ValidationErrorDetail) {
	if f != nil && !f.Hasta.IsZero() && f.Desde.After(f.Hasta) {
		(*errores)(errs).add("fecha.hasta", *f, "debe ser igual o posterior a desde")
	}
}

// reglas controla las de aceptarFECred del manual de WSFECRED v2.0.3.
func (a Aceptacion) reglas(errs *[]common.ValidationErrorDetail) {
	e := (*errores)(errs)
	sinRepetir(e, "retenciones", "codTipo", 2003, a.Retenciones, func(r Retencion) int { return r.CodTipo })
	sinRepetir(e, "ajustesOperacion", "codigo", 2013, a.AjustesOperacion, func(x AjusteOperacion) int { return x.Codigo })
	reglasFormasCancelacion(a.FormasCancelacion)(errs)

	const campoCBU = "cbuComprador"
	hayCBU := a.CBUComprador != ""
	if informa := a.InformaCBU != nil && *a.InformaCBU; informa != hayCBU {
		e.add(campoCBU, a.CBUComprador, "informaCBU y cbuComprador van juntos (12013)")
	}
	if hayCBU {
		if a.TipoCancelacion == CancelacionTotal {
			e.add(campoCBU, a.CBUComprador, "no se informa con cancelación total (12012)")
		}
		if a.SaldoAceptado != nil && *a.SaldoAceptado == 0 {
			e.add(campoCBU, a.CBUComprador, "no se informa si el saldo aceptado es 0 (2016)")
		}
		if len(a.CBUComprador) == 22 && strings.Trim(a.CBUComprador, "0123456789") == "" { // si no, ya lo informa el schema
			if _, err := common.ValidateCBU(a.CBUComprador); err != nil {
				e.add(campoCBU, a.CBUComprador, "%v", err)
			}
		}
	}

	if (len(a.Retenciones) > 0) != (a.ImporteTotalRetPesos > 0) {
		e.add("importeTotalRetPesos", a.ImporteTotalRetPesos, "retenciones e importeTotalRetPesos > 0 van juntos (12007)")
	}
	importe, formas, tipo := a.ImporteCancelado > 0, len(a.FormasCancelacion) > 0, a.TipoCancelacion != ""
	if importe != formas || formas != tipo {
		e.add("importeCancelado", a.ImporteCancelado, "una cancelación lleva importeCancelado > 0, formasCancelacion y tipoCancelacion (12008)")
	}
	if a.CodMoneda == monedaPesos && a.CotizacionMonedaUlt != 1 {
		e.add("cotizacionMonedaUlt", a.CotizacionMonedaUlt, "con %s la cotización es 1 (2007, 12000)", monedaPesos)
	}
}
