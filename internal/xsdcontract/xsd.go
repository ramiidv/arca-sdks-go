package xsdcontract

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// unbounded es el maxOccurs de un elemento que se repite sin límite.
const unbounded = math.MaxInt

// element es un elemento de un tipo complejo del XSD.
type element struct {
	name     string
	min, max int          // en un xsd:choice, min es 0
	typeName string       // tipo con nombre, o el elemento global de un ref
	inline   *complexType // tipo anónimo
	choice   bool         // es parte de un xsd:choice
	all      bool         // es parte de un xsd:all (sin orden)
}

// complexType son los elementos de un tipo complejo, en orden. base es el tipo
// que extiende, hasta que resolve agrega sus elementos adelante.
type complexType struct {
	base     string
	elements []*element
}

// Types son los tipos complejos con nombre y los elementos globales de un XSD.
type Types struct {
	complexTypes map[string]*complexType
	elements     map[string]*element
}

// Load lee los tipos de uno o más documentos (WSDL con wsdl:types, o XSD
// sueltos) y resuelve la herencia (complexContent/extension).
func Load(documents ...string) (*Types, error) {
	t := &Types{complexTypes: map[string]*complexType{}, elements: map[string]*element{}}
	for _, data := range documents {
		doc, err := xmlutil.Parse(data, xmlutil.ParseOptions{StripPrefixes: true})
		if err != nil {
			return nil, err
		}
		schemas := doc.All("schema")
		if defs := doc.First("definitions"); defs != nil {
			schemas = nil
			for _, types := range defs.All("types") {
				schemas = append(schemas, types.All("schema")...)
			}
		}
		if len(schemas) == 0 {
			return nil, fmt.Errorf("xsdcontract: el documento no tiene ningún schema")
		}
		for _, s := range schemas {
			for _, c := range s.Children {
				name, _ := c.Attr("name")
				switch c.Name {
				case "complexType":
					if t.complexTypes[name], err = readComplexType(c); err != nil {
						return nil, err
					}
				case "element":
					if t.elements[name], err = readElement(c); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	done := map[*complexType]bool{}
	for _, ct := range t.complexTypes {
		t.resolve(ct, done)
	}
	for _, e := range t.elements {
		if e.inline != nil {
			t.resolve(e.inline, done)
		}
	}
	return t, nil
}

func localName(qname string) string { return qname[strings.LastIndexByte(qname, ':')+1:] }

func occurs(e *xmlutil.Element, attr string) (int, error) {
	v, ok := e.Attr(attr)
	switch {
	case !ok:
		return 1, nil
	case v == "unbounded":
		return unbounded, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("xsdcontract: %s inválido: %q", attr, v)
	}
	return n, nil
}

func readElement(e *xmlutil.Element) (*element, error) {
	name, _ := e.Attr("name")
	typeName, _ := e.Attr("type")
	if ref, ok := e.Attr("ref"); ok {
		name, typeName = localName(ref), ref
	}
	out := &element{name: name, typeName: localName(typeName)}
	var err error
	if out.min, err = occurs(e, "minOccurs"); err != nil {
		return nil, err
	}
	if out.max, err = occurs(e, "maxOccurs"); err != nil {
		return nil, err
	}
	if ct := e.First("complexType"); ct != nil {
		out.inline, err = readComplexType(ct)
	}
	return out, err
}

func readComplexType(e *xmlutil.Element) (*complexType, error) {
	ct := &complexType{}
	body := e
	if content := e.First("complexContent"); content != nil {
		if ext := content.First("extension"); ext != nil {
			base, _ := ext.Attr("base")
			ct.base, body = localName(base), ext
		}
	}
	for _, c := range body.Children {
		if err := readGroup(c, false, ct); err != nil {
			return nil, err
		}
	}
	return ct, nil
}

// readGroup agrega a ct los elementos de un sequence, choice o all, incluidos
// los de los grupos anidados. Cualquier otro nodo se ignora.
func readGroup(g *xmlutil.Element, choice bool, ct *complexType) error {
	switch g.Name {
	case "sequence", "all":
	case "choice":
		choice = true
	default:
		return nil
	}
	groupMin, err := occurs(g, "minOccurs")
	if err != nil {
		return err
	}
	for _, c := range g.Children {
		if c.Name != "element" {
			if err := readGroup(c, choice, ct); err != nil {
				return err
			}
			continue
		}
		el, err := readElement(c)
		if err != nil {
			return err
		}
		if choice || groupMin == 0 {
			el.min = 0
		}
		el.choice, el.all = choice, g.Name == "all"
		ct.elements = append(ct.elements, el)
	}
	return nil
}

// resolve agrega a ct, y a los tipos anónimos de adentro, los elementos del
// tipo que extienden.
func (t *Types) resolve(ct *complexType, done map[*complexType]bool) {
	if done[ct] {
		return
	}
	done[ct] = true
	if base := t.complexTypes[ct.base]; base != nil {
		t.resolve(base, done)
		ct.elements = append(append([]*element{}, base.elements...), ct.elements...)
	}
	for _, e := range ct.elements {
		if e.inline != nil {
			t.resolve(e.inline, done)
		}
	}
}

// typeOf es el tipo complejo de un elemento, o nil si es simple.
func (t *Types) typeOf(e *element) *complexType {
	if e.inline != nil {
		return e.inline
	}
	if ct := t.complexTypes[e.typeName]; ct != nil {
		return ct
	}
	if global := t.elements[e.typeName]; global != nil && global != e {
		return t.typeOf(global)
	}
	return nil
}
