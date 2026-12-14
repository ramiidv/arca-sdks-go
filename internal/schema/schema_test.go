package schema

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// render muestra los elementos como a(1) b{c(x)}: nombre, texto entre
// paréntesis o hijos entre llaves.
func render(els []*xmlutil.Element) string {
	parts := make([]string, len(els))
	for i, e := range els {
		if len(e.Children) > 0 {
			parts[i] = e.Name + "{" + render(e.Children) + "}"
		} else {
			parts[i] = e.Name + "(" + e.Text() + ")"
		}
	}
	return strings.Join(parts, " ")
}

func encode(t *testing.T, v any) string {
	t.Helper()
	els, err := Encode(v, "t", nil)
	if err != nil {
		t.Fatalf("Encode(%+v): %v", v, err)
	}
	return render(els)
}

// encodeErrors devuelve los mensajes de los errores de validación (nil si no hay).
func encodeErrors(t *testing.T, v any) []string {
	t.Helper()
	_, err := Encode(v, "test", nil)
	if err == nil {
		return nil
	}
	var ve *common.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error de otro tipo: %T %v", err, err)
	}
	if !errors.Is(err, common.ErrValidation) {
		t.Fatal("no es ErrValidation")
	}
	msgs := make([]string, len(ve.Details))
	for i, d := range ve.Details {
		msgs[i] = d.Message
	}
	return msgs
}

func wantErrors(t *testing.T, v any, want ...string) {
	t.Helper()
	got := encodeErrors(t, v)
	if !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
		t.Errorf("errores de %+v:\n got  %q\n want %q", v, got, want)
	}
}

func wantInvalid(t *testing.T, v any) {
	t.Helper()
	if len(encodeErrors(t, v)) == 0 {
		t.Errorf("%+v tendría que ser inválido", v)
	}
}

func parse(t *testing.T, xml string) *xmlutil.Element {
	t.Helper()
	doc, err := xmlutil.Parse(xml, xmlutil.ParseOptions{StripPrefixes: true})
	if err != nil {
		t.Fatal(err)
	}
	return doc.Children[0]
}

func decode[T any](t *testing.T, xml string, opts DecodeOptions) (T, error) {
	t.Helper()
	var out T
	err := Decode(parse(t, xml), &out, "r", opts)
	return out, err
}

func mustDecode[T any](t *testing.T, xml string) T {
	t.Helper()
	out, err := decode[T](t, xml, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode(%s): %v", xml, err)
	}
	return out
}

func wantDecodeError[T any](t *testing.T, xml, want string) {
	t.Helper()
	_, err := decode[T](t, xml, DecodeOptions{})
	if err == nil {
		t.Fatalf("Decode(%s) tendría que fallar con %q", xml, want)
	}
	if !errors.Is(err, common.ErrResponse) {
		t.Errorf("Decode(%s): %T no es ErrResponse", xml, err)
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("Decode(%s) = %q, quería %q", xml, err, want)
	}
}

func ptr[T any](v T) *T { return &v }

// --- encode ---

func TestEncodeDecimales(t *testing.T) {
	type S struct {
		A float64  `xml:"a" arca:"dec=2,min=0"`
		B *float64 `xml:"b" arca:"dec=3,min=0"`
	}
	if got := encode(t, S{A: 1.015, B: ptr(2.0)}); got != "a(1.02) b(2.000)" {
		t.Error(got)
	}
	for _, bad := range []float64{math.NaN(), math.Inf(1), -1} {
		wantInvalid(t, S{A: bad})
	}
	type R struct {
		A float64 `xml:"a" arca:"dec=2"`
		B float64 `xml:"b" arca:"dec=2"`
	}
	// Mitad al par (Round Half Even, el método de los manuales de ARCA).
	if got := encode(t, R{A: 8.565, B: 1.005}); got != "a(8.56) b(1.00)" {
		t.Error(got)
	}
	if got := encode(t, R{A: 8.575, B: -0.001}); got != "a(8.58) b(0.00)" {
		t.Error(got)
	}
}

func TestEncodeEnteros(t *testing.T) {
	type S struct {
		A int `xml:"a" arca:"min=0,max=9,minEx"`
	}
	wantErrors(t, S{A: 0}, "a: debe ser mayor a 0")
	wantErrors(t, S{A: 10}, "a: debe ser menor o igual a 9")
	if got := encode(t, S{A: 1}); got != "a(1)" {
		t.Error(got)
	}
	type G struct {
		A int64  `xml:"a"`
		B uint64 `xml:"b"`
	}
	wantErrors(t, G{A: 1 << 53, B: 1}, "a: debe ser un número entero")
	wantErrors(t, G{A: -(1 << 53), B: 1 << 60}, "a: debe ser un número entero", "b: debe ser un número entero")
	if got := encode(t, G{A: 1<<53 - 1}); got != "a(9007199254740991) b(0)" {
		t.Error(got)
	}
}

func TestEncodeID(t *testing.T) {
	type S struct {
		A string `xml:"a" arca:"id"`
	}
	if got := encode(t, S{A: "010100012345"}); got != "a(010100012345)" {
		t.Error(got)
	}
	for _, bad := range []string{"12A", "", "000", "1234567890123456789", " 12"} {
		wantErrors(t, S{A: bad}, "a: debe ser un número positivo (string o number)")
	}
}

