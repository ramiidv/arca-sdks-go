package schema

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/js"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// zonaRE es un xsd:date con la zona horaria, que es opcional.
var zonaRE = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:Z|[+-]\d{2}:\d{2})$`)

// DecodeOptions configura [Decode].
type DecodeOptions struct {
	// Emision indica que la respuesta es de una operación de emisión: el error
	// por defecto lleva Uncertain en true (ARCA respondió pero no se puede
	// confirmar el resultado).
	Emision bool
	// Error, si no es nil, crea el error ante una respuesta inválida en lugar
	// del [*common.ResponseError] por defecto.
	Error func(message string) error
	// OmitEmptyLists deja en nil las listas que no vinieron. Si es false, se
	// devuelven como slices vacíos.
	OmitEmptyLists bool
	// ParseNumbers indica que el texto se lee como lo leía el SDK de
	// TypeScript con parseNumbers (los servicios que todavía lo usan).
	ParseNumbers bool
	// Tolerant omite lo que no es imprescindible y vino mal, en lugar de
	// rechazar toda la respuesta: un campo opcional inválido queda sin valor, un
	// objeto opcional al que le falta un elemento req se omite entero y los
	// ítems inválidos de una lista se descartan. Sirve para las emisiones, donde
	// la operación ya está hecha.
	Tolerant bool
}

// Decode lee una respuesta según las etiquetas de dst, un puntero a struct.
// path es el nombre del nodo en los mensajes de error. Los elementos que no
// están en el struct se ignoran; un elemento xsi:nil cuenta como ausente; un
// objeto opcional vacío (<x/>) se saltea.
//
// Si falta (o viene vacío) un elemento obligatorio (opción req), o un valor
// no tiene el tipo del campo, devuelve un [*common.ResponseError] (o el de
// opts.Error): "Respuesta inválida: ...".
func Decode(node *xmlutil.Element, dst any, path string, opts DecodeOptions) error {
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("schema: Decode necesita un puntero a struct, no %T", dst)
	}
	s, err := specOf(rv.Elem().Type())
	if err != nil {
		return err
	}
	d := decoder{opts: opts}
	out := reflect.New(s.typ).Elem()
	if _, err := d.node(node, s, path, out); err != nil {
		return err
	}
	rv.Elem().Set(out)
	return nil
}

type decoder struct {
	opts DecodeOptions
}

func (d *decoder) fail(format string, args ...any) error {
	msg := "Respuesta inválida: " + fmt.Sprintf(format, args...)
	if d.opts.Error != nil {
		return d.opts.Error(msg)
	}
	return &common.ResponseError{Message: msg, Uncertain: d.opts.Emision}
}

// Resultado de decodificar un valor, como lo ve el SDK de TypeScript.
type state int

const (
	undefined state = iota // no se asigna
	emptyText              // string vacío: se asigna, pero cuenta como vacío
	set
)

// node decodifica los campos de s desde el elemento y devuelve qué campos
// quedaron con valor (para un choice).
func (d *decoder) node(el *xmlutil.Element, s *spec, path string, out reflect.Value) ([]bool, error) {
	if el == nil || el.IsNil() {
		el = &xmlutil.Element{}
	}
	if len(el.Attrs) == 0 && len(el.Children) == 0 && el.HasText() {
		return nil, d.fail("%s no es un elemento complejo", path)
	}
	present := make([]bool, len(s.fields))
	for i, f := range s.fields {
		fv := out.FieldByIndex(f.index)
		ok, err := d.field(el, f, path+"."+f.api, fv)
		if err != nil {
			if !d.opts.Tolerant || f.req {
				return nil, err
			}
			fv.SetZero()
			continue
		}
		present[i] = ok
	}
	return present, nil
}

// field decodifica un campo de el en fv y dice si quedó con valor.
func (d *decoder) field(el *xmlutil.Element, f *field, path string, fv reflect.Value) (bool, error) {
	matches := el.All(f.xmlName)
	if f.list {
		return d.list(matches, f, path, fv)
	}
	if len(matches) == 0 || (len(matches) == 1 && matches[0].IsNil()) {
		if f.req {
			return false, d.fail("falta %s", path)
		}
		return false, nil
	}
	if len(matches) > 1 {
		return false, d.fail("%s aparece más de una vez", path)
	}
	item := matches[0]
	// Un choice presente pero vacío no trae ninguna opción: lo rechaza value.
	if f.kind == kObj && !f.choice && item.IsEmpty() && !f.req {
		return false, nil
	}
	st, err := d.value(item, f, path, fv)
	if err != nil {
		return false, err
	}
	if f.req && (st == undefined || st == emptyText) {
		return false, d.fail("%s vacío", path)
	}
	return st == set, nil
}

func (d *decoder) list(matches []*xmlutil.Element, f *field, path string, fv reflect.Value) (bool, error) {
	items, ok := d.listItems(matches, f)
	if !ok {
		if f.req {
			return false, d.fail("falta %s", path)
		}
		if d.opts.OmitEmptyLists {
			return false, nil
		}
	}
	sl := reflect.MakeSlice(sliceType(fv), 0, len(items))
	for j, item := range items {
		ev := reflect.New(sl.Type().Elem()).Elem()
		if _, err := d.value(item, f, fmt.Sprintf("%s[%d]", path, j), ev); err != nil {
			if d.opts.Tolerant {
				continue
			}
			return false, err
		}
		sl = reflect.Append(sl, ev)
	}
	setValue(fv, sl)
	return true, nil
}

// listItems devuelve los ítems de una lista; ok es false si la lista no vino.
func (d *decoder) listItems(matches []*xmlutil.Element, f *field) ([]*xmlutil.Element, bool) {
	if len(matches) == 0 {
		return nil, false
	}
	items := matches
	if f.wrap != "" {
		// Un contenedor nil, vacío, con texto o repetido es una lista vacía.
		if len(matches) > 1 || matches[0].IsNil() || !matches[0].IsObject() {
			return nil, true
		}
		items = matches[0].All(f.wrap)
	}
	return slices.DeleteFunc(slices.Clone(items), (*xmlutil.Element).IsNil), true
}

func sliceType(fv reflect.Value) reflect.Type {
	t := fv.Type()
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// setValue asigna v a fv; si fv es un puntero, a un valor nuevo.
func setValue(fv, v reflect.Value) {
	if fv.Kind() == reflect.Pointer && v.Type() != fv.Type() {
		p := reflect.New(fv.Type().Elem())
		p.Elem().Set(v)
		fv.Set(p)
		return
	}
	fv.Set(v)
}

// value decodifica el elemento en fv (el campo o un ítem de una lista).
func (d *decoder) value(el *xmlutil.Element, f *field, path string, fv reflect.Value) (state, error) {
	target := reflect.New(f.typ).Elem()
	var st state
	if f.kind == kObj {
		present, err := d.node(el, f.sub, path, target)
		if err != nil {
			return undefined, err
		}
		if f.choice && !slices.Contains(present, true) {
			names := make([]string, len(f.sub.fields))
			for i, o := range f.sub.fields {
				names[i] = o.api
			}
			return undefined, d.fail("falta %s.%s", path, strings.Join(names, "|"))
		}
		st = set
	} else {
		var err error
		if st, err = d.scalar(el, f, path, target); err != nil {
			return undefined, err
		}
	}
	// Un string vacío se asigna (como en TS); en otro tipo queda el valor cero.
	if st == set || (st == emptyText && f.typ.Kind() == reflect.String) {
		setValue(fv, target)
	}
	return st, nil
}

func (d *decoder) scalar(el *xmlutil.Element, f *field, path string, out reflect.Value) (state, error) {
	if len(el.Children) > 0 && !el.HasText() {
		return undefined, d.fail("%s no es un valor simple", path)
	}
	text := el.ScalarText(d.opts.ParseNumbers)
	str := func() (state, error) {
		if text == "" {
			return emptyText, nil
		}
		out.SetString(text)
		return set, nil
	}
	switch f.kind {
	case kStr:
		if f.values != nil && text != "" && !slices.Contains(f.values, text) {
			return undefined, d.fail("%s tiene un valor inesperado (%s)", path, text)
		}
		return str()
	case kID, kBase64:
		return str()
	case kDate, kDate8:
		if f.typ.Kind() == reflect.String || text == "" {
			return str()
		}
		fecha, err := common.ParseFecha(zonaRE.ReplaceAllString(text, "$1"))
		if err != nil {
			return undefined, d.fail("%s no es una fecha (%s)", path, text)
		}
		if f.typ == timeType {
			out.Set(reflect.ValueOf(fecha.Time()))
		} else {
			out.Set(reflect.ValueOf(fecha))
		}
		return set, nil
	case kDateTime:
		if f.typ.Kind() == reflect.String || text == "" {
			return str()
		}
		t, ok := parseDateTime(text)
		if !ok {
			return undefined, d.fail("%s no es una fecha/hora (%s)", path, text)
		}
		if f.typ == fechaType {
			out.Set(reflect.ValueOf(common.FechaDe(t)))
		} else {
			out.Set(reflect.ValueOf(t))
		}
		return set, nil
	case kCUIT, kInt, kDec, kDouble:
		if text == "" {
			return undefined, nil
		}
		if f.kind == kCUIT && f.typ.Kind() == reflect.String {
			out.SetString(text)
			return set, nil
		}
		n := js.Number(text)
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return undefined, d.fail("%s no es numérico (%s)", path, text)
		}
		if out.Kind() == reflect.Float64 {
			out.SetFloat(n)
			return set, nil
		}
		if n != math.Trunc(n) {
			return undefined, d.fail("%s no es entero (%s)", path, text)
		}
		if !setInt(out, n) {
			return undefined, d.fail("%s está fuera de rango (%s)", path, text)
		}
		return set, nil
	case kBool, kSiNo:
		if text == "" {
			return undefined, nil
		}
		yes, no := "true", "false"
		if f.kind == kSiNo {
			yes, no = "S", "N"
		}
		switch {
		case text == yes || (f.kind == kBool && text == "1"):
			out.SetBool(true)
		case text == no || (f.kind == kBool && text == "0"):
			out.SetBool(false)
		default:
			return undefined, d.fail("%s no es %s/%s (%s)", path, yes, no, text)
		}
		return set, nil
	case kCustom:
		dec, ok := out.Addr().Interface().(Decoder)
		if !ok {
			if out.Kind() == reflect.String {
				return str()
			}
			return undefined, fmt.Errorf("schema: %s: %s no implementa DecodeArca", path, f.typ)
		}
		if text == "" && f.req {
			return emptyText, nil
		}
		if err := dec.DecodeArca(text); err != nil {
			return undefined, d.fail("%s: %s", path, err.Error())
		}
		return set, nil
	}
	return undefined, nil
}

// setInt guarda el entero n en out; false si no entra en su tipo.
func setInt(out reflect.Value, n float64) bool {
	if out.CanInt() {
		if n < -(1<<63) || n >= 1<<63 || out.OverflowInt(int64(n)) {
			return false
		}
		out.SetInt(int64(n))
		return true
	}
	if n < 0 || n >= 1<<64 || out.OverflowUint(uint64(n)) {
		return false
	}
	out.SetUint(uint64(n))
	return true
}

// parseDateTime lee un xsd:dateTime; sin zona horaria, es hora de Argentina.
func parseDateTime(s string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	t, err := time.ParseInLocation("2006-01-02T15:04:05.999999999", s, common.UbicacionAR())
	return t, err == nil
}
