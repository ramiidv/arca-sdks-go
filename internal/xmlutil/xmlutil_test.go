package xmlutil

import (
	"errors"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

func TestParseRechazaDoctype(t *testing.T) {
	for _, x := range []string{
		`<!DOCTYPE a [<!ENTITY x "y">]><a>&x;</a>`,
		`<?xml version="1.0"?><!doctype r><r/>`,
	} {
		_, err := Parse(x, ParseOptions{})
		var re *common.ResponseError
		if !errors.As(err, &re) || !strings.Contains(re.Message, "DOCTYPE") {
			t.Errorf("%q: quiero ResponseError por el DOCTYPE, obtuve %v", x, err)
		}
	}
}

func TestParseErroresDeSintaxis(t *testing.T) {
	for _, x := range []string{`<a b="1>`, `<a><!-- x </a>`, `<a><![CDATA[ x </a>`, `<?pi <a/>`, `<a>1</a`} {
		_, err := Parse(x, ParseOptions{})
		if !IsSyntaxError(err) {
			t.Errorf("%q: quiero un error de sintaxis, obtuve %v", x, err)
		}
	}
}

func TestBuscarPorNombreLocal(t *testing.T) {
	doc, err := Parse(`<soap:Envelope xmlns:soap="u"><soap:Body><ns2:r xmlns:ns2="x"><a xsi:nil="true"/><b nil="true"/><c nil="false"/></ns2:r></soap:Body></soap:Envelope>`, ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	body := doc.LocalFirst("Envelope").LocalFirst("Body")
	if body == nil || body.Name != "soap:Body" {
		t.Fatalf("no encontró soap:Body: %+v", body)
	}
	r := body.LocalFirst("r")
	if !r.First("a").IsNil() || !r.First("b").IsNil() || r.First("c").IsNil() {
		t.Error("IsNil no reconoce xsi:nil con y sin prefijo")
	}
	if doc.LocalFirst("Nada") != nil || (*Element)(nil).LocalFirst("x") != nil {
		t.Error("un nombre que no existe tendría que dar nil")
	}
	// Un texto no es un objeto: no tiene hijos que buscar.
	if NewElement("x", "texto").FindLocal("x") != "" {
		t.Error("FindLocal en un valor simple tendría que dar vacío")
	}
}

func TestBuildRechazaNombresInvalidos(t *testing.T) {
	for _, name := range []string{"a><evil/><a", "a b", "1a", "a:b:c", "?xml", "", "<a>", "a/"} {
		_, err := Build(NewElement(name, "v"))
		var ve *common.ValidationError
		if !errors.As(err, &ve) || ve.Field != "buildXml" {
			t.Errorf("%q: quiero ValidationError de buildXml, obtuve %v", name, err)
		}
	}
	ok := &Element{Name: "ok", Children: []*Element{{Name: "bien"}, {Name: `a"b`}}}
	if _, err := Build(ok); err == nil {
		t.Error("un nombre inválido en un hijo tendría que fallar")
	}
	attr := &Element{Name: "ok", Attrs: []Attr{{Name: "x y", Value: "1"}}}
	if _, err := Build(attr); err == nil {
		t.Error("un atributo inválido tendría que fallar")
	}
	// El mensaje cita los primeros 50 caracteres, entre comillas como JSON.
	_, err := Build(NewElement(strings.Repeat("ñ", 60)+" x", ""))
	var ve *common.ValidationError
	if !errors.As(err, &ve) || ve.Message != `Nombre de elemento o atributo XML inválido: "`+strings.Repeat("ñ", 50)+`"` {
		t.Errorf("mensaje inesperado: %v", err)
	}
}

func TestBuildEscapaYAceptaNoASCII(t *testing.T) {
	e := &Element{Name: "ser:dummy", Attrs: []Attr{{Name: "xmlns:ser", Value: "urn:x"}}}
	e.Add(NewElement("año", "a<b&c"))
	x := &Element{Name: "x-y.z_1", Attrs: []Attr{{Name: "id", Value: "1"}}}
	x.SetText("t")
	e.Add(x)
	got, err := Build(e)
	if err != nil {
		t.Fatal(err)
	}
	want := "<ser:dummy xmlns:ser=\"urn:x\">\n  <año>a&lt;b&amp;c</año>\n  <x-y.z_1 id=\"1\">t</x-y.z_1>\n</ser:dummy>\n"
	if got != want {
		t.Errorf("Build:\n%q\nquiero\n%q", got, want)
	}
}

func TestParseValue(t *testing.T) {
	// " false " también prueba que se recortan los espacios.
	cases := []struct {
		in   string
		want any
	}{
		{"true", true}, {" false ", false}, {"7", 7.0}, {"007", "007"}, {"1E3", 1000.0},
		{"20111111112", "20111111112"}, {"0x10", "0x10"}, {"x", "x"},
	}
	for _, c := range cases {
		in, want := c.in, c.want
		if got := ParseValue(in); got != want {
			t.Errorf("ParseValue(%q) = %#v, quiero %#v", in, got, want)
		}
	}
	if JSString(10.5) != "10.5" || JSString(true) != "true" || JSString("a") != "a" || JSString(nil) != "" {
		t.Error("JSString no escribe como String() de JS")
	}
	e, _ := Parse(`<a><b>10.50</b></a>`, ParseOptions{})
	b := e.First("a").First("b")
	if b.ScalarText(true) != "10.5" || b.ScalarText(false) != "10.50" || (&Element{}).ScalarText(true) != "" {
		t.Error("ScalarText no respeta parseNumbers")
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"<a>1</a>", "<a b='1'><![CDATA[x]]></a>", "<?xml version=\"1.1\"?><a>&#7;</a>", "</a><b", "<a:b:c d:e='f'/>"} {
		f.Add(s)
	}
	f.Fuzz(func(_ *testing.T, s string) {
		for _, strip := range []bool{false, true} {
			doc, err := Parse(s, ParseOptions{StripPrefixes: strip})
			if err != nil {
				continue
			}
			_ = doc.DocumentValue(true)
			_ = doc.DocumentValue(false)
		}
	})
}

// TestLimiteDeAnidamiento: el mismo límite que fast-xml-parser, que admite 101
// niveles. Sin él, recorrer el árbol agota la pila y termina el proceso.
func TestLimiteDeAnidamiento(t *testing.T) {
	anidado := func(n int) string { return strings.Repeat("<a>", n) + strings.Repeat("</a>", n) }
	doc, err := Parse(anidado(101), ParseOptions{})
	if err != nil {
		t.Fatalf("101 niveles: %v", err)
	}
	doc.DocumentValue(true)
	for _, n := range []int{102, 3_000_000} {
		if _, err := Parse(anidado(n), ParseOptions{}); !IsSyntaxError(err) {
			t.Errorf("%d niveles: quiero un error de sintaxis, obtuve %v", n, err)
		}
	}
}

func TestAtributoRepetido(t *testing.T) {
	doc, err := Parse(`<a x="1" y="2" x="3"/>`, ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.First("a").Attrs; len(got) != 2 || got[0] != (Attr{"x", "3"}) || got[1] != (Attr{"y", "2"}) {
		t.Errorf("atributos = %v", got)
	}
}