func TestEncodeOrdenDelSchema(t *testing.T) {
	type S struct {
		A int    `xml:"a"`
		B string `xml:"b"`
	}
	if got := encode(t, &S{B: "x", A: 1}); got != "a(1) b(x)" {
		t.Error(got)
	}
}

func TestEncodeStrings(t *testing.T) {
	type S struct {
		A string  `xml:"a" arca:"pattern=^\\d{4}$"`
		B *string `xml:"b" arca:"opt,values=S|N"`
		C *string `xml:"c" arca:"opt,maxLen=2"`
	}
	if got := encode(t, S{A: "0012"}); got != "a(0012)" {
		t.Error(got)
	}
	wantErrors(t, S{A: "12"}, `a: formato inválido (^\d{4}$)`)
	wantErrors(t, S{A: "0012", B: ptr("X")}, "b: valores permitidos: S, N")
	wantErrors(t, S{A: "0012", C: ptr("abc")}, "c: debe tener como máximo 2 caracteres")
	// El largo es en unidades UTF-16, como en JavaScript.
	if got := encode(t, S{A: "0012", C: ptr("ñ")}); got != "a(0012) c(ñ)" {
		t.Error(got)
	}
	wantErrors(t, S{A: "0012", C: ptr("a😀")}, "c: debe tener como máximo 2 caracteres")
}

func TestEncodePatternConMensaje(t *testing.T) {
	type S struct {
		Nombre string `xml:"nombre" arca:"pattern='^[\\w, ]+$',msg='letras, números, comas y espacios'"`
		Vacio  string `xml:"vacio" arca:"noVacio"`
	}
	wantErrors(t, S{Nombre: "a-b", Vacio: "x"}, "nombre: letras, números, comas y espacios")
	if got := encode(t, S{Nombre: "a, b", Vacio: "x"}); got != "nombre(a, b) vacio(x)" {
		t.Error(got)
	}
	_, err := Encode(S{Nombre: "x", Vacio: " "}, "t", nil)
	if err == nil || err.Error() != "Validación de t fallida: vacio: no puede estar vacío" {
		t.Error(err)
	}
}

func TestEncodeNoVacio(t *testing.T) {
	type S struct {
		A string `xml:"a" arca:"noVacio"`
		B string `xml:"b" arca:"noVacio,maxLen=3"`
		C string `xml:"c" arca:"noVacio,minLen=2"`
	}
	wantErrors(t, S{A: "x", B: "abc", C: "ab"})
	wantErrors(t, S{A: "", B: "   ", C: "a"},
		"a: no puede estar vacío", "b: no puede estar vacío", "c: debe tener al menos 2 caracteres")
	wantErrors(t, S{A: "x", B: "abcd", C: "ab"}, "b: debe tener como máximo 3 caracteres")
	// Los espacios de JavaScript (NBSP, U+3000) cuentan como vacío.
	wantErrors(t, S{A: "\u00a0\u3000", B: "x", C: "ab"}, "a: no puede estar vacío")
}

func TestEncodeCUIT(t *testing.T) {
	type S struct {
		A string `xml:"a" arca:"cuit"`
		B int64  `xml:"b" arca:"cuit"`
	}
	if got := encode(t, S{A: "20-12345678-6", B: 20123456786}); got != "a(20123456786) b(20123456786)" {
		t.Error(got)
	}
	wantErrors(t, S{A: "20123456789", B: 20123456786},
		"a: Dígito verificador incorrecto (esperado: 6, recibido: 9)")
	wantErrors(t, S{A: "20123456786", B: 123}, "b: El CUIT debe tener 11 dígitos numéricos")
}

func TestEncodeFechas(t *testing.T) {
	type S struct {
		A string       `xml:"a" arca:"fecha"`
		B string       `xml:"b" arca:"fecha8"`
		C common.Fecha `xml:"c" arca:"fecha8"`
		D time.Time    `xml:"d" arca:"fecha"`
	}
	c, _ := common.NewFecha(2026, 1, 2)
	d := time.Date(2026, 1, 1, 2, 59, 59, 0, time.UTC) // 31/12 en Argentina
	if got := encode(t, S{A: "20261101", B: "2026-11-01", C: c, D: d}); got != "a(2026-11-01) b(20261101) c(20260102) d(2025-12-31)" {
		t.Error(got)
	}
	wantErrors(t, S{A: "20261332", B: "20260230", C: c, D: d},
		"a: fecha inválida (Date, AAAAMMDD o AAAA-MM-DD)", "b: fecha inválida (Date, AAAAMMDD o AAAA-MM-DD)")
	wantErrors(t, S{A: "20261101", B: "20261101"},
		"c: fecha inválida (Date, AAAAMMDD o AAAA-MM-DD)", "d: fecha inválida (Date, AAAAMMDD o AAAA-MM-DD)")
}

