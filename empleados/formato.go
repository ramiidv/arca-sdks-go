package empleados

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/ramiidv/arca-sdks-go/common"
)

// ErrSerialization es el centinela de [*SerializationError], para errors.Is.
var ErrSerialization error = centinela("ARCA_SERIALIZATION_ERROR")

type centinela string

func (c centinela) Error() string { return string(c) }

// SerializationError indica que un valor no se puede escribir en su campo: no
// entra, no es numérico, tiene un carácter no representable, etc. Nunca se
// trunca en silencio.
type SerializationError struct {
	Message string
	// Field es el campo del registro, y Desde y Hasta sus posiciones.
	Field        string
	Desde, Hasta int
	Value        any
}

// Error devuelve el mensaje.
func (e *SerializationError) Error() string { return e.Message }

// Code devuelve el código estable del error.
func (e *SerializationError) Code() string { return ErrSerialization.Error() }

// Is dice si target es el centinela de este tipo de error o [common.ErrArca].
func (e *SerializationError) Is(target error) bool {
	return target == ErrSerialization || target == common.ErrArca //nolint:errorlint // comparación por identidad dentro de un método Is
}

func (e *SerializationError) detalle() common.ValidationErrorDetail {
	return common.ValidationErrorDetail{Field: e.Field, Message: e.Message, Value: e.Value}
}

// Formato ajusta lo que el manual de ARCA no define. El valor cero es la
// convención habitual de los archivos de ARCA.
type Formato struct {
	// LF termina las líneas con LF en lugar de CRLF.
	LF bool
	// SinFinDeLineaFinal no escribe el fin de línea del último registro.
	SinFinDeLineaFinal bool
	// ASCII solo admite caracteres ASCII, en lugar de ISO-8859-1.
	ASCII bool
	// Transliterar le quita los diacríticos a un carácter no representable, en
	// lugar de dar error: con ASCII, Ñ pasa a N; en ISO-8859-1, ő pasa a o. Si aun
	// así no es representable, da error.
	Transliterar bool
	// NumericosEnBlanco escribe los numéricos no informados con espacios, en
	// lugar de ceros. La rectificación y la marca de la posición 130 siempre van
	// en 0.
	NumericosEnBlanco bool
}

