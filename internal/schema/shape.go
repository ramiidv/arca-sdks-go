package schema

import "reflect"

// Shape describe los elementos de un struct, en orden, para compararlos con el
// XSD (ver internal/xsdcontract).
type Shape struct {
	Fields []ShapeField
}

// ShapeField es un elemento de un [Shape].
type ShapeField struct {
	// Name es el nombre del elemento; Wrap, el de cada ítem si el elemento es
	// el contenedor de una lista.
	Name, Wrap string
	Optional   bool
	List       bool
	// Choice: el struct es un xsd:choice.
	Choice bool
	// Object describe el struct anidado; nil si es un escalar.
	Object *Shape
}

// ShapeOf describe el struct t. Devuelve un error si sus etiquetas no son
// válidas.
func ShapeOf(t reflect.Type) (*Shape, error) {
	s, err := specOf(t)
	if err != nil {
		return nil, err
	}
	return shapeOf(s, map[*spec]*Shape{}), nil
}

func shapeOf(s *spec, seen map[*spec]*Shape) *Shape {
	if sh, ok := seen[s]; ok {
		return sh
	}
	sh := &Shape{Fields: make([]ShapeField, len(s.fields))}
	seen[s] = sh
	for i, f := range s.fields {
		sh.Fields[i] = ShapeField{Name: f.xmlName, Wrap: f.wrap, Optional: f.opt, List: f.list, Choice: f.choice}
		if f.sub != nil {
			sh.Fields[i].Object = shapeOf(f.sub, seen)
		}
	}
	return sh
}