func TestEncodeFechaHora(t *testing.T) {
	type S struct {
		D string `xml:"d" arca:"fechaHora"`
	}
	type T struct {
		D time.Time `xml:"d"`
	}
	const msg = "d: fecha/hora inválida (Date o ISO-8601, ej: 2026-11-01T08:30:00-03:00)"
	wantErrors(t, T{}, "d: fecha/hora inválida")
	if got := encode(t, T{D: time.Date(2026, 1, 1, 2, 15, 30, 0, time.UTC)}); got != "d(2025-12-31T23:15:30-03:00)" {
		t.Error(got)
	}
	type M struct {
		D time.Time    `xml:"d" arca:"fechaHora,millis"`
		E common.Fecha `xml:"e" arca:"fechaHora,millis"`
		F common.Fecha `xml:"f" arca:"fechaHora"`
	}
	dia, _ := common.NewFecha(2026, 1, 2)
	m := M{D: time.Date(2026, 1, 1, 2, 15, 30, 45_000_000, time.UTC), E: dia, F: dia}
	if got := encode(t, m); got != "d(2025-12-31T23:15:30.045-03:00) e(2026-01-02T00:00:00.000-03:00) f(2026-01-02T00:00:00-03:00)" {
		t.Error(got)
	}
	m.E = common.Fecha{}
	wantErrors(t, m, "e: fecha inválida (Date, AAAAMMDD o AAAA-MM-DD)")
	type L struct {
		D time.Time `xml:"d" arca:"sinZona,opt"`
	}
	if got := encode(t, L{D: time.Date(2026, 1, 1, 2, 15, 30, 0, time.UTC)}); got != "d(2025-12-31T23:15:30)" {
		t.Error(got)
	}
	// Sin zona horaria se envía tal cual.
	for _, ok := range []string{"2026-11-01T10:00:00", "2028-02-29T10:00:00-03:00", "2026-11-01T24:00:00.000Z",
		"2026-11-01T10:00:00.123456789+23:59"} {
		if got := encode(t, S{D: ok}); got != "d("+ok+")" {
			t.Error(got)
		}
	}
	for _, bad := range []string{"2026-13-01T10:00:00-03:00", "01/11/2026 10:00", "2026-11-01T08:30",
		"2026-11-01T08:30-03:00", "2026-02-30T00:00:00", "2026-02-29T10:00:00-03:00", "2026-04-31T00:00:00Z",
		"2026-11-01T24:00:01", "2026-11-01T24:00:00.1", "2026-11-01T10:60:00", "2026-11-01T10:00:60",
		"2026-11-01T25:00:00", "2026-11-01T10:00:00+24:00", "2026-11-01T10:00:00+10:60", "2026-11-01T10:00:00.Z",
		"0000-01-01T00:00:00",
		"2026-00-01T10:00:00", "2026-11-00T10:00:00", "2026-11-01t10:00:00"} {
		wantErrors(t, S{D: bad}, msg)
	}
}

func TestEncodeListas(t *testing.T) {
	type L struct {
		A []string `xml:"a"`
	}
	wantErrors(t, L{A: []string{}}, "a debe tener al menos 1 elemento(s)")
	wantErrors(t, L{}, "a es requerido")
	type O struct {
		A []string `xml:"a" arca:"opt,minItems=0"`
	}
	if got := encode(t, O{A: []string{}}); got != "" {
		t.Error(got)
	}
	type W struct {
		A []string `xml:"a>item" arca:"maxItems=2"`
	}
	if got := encode(t, W{A: []string{"x", "y"}}); got != "a{item(x) item(y)}" {
		t.Error(got)
	}
	wantErrors(t, W{A: []string{"a", "b", "c"}}, "a debe tener como máximo 2 elemento(s)")
	type M struct {
		L []int `xml:"l" arca:"opt,maxItems=1"`
	}
	wantErrors(t, M{L: []int{1, 2}}, "l debe tener como máximo 1 elemento(s)")
	wantErrors(t, M{})
	type N struct {
		L []int `xml:"l"`
	}
	if got := encode(t, N{L: []int{1, 2, 3}}); got != "l(1) l(2) l(3)" {
		t.Error(got)
	}
	type P struct {
		L []*string `xml:"l"`
	}
	wantErrors(t, P{L: []*string{ptr("x"), nil}}, "l[1]: debe ser un string")
}

func TestEncodeTodosLosErrores(t *testing.T) {
	type X struct {
		A int     `xml:"a" arca:"min=1"`
		B *string `xml:"b"`
	}
	type S struct {
		X *X   `xml:"x"`
		Y []*X `xml:"y" arca:"opt"`
	}
	_, err := Encode(S{X: &X{}, Y: []*X{nil}}, "t", nil)
	var ve *common.ValidationError
	if !errors.As(err, &ve) {
		t.Fatal(err)
	}
	var fields []string
	for _, d := range ve.Details {
		fields = append(fields, d.Field)
	}
	if want := []string{"x.a", "x.b", "y[0]"}; !reflect.DeepEqual(fields, want) {
		t.Errorf("campos %q, quería %q", fields, want)
	}
	if ve.Field != "x.a" || !strings.HasPrefix(ve.Message, "Validación de t fallida: x.a: debe ser mayor o igual a 1; x.b es requerido; y[0] debe ser un objeto") {
		t.Error(ve.Field, ve.Message)
	}
}