// Linea devuelve el registro en una línea de 130 caracteres, sin fin de línea.
// No aplica las reglas de [Registro.Validar]. El error es un
// [*SerializationError] con el primer campo que no se puede escribir.
func (r Registro) Linea(f Formato) (string, error) {
	var b strings.Builder
	for i, v := range r.valores() {
		s, err := f.campo(diseno[i], v)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// campo escribe v con el ancho de c.
func (f Formato) campo(c Campo, v any) (string, *SerializationError) {
	s, motivo := f.texto(c, v)
	if motivo != "" {
		return "", &SerializationError{
			Message: fmt.Sprintf("Campo \"%s\" (posiciones %d-%d, %s): %s", c.Nombre, c.Desde, c.Hasta, c.Descripcion, motivo),
			Field:   c.Nombre, Desde: c.Desde, Hasta: c.Hasta, Value: v,
		}
	}
	return s, nil
}

// texto devuelve v con el ancho de c, o el motivo por el que no se puede escribir.
func (f Formato) texto(c Campo, v any) (s, motivo string) {
	switch v := v.(type) {
	case Movimiento:
		if !v.valido() {
			return "", fmt.Sprintf("debe ser uno de %s (se recibió %q).", listaMovimientos, v)
		}
		return string(v), ""
	case string:
		if c.Nombre == campoCUIL {
			return textoCUIL(v)
		}
	}

	if esVacio(v) {
		relleno := " "
		if c.Tipo == TipoNumerico && (!f.NumericosEnBlanco || c.Nombre == campoRectificacion || c.Nombre == campoMarca) {
			relleno = "0"
		}
		return strings.Repeat(relleno, c.Longitud()), ""
	}
	switch v := v.(type) {
	case common.Fecha:
		if v.Year() < 1 || v.Year() > 9999 {
			return "", fmt.Sprintf("el año %d no está entre 1 y 9999.", v.Year())
		}
		return textoFecha(v), ""
	case *float64:
		return textoImporte(*v, c.Longitud())
	default:
		if c.Tipo == TipoNumerico {
			return textoNumerico(v.(string), c.Longitud())
		}
		return f.textoAlfanumerico(v.(string), c.Longitud())
	}
}

func esVacio(v any) bool { return reflect.ValueOf(v).IsZero() }

func textoFecha(f common.Fecha) string {
	return fmt.Sprintf("%04d/%02d/%02d", f.Year(), int(f.Month()), f.Day())
}

func soloDigitos(s string) bool { return strings.Trim(s, "0123456789") == "" }

func textoCUIL(cuil string) (s, motivo string) {
	if cuil == "" {
		return "", "es obligatorio."
	}
	n := common.NormalizeCUIT(cuil)
	if len(n) != 11 || !soloDigitos(n) {
		return "", fmt.Sprintf("debe tener 11 dígitos (se recibió %q).", cuil)
	}
	return n, ""
}

func textoNumerico(v string, largo int) (s, motivo string) {
	if !soloDigitos(v) {
		return "", fmt.Sprintf("debe contener solo dígitos (se recibió %q).", v)
	}
	if len(v) > largo {
		return "", fmt.Sprintf("%q tiene %d dígitos y el campo admite %d.", v, len(v), largo)
	}
	return strings.Repeat("0", largo-len(v)) + v, ""
}

// textoImporte escribe v en centavos, sin separador decimal.
func textoImporte(v float64, largo int) (s, motivo string) {
	texto := strconv.FormatFloat(v, 'f', -1, 64)
	if v < 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return "", fmt.Sprintf("debe ser un importe finito y no negativo (se recibió %s).", texto)
	}
	exactos := math.Abs(v * 100) // Abs: -0 se escribe como 0
	centavos := math.Round(exactos)
	// La tolerancia es relativa al importe, como en arca-sdks: cuanto más grande,
	// más decimales de más se redondean al centavo en lugar de dar error (desde
	// $ 5.000, todos).
	if math.Abs(exactos-centavos) > 1e-6*max(1, exactos) {
		return "", fmt.Sprintf("admite como máximo 2 decimales (se recibió %s).", texto)
	}
	if centavos >= 1<<53 { // desde acá un float64 no distingue los centavos
		return "", "importe demasiado grande."
	}
	digitos := strconv.FormatFloat(centavos, 'f', 0, 64)
	if len(digitos) > largo {
		return "", fmt.Sprintf("%s ocupa %d posiciones (2 decimales implícitos) y el campo admite %d.", texto, len(digitos), largo)
	}
	return strings.Repeat("0", largo-len(digitos)) + digitos, ""
}

func (f Formato) textoAlfanumerico(v string, largo int) (s, motivo string) {
	if strings.ContainsFunc(v, unicode.IsControl) {
		return "", "contiene caracteres de control (saltos de línea, tabulaciones, etc.)."
	}
	limite, codificacion := rune(unicode.MaxLatin1), "ISO-8859-1"
	if f.ASCII {
		limite, codificacion = unicode.MaxASCII, "ASCII"
	}
	noRepresentable := func(r rune) bool { return r > limite }

	s = norm.NFC.String(v)
	if f.Transliterar {
		var b strings.Builder
		for _, r := range s {
			if noRepresentable(r) {
				b.WriteString(sinDiacriticos(r))
			} else {
				b.WriteRune(r)
			}
		}
		s = b.String()
	}
	if i := strings.IndexFunc(s, noRepresentable); i >= 0 {
		r, _ := utf8.DecodeRuneInString(s[i:])
		return "", fmt.Sprintf("el caracter \"%c\" no es representable en %s.", r, codificacion)
	}
	n := utf8.RuneCountInString(s)
	if n > largo {
		return "", fmt.Sprintf("%q tiene %d caracteres y el campo admite %d.", s, n, largo)
	}
	return s + strings.Repeat(" ", largo-n), ""
}

// sinDiacriticos le quita a r las marcas combinantes U+0300 a U+036F.
func sinDiacriticos(r rune) string {
	return norm.NFC.String(strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f {
			return -1
		}
		return r
	}, norm.NFD.String(string(r))))
}
