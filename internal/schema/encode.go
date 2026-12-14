package schema

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/js"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// maxSafeInteger es Number.MAX_SAFE_INTEGER: el entero más grande que el SDK
// de TypeScript acepta en un campo entero.
const maxSafeInteger = 1<<53 - 1

var (
	idRE       = regexp.MustCompile(`^\d{1,18}$`)
	dateTimeRE = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d+))?(Z|[+-](\d{2}):(\d{2}))?$`)
)

const (
	msgFecha     = "fecha inválida (Date, AAAAMMDD o AAAA-MM-DD)"
	msgFechaHora = "fecha/hora inválida (Date o ISO-8601, ej: 2026-11-01T08:30:00-03:00)"
)

// Encode valida un request (un struct o un puntero a struct) según las
// etiquetas de sus campos y lo devuelve como los elementos del body, en el
// orden de los campos (el del XSD).
//
// Si algún campo es inválido devuelve un [*common.ValidationError] con todos
// los problemas: "Validación de <context> fallida: ...". extra, si no es nil,
// suma validaciones entre campos; sus errores se ordenan junto con los del
// schema según el campo de primer nivel.
//
// Un campo falta si es un puntero, slice o interfaz nil, o si tiene la opción
// opt y vale el valor cero de su tipo.
func Encode(v any, context string, extra func(errs *[]common.ValidationErrorDetail)) ([]*xmlutil.Element, error) {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	var e encoder
	var out []*xmlutil.Element
	if !rv.IsValid() || rv.Kind() == reflect.Pointer {
		e.add("(raíz)", "el request debe ser un objeto", v)
	} else {
		if rv.Kind() != reflect.Struct {
			return nil, fmt.Errorf("schema: Encode necesita un struct, no %T", v)
		}
		s, err := specOf(rv.Type())
		if err != nil {
			return nil, err
		}
		out = e.object(rv, s, "")
		if extra != nil {
			extra(&e.errs)
			sortBySchemaOrder(e.errs, s)
		}
	}
	if len(e.errs) > 0 {
		msgs := make([]string, len(e.errs))
		for i, d := range e.errs {
			msgs[i] = d.Message
		}
		return nil, &common.ValidationError{
			Message: "Validación de " + context + " fallida: " + strings.Join(msgs, "; "),
			Field:   e.errs[0].Field,
			Details: e.errs,
		}
	}
	return out, nil
}

// sortBySchemaOrder ordena los errores según el campo de primer nivel en el
// schema (estable). Los campos que no están en el schema van al final.
func sortBySchemaOrder(errs []common.ValidationErrorDetail, s *spec) {
	order := make(map[string]int, len(s.fields))
	for i, f := range s.fields {
		if _, ok := order[f.api]; !ok {
			order[f.api] = i
		}
	}
	rank := func(d common.ValidationErrorDetail) int {
		first := d.Field
		if i := strings.IndexAny(first, ".["); i >= 0 {
			first = first[:i]
		}
		if r, ok := order[first]; ok {
			return r
		}
		return len(order)
	}
	slices.SortStableFunc(errs, func(a, b common.ValidationErrorDetail) int { return rank(a) - rank(b) })
}

type encoder struct {
	errs []common.ValidationErrorDetail
}

func (e *encoder) add(field, message string, value any) {
	e.errs = append(e.errs, common.ValidationErrorDetail{Field: field, Message: message, Value: value})
}

// fail suma un error con el mensaje "path: motivo".
func (e *encoder) fail(path, motivo string, value any) {
	e.add(path, path+": "+motivo, value)
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// absent dice si el campo falta en el request.
func absent(v reflect.Value, f *field) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Interface, reflect.Map:
		if v.IsNil() {
			return true
		}
	}
	return f.opt && v.IsZero()
}

func iface(v reflect.Value) any {
	if !v.IsValid() || !v.CanInterface() {
		return nil
	}
	return v.Interface()
}

func (e *encoder) object(v reflect.Value, s *spec, path string) []*xmlutil.Element {
	var out []*xmlutil.Element
	for _, f := range s.fields {
		p := join(path, f.api)
		fv := v.FieldByIndex(f.index)
		if absent(fv, f) {
			if !f.opt {
				e.add(p, p+" es requerido", nil)
			}
			continue
		}
		if !f.list {
			out = append(out, e.value(fv, f, p, f.xmlName))
			continue
		}
		for fv.Kind() == reflect.Pointer {
			fv = fv.Elem()
		}
		n := fv.Len()
		switch {
		case n < f.minItems:
			e.add(p, fmt.Sprintf("%s debe tener al menos %d elemento(s)", p, f.minItems), iface(fv))
			continue
		case f.maxItems >= 0 && n > f.maxItems:
			e.add(p, fmt.Sprintf("%s debe tener como máximo %d elemento(s)", p, f.maxItems), iface(fv))
			continue
		case n == 0:
			continue
		}
		name := f.xmlName
		if f.wrap != "" {
			name = f.wrap
		}
		items := make([]*xmlutil.Element, n)
		for i := range n {
			items[i] = e.value(fv.Index(i), f, fmt.Sprintf("%s[%d]", p, i), name)
		}
		if f.wrap != "" {
			out = append(out, &xmlutil.Element{Name: f.xmlName, Children: items})
		} else {
			out = append(out, items...)
		}
	}
	return out
}

// value codifica un valor presente (o un ítem de una lista) como el elemento name.
func (e *encoder) value(v reflect.Value, f *field, path, name string) *xmlutil.Element {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			if f.kind == kObj {
				e.add(path, path+" debe ser un objeto", nil)
			} else {
				e.fail(path, nilMessage(f.kind), nil)
			}
			return &xmlutil.Element{Name: name}
		}
		if f.kind == kCustom && v.Type().Implements(encoderType) {
			break
		}
		v = v.Elem()
	}
	if f.kind == kObj {
		if f.choice {
			var present []string
			for _, o := range f.sub.fields {
				if !absent(v.FieldByIndex(o.index), o) {
					present = append(present, o.api)
				}
			}
			if len(present) != 1 {
				names := make([]string, len(f.sub.fields))
				for i, o := range f.sub.fields {
					names[i] = o.api
				}
				e.fail(path, "debe tener exactamente uno de "+strings.Join(names, ", "), iface(v))
			}
		}
		return &xmlutil.Element{Name: name, Children: e.object(v, f.sub, path)}
	}
	return xmlutil.NewElement(name, e.scalar(v, f, path))
}

// nilMessage es el error de un ítem nil de una lista de escalares: el de un
// valor del tipo equivocado en el SDK de TypeScript.
func nilMessage(k kind) string {
	switch k {
	case kStr:
		return "debe ser un string"
	case kInt:
		return "debe ser un número entero"
	case kID:
		return "debe ser un número positivo (string o number)"
	case kDec, kDouble:
		return "debe ser un número finito"
	case kBool, kSiNo:
		return "debe ser boolean"
	case kCUIT:
		return "El CUIT debe tener 11 dígitos numéricos"
	case kDate, kDate8:
		return msgFecha
	case kDateTime:
		return msgFechaHora
	case kBase64:
		return "debe ser un string base64"
	default:
		return "es requerido"
	}
}

func (e *encoder) scalar(v reflect.Value, f *field, path string) string {
	val := iface(v)
	fail := func(motivo string) string {
		e.fail(path, motivo, val)
		return ""
	}
	switch f.kind {
	case kStr:
		s := v.String()
		if motivo := checkString(s, f); motivo != "" {
			return fail(motivo)
		}
		return s
	case kInt:
		var n float64
		if v.CanInt() {
			i := v.Int()
			if i > maxSafeInteger || i < -maxSafeInteger {
				return fail("debe ser un número entero")
			}
			n = float64(i)
		} else {
			u := v.Uint()
			if u > maxSafeInteger {
				return fail("debe ser un número entero")
			}
			n = float64(u)
		}
		if motivo := checkRange(n, f); motivo != "" {
			return fail(motivo)
		}
		out := js.FormatNumber(n)
		if motivo := checkValues(out, f); motivo != "" {
			return fail(motivo)
		}
		return out
	case kID:
		s := v.String()
		if !idRE.MatchString(s) || strings.Trim(s, "0") == "" {
			return fail("debe ser un número positivo (string o number)")
		}
		return s
	case kDec:
		x := v.Float()
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return fail("debe ser un número finito")
		}
		r := common.RoundHalfEven(x, f.digits)
		if motivo := checkRange(r, f); motivo != "" {
			return fail(motivo)
		}
		return js.ToFixed(r, f.digits)
	case kDouble:
		x := v.Float()
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return fail("debe ser un número finito")
		}
		if motivo := checkRange(x, f); motivo != "" {
			return fail(motivo)
		}
		return js.FormatNumber(x)
	case kBool:
		return strconv.FormatBool(v.Bool())
	case kSiNo:
		if v.Bool() {
			return "S"
		}
		return "N"
	case kCUIT:
		s := ""
		if v.Kind() == reflect.String {
			s = v.String()
		} else {
			s = strconv.FormatInt(v.Int(), 10)
		}
		if slices.Contains(f.values, s) {
			return s
		}
		n, err := common.ValidateCUIT(s)
		if err != nil {
			var ve *common.ValidationError
			if errors.As(err, &ve) && len(ve.Details) > 0 {
				return fail(ve.Details[0].Message)
			}
			return fail("CUIT inválido")
		}
		return n
	case kDate, kDate8:
		fecha, ok := fechaOf(v)
		if !ok {
			return fail(msgFecha)
		}
		if f.kind == kDate {
			return fecha.ISO()
		}
		return fecha.String()
	case kDateTime:
		switch t := val.(type) {
		case time.Time:
			if t.IsZero() {
				return fail("fecha/hora inválida")
			}
			s := common.FormatDateTimeAR(t, f.millis)
			if f.sinZona {
				s = strings.TrimSuffix(s, "-03:00")
			}
			return s
		case common.Fecha:
			if t.IsZero() {
				return fail(msgFecha)
			}
			return common.FormatDateTimeAR(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, common.UbicacionAR()), f.millis)
		}
		s := v.String()
		if !validDateTime(s) {
			return fail(msgFechaHora)
		}
		return s
	case kBase64:
		return v.String()
	case kCustom:
		enc, ok := val.(Encoder)
		if !ok && v.CanAddr() {
			enc, ok = v.Addr().Interface().(Encoder)
		}
		if !ok {
			return v.String()
		}
		s, err := enc.EncodeArca()
		if err != nil {
			return fail(err.Error())
		}
		return s
	}
	return ""
}

func checkValues(s string, f *field) string {
	if f.values != nil && !slices.Contains(f.values, s) {
		return "valores permitidos: " + strings.Join(f.values, ", ")
	}
	return ""
}

// checkString valida un xsd:string y devuelve el motivo si es inválido.
func checkString(s string, f *field) string {
	if motivo := checkValues(s, f); motivo != "" {
		return motivo
	}
	switch {
	case f.minLen >= 0 && js.Len16(s) < f.minLen:
		return fmt.Sprintf("debe tener al menos %d caracteres", f.minLen)
	case f.maxLen >= 0 && js.Len16(s) > f.maxLen:
		return fmt.Sprintf("debe tener como máximo %d caracteres", f.maxLen)
	case f.noVacio && !js.HasNonSpace(s):
		return "no puede estar vacío"
	case f.pattern != nil && !f.pattern.MatchString(s):
		if f.patternMsg != "" {
			return f.patternMsg
		}
		return "formato inválido (" + f.patternSrc + ")"
	case strings.ContainsFunc(s, invalidXMLChar):
		return "tiene caracteres de control que XML no admite"
	case !utf8.ValidString(s):
		// Un surrogate suelto de JavaScript llega a Go como UTF-8 inválido.
		return "tiene un surrogate UTF-16 sin su par (no es texto válido)"
	}
	return ""
}

// invalidXMLChar: caracteres que XML 1.0 no admite (controles salvo tab, LF y
// CR, y U+FFFE/U+FFFF).
func invalidXMLChar(r rune) bool {
	return (r < 0x20 && r != '\t' && r != '\n' && r != '\r') || r == 0xFFFE || r == 0xFFFF
}

func checkRange(n float64, f *field) string {
	if f.min != nil {
		if f.minEx && n <= *f.min {
			return "debe ser mayor a " + js.FormatNumber(*f.min)
		}
		if !f.minEx && n < *f.min {
			return "debe ser mayor o igual a " + js.FormatNumber(*f.min)
		}
	}
	if f.max != nil && n > *f.max {
		return "debe ser menor o igual a " + js.FormatNumber(*f.max)
	}
	return ""
}

// fechaOf lee la fecha de un campo string (AAAAMMDD o AAAA-MM-DD),
// common.Fecha o time.Time (el día en Argentina).
func fechaOf(v reflect.Value) (common.Fecha, bool) {
	switch x := iface(v).(type) {
	case common.Fecha:
		return x, !x.IsZero()
	case time.Time:
		if x.IsZero() {
			return common.Fecha{}, false
		}
		return common.FechaDe(x), true
	}
	f, err := common.ParseFecha(v.String())
	return f, err == nil
}

// validDateTime dice si s es un xsd:dateTime que acepta el SDK de TypeScript:
// el formato con segundos, lo que acepta Date.parse de V8 y una fecha que
// existe.
func validDateTime(s string) bool {
	m := dateTimeRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	n := func(i int) int { x, _ := strconv.Atoi(m[i]); return x }
	h, mi, sec := n(4), n(5), n(6)
	if mi > 59 || sec > 59 || h > 24 || (h == 24 && (mi != 0 || sec != 0 || strings.Trim(m[7], "0") != "")) {
		return false
	}
	if m[9] != "" && (n(9) > 23 || n(10) > 59) {
		return false
	}
	_, err := common.ParseFecha(s[:10])
	return err == nil
}