func TestEncodeRaizInvalida(t *testing.T) {
	type S struct {
		A string `xml:"a"`
	}
	wantErrors(t, (*S)(nil), "el request debe ser un objeto")
	wantErrors(t, nil, "el request debe ser un objeto")
	if _, err := Encode("hola", "t", nil); err == nil || errors.Is(err, common.ErrValidation) {
		t.Error("un tipo que no es struct es un error de programación", err)
	}
}

func TestEncodeBoolYSiNo(t *testing.T) {
	type S struct {
		A bool `xml:"a" arca:"siNo"`
		B bool `xml:"b" arca:"siNo"`
		C bool `xml:"c"`
	}
	if got := encode(t, S{A: true, C: true}); got != "a(S) b(N) c(true)" {
		t.Error(got)
	}
}

func TestEncodeDouble(t *testing.T) {
	type S struct {
		A float64 `xml:"a" arca:"double,min=0"`
	}
	for v, want := range map[float64]string{1.23456: "1.23456", 1e21: "1e+21", 1e-7: "1e-7", 0.1: "0.1"} {
		if got := encode(t, S{A: v}); got != "a("+want+")" {
			t.Error(got)
		}
	}
	wantErrors(t, S{A: math.Inf(-1)}, "a: debe ser un número finito")
	wantErrors(t, S{A: -0.5}, "a: debe ser mayor o igual a 0")
}

func TestEncodeNombreXMLDistinto(t *testing.T) {
	type S struct {
		CUITEmisor string `xml:"CUITEmisor" arca:"cuit,api=cuitEmisor"`
	}
	if got := encode(t, S{CUITEmisor: "20123456786"}); got != "CUITEmisor(20123456786)" {
		t.Error(got)
	}
	_, err := Encode(S{CUITEmisor: "x"}, "t", nil)
	var ve *common.ValidationError
	if !errors.As(err, &ve) || ve.Field != "cuitEmisor" {
		t.Error(err)
	}
	var out struct {
		CUITEmisor string `xml:"CUITEmisor" arca:"cuit,api=cuitEmisor"`
	}
	if err := Decode(parse(t, "<r><CUITEmisor>20123456786</CUITEmisor></r>"), &out, "r", DecodeOptions{}); err != nil || out.CUITEmisor != "20123456786" {
		t.Error(out, err)
	}
}

// digitos es un escalar propio: acepta guiones y envía solo los dígitos.
type digitos string

func (d digitos) EncodeArca() (string, error) {
	s := strings.ReplaceAll(string(d), "-", "")
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return "", errors.New("debe tener sólo dígitos")
	}
	return s, nil
}

func (d *digitos) DecodeArca(text string) error {
	if text == "" || strings.Trim(text, "0123456789") != "" {
		return errors.New("no son dígitos")
	}
	*d = digitos(text)
	return nil
}

func TestCustom(t *testing.T) {
	type S struct {
		A digitos `xml:"a"`
	}
	if got := encode(t, S{A: "20-123"}); got != "a(20123)" {
		t.Error(got)
	}
	wantErrors(t, S{A: "x"}, "a: debe tener sólo dígitos")
	if r := mustDecode[S](t, "<r><a>123</a></r>"); r.A != "123" {
		t.Error(r)
	}
	wantDecodeError[S](t, "<r><a>x</a></r>", "Respuesta inválida: r.a: no son dígitos")
}

func TestEncodeControlesYSurrogates(t *testing.T) {
	type S struct {
		S string `xml:"s"`
	}
	wantErrors(t, S{S: "a\x00b"}, "s: tiene caracteres de control que XML no admite")
	wantErrors(t, S{S: "a\x1fb"}, "s: tiene caracteres de control que XML no admite")
	wantErrors(t, S{S: "a\uffffb"}, "s: tiene caracteres de control que XML no admite")
	if got := encode(t, S{S: "a\tb\nc\rd"}); got != "s(a\tb\nc\rd)" {
		t.Error(got)
	}
	// Un surrogate suelto de JavaScript llega a Go como UTF-8 inválido.
	wantErrors(t, S{S: "a\xed\xa0\x80b"}, "s: tiene un surrogate UTF-16 sin su par (no es texto válido)")
	wantErrors(t, S{S: "a\xff"}, "s: tiene un surrogate UTF-16 sin su par (no es texto válido)")
	if got := encode(t, S{S: "ok 😀"}); got != "s(ok 😀)" {
		t.Error(got)
	}
}

func TestEncodeBase64(t *testing.T) {
	type S struct {
		B string `xml:"b" arca:"base64"`
	}
	if got := encode(t, S{B: "QUJD"}); got != "b(QUJD)" {
		t.Error(got)
	}
}

