package xmlutil

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type resultado struct {
	OK    any  `json:"ok"`
	Error bool `json:"error"`
}

type referencia struct {
	Parse []struct {
		XML       string    `json:"xml"`
		Num       resultado `json:"num"`
		Text      resultado `json:"text"`
		NumStrip  resultado `json:"numStrip"`
		TextStrip resultado `json:"textStrip"`
	} `json:"parse"`
	Build []struct {
		Tree json.RawMessage `json:"tree"`
		XML  string          `json:"xml"`
	} `json:"build"`
}

func cargar(t *testing.T) referencia {
	t.Helper()
	data, err := os.ReadFile("testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	var r referencia
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// TestParseParidad compara el árbol de Parse, con la forma de fast-xml-parser,
// con lo que devuelve el SDK de TypeScript para los mismos XML.
func TestParseParidad(t *testing.T) {
	r := cargar(t)
	if len(r.Parse) < 800 {
		t.Fatalf("referencia con %d casos", len(r.Parse))
	}
	for _, c := range r.Parse {
		for _, m := range []struct {
			nombre      string
			strip, nums bool
			want        resultado
		}{
			{"num", false, true, c.Num},
			{"text", false, false, c.Text},
			{"numStrip", true, true, c.NumStrip},
			{"textStrip", true, false, c.TextStrip},
		} {
			doc, err := Parse(c.XML, ParseOptions{StripPrefixes: m.strip})
			if m.want.Error {
				if err == nil {
					t.Errorf("%s %q: TS da error y Go no", m.nombre, c.XML)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s %q: %v", m.nombre, c.XML, err)
				continue
			}
			got := doc.DocumentValue(m.nums)
			delete(got, "?xml")
			if !reflect.DeepEqual(any(got), m.want.OK) {
				gj, _ := json.Marshal(got)
				wj, _ := json.Marshal(m.want.OK)
				t.Errorf("%s %q:\n Go %s\n TS %s", m.nombre, c.XML, gj, wj)
			}
		}
	}
}

// arbol arma un Element a partir de [nombre, [[atributo, valor]...], texto | hijos].
func arbol(t *testing.T, raw json.RawMessage) *Element {
	t.Helper()
	var parts []json.RawMessage
	if err := json.Unmarshal(raw, &parts); err != nil || len(parts) != 3 {
		t.Fatalf("árbol inválido: %s", raw)
	}
	var name string
	var attrs [][2]string
	_ = json.Unmarshal(parts[0], &name)
	_ = json.Unmarshal(parts[1], &attrs)
	e := &Element{Name: name}
	for _, a := range attrs {
		e.Attrs = append(e.Attrs, Attr{Name: a[0], Value: a[1]})
	}
	var text string
	if json.Unmarshal(parts[2], &text) == nil {
		e.SetText(text)
		return e
	}
	var kids []json.RawMessage
	if err := json.Unmarshal(parts[2], &kids); err != nil {
		t.Fatalf("hijos inválidos: %s", parts[2])
	}
	for _, k := range kids {
		e.Add(arbol(t, k))
	}
	return e
}

func TestBuildParidad(t *testing.T) {
	r := cargar(t)
	if len(r.Build) < 400 {
		t.Fatalf("referencia con %d casos", len(r.Build))
	}
	for _, c := range r.Build {
		got, err := Build(arbol(t, c.Tree))
		if err != nil {
			t.Errorf("%s: %v", c.Tree, err)
			continue
		}
		if got != c.XML {
			t.Errorf("%s:\n Go %q\n TS %q", c.Tree, got, c.XML)
		}
	}
}
