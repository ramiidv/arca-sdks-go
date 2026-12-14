// Package js reproduce la semántica de JavaScript que el SDK de TypeScript
// usa al validar y al leer respuestas: qué es un espacio para \s y trim, el
// largo de un string en unidades UTF-16, cómo convierte Number() un texto y
// cómo escribe String() un número.
package js

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// IsSpace dice si r es un espacio para JavaScript: lo que reconoce \s en una
// expresión regular y lo que quita String.prototype.trim. Incluye los
// espacios Unicode y el BOM, que unicode.IsSpace trata distinto.
func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00a0', '\u1680', '\u2028', '\u2029',
		'\u202f', '\u205f', '\u3000', '\ufeff':
		return true
	}
	return r >= '\u2000' && r <= '\u200a'
}

// Trim quita los espacios del principio y el final como String.prototype.trim.
func Trim(s string) string {
	return strings.TrimFunc(s, IsSpace)
}

// HasNonSpace dice si s tiene algún carácter que no es espacio: lo mismo que
// /\S/.test(s) en JavaScript.
func HasNonSpace(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return !IsSpace(r) }) >= 0
}

// Len16 es el largo de s como String.prototype.length: en unidades UTF-16.
// Una letra con tilde cuenta 1 y un emoji 2. Cada byte de UTF-8 inválido
// cuenta 1, como el surrogate suelto que lo representa.
func Len16(s string) int {
	n := 0
	for _, r := range s {
		if r == utf8.RuneError {
			n++
			continue
		}
		n += utf16.RuneLen(r)
	}
	return n
}

// FormatNumber escribe v como String(v) en JavaScript: el menor número de
// dígitos que identifica el valor, en notación decimal entre 1e-7 y 1e21 y
// exponencial fuera de ese rango.
func FormatNumber(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "Infinity"
	case math.IsInf(v, -1):
		return "-Infinity"
	case v == 0:
		return "0"
	}
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	// "d.ddde±x": dígitos significativos y exponente decimal.
	e := strconv.FormatFloat(v, 'e', -1, 64)
	mant, expStr, _ := strings.Cut(e, "e")
	digits := strings.Replace(mant, ".", "", 1)
	exp, _ := strconv.Atoi(expStr)
	k := len(digits)
	n := exp + 1 // posición del punto decimal, como en la especificación
	var out string
	switch {
	case k <= n && n <= 21:
		out = digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		out = digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		out = "0." + strings.Repeat("0", -n) + digits
	default:
		expSign := "+"
		if n-1 < 0 {
			expSign = "-"
		}
		abs := n - 1
		if abs < 0 {
			abs = -abs
		}
		out = digits[:1]
		if k > 1 {
			out += "." + digits[1:]
		}
		out += "e" + expSign + strconv.Itoa(abs)
	}
	return sign + out
}

// Number convierte s como Number(s) en JavaScript: recorta los espacios de
// JavaScript, un texto vacío vale 0, acepta 0x, 0o y 0b sin signo, Infinity
// con signo opcional y la notación decimal con exponente. Devuelve NaN si el
// texto no es un número.
func Number(s string) float64 {
	s = Trim(s)
	if s == "" {
		return 0
	}
	if len(s) > 2 && s[0] == '0' {
		base := 0
		switch s[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			return radix(s[2:], base)
		}
	}
	switch s {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if !esDecimal(s) {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !isRange(err) {
		return math.NaN()
	}
	// Con un exponente fuera de rango ParseFloat devuelve ±Inf o 0, igual que JavaScript.
	return f
}

func isRange(err error) bool {
	var ne *strconv.NumError
	if e, ok := err.(*strconv.NumError); ok { //nolint:errorlint // ParseFloat devuelve *NumError sin envolver
		ne = e
	}
	return ne != nil && ne.Err == strconv.ErrRange //nolint:errorlint // comparación con el centinela de strconv
}

// radix convierte los dígitos de un literal 0x, 0o o 0b. El valor se redondea
// al float64 más cercano, como en JavaScript.
func radix(digits string, base int) float64 {
	if digits == "" {
		return math.NaN()
	}
	for _, c := range digits {
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'z':
			d = int(c-'a') + 10
		case c >= 'A' && c <= 'Z':
			d = int(c-'A') + 10
		default:
			return math.NaN()
		}
		if d >= base {
			return math.NaN()
		}
	}
	n, ok := new(big.Int).SetString(digits, base)
	if !ok {
		return math.NaN()
	}
	f, _ := new(big.Float).SetInt(n).Float64()
	return f
}

// esDecimal dice si s es un StrDecimalLiteral de JavaScript (sin Infinity):
// signo opcional, dígitos con punto opcional (o punto y dígitos) y exponente
// opcional. Rechaza lo que ParseFloat acepta y JavaScript no ("inf", "1_0",
// "0x1p3").
func esDecimal(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	ent := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		ent++
	}
	frac := 0
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			frac++
		}
	}
	if ent == 0 && frac == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exp := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			exp++
		}
		if exp == 0 {
			return false
		}
	}
	return i == len(s)
}

// Quote escribe s como un string JSON igual que JSON.stringify: escapa
// las comillas, la barra invertida y los caracteres de control, y deja el
// resto tal cual (incluidos <, > y &, que encoding/json escapa).
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// ToFixed es Number.prototype.toFixed(digits) de JavaScript: redondea el valor
// exacto del float64 a digits decimales y, en un empate exacto, elige el número
// de mayor magnitud (0.25 con 1 decimal da "0.3"; strconv daría "0.2"). Desde
// 1e21 devuelve [FormatNumber], como JavaScript. digits va de 0 a 100.
func ToFixed(v float64, digits int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) >= 1e21 {
		return FormatNumber(v)
	}
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	// v·10^digits es exacto con esta precisión: 53 bits del float64 más los
	// de 10^digits (menos de 4 por dígito) y el exponente binario.
	m := new(big.Float).SetPrec(2048).SetFloat64(v)
	m.Mul(m, new(big.Float).SetPrec(2048).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)))
	n, _ := m.Int(nil)
	frac := new(big.Float).SetPrec(2048).Sub(m, new(big.Float).SetPrec(2048).SetInt(n))
	if frac.Cmp(big.NewFloat(0.5)) >= 0 {
		n.Add(n, big.NewInt(1))
	}
	s := n.String()
	if digits > 0 {
		if len(s) <= digits {
			s = strings.Repeat("0", digits-len(s)+1) + s
		}
		s = s[:len(s)-digits] + "." + s[len(s)-digits:]
	}
	return sign + s
}