func TestEncodeImporteYPorcentaje(t *testing.T) {
	type S struct {
		A float64 `xml:"a" arca:"dec=2,min=0"`
		B float64 `xml:"b" arca:"dec=2,min=0,max=100"`
	}
	if got := encode(t, S{A: 10.015}); got != "a(10.02) b(0.00)" {
		t.Error(got)
	}
	wantErrors(t, S{A: -1, B: 100.01}, "a: debe ser mayor o igual a 0", "b: debe ser menor o igual a 100")
	wantErrors(t, S{B: 100.5}, "b: debe ser menor o igual a 100")
	wantErrors(t, S{B: -0.5}, "b: debe ser mayor o igual a 0")
	if got := encode(t, S{B: 10.555}); got != "a(0.00) b(10.56)" {
		t.Error(got)
	}
	type M struct {
		N float64 `xml:"n" arca:"dec=2,max=10"`
	}
	wantErrors(t, M{N: 10.006}, "n: debe ser menor o igual a 10")
	if got := encode(t, M{N: 10.004}); got != "n(10.00)" {
		t.Error(got)
	}
}

func TestEncodeOpcionalCero(t *testing.T) {
	type S struct {
		A int     `xml:"a" arca:"opt"`
		B *int    `xml:"b"`
		C *int    `xml:"c" arca:"opt"`
		D string  `xml:"d" arca:"opt"`
		E float64 `xml:"e" arca:"dec=2,opt"`
	}
	// Un opcional con el valor cero no se envía; con puntero, sí.
	if got := encode(t, S{B: ptr(0), C: ptr(0)}); got != "b(0) c(0)" {
		t.Error(got)
	}
	wantErrors(t, S{}, "b es requerido")
}

type idCtaCte struct {
	CodCtaCte string     `xml:"codCtaCte" arca:"id,opt"`
	IDFactura *idFactura `xml:"idFactura" arca:"opt,api=idFactura"`
}

type idFactura struct {
	Nro int `xml:"nro"`
}

func TestChoiceEncode(t *testing.T) {
	type Req struct {
		IDCtaCte idCtaCte `xml:"idCtaCte" arca:"choice"`
	}
	if got := encode(t, Req{IDCtaCte: idCtaCte{CodCtaCte: "123"}}); got != "idCtaCte{codCtaCte(123)}" {
		t.Error(got)
	}
	_, err := Encode(Req{}, "t", nil)
	if err == nil || !strings.Contains(err.Error(), "idCtaCte: debe tener exactamente uno de codCtaCte, idFactura") {
		t.Error(err)
	}
	wantErrors(t, Req{IDCtaCte: idCtaCte{CodCtaCte: "1", IDFactura: &idFactura{Nro: 1}}},
		"idCtaCte: debe tener exactamente uno de codCtaCte, idFactura")
}

func TestExtraIntercalado(t *testing.T) {
	type S struct {
		A int `xml:"a" arca:"min=1"`
		B int `xml:"b"`
		C int `xml:"c" arca:"min=1"`
	}
	_, err := Encode(S{B: 1}, "t", func(errs *[]common.ValidationErrorDetail) {
		*errs = append(*errs, common.ValidationErrorDetail{Field: "b", Message: "b: regla extra", Value: 1},
			common.ValidationErrorDetail{Field: "zz", Message: "zz: al final"},
			common.ValidationErrorDetail{Field: "a[0].x", Message: "a[0].x: con a"})
	})
	var ve *common.ValidationError
	if !errors.As(err, &ve) {
		t.Fatal(err)
	}
	var fields []string
	for _, d := range ve.Details {
		fields = append(fields, d.Field)
	}
	if want := []string{"a", "a[0].x", "b", "c", "zz"}; !reflect.DeepEqual(fields, want) {
		t.Errorf("campos %q, quería %q", fields, want)
	}
}

func TestEtiquetasInvalidas(t *testing.T) {
	cases := []any{
		struct {
			A float64 `xml:"a"`
		}{},
		struct {
			A string `xml:"a" arca:"desconocida"`
		}{},
		struct {
			A string `xml:"a" arca:"maxLen=x"`
		}{},
		struct {
			A string `xml:"a" arca:"pattern=("`
		}{},
		struct {
			A string `xml:"a>b"`
		}{},
		struct {
			A int `xml:"a" arca:"noVacio"`
		}{},
		struct {
			A string `xml:"a" arca:"msg='x'"`
		}{},
		struct {
			A string `xml:"a" arca:"pattern='x"`
		}{},
		struct {
			A common.Fecha `xml:"a"`
		}{},
		struct {
			A common.Fecha `xml:"a" arca:"fecha,millis"`
		}{},
		struct {
			A chan int `xml:"a"`
		}{},
		struct {
			A struct {
				B string `xml:"b"`
			} `xml:"a" arca:"choice"`
		}{},
	}
	for i, c := range cases {
		_, err := Encode(c, "t", nil)
		if err == nil || errors.Is(err, common.ErrValidation) || !strings.HasPrefix(err.Error(), "schema: ") {
			t.Errorf("caso %d: quería un error de etiqueta, dio %v", i, err)
		}
		// El error queda en caché: la segunda vez da el mismo.
		if _, err2 := Encode(c, "t", nil); fmt.Sprint(err2) != fmt.Sprint(err) {
			t.Errorf("caso %d: %v != %v", i, err2, err)
		}
	}
}

// --- decode ---

