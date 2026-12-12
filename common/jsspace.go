package common

import "strings"

// esEspacioJS dice si r es un espacio para JavaScript: lo que reconoce \s en
// una expresión regular y lo que quita String.prototype.trim. Incluye los
// espacios Unicode y el BOM, que unicode.IsSpace trata distinto.
func esEspacioJS(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00a0', '\u1680', '\u2028', '\u2029',
		'\u202f', '\u205f', '\u3000', '\ufeff':
		return true
	}
	return r >= '\u2000' && r <= '\u200a'
}

// trimJS quita los espacios del principio y el final como String.prototype.trim.
func trimJS(s string) string {
	return strings.TrimFunc(s, esEspacioJS)
}

// esDigitos dice si s tiene solo dígitos ASCII (como \d de JavaScript) y un
// largo entre minimo y maximo.
func esDigitos(s string, minimo, maximo int) bool {
	if len(s) < minimo || len(s) > maximo {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
