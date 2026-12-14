package xmlutil

import (
	"regexp"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/js"
)

// xmlName es un nombre XML con prefijo opcional, como QNAME_RE en TS.
var xmlName = regexp.MustCompile(`^[\p{L}_][\p{L}\p{M}\p{N}._-]*(?::[\p{L}_][\p{L}\p{M}\p{N}._-]*)?$`)

// Build escribe los elementos como el XMLBuilder de fast-xml-parser con
// format y suppressEmptyNode: un elemento por línea, con dos espacios de
// sangría por nivel; un elemento sin hijos ni texto como <x/>; el texto y
// los atributos escapados.
//
// Devuelve un [*common.ValidationError] si algún nombre de elemento o de
// atributo no es un nombre XML válido.
func Build(elems ...*Element) (string, error) {
	var b strings.Builder
	for _, e := range elems {
		if err := build(&b, e, 0); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

func build(b *strings.Builder, e *Element, depth int) error {
	if err := validName(e.Name); err != nil {
		return err
	}
	indent := strings.Repeat("  ", depth)
	b.WriteString(indent)
	b.WriteByte('<')
	b.WriteString(e.Name)
	for _, a := range e.Attrs {
		if err := validName(a.Name); err != nil {
			return err
		}
		b.WriteByte(' ')
		b.WriteString(a.Name)
		b.WriteString(`="`)
		b.WriteString(Escape(a.Value))
		b.WriteByte('"')
	}
	text := e.Text()
	switch {
	case len(e.Children) == 0 && text == "":
		b.WriteString("/>\n")
	case len(e.Children) == 0:
		b.WriteByte('>')
		b.WriteString(Escape(text))
		b.WriteString("</")
		b.WriteString(e.Name)
		b.WriteString(">\n")
	default:
		b.WriteString(">\n")
		for _, c := range e.Children {
			if err := build(b, c, depth+1); err != nil {
				return err
			}
		}
		if text != "" {
			b.WriteString(indent)
			b.WriteString("  ")
			b.WriteString(Escape(text))
			b.WriteByte('\n')
		}
		b.WriteString(indent)
		b.WriteString("</")
		b.WriteString(e.Name)
		b.WriteString(">\n")
	}
	return nil
}

// validName controla un nombre de elemento o de atributo. El error lleva los
// primeros 50 caracteres del nombre, como en TS.
func validName(name string) error {
	if xmlName.MatchString(name) {
		return nil
	}
	short := firstUTF16(name, 50)
	return &common.ValidationError{
		Message: "Nombre de elemento o atributo XML inválido: " + js.Quote(short),
		Field:   "buildXml",
		Details: []common.ValidationErrorDetail{{Field: short, Message: "no es un nombre XML válido"}},
	}
}

// firstUTF16 devuelve el prefijo de s de hasta n unidades UTF-16, como
// s.slice(0, n) en JavaScript (sin partir un carácter).
func firstUTF16(s string, n int) string {
	count := 0
	for i, r := range s {
		w := js.Len16(string(r))
		if count+w > n {
			return s[:i]
		}
		count += w
	}
	return s
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&apos;", `"`, "&quot;")

// Escape escapa &, <, >, ' y " para un texto o un valor de atributo.
func Escape(s string) string { return escaper.Replace(s) }
