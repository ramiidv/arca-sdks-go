package xsdcontract

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Case es un struct y el tipo o elemento del WSDL al que corresponde.
type Case struct {
	typ    reflect.Type
	xsd    string
	dir    Direction
	ignore []string
}

// Req es el caso de un struct de pedido. ignore son los campos del WSDL que el
// struct no tiene a propósito.
func Req[T any](xsd string, ignore ...string) Case {
	return Case{reflect.TypeFor[T](), xsd, Request, ignore}
}

// Resp es el caso de un struct de respuesta (ver [Req]).
func Resp[T any](xsd string, ignore ...string) Case {
	return Case{reflect.TypeFor[T](), xsd, Response, ignore}
}

// Run controla los casos contra los WSDL y XSD de files.
func Run(t *testing.T, cases []Case, files ...string) {
	t.Helper()
	docs := make([]string, len(files))
	for i, f := range files {
		b, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			t.Fatal(err)
		}
		docs[i] = string(b)
	}
	types, err := Load(docs...)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		for _, p := range types.Check(c.typ, c.xsd, c.dir, c.ignore...) {
			t.Errorf("%s ↔ %s: %s", c.typ.Name(), c.xsd, p)
		}
	}
}
