package xmlutil

import (
	"slices"
	"strings"
)

// Attr es un atributo de un elemento. Name lleva el prefijo tal cual vino
// ("xmlns:ser", "xsi:nil"), salvo que el documento se haya parseado sin
// prefijos.
type Attr struct {
	Name  string
	Value string
}

// Element es un elemento XML: nombre, atributos en orden, hijos en orden y
// texto. Es el árbol que arma [Parse] y el que escribe [Build].
//
// El texto de un elemento parseado se guarda en tramos, como lo guarda
// fast-xml-parser: cada tramo entre dos etiquetas, ya recortado y con las
// entidades resueltas, y cada sección CDATA tal cual. [Element.Text] los
// devuelve unidos; [Element.Value] los convierte a número como el SDK de
// TypeScript.
type Element struct {
	Name     string
	Attrs    []Attr
	Children []*Element
	parts    []string
}

// NewElement crea un elemento con texto (sin hijos ni atributos).
func NewElement(name, text string) *Element {
	e := &Element{Name: name}
	if text != "" {
		e.parts = []string{text}
	}
	return e
}

// SetText reemplaza el texto del elemento.
func (e *Element) SetText(text string) {
	e.parts = nil
	if text != "" {
		e.parts = []string{text}
	}
}

// Text devuelve el texto del elemento, sin convertir a número.
func (e *Element) Text() string {
	if e == nil {
		return ""
	}
	return strings.Join(e.parts, "")
}

// HasText dice si el elemento tiene texto propio (no cuenta el de los hijos).
func (e *Element) HasText() bool {
	return e.Text() != ""
}

// IsObject dice si el elemento es un objeto para fast-xml-parser: tiene
// atributos o hijos. Si no, es un valor simple (su texto) o un string vacío.
func (e *Element) IsObject() bool {
	return e != nil && (len(e.Attrs) > 0 || len(e.Children) > 0)
}

// IsEmpty dice si el elemento está vacío: sin hijos ni texto (puede tener
// atributos). Es lo que el SDK de TypeScript llama un elemento vacío: `<x/>`,
// `<x></x>` o un elemento con solo atributos.
func (e *Element) IsEmpty() bool {
	return e == nil || (len(e.Children) == 0 && !e.HasText())
}

// Attr devuelve el valor del atributo con ese nombre exacto.
func (e *Element) Attr(name string) (string, bool) {
	if e == nil {
		return "", false
	}
	for _, a := range e.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// IsNil dice si el elemento tiene xsi:nil="true" (con o sin el prefijo en el
// atributo).
func (e *Element) IsNil() bool {
	if e == nil || len(e.Attrs) == 0 {
		return false
	}
	v, ok := e.Attr("nil")
	if !ok {
		v, ok = e.Attr("xsi:nil")
	}
	return ok && v == "true"
}

// All devuelve los hijos con ese nombre exacto, en orden.
func (e *Element) All(name string) []*Element {
	if e == nil {
		return nil
	}
	var out []*Element
	for _, c := range e.Children {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// First devuelve el primer hijo con ese nombre exacto, o nil.
func (e *Element) First(name string) *Element {
	if e == nil {
		return nil
	}
	for _, c := range e.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Names devuelve los nombres distintos de los hijos, en el orden en que
// aparecen por primera vez (el orden de las claves del objeto en TypeScript).
func (e *Element) Names() []string {
	var out []string
	seen := map[string]struct{}{}
	for _, c := range e.Children {
		if _, ok := seen[c.Name]; !ok {
			seen[c.Name] = struct{}{}
			out = append(out, c.Name)
		}
	}
	return out
}

// FindLocal busca entre los hijos el nombre cuyo nombre local es alguno de
// names: "Body" encuentra Body, soap:Body, S:Body. Para cada nombre prueba
// primero el exacto y después el primero con prefijo. Devuelve el nombre
// encontrado, o "" si no hay ninguno. Solo busca en objetos (ver
// [Element.IsObject]).
func (e *Element) FindLocal(names ...string) string {
	if !e.IsObject() {
		return ""
	}
	keys := e.Names()
	for _, name := range names {
		if slices.Contains(keys, name) {
			return name
		}
		for _, k := range keys {
			if strings.HasSuffix(k, ":"+name) {
				return k
			}
		}
	}
	return ""
}

// Local devuelve los hijos cuyo nombre local es alguno de names (ver
// [Element.FindLocal]).
func (e *Element) Local(names ...string) []*Element {
	k := e.FindLocal(names...)
	if k == "" {
		return nil
	}
	return e.All(k)
}

// LocalFirst devuelve el primer hijo de [Element.Local], o nil.
func (e *Element) LocalFirst(names ...string) *Element {
	l := e.Local(names...)
	if len(l) == 0 {
		return nil
	}
	return l[0]
}

// Add agrega hijos al elemento y lo devuelve.
func (e *Element) Add(children ...*Element) *Element {
	e.Children = append(e.Children, children...)
	return e
}