func TestDecodeStringsYNumeros(t *testing.T) {
	type R struct {
		CodPostal string   `xml:"codPostal"`
		Dato      string   `xml:"dato"`
		Cant      int      `xml:"cant"`
		L         []string `xml:"l"`
	}
	r := mustDecode[R](t, "<r><codPostal>0012</codPostal><dato>10.50</dato><cant>007</cant></r>")
	if r.CodPostal != "0012" || r.Dato != "10.50" || r.Cant != 7 || r.L == nil || len(r.L) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestDecodeParseNumbers(t *testing.T) {
	type R struct {
		Codigo string `xml:"codigo"`
		Dato   string `xml:"dato"`
		N      int    `xml:"n"`
	}
	r, err := decode[R](t, "<r><codigo>007</codigo><dato>10.50</dato><n>42</n></r>", DecodeOptions{ParseNumbers: true})
	if err != nil || r.Codigo != "007" || r.Dato != "10.5" || r.N != 42 {
		t.Errorf("%+v %v", r, err)
	}
}

func TestDecodeCUIT(t *testing.T) {
	type R struct {
		A int64  `xml:"a" arca:"cuit"`
		B string `xml:"b" arca:"cuit"`
	}
	r := mustDecode[R](t, "<r><a>20123456786</a><b>20123456786</b></r>")
	if r.A != 20123456786 || r.B != "20123456786" {
		t.Error(r)
	}
	wantDecodeError[R](t, "<r><a>20.5</a></r>", "Respuesta inválida: r.a no es entero (20.5)")
}

func TestDecodeObligatorios(t *testing.T) {
	type S struct {
		A string `xml:"a" arca:"req"`
	}
	type I struct {
		A int `xml:"a" arca:"req"`
	}
	wantDecodeError[S](t, "<r/>", "Respuesta inválida: falta r.a")
	wantDecodeError[S](t, "<r><a/></r>", "Respuesta inválida: r.a vacío")
	wantDecodeError[I](t, "<r><a></a></r>", "Respuesta inválida: r.a vacío")
	type O struct {
		A *string `xml:"a"`
	}
	if r := mustDecode[O](t, "<r><a/></r>"); r.A == nil || *r.A != "" {
		t.Error("opcional vacío: quería \"\"", r.A)
	}
	if r := mustDecode[O](t, "<r/>"); r.A != nil {
		t.Error("ausente: quería nil")
	}
}

func TestDecodeTipos(t *testing.T) {
	type I struct {
		A int `xml:"a"`
	}
	wantDecodeError[I](t, "<r><a>abc</a></r>", "r.a no es numérico (abc)")
	wantDecodeError[I](t, "<r><a>1.5</a></r>", "r.a no es entero (1.5)")
	wantDecodeError[I](t, "<r><a>1</a><a>2</a></r>", "r.a aparece más de una vez")
	wantDecodeError[I](t, "<r><a><b>1</b></a></r>", "r.a no es un valor simple")
	type I8 struct {
		A int8  `xml:"a"`
		B uint8 `xml:"b"`
	}
	wantDecodeError[I8](t, "<r><a>200</a></r>", "r.a está fuera de rango (200)")
	wantDecodeError[I8](t, "<r><b>-1</b></r>", "r.b está fuera de rango (-1)")
	// Number() de JavaScript: espacios, hexadecimal y exponente.
	if r := mustDecode[I](t, "<r><a>0x10</a></r>"); r.A != 16 {
		t.Error(r)
	}
	if r := mustDecode[I](t, "<r><a>1e3</a></r>"); r.A != 1000 {
		t.Error(r)
	}
	type E struct {
		A string `xml:"a" arca:"values=A|R"`
	}
	wantDecodeError[E](t, "<r><a>X</a></r>", "r.a tiene un valor inesperado (X)")
	if r := mustDecode[E](t, "<r><a/></r>"); r.A != "" {
		t.Error(r)
	}
	type D struct {
		A float64 `xml:"a" arca:"double"`
		N float64 `xml:"n" arca:"dec=2"`
	}
	if r := mustDecode[D](t, "<r><a>1.5</a><n>-0.25</n></r>"); r.A != 1.5 || r.N != -0.25 {
		t.Error(r)
	}
}

func TestDecodeBool(t *testing.T) {
	type R struct {
		A bool `xml:"a"`
		B bool `xml:"b"`
		C bool `xml:"c"`
		D bool `xml:"d" arca:"siNo"`
		E bool `xml:"e" arca:"siNo"`
	}
	r := mustDecode[R](t, "<r><a>1</a><b>0</b><c>true</c><d>S</d><e>N</e></r>")
	if !r.A || r.B || !r.C || !r.D || r.E {
		t.Errorf("%+v", r)
	}
	wantDecodeError[R](t, "<r><d>1</d></r>", "r.d no es S/N (1)")
	wantDecodeError[R](t, "<r><a>si</a></r>", "r.a no es true/false (si)")
}

func TestDecodeNil(t *testing.T) {
	type O struct {
		A *string `xml:"a"`
	}
	if r := mustDecode[O](t, `<r xmlns:xsi="x"><a xsi:nil="true"/></r>`); r.A != nil {
		t.Error("nil: quería ausente")
	}
	type M struct {
		A string `xml:"a" arca:"req"`
	}
	wantDecodeError[M](t, `<r><a nil="true"/></r>`, "falta r.a")
	type L struct {
		L []string `xml:"l"`
	}
	if r := mustDecode[L](t, `<r><l>x</l><l nil="true"/><l>y</l></r>`); !reflect.DeepEqual(r.L, []string{"x", "y"}) {
		t.Error(r)
	}
	r, _ := decode[L](t, `<r><l nil="true"/></r>`, DecodeOptions{OmitEmptyLists: true})
	if r.L == nil || len(r.L) != 0 {
		t.Error("una lista nil vino: es una lista vacía", r.L)
	}
}

func TestDecodeListas(t *testing.T) {
	type W struct {
		L []string `xml:"l>item" arca:"req"`
	}
	wantDecodeError[W](t, "<r/>", "falta r.l")
	if r := mustDecode[W](t, "<r><l/></r>"); r.L == nil || len(r.L) != 0 {
		t.Error(r)
	}
	if r := mustDecode[W](t, "<r><l><item>a</item><otro/><item>b</item></l></r>"); !reflect.DeepEqual(r.L, []string{"a", "b"}) {
		t.Error(r)
	}
	type O struct {
		L []string `xml:"l"`
	}
	if r, _ := decode[O](t, "<r/>", DecodeOptions{OmitEmptyLists: true}); r.L != nil {
		t.Error(r)
	}
	type P struct {
		L []*int `xml:"l"`
		M []int  `xml:"m"`
	}
	r := mustDecode[P](t, "<r><l>1</l><l/><m/><m>2</m></r>")
	if len(r.L) != 2 || *r.L[0] != 1 || r.L[1] != nil || !reflect.DeepEqual(r.M, []int{0, 2}) {
		t.Errorf("%+v", r)
	}
	type I struct {
		Nro int `xml:"nro" arca:"req"`
	}
	type Q struct {
		L []I `xml:"l>i"`
	}
	wantDecodeError[Q](t, "<r><l><i><nro>1</nro></i><i/></l></r>", "falta r.l[1].nro")
}

func TestDecodeObjetoVacio(t *testing.T) {
	type A struct {
		A string `xml:"a" arca:"req"`
	}
	type S struct {
		O *A `xml:"o"`
	}
	if r := mustDecode[S](t, "<r><o/></r>"); r.O != nil {
		t.Error("opcional vacío: quería nil")
	}
	type M struct {
		O A `xml:"o" arca:"req"`
	}
	wantDecodeError[M](t, "<r><o/></r>", "falta r.o.a")
	wantDecodeError[M](t, "<r><o>texto</o></r>", "r.o no es un elemento complejo")
}

func TestDecodeChoice(t *testing.T) {
	type Info struct {
		A string `xml:"a" arca:"opt"`
		B string `xml:"b" arca:"opt"`
	}
	type R struct {
		Info *Info `xml:"info" arca:"choice"`
	}
	if r := mustDecode[R](t, "<r><info><b>x</b></info></r>"); r.Info == nil || r.Info.B != "x" {
		t.Error(r)
	}
	if r := mustDecode[R](t, "<r><info><a>x</a><b>y</b></info></r>"); r.Info == nil || r.Info.A != "x" || r.Info.B != "y" {
		t.Error("una respuesta con dos opciones se acepta", r)
	}
	if r := mustDecode[R](t, "<r/>"); r.Info != nil {
		t.Error(r)
	}
	wantDecodeError[R](t, "<r><info><c>x</c></info></r>", "falta r.info.a|b")
	wantDecodeError[R](t, "<r><info/></r>", "falta r.info.a|b")
	wantDecodeError[R](t, "<r><info><a/></info></r>", "falta r.info.a|b")
}

func TestDecodeFechas(t *testing.T) {
	type R struct {
		A common.Fecha `xml:"a" arca:"fecha"`
		B string       `xml:"b" arca:"fecha8"`
		C time.Time    `xml:"c"`
		D time.Time    `xml:"d"`
		E common.Fecha `xml:"e" arca:"fecha8"`
		F common.Fecha `xml:"f" arca:"fechaHora"`
	}
	r := mustDecode[R](t, "<r><a>2026-11-01</a><b>20261101</b><c>2026-11-01T10:00:00-03:00</c><d>2026-11-01T10:00:00</d><e/><f>2026-11-01T02:00:00Z</f></r>")
	if r.A.ISO() != "2026-11-01" || r.F.ISO() != "2026-10-31" || r.B != "20261101" || !r.C.Equal(r.D) || r.C.Hour() != 10 || !r.E.IsZero() {
		t.Errorf("%+v", r)
	}
	// xsd:date admite una zona horaria, que no cambia el día.
	for _, zona := range []string{"Z", "-03:00", "+00:00"} {
		if r := mustDecode[R](t, "<r><a>2026-11-01"+zona+"</a></r>"); r.A.ISO() != "2026-11-01" {
			t.Errorf("%s: %+v", zona, r)
		}
	}
	wantDecodeError[R](t, "<r><a>2026-02-30</a></r>", "r.a no es una fecha (2026-02-30)")
	wantDecodeError[R](t, "<r><a>2026-11-01T10:00:00Z</a></r>", "r.a no es una fecha (2026-11-01T10:00:00Z)")
	wantDecodeError[R](t, "<r><c>ayer</c></r>", "r.c no es una fecha/hora (ayer)")
}

func TestDecodeErrores(t *testing.T) {
	type R struct {
		N float64 `xml:"n" arca:"dec=2"`
	}
	_, err := decode[R](t, "<r><n>x</n></r>", DecodeOptions{})
	var re *common.ResponseError
	if !errors.As(err, &re) || re.Uncertain {
		t.Error(err)
	}
	_, err = decode[R](t, "<r><n>x</n></r>", DecodeOptions{Emision: true})
	if !errors.As(err, &re) || !re.Uncertain {
		t.Error(err)
	}
	propio := errors.New("propio")
	_, err = decode[R](t, "<r><n>x</n></r>", DecodeOptions{Emision: true, Error: func(m string) error {
		return fmt.Errorf("%w: %s", propio, m)
	}})
	if !errors.Is(err, propio) || !strings.HasSuffix(err.Error(), "Respuesta inválida: r.n no es numérico (x)") {
		t.Error(err)
	}
	var out R
	if err := Decode(nil, out, "r", DecodeOptions{}); err == nil || errors.Is(err, common.ErrResponse) {
		t.Error("dst que no es puntero: error de programación", err)
	}
	// Un nodo nil es un elemento vacío.
	if err := Decode(nil, &out, "r", DecodeOptions{}); err != nil {
		t.Error(err)
	}
}

type baseEmbebida struct {
	A string `xml:"A"`
	B int    `xml:"B" arca:"opt"`
}

type conEmbebido struct {
	Antes string `xml:"Antes"`
	baseEmbebida
	Despues string `xml:"Despues"`
}

func TestStructEmbebido(t *testing.T) {
	els, err := Encode(conEmbebido{"1", baseEmbebida{"2", 3}, "4"}, "x", nil)
	if err != nil {
		t.Fatal(err)
	}
	var orden []string
	for _, e := range els {
		orden = append(orden, e.Name+"="+e.Text())
	}
	if got := strings.Join(orden, " "); got != "Antes=1 A=2 B=3 Despues=4" {
		t.Errorf("orden: %s", got)
	}
	var out conEmbebido
	if err := Decode((&xmlutil.Element{}).Add(els...), &out, "r", DecodeOptions{}); err != nil {
		t.Fatal(err)
	}
	if out != (conEmbebido{"1", baseEmbebida{"2", 3}, "4"}) {
		t.Errorf("decodificado: %+v", out)
	}
	shape, err := ShapeOf(reflect.TypeFor[conEmbebido]())
	if err != nil || len(shape.Fields) != 4 || shape.Fields[1].Name != "A" {
		t.Errorf("shape: %+v, %v", shape, err)
	}
}

func TestEncodeValoresDeEnteros(t *testing.T) {
	type R struct {
		A int  `xml:"a" arca:"values=1|3"`
		B *int `xml:"b" arca:"opt,values=0|2"`
	}
	if got := encode(t, R{A: 3, B: new(0)}); got != "a(3) b(0)" {
		t.Error(got)
	}
	wantErrors(t, R{A: 2, B: new(1)}, "a: valores permitidos: 1, 3", "b: valores permitidos: 0, 2")
}

func TestDecodeTolerant(t *testing.T) {
	type Obj struct {
		X int    `xml:"x" arca:"req"`
		Y string `xml:"y"`
	}
	type R struct {
		ID    int    `xml:"id" arca:"req"`
		N     int    `xml:"n"`
		O     *Obj   `xml:"o"`
		V     Obj    `xml:"v"`
		L     []Obj  `xml:"l"`
		Final string `xml:"final"`
	}
	const xml = "<r><id>7</id><n>mal</n><o><y>a</y></o><v><y>b</y><x>mal</x></v><l><x>1</x></l><l><y>c</y></l><l><x>3</x></l><final>ok</final></r>"
	got, err := decode[R](t, xml, DecodeOptions{Tolerant: true})
	want := R{ID: 7, L: []Obj{{X: 1}, {X: 3}}, Final: "ok"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, %v", got, err)
	}
	wantDecodeError[R](t, xml, "r.n")

	// Lo imprescindible se exige igual.
	for _, xml := range []string{"<r><n>1</n></r>", "<r><id>mal</id></r>", "<r><id/></r>"} {
		if got, err := decode[R](t, xml, DecodeOptions{Tolerant: true}); err == nil {
			t.Errorf("%s: %+v", xml, got)
		}
	}
}

func TestEncodeValoresDeCUIT(t *testing.T) {
	type R struct {
		A string `xml:"a" arca:"cuit,values=0"`
		B string `xml:"b" arca:"cuit,opt"`
	}
	if got := encode(t, R{A: "0"}); got != "a(0)" {
		t.Error(got)
	}
	if got := encode(t, R{A: "20-12345678-6"}); got != "a(20123456786)" {
		t.Error(got)
	}
	if _, err := Encode(R{A: "1", B: "0"}, "op", nil); err == nil || !strings.Contains(err.Error(), "a:") || !strings.Contains(err.Error(), "b:") {
		t.Error(err)
	}
}
