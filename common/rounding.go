package common

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// RoundHalfUp redondea v a digits decimales, mitad hacia arriba en valor
// absoluto, sobre el valor decimal que se escribió: 8.575 da 8.58 aunque en
// binario sea 8.57499999…
func RoundHalfUp(v float64, digits int) float64 {
	p := math.Pow10(digits)
	scaled := aPrecision15(math.Abs(v) * p)
	return sinCeroNegativo(signo(v) * jsRound(scaled) / p)
}

// RoundHalfEven redondea v a digits decimales, mitad al par (el redondeo que
// piden los manuales de ARCA), sobre el valor decimal que se escribió: 8.565
// da 8.56, 8.575 da 8.58 y 2.675 da 2.68, aunque en binario sean 8.5649999…,
// 8.57499999… y 2.67499999… Es simétrico para los negativos.
func RoundHalfEven(v float64, digits int) float64 {
	p := math.Pow10(digits)
	scaled := aPrecision15(math.Abs(v) * p)
	piso := math.Floor(scaled)
	diff := scaled - piso
	redondeado := piso
	if diff > 0.5 || (diff == 0.5 && math.Mod(piso, 2) == 1) {
		redondeado = piso + 1
	}
	return sinCeroNegativo(signo(v) * redondeado / p)
}

// signo es Math.sign de JavaScript: -1, 0, 1, o NaN.
func signo(v float64) float64 {
	switch {
	case math.IsNaN(v):
		return math.NaN()
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// sinCeroNegativo devuelve 0 en lugar de -0, como `result === 0 ? 0 : result`.
func sinCeroNegativo(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

// jsRound es Math.round de JavaScript: al entero más cercano y, si está justo
// en el medio, hacia +∞ (-2.5 da -2).
func jsRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	piso := math.Floor(x)
	if x-piso >= 0.5 {
		return piso + 1
	}
	return piso
}

// aPrecision15 es Number(x.toPrecision(15)) de JavaScript para x >= 0: el
// valor decimal exacto de x redondeado a 15 cifras significativas (si queda
// justo en el medio, hacia arriba) y vuelto a leer como float64.
func aPrecision15(x float64) float64 {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	// Expansión decimal exacta: un float64 tiene a lo sumo 767 cifras
	// significativas, así que 800 decimales no redondean nada.
	exacto := new(big.Float).SetFloat64(x).Text('e', 800)
	mant, exp, _ := strings.Cut(exacto, "e")
	digitos := []byte(strings.Replace(mant, ".", "", 1))
	e, _ := strconv.Atoi(exp)

	cifras := digitos[:15]
	// Desde la mitad hacia arriba (en la mitad exacta, toPrecision elige el mayor).
	if digitos[15] >= '5' {
		i := len(cifras) - 1
		for ; i >= 0 && cifras[i] == '9'; i-- {
			cifras[i] = '0'
		}
		if i < 0 {
			cifras = append([]byte{'1'}, cifras[:14]...)
			e++
		} else {
			cifras[i]++
		}
	}
	v, _ := strconv.ParseFloat(string(cifras[:1])+"."+string(cifras[1:])+"e"+strconv.Itoa(e), 64)
	return v
}
