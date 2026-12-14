package common

import (
	"math"
	"math/big"
	"slices"
)

// MontoIdentificacionConsumidorFinal es el total en pesos desde el que un
// comprobante a consumidor final tiene que identificar al receptor (RG 1415,
// texto según la RG 5700/2025): $10.000.000.
const MontoIdentificacionConsumidorFinal = 10_000_000

// TributosTransparenciaFiscal devuelve los códigos de tributo que suman en
// "Otros Impuestos Nacionales Indirectos" (RG 5614/2024): 1 (impuestos
// nacionales) y 4 (impuestos internos).
func TributosTransparenciaFiscal() []int { return []int{1, 4} }

// TransparenciaFiscal son los importes del "Régimen de Transparencia Fiscal al
// Consumidor (Ley 27.743)" que la RG 5614/2024 pide mostrar en el comprobante
// impreso.
type TransparenciaFiscal struct {
	// IVAContenido es la suma del IVA del comprobante.
	IVAContenido float64
	// OtrosImpuestosNacionalesIndirectos es la suma de los tributos elegidos.
	OtrosImpuestosNacionalesIndirectos float64
}

// ErrorMontoIdentificacion devuelve el problema de la opción
// montoIdentificacionConsumidorFinal si no es mayor que 0, o nil si es válida.
// +Inf es válido y desactiva el control.
func ErrorMontoIdentificacion(tope float64) *ValidationErrorDetail {
	if tope > 0 {
		return nil
	}
	return &ValidationErrorDetail{Field: "montoIdentificacionConsumidorFinal", Message: "debe ser un número > 0", Value: tope}
}

// AlcanzaMontoIdentificacion dice si total*cotizacion (el total en pesos) es
// mayor o igual que tope. Compara en enteros (total al centavo, cotización a 6
// decimales), sin errores de punto flotante ni redondeos que adelanten el
// tope. Un tope infinito nunca se alcanza.
func AlcanzaMontoIdentificacion(total, cotizacion, tope float64) bool {
	for _, v := range []float64{tope, total, cotizacion} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	totalCents := entero(jsRound(RoundHalfEven(total, 2) * 100))
	cotizMicros := entero(jsRound(RoundHalfEven(cotizacion, 6) * 1_000_000))
	topeCents := entero(jsRound(RoundHalfEven(tope, 2) * 100))
	izq := new(big.Int).Mul(totalCents, cotizMicros)
	der := new(big.Int).Mul(topeCents, big.NewInt(1_000_000))
	return izq.Cmp(der) >= 0
}

// entero convierte un float64 entero y finito a big.Int, sin pérdida.
func entero(v float64) *big.Int {
	i, _ := new(big.Float).SetFloat64(v).Int(nil)
	return i
}

// TributoImporte es un tributo del comprobante para [SumarTransparenciaFiscal].
type TributoImporte struct {
	// Codigo es el código del tributo; nil si no tiene, y entonces no se cuenta.
	Codigo  *int
	Importe float64
}

// SumarTransparenciaFiscal suma, en centavos y mitad al par, el IVA y los
// tributos de "Otros Impuestos Nacionales Indirectos": los de codigos, o los
// de [TributosTransparenciaFiscal] si codigos es nil. Con una lista vacía
// (no nil), "otros" da 0.
func SumarTransparenciaFiscal(ivas []float64, tributos []TributoImporte, codigos []int) TransparenciaFiscal {
	if codigos == nil {
		codigos = TributosTransparenciaFiscal()
	}
	cents := func(n float64) float64 { return jsRound(RoundHalfEven(n, 2) * 100) }
	var iva, otros float64
	for _, importe := range ivas {
		iva += cents(importe)
	}
	for _, t := range tributos {
		if t.Codigo != nil && slices.Contains(codigos, *t.Codigo) {
			otros += cents(t.Importe)
		}
	}
	return TransparenciaFiscal{IVAContenido: iva / 100, OtrosImpuestosNacionalesIndirectos: otros / 100}
}
