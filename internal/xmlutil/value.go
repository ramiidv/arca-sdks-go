package xmlutil

import (
	"math"
	"regexp"
	"strings"

	"github.com/ramiidv/arca-sdks-go/internal/js"
)

// ParseValue convierte un texto como fast-xml-parser con parseTagValue en el
// SDK de TypeScript: "true" y "false" pasan a bool y los números a float64,
// salvo los de 8 o más dígitos (CUIT, CAE, fechas AAAAMMDD), los que tienen
// ceros a la izquierda y los hexadecimales, que quedan como texto.
func ParseValue(text string) any {
	switch js.Trim(text) {
	case "true":
		return true
	case "false":
		return false
	}
	if n, ok := toNumber(text); ok {
		return n
	}
	return text
}

// JSString es String(v) para un valor de [ParseValue] o de [Element.Value].
func JSString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return js.FormatNumber(x)
	}
	return ""
}

var (
	skipLikeRE  = regexp.MustCompile(`^\d{8,}$`)
	numRE       = regexp.MustCompile(`^([\-\+])?(0*)([0-9]*(\.[0-9]*)?)$`)
	eNotationRE = regexp.MustCompile(`^([-+])?(0*)(\d*(\.\d*)?[eE][-\+]?\d+)$`)
)

// toNumber reproduce strnum (la conversión de fast-xml-parser) con las
// opciones del SDK: hex y leadingZeros en false, skipLike /^\d{8,}$/ y la
// notación exponencial habilitada. ok es false si el texto queda como string.
func toNumber(str string) (float64, bool) {
	if str == "" {
		return 0, false
	}
	t := js.Trim(str)
	switch {
	case t == "":
		return 0, false
	case skipLikeRE.MatchString(t):
		return 0, false
	case t == "0":
		return 0, true
	}
	if n := js.Number(t); math.IsNaN(n) || math.IsInf(n, 0) {
		// Ni NaN ni ±Infinity se convierten: queda el texto original.
		return 0, false
	}
	if strings.ContainsAny(t, "eE") {
		return resolveENotation(t)
	}
	m := numRE.FindStringSubmatch(t)
	if m == nil {
		return 0, false
	}
	sign, zeros := m[1], m[2]
	trimmed := trimZeros(m[3])
	at := len(zeros)
	if sign != "" {
		at++
	}
	decimalAdjacent := at < len(t) && t[at] == '.'
	if len(zeros) > 1 || (len(zeros) == 1 && !decimalAdjacent) {
		return 0, false
	}
	num := js.Number(t)
	parsed := js.FormatNumber(num)
	if num == 0 {
		return num, true
	}
	if strings.ContainsAny(parsed, "eE") {
		return num, true
	}
	if strings.Contains(t, ".") {
		if parsed == "0" || parsed == trimmed || parsed == sign+trimmed {
			return num, true
		}
		return 0, false
	}
	if zeros != "" {
		if trimmed == parsed || sign+trimmed == parsed {
			return num, true
		}
		return 0, false
	}
	if t == parsed || t == sign+parsed {
		return num, true
	}
	return 0, false
}

func resolveENotation(t string) (float64, bool) {
	m := eNotationRE.FindStringSubmatch(t)
	if m == nil {
		return 0, false
	}
	sign, zeros, rest := m[1], m[2], m[3]
	eChar := byte('E')
	if strings.Contains(rest, "e") {
		eChar = 'e'
	}
	at := len(zeros)
	if sign != "" {
		at++
	}
	eAdjacent := at < len(t) && t[at] == eChar
	switch {
	case len(zeros) > 1 && eAdjacent:
		return 0, false
	case len(zeros) == 1 && (strings.HasPrefix(rest, "."+string(eChar)) || rest[0] == eChar):
		return js.Number(t), true
	case len(zeros) > 0:
		return 0, false
	}
	return js.Number(t), true
}

// trimZeros quita los ceros finales de un número con punto decimal ("1.50" →
// "1.5", ".5" → "0.5", "5." → "5").
func trimZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	switch {
	case s == ".":
		return "0"
	case s[0] == '.':
		return "0" + s
	case s[len(s)-1] == '.':
		return s[:len(s)-1]
	}
	return s
}

// textValue es el texto del elemento como lo deja fast-xml-parser: con
// parseNumbers, cada tramo pasa por [ParseValue] y, si hay más de uno, se
// unen como strings. ok es false si no hay texto.
func (e *Element) textValue(parseNumbers bool) (any, bool) {
	if !parseNumbers {
		t := e.Text()
		return t, t != ""
	}
	switch len(e.parts) {
	case 0:
		return nil, false
	case 1:
		if e.parts[0] == "" {
			return nil, false
		}
		return ParseValue(e.parts[0]), true
	}
	var b strings.Builder
	for _, p := range e.parts {
		b.WriteString(JSString(ParseValue(p)))
	}
	t := b.String()
	return t, t != ""
}

// ScalarText es String() del valor simple del elemento: su texto, con
// parseNumbers convertido como lo convierte fast-xml-parser ("007" queda
// igual, "10.50" pasa a "10.5").
func (e *Element) ScalarText(parseNumbers bool) string {
	v, ok := e.textValue(parseNumbers)
	if !ok {
		return ""
	}
	return JSString(v)
}

// Value devuelve el elemento con la forma que le da fast-xml-parser en el
// SDK de TypeScript: "" si está vacío; el texto (string, float64 o bool con
// parseNumbers) si no tiene hijos ni atributos; si no, un map[string]any con
// un valor por nombre de hijo ([]any si se repite), "#text" y los atributos
// como "@_nombre".
func (e *Element) Value(parseNumbers bool) any {
	obj := e.object(parseNumbers)
	if len(e.Attrs) > 0 {
		return obj
	}
	if t, ok := obj["#text"]; ok && len(obj) == 1 {
		return t
	}
	if len(obj) == 0 {
		return ""
	}
	return obj
}

// DocumentValue devuelve el documento (la raíz de [Parse]) con la forma de
// fast-xml-parser: un objeto con los elementos de primer nivel.
func (e *Element) DocumentValue(parseNumbers bool) map[string]any {
	return e.object(parseNumbers)
}

func (e *Element) object(parseNumbers bool) map[string]any {
	obj := make(map[string]any)
	for _, c := range e.Children {
		v := c.Value(parseNumbers)
		if prev, ok := obj[c.Name]; ok {
			if arr, isArr := prev.([]any); isArr {
				obj[c.Name] = append(arr, v)
			} else {
				obj[c.Name] = []any{prev, v}
			}
			continue
		}
		obj[c.Name] = v
	}
	if t, ok := e.textValue(parseNumbers); ok {
		obj["#text"] = t
	}
	for _, a := range e.Attrs {
		obj["@_"+a.Name] = a.Value
	}
	return obj
}
