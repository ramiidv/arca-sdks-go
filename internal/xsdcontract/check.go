package xsdcontract

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/internal/schema"
)

// Direction dice si el struct es un request o una respuesta.
type Direction int

const (
	// Request es un request: los elementos obligatorios del XSD tienen que estar en el
	// struct y no ser opcionales.
	Request Direction = iota
	// Response es una respuesta: el struct puede ignorar elementos (no los decodifica) y ser
	// más estricto que el XSD.
	Response
)

// Check compara el struct typ con un tipo del XSD (el nombre de un complexType
// o de un elemento global) y devuelve las diferencias, o nil si coinciden:
// nombres que no existen, un orden distinto al de la xsd:sequence, elementos
// obligatorios que faltan o son opcionales, listas que en el XSD no se repiten
// (o al revés) y xsd:choice que no son choice (o al revés). Recorre los structs
// anidados. ignore son los elementos obligatorios que el SDK omite a propósito,
// con su ruta: "a.b".
func (t *Types) Check(typ reflect.Type, name string, dir Direction, ignore ...string) []string {
	shape, err := schema.ShapeOf(typ)
	if err != nil {
		return []string{err.Error()}
	}
	ct := t.complexTypes[name]
	if ct == nil && t.elements[name] != nil {
		ct = t.typeOf(t.elements[name])
	}
	if ct == nil {
		return []string{name + ": no existe en el XSD"}
	}
	c := &checker{types: t, dir: dir, ignore: ignore, visiting: map[*complexType]bool{}}
	c.compare(shape, ct, name)
	return c.problems
}

type checker struct {
	types    *Types
	dir      Direction
	ignore   []string
	problems []string
	visiting map[*complexType]bool
}

func (c *checker) add(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *checker) compare(shape *schema.Shape, ct *complexType, path string) {
	if c.visiting[ct] {
		return
	}
	c.visiting[ct] = true
	defer delete(c.visiting, ct)

	last, lastName := -1, ""
	present := map[string]bool{}
	for _, f := range shape.Fields {
		p := path + "." + f.Name
		present[f.Name] = true
		i := slices.IndexFunc(ct.elements, func(e *element) bool { return e.name == f.Name })
		if i < 0 {
			names := make([]string, len(ct.elements))
			for j, e := range ct.elements {
				names[j] = e.name
			}
			c.add("%s: no existe en el XSD (elementos: %s)", p, strings.Join(names, ", "))
			continue
		}
		e := ct.elements[i]
		if !e.choice && !e.all {
			if i < last {
				c.add("%s: en el XSD va antes que %s", p, lastName)
			} else {
				last = i
			}
			lastName = f.Name
		}
		c.checkField(f, e, p)
	}

	if c.dir != Request {
		return
	}
	for _, e := range ct.elements {
		p := path + "." + e.name
		_, relative, _ := strings.Cut(p, ".")
		if e.min >= 1 && !present[e.name] && !slices.Contains(c.ignore, relative) {
			c.add("%s: obligatorio en el XSD (minOccurs=%d) y no está en el struct", p, e.min)
		}
	}
}

func (c *checker) checkField(f schema.ShapeField, e *element, path string) {
	item := c.types.typeOf(e)
	switch {
	case f.Wrap != "": // contenedor de una lista
		var inner *element
		if item != nil {
			if i := slices.IndexFunc(item.elements, func(e *element) bool { return e.name == f.Wrap }); i >= 0 {
				inner = item.elements[i]
			}
		}
		if inner == nil {
			c.add("%s: el contenedor no tiene el elemento %s en el XSD", path, f.Wrap)
			return
		}
		if inner.max <= 1 {
			c.add("%s.%s: es una lista en el struct pero no se repite en el XSD", path, f.Wrap)
		}
		item = c.types.typeOf(inner)
	case f.List && e.max <= 1:
		c.add("%s: es una lista en el struct pero no se repite en el XSD (maxOccurs=1)", path)
	case !f.List && e.max > 1:
		repeats := "unbounded"
		if e.max != unbounded {
			repeats = strconv.Itoa(e.max)
		}
		c.add("%s: se repite en el XSD (maxOccurs=%s) pero no es una lista en el struct", path, repeats)
	}

	if c.dir == Request && f.Optional && e.min >= 1 {
		c.add("%s: obligatorio en el XSD pero opcional en el struct", path)
	}

	if f.Object == nil {
		if item != nil && len(item.elements) > 0 {
			c.add("%s: es un tipo complejo en el XSD pero un escalar en el struct", path)
		}
		return
	}
	if item == nil {
		c.add("%s: es un struct pero en el XSD es un tipo simple", path)
		return
	}
	isChoice := len(item.elements) > 0 && !slices.ContainsFunc(item.elements, func(e *element) bool { return !e.choice })
	if isChoice && !f.Choice {
		c.add("%s: es un xsd:choice en el XSD; usar la opción choice", path)
	}
	if !isChoice && f.Choice {
		c.add("%s: tiene la opción choice pero no es un xsd:choice en el XSD", path)
	}
	c.compare(f.Object, item, path)
}
