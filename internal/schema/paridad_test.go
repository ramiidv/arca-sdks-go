package schema

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Structs con los mismos schemas que testdata/generar-referencia.mjs.
type (
	pStr struct {
		A string `xml:"a" arca:"minLen=2,maxLen=5"`
	}
	pValues struct {
		A string `xml:"a" arca:"values=A|BB"`
	}
	pNoVacio struct {
		A string `xml:"a" arca:"noVacio,maxLen=4"`
	}
	pPattern struct {
		A string `xml:"a" arca:"pattern=^\\d{2}-\\d{3}$"`
	}
	pInt struct {
		A int64 `xml:"a" arca:"min=0,max=100,minEx"`
	}
	pInt2 struct {
		A int `xml:"a" arca:"min=-5,max=5"`
	}
	pID struct {
		A string `xml:"a" arca:"id"`
	}
	pDec2 struct {
		A float64 `xml:"a" arca:"dec=2,min=0,max=1000"`
	}
	pDec0 struct {
		A float64 `xml:"a" arca:"dec=0"`
	}
	pDec4 struct {
		A float64 `xml:"a" arca:"dec=4,min=-10,max=10,minEx"`
	}
	pDec6 struct {
		A float64 `xml:"a" arca:"dec=6"`
	}
	pDouble struct {
		A float64 `xml:"a" arca:"double,min=0"`
	}
	pCUIT struct {
		A string `xml:"a" arca:"cuit"`
	}
	pDate struct {
		A string `xml:"a" arca:"fecha"`
	}
	pDate8 struct {
		A string `xml:"a" arca:"fecha8"`
	}
	pDateTime struct {
		A string `xml:"a" arca:"fechaHora"`
	}
	pBool struct {
		A bool `xml:"a"`
	}
	pSiNo struct {
		A bool `xml:"a" arca:"siNo"`
	}
)

var paridadTipos = map[string]reflect.Type{
	"str": reflect.TypeFor[pStr](), "values": reflect.TypeFor[pValues](), "noVacio": reflect.TypeFor[pNoVacio](),
	"pattern": reflect.TypeFor[pPattern](), "int": reflect.TypeFor[pInt](), "int2": reflect.TypeFor[pInt2](),
	"id": reflect.TypeFor[pID](), "dec2": reflect.TypeFor[pDec2](), "dec0": reflect.TypeFor[pDec0](),
	"dec4": reflect.TypeFor[pDec4](), "dec6": reflect.TypeFor[pDec6](), "double": reflect.TypeFor[pDouble](),
	"cuit": reflect.TypeFor[pCUIT](), "date": reflect.TypeFor[pDate](), "date8": reflect.TypeFor[pDate8](),
	"datetime": reflect.TypeFor[pDateTime](), "bool": reflect.TypeFor[pBool](), "siNo": reflect.TypeFor[pSiNo](),
}

type caso struct {
	Schema string          `json:"schema"`
	Kind   string          `json:"kind"`
	In     json.RawMessage `json:"in"`
	Text   string          `json:"text"`
	Out    *string         `json:"out"`
	Err    *string         `json:"err"`
	Absent bool            `json:"absent"`
}

func cargarReferencia(t *testing.T) (encode, decode []caso) {
	t.Helper()
	data, err := os.ReadFile("testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct{ Encode, Decode []caso }
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Encode) == 0 || len(r.Decode) == 0 {
		t.Fatal("referencia vacía")
	}
	return r.Encode, r.Decode
}

func TestEncodeParidad(t *testing.T) {
	casos, _ := cargarReferencia(t)
	for _, c := range casos {
		typ, ok := paridadTipos[c.Schema]
		if !ok {
			t.Fatalf("schema %q sin struct", c.Schema)
		}
		v := reflect.New(typ).Elem()
		a := v.Field(0)
		switch c.Kind {
		case "string":
			var s string
			mustJSON(t, c.In, &s)
			a.SetString(s)
		case "int":
			var n float64
			mustJSON(t, c.In, &n)
			a.SetInt(int64(n))
		case "float":
			var b string
			mustJSON(t, c.In, &b)
			u, err := strconv.ParseUint(b, 16, 64)
			if err != nil {
				t.Fatal(err)
			}
			a.SetFloat(math.Float64frombits(u))
		case "bool":
			var b bool
			mustJSON(t, c.In, &b)
			a.SetBool(b)
		}
		els, err := Encode(v.Interface(), "t", nil)
		switch {
		case c.Err != nil && (err == nil || err.Error() != *c.Err):
			t.Errorf("%s %s: Go da %v / %v, TS da el error %q", c.Schema, c.In, render(els), err, *c.Err)
		case c.Out != nil && (err != nil || len(els) != 1 || els[0].Text() != *c.Out):
			t.Errorf("%s %s: Go da %v / %v, TS da %q", c.Schema, c.In, render(els), err, *c.Out)
		}
	}
}

func TestDecodeParidad(t *testing.T) {
	_, casos := cargarReferencia(t)
	for _, c := range casos {
		v := reflect.New(paridadTipos[c.Schema])
		node := &xmlutil.Element{Name: "r", Children: []*xmlutil.Element{xmlutil.NewElement("a", c.Text)}}
		err := Decode(node, v.Interface(), "r", DecodeOptions{})
		a := v.Elem().Field(0)
		var got string
		switch a.Kind() {
		case reflect.Float64:
			got = strconv.FormatFloat(a.Float(), 'g', -1, 64)
		case reflect.Bool:
			got = strconv.FormatBool(a.Bool())
		case reflect.String:
			got = a.String()
		default:
			got = strconv.FormatInt(a.Int(), 10)
		}
		switch {
		case c.Err != nil:
			if err == nil || err.Error() != *c.Err {
				t.Errorf("%s %q: Go da %q / %v, TS da el error %q", c.Schema, c.Text, got, err, *c.Err)
			}
		case err != nil && c.Out != nil && a.Kind() == reflect.Int64 && fueraDeInt64(*c.Out) &&
			strings.Contains(err.Error(), "está fuera de rango"):
			// Diferencia buscada: TS devuelve el number, Go no tiene dónde guardarlo.
		case err != nil:
			t.Errorf("%s %q: Go da el error %v, TS da %v", c.Schema, c.Text, err, c.Out)
		case c.Absent:
			if !a.IsZero() {
				t.Errorf("%s %q: Go da %q, TS no asigna nada", c.Schema, c.Text, got)
			}
		default:
			want, _ := strconv.ParseFloat(*c.Out, 64)
			if a.Kind() == reflect.String || a.Kind() == reflect.Bool {
				if got != *c.Out {
					t.Errorf("%s %q: Go da %q, TS da %q", c.Schema, c.Text, got, *c.Out)
				}
			} else if g, _ := strconv.ParseFloat(got, 64); g != want && !(math.IsNaN(g) && math.IsNaN(want)) {
				t.Errorf("%s %q: Go da %s, TS da %s", c.Schema, c.Text, got, *c.Out)
			}
		}
	}
}

func mustJSON(t *testing.T, raw json.RawMessage, dst any) {
	t.Helper()
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatal(err)
	}
}

func fueraDeInt64(s string) bool {
	n, _ := strconv.ParseFloat(s, 64)
	return n < math.MinInt64 || n >= math.MaxInt64
}
