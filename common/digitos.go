package common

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
