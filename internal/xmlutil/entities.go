package xmlutil

import (
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/internal/js"
)

// entidades son las referencias con nombre que resuelve fast-xml-parser con
// htmlEntities: las 5 de XML, COMMON_HTML y CURRENCY de @nodable/entities.
// Las demás quedan tal cual en el texto.
var entidades = map[string]string{
	"amp": "&", "apos": "'", "gt": ">", "lt": "<", "quot": "\"",
	"nbsp": "\u00a0", "copy": "©", "reg": "®", "trade": "™", "mdash": "—", "ndash": "–",
	"hellip": "…", "laquo": "«", "raquo": "»", "lsquo": "‘", "rsquo": "’", "ldquo": "“",
	"rdquo": "”", "bull": "•", "para": "¶", "sect": "§", "deg": "°", "frac12": "½",
	"frac14": "¼", "frac34": "¾",
	"cent": "¢", "pound": "£", "curren": "¤", "yen": "¥", "euro": "€", "dollar": "$",
	"fnof": "ƒ", "inr": "₹", "af": "؋", "birr": "ብር", "peso": "₱", "rub": "₽", "won": "₩",
	"yuan": "¥", "cedil": "¸",
}

// decodeEntities resuelve las referencias de s como el EntityDecoder de
// @nodable/entities: con nombre (ver entidades) y numéricas (&#243;, &#xF3;).
// Una referencia sin ';' dentro de los 32 caracteres siguientes, desconocida
// o fuera de rango queda tal cual. Las numéricas al carácter nulo, a un
// surrogate o a un control que XML 1.0 no admite se borran (en XML 1.1 los
// controles se admiten).
func decodeEntities(s string, xml11 bool) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	last := 0
	i := 0
	for i < len(s) {
		if s[i] != '&' {
			i++
			continue
		}
		j := i + 1
		for j < len(s) && s[j] != ';' && j-i <= 32 {
			j++
		}
		if j >= len(s) || s[j] != ';' {
			i++
			continue
		}
		token := s[i+1 : j]
		if token == "" {
			i++
			continue
		}
		var repl string
		var ok bool
		if token[0] == '#' {
			repl, ok = numericRef(token, xml11)
		} else {
			repl, ok = entidades[token]
		}
		if !ok {
			i++
			continue
		}
		b.WriteString(s[last:i])
		b.WriteString(repl)
		last = j + 1
		i = last
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// numericRef resuelve una referencia numérica ("#243", "#xF3"). ok es false
// si queda tal cual.
func numericRef(token string, xml11 bool) (string, bool) {
	base := 10
	digits := token[1:]
	if len(token) > 1 && (token[1] == 'x' || token[1] == 'X') {
		base = 16
		digits = token[2:]
	}
	cp, ok := parseInt(digits, base)
	if !ok || cp < 0 || cp > 0x10FFFF {
		return "", false
	}
	switch {
	case cp == 0, cp >= 0xD800 && cp <= 0xDFFF:
		return "", true
	case !xml11 && cp < 0x20 && cp != 0x09 && cp != 0x0A && cp != 0x0D:
		return "", true
	}
	return string(rune(cp)), true
}

// parseInt reproduce parseInt(s, base) de JavaScript para base 10 y 16:
// espacios iniciales, signo opcional, "0x" opcional en base 16 y el prefijo
// más largo de dígitos válidos. ok es false si no hay dígitos.
func parseInt(s string, base int) (int64, bool) {
	s = strings.TrimLeftFunc(s, js.IsSpace)
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	if base == 16 && len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		s = s[2:]
	}
	n := 0
	for n < len(s) {
		c := s[n]
		valid := c >= '0' && c <= '9'
		if base == 16 {
			valid = valid || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		}
		if !valid {
			break
		}
		n++
	}
	if n == 0 {
		return 0, false
	}
	// Más de 8 dígitos hexadecimales o 10 decimales ya superan 0x10FFFF.
	if n > 10 {
		if neg {
			return -1, true
		}
		return 0x110000, true
	}
	v, err := strconv.ParseInt(s[:n], base, 64)
	if err != nil {
		return 0, false
	}
	if neg {
		v = -v
	}
	return v, true
}
