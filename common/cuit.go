package common

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/internal/js"
)

var pesosCUIT = [10]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}

// prefijosCUIT son los prefijos válidos: personas humanas (20, 23, 24, 27),
// personas jurídicas (30, 33, 34) y CUIT país o sujetos del exterior (50, 51, 55).
var prefijosCUIT = []int{20, 23, 24, 27, 30, 33, 34, 50, 51, 55}

// NormalizeCUIT quita guiones, puntos y espacios de un CUIT o CUIL (por
// ejemplo "20-12345678-6" o "20.12345678.6"). No valida.
func NormalizeCUIT(cuit string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '.' || js.IsSpace(r) {
			return -1
		}
		return r
	}, cuit)
}

func errorCUIT(cuit, field, message, detail string) *ValidationError {
	return &ValidationError{
		Message: fmt.Sprintf("CUIT inválido: \"%s\". %s", cuit, message),
		Field:   field,
		Details: []ValidationErrorDetail{{Field: field, Message: detail, Value: cuit}},
	}
}

// FormatCUIT formatea un CUIT o CUIL como XX-XXXXXXXX-X. Acepta el CUIT con o
// sin separadores; devuelve un [*ValidationError] si no tiene 11 dígitos.
func FormatCUIT(cuit string) (string, error) {
	n := NormalizeCUIT(cuit)
	if !esDigitos(n, 11, 11) {
		return "", errorCUIT(cuit, "cuit", "Debe tener 11 dígitos.", "El CUIT debe tener 11 dígitos numéricos")
	}
	return n[:2] + "-" + n[2:10] + "-" + n[10:], nil
}

// ValidateCUIT valida un CUIT o CUIL (formato y dígito verificador) y lo
// devuelve normalizado, con 11 dígitos. Acepta XX-XXXXXXXX-X o XXXXXXXXXXX.
// Si es inválido devuelve un [*ValidationError] para el campo "cuit".
func ValidateCUIT(cuit string) (string, error) {
	return ValidateCUITField(cuit, "cuit")
}

// ValidateCUITField es como [ValidateCUIT], con otro nombre de campo en el error.
func ValidateCUITField(cuit, field string) (string, error) {
	n := NormalizeCUIT(cuit)
	if !esDigitos(n, 11, 11) {
		return "", errorCUIT(cuit, field, "Debe tener 11 dígitos.", "El CUIT debe tener 11 dígitos numéricos")
	}

	prefijo, _ := strconv.Atoi(n[:2])
	if !slices.Contains(prefijosCUIT, prefijo) {
		return "", errorCUIT(cuit, field, fmt.Sprintf("Prefijo %d no es válido.", prefijo),
			fmt.Sprintf("Prefijo %d no es un prefijo CUIT válido", prefijo))
	}

	suma := 0
	for i, p := range pesosCUIT {
		suma += int(n[i]-'0') * p
	}
	var esperado int
	switch resto := suma % 11; resto {
	case 0:
		esperado = 0
	case 1:
		return "", errorCUIT(cuit, field, "Dígito verificador no puede ser calculado (remainder=1).",
			"CUIT con dígito verificador inválido (remainder=1)")
	default:
		esperado = 11 - resto
	}

	if recibido := int(n[10] - '0'); recibido != esperado {
		detalle := fmt.Sprintf("Dígito verificador incorrecto (esperado: %d, recibido: %d)", esperado, recibido)
		return "", errorCUIT(cuit, field, detalle+".", detalle)
	}
	return n, nil
}

// IsValidCUIT dice si un CUIT o CUIL es válido.
func IsValidCUIT(cuit string) bool {
	_, err := ValidateCUIT(cuit)
	return err == nil
}

// ValidateCBU valida un CBU (22 dígitos y los dos dígitos verificadores) y lo
// devuelve solo con dígitos. Acepta espacios y guiones como separadores. Si es
// inválido devuelve un [*ValidationError] para el campo "cbu".
func ValidateCBU(cbu string) (string, error) {
	raw := cbu
	cbu = strings.Map(func(r rune) rune {
		if r == '-' || js.IsSpace(r) {
			return -1
		}
		return r
	}, cbu)
	if !esDigitos(cbu, 22, 22) {
		return "", &ValidationError{
			Message: fmt.Sprintf("CBU inválido: \"%s\". Debe tener 22 dígitos.", raw),
			Field:   "cbu",
			Details: []ValidationErrorDetail{{Field: "cbu", Message: "El CBU debe tener 22 dígitos numéricos", Value: raw}},
		}
	}

	// Ponderadores oficiales del BCRA. Bloque 1: banco, sucursal y verificador
	// (7-1-3-9 cíclico); bloque 2: cuenta y verificador (3-9-7-1 cíclico).
	bloques := []struct {
		nombre string
		desde  int
		pesos  []int
	}{
		{"1", 0, []int{7, 1, 3, 9, 7, 1, 3}},
		{"2", 8, []int{3, 9, 7, 1, 3, 9, 7, 1, 3, 9, 7, 1, 3}},
	}
	for _, b := range bloques {
		suma := 0
		for i, p := range b.pesos {
			suma += int(cbu[b.desde+i]-'0') * p
		}
		esperado := (10 - suma%10) % 10
		if recibido := int(cbu[b.desde+len(b.pesos)] - '0'); recibido != esperado {
			return "", &ValidationError{
				Message: fmt.Sprintf("CBU inválido: \"%s\". Dígito verificador del bloque %s incorrecto.", cbu, b.nombre),
				Field:   "cbu",
				Details: []ValidationErrorDetail{{
					Field:   "cbu",
					Message: fmt.Sprintf("Dígito verificador del bloque %s incorrecto (esperado: %d, recibido: %d)", b.nombre, esperado, recibido),
					Value:   cbu,
				}},
			}
		}
	}
	return cbu, nil
}

// IsValidCBU dice si un CBU es válido.
func IsValidCBU(cbu string) bool {
	_, err := ValidateCBU(cbu)
	return err == nil
}
