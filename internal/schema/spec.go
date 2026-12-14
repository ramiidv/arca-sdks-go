package schema

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Encoder lo implementa un campo con un escalar propio (custom en TS):
// devuelve el texto a enviar, o un error cuyo mensaje es el motivo.
type Encoder interface {
	EncodeArca() (string, error)
}

// Decoder lo implementa (con receptor puntero) un campo con un escalar
// propio para leerlo de la respuesta. El mensaje del error es el motivo.
type Decoder interface {
	DecodeArca(text string) error
}

type kind int

const (
	kStr kind = iota
	kInt
	kID
	kDec
	kBool
	kSiNo
	kDouble
	kCUIT
	kDate
	kDate8
	kDateTime
	kBase64
	kCustom
	kObj
)

var (
	fechaType   = reflect.TypeFor[common.Fecha]()
	timeType    = reflect.TypeFor[time.Time]()
	encoderType = reflect.TypeFor[Encoder]()
	decoderType = reflect.TypeFor[Decoder]()
)

// field es la regla de un campo del struct, armada de sus etiquetas.
type field struct {
	index    []int  // camino del campo, para reflect.Value.FieldByIndex
	api      string // nombre en los errores (el de la API de TS)
	xmlName  string // elemento (el contenedor, si hay wrap)
	wrap     string // nombre de cada ítem dentro del contenedor
	kind     kind
	typ      reflect.Type // tipo del valor (sin puntero; el del ítem en una lista)
	opt, req bool
	list     bool
	minItems int
	maxItems int // -1: sin tope

	minLen, maxLen int // -1: sin límite
	values         []string
	pattern        *regexp.Regexp
	patternSrc     string
	patternMsg     string // msg=: reemplaza "formato inválido (...)"
	noVacio        bool

	min, max *float64
	minEx    bool
	digits   int
	millis   bool
	sinZona  bool // fechaHora sin zona horaria

	choice bool
	sub    *spec // struct anidado
}

type spec struct {
	typ    reflect.Type
	fields []*field
}

var cache sync.Map // reflect.Type → *spec o error

// specOf devuelve las reglas del struct t, armadas una sola vez.
func specOf(t reflect.Type) (*spec, error) {
	if v, ok := cache.Load(t); ok {
		if err, isErr := v.(error); isErr {
			return nil, err
		}
		return v.(*spec), nil
	}
	s, err := buildSpec(t, map[reflect.Type]*spec{})
	if err != nil {
		cache.Store(t, err)
		return nil, err
	}
	cache.Store(t, s)
	return s, nil
}

func buildSpec(t reflect.Type, seen map[reflect.Type]*spec) (*spec, error) {
	if s, ok := seen[t]; ok {
		return s, nil
	}
	s := &spec{typ: t}
	seen[t] = s
	if err := s.addFields(t, nil, seen); err != nil {
		return nil, err
	}
	return s, nil
}

// addFields suma a s los campos de t, que está en el camino index. Los de un
// struct embebido van en su lugar, como si fueran de t.
func (s *spec) addFields(t reflect.Type, index []int, seen map[reflect.Type]*spec) error {
	for i := range t.NumField() {
		sf := t.Field(i)
		path := append(slices.Clone(index), i)
		if sf.Tag.Get("xml") == "-" {
			continue
		}
		if sf.Anonymous && sf.Tag == "" && sf.Type.Kind() == reflect.Struct {
			if err := s.addFields(sf.Type, path, seen); err != nil {
				return err
			}
			continue
		}
		if !sf.IsExported() {
			continue
		}
		f, err := buildField(sf, path, seen)
		if err != nil {
			return fmt.Errorf("schema: %s.%s: %w", t.Name(), sf.Name, err)
		}
		s.fields = append(s.fields, f)
	}
	return nil
}

func buildField(sf reflect.StructField, index []int, seen map[reflect.Type]*spec) (*field, error) {
	f := &field{index: index, minLen: -1, maxLen: -1, maxItems: -1}
	name, _, _ := strings.Cut(sf.Tag.Get("xml"), ",")
	if name == "" {
		name = sf.Name
	}
	f.xmlName, f.wrap, _ = strings.Cut(name, ">")
	f.api = f.xmlName

	t := sf.Type
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() == reflect.Slice && t.Elem().Kind() != reflect.Uint8 {
		f.list = true
		f.minItems = 1
		t = t.Elem()
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
	}
	if f.wrap != "" && !f.list {
		return nil, fmt.Errorf("%q: un contenedor (a>b) tiene que ser una lista", name)
	}
	f.typ = t

	opts, err := splitTag(sf.Tag.Get("arca"))
	if err != nil {
		return nil, err
	}
	explicit := false
	for _, opt := range opts {
		key, val, hasVal := strings.Cut(opt, "=")
		val = unquote(val)
		switch key {
		case "str":
			f.kind, explicit = kStr, true
		case "int":
			f.kind, explicit = kInt, true
		case "id":
			f.kind, explicit = kID, true
		case "dec":
			f.kind, explicit = kDec, true
			f.digits, err = strconv.Atoi(val)
		case "bool":
			f.kind, explicit = kBool, true
		case "siNo":
			f.kind, explicit = kSiNo, true
		case "double":
			f.kind, explicit = kDouble, true
		case "cuit":
			f.kind, explicit = kCUIT, true
		case "fecha":
			f.kind, explicit = kDate, true
		case "fecha8":
			f.kind, explicit = kDate8, true
		case "fechaHora":
			f.kind, explicit = kDateTime, true
		case "sinZona":
			f.kind, explicit, f.sinZona = kDateTime, true, true
		case "base64":
			f.kind, explicit = kBase64, true
		case "choice":
			f.choice = true
		case "opt":
			f.opt = true
		case "req":
			f.req = true
		case "minEx":
			f.minEx = true
		case "millis":
			f.millis = true
		case "noVacio":
			f.noVacio = true
		case "api":
			f.api = val
		case "min", "max":
			var n float64
			n, err = strconv.ParseFloat(val, 64)
			if key == "min" {
				f.min = &n
			} else {
				f.max = &n
			}
		case "minLen":
			f.minLen, err = strconv.Atoi(val)
		case "maxLen":
			f.maxLen, err = strconv.Atoi(val)
		case "values":
			f.values = strings.Split(val, "|")
		case "pattern":
			f.patternSrc = val
			f.pattern, err = regexp.Compile(val)
		case "msg":
			f.patternMsg = val
		case "minItems":
			f.minItems, err = strconv.Atoi(val)
		case "maxItems":
			f.maxItems, err = strconv.Atoi(val)
		default:
			return nil, fmt.Errorf("opción desconocida %q", key)
		}
		if err != nil || (hasVal && val == "") {
			return nil, fmt.Errorf("opción %q inválida", opt)
		}
	}

	isCustom := t.Implements(encoderType) || reflect.PointerTo(t).Implements(encoderType) ||
		reflect.PointerTo(t).Implements(decoderType)
	if !explicit {
		switch {
		case isCustom:
			f.kind = kCustom
		case t == timeType:
			f.kind = kDateTime
		case t == fechaType:
			return nil, fmt.Errorf("common.Fecha necesita fecha, fecha8 o fechaHora")
		case t.Kind() == reflect.String:
			f.kind = kStr
		case t.Kind() == reflect.Bool:
			f.kind = kBool
		case isInt(t):
			f.kind = kInt
		case t.Kind() == reflect.Float64:
			return nil, fmt.Errorf("float64 necesita dec=N o double")
		case t.Kind() == reflect.Struct:
			f.kind = kObj
		default:
			return nil, fmt.Errorf("tipo %s no admitido", t)
		}
	}
	if err := checkType(f, t); err != nil {
		return nil, err
	}
	if f.kind == kObj {
		sub, err := buildSpec(t, seen)
		if err != nil {
			return nil, err
		}
		f.sub = sub
		if f.choice {
			// Las opciones de un choice son opcionales.
			for _, o := range sub.fields {
				if !o.opt && !o.list {
					return nil, fmt.Errorf("la opción %s de un choice tiene que ser opt", o.api)
				}
			}
		}
	}
	return f, nil
}

func isInt(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	}
	return false
}

// checkType controla que el tipo Go sirva para el tipo del schema.
func checkType(f *field, t reflect.Type) error {
	str := t.Kind() == reflect.String
	ok := false
	switch f.kind {
	case kStr, kBase64:
		ok = str
	case kInt:
		ok = isInt(t)
	case kID:
		ok = str
	case kDec, kDouble:
		ok = t.Kind() == reflect.Float64
	case kBool, kSiNo:
		ok = t.Kind() == reflect.Bool
	case kCUIT:
		ok = str || t.Kind() == reflect.Int64
	case kDate, kDate8:
		ok = str || t == fechaType || t == timeType
	case kDateTime:
		ok = str || t == timeType || t == fechaType
	case kCustom:
		ok = true
	case kObj:
		ok = t.Kind() == reflect.Struct
	}
	if !ok {
		return fmt.Errorf("el tipo %s no sirve para este campo", t)
	}
	if (f.patternMsg != "" && f.pattern == nil) || ((f.pattern != nil || f.noVacio) && f.kind != kStr) {
		return fmt.Errorf("pattern, msg y noVacio van solo en un string")
	}
	if f.millis && f.kind != kDateTime {
		return fmt.Errorf("millis va solo en una fechaHora")
	}
	if f.choice && f.kind != kObj {
		return fmt.Errorf("choice solo va en un struct")
	}
	return nil
}

// splitTag separa las opciones de la etiqueta arca por comas. Un valor entre
// comillas simples puede tener comas (” es una comilla):
// pattern='^\d{1,3}$',msg='letras, números y guiones'.
func splitTag(tag string) ([]string, error) {
	var opts []string
	var cur strings.Builder
	quoted := false
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		switch {
		case c == '\'' && quoted && i+1 < len(tag) && tag[i+1] == '\'':
			cur.WriteString("''")
			i++
		case c == '\'':
			quoted = !quoted
			cur.WriteByte(c)
		case c == ',' && !quoted:
			if cur.Len() > 0 {
				opts = append(opts, cur.String())
			}
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if quoted {
		return nil, fmt.Errorf("comilla sin cerrar en la etiqueta arca")
	}
	if cur.Len() > 0 {
		opts = append(opts, cur.String())
	}
	return opts, nil
}

// unquote quita las comillas simples de un valor de la etiqueta.
func unquote(v string) string {
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	return v
}
