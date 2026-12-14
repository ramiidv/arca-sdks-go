package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	archivoTabla = "testdata/paridad.json"
	dirWSDL      = "testdata/wsdl"
)

// tabla es testdata/paridad.json.
type tabla struct {
	// Servicios son los que ya están portados.
	Servicios []servicio `json:"servicios"`
	// Pendientes son los WSDL y XSD de TS de los servicios sin portar.
	Pendientes []string `json:"pendientes"`
	// Exclusiones es la funcionalidad de TS que no se porta y que no es una
	// operación de un WSDL. Solo documenta: no se controla.
	Exclusiones []exclusion `json:"exclusiones"`
}

type exclusion struct {
	Funcion string `json:"funcion"`
	Motivo  string `json:"motivo"`
}

type servicio struct {
	Nombre    string `json:"nombre"`
	PaqueteTS string `json:"paqueteTS"` // ej: "packages/common"
	PaqueteGo string `json:"paqueteGo"` // ej: "wsaa"
	WSDL      []wsdl `json:"wsdl"`
	// Esquemas son los XSD que acompañan a los WSDL.
	Esquemas []string `json:"esquemas,omitempty"`
}

type wsdl struct {
	Archivo string `json:"archivo"`
	// Clientes son los archivos de TS que llaman a sus operaciones, incluidos
	// los clientes base, relativos al paquete de TS.
	Clientes      []string `json:"clientes"`
	Implementadas []string `json:"implementadas"`
	// Excluidas son las operaciones que no se implementan, con el motivo.
	Excluidas map[string]string `json:"excluidas,omitempty"`
}

// archivos son los WSDL y XSD del servicio.
func (s servicio) archivos() []string {
	out := slices.Clone(s.Esquemas)
	for _, w := range s.WSDL {
		out = append(out, w.Archivo)
	}
	return out
}

func leerTabla(goFS fs.FS) (*tabla, error) {
	data, err := fs.ReadFile(goFS, archivoTabla)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var t tabla
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("%s: %w", archivoTabla, err)
	}
	if len(t.Servicios) == 0 {
		return nil, fmt.Errorf("%s: no tiene servicios", archivoTabla)
	}
	return &t, nil
}

// operacionesWSDL devuelve las operaciones de los portType, sin repetir.
func operacionesWSDL(data []byte) ([]string, error) {
	var ops []string
	var abiertos []string
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Local == "operation" && len(abiertos) > 0 && abiertos[len(abiertos)-1] == "portType" {
				for _, a := range el.Attr {
					if a.Name.Local == "name" {
						ops = append(ops, a.Value)
					}
				}
			}
			abiertos = append(abiertos, el.Name.Local)
		case xml.EndElement:
			abiertos = abiertos[:len(abiertos)-1]
		}
	}
	if len(ops) == 0 {
		return nil, errors.New("no tiene operaciones en ningún portType")
	}
	slices.Sort(ops)
	return slices.Compact(ops), nil
}

// controlarGo compara la tabla con los WSDL de testdata y con el código de Go.
func controlarGo(t *tabla, goFS fs.FS) []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	for _, s := range t.Servicios {
		literales, err := literalesGo(goFS, s.PaqueteGo)
		if err != nil {
			add("%s: %v", s.Nombre, err)
			continue
		}
		for _, w := range s.WSDL {
			donde := s.Nombre + " (" + w.Archivo + ")"
			data, err := fs.ReadFile(goFS, path.Join(dirWSDL, w.Archivo))
			if err != nil {
				add("%s: %v", donde, err)
				continue
			}
			ops, err := operacionesWSDL(data)
			if err != nil {
				add("%s: %v", donde, err)
				continue
			}
			for _, op := range ops {
				motivo, excluida := w.Excluidas[op]
				implementada := slices.Contains(w.Implementadas, op)
				switch {
				case implementada && excluida:
					add("%s: %s está como implementada y como excluida", donde, op)
				case !implementada && !excluida:
					add("%s: la operación %s del WSDL no está en la tabla", donde, op)
				case excluida && strings.TrimSpace(motivo) == "":
					add("%s: %s está excluida sin motivo", donde, op)
				case implementada && !literales[op]:
					add("%s: %s figura como implementada, pero el paquete %s no la usa", donde, op, s.PaqueteGo)
				}
			}
			for _, op := range w.operaciones() {
				if !slices.Contains(ops, op) {
					add("%s: %s está en la tabla pero no en el WSDL", donde, op)
				}
			}
		}
	}
	return out
}

// operaciones son todas las de la tabla, en orden.
func (w wsdl) operaciones() []string {
	out := slices.Clone(w.Implementadas)
	for op := range w.Excluidas {
		out = append(out, op)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// controlarTS compara los WSDL y la tabla con un checkout de TS.
func controlarTS(t *tabla, goFS, tsFS fs.FS) []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	conocidos := map[string]bool{}
	for _, p := range t.Pendientes {
		conocidos[p] = true
	}
	for _, s := range t.Servicios {
		for _, a := range s.archivos() {
			enTS := path.Join(s.PaqueteTS, "wsdl", a)
			if conocidos[enTS] {
				add("%s: %s está en un servicio y también en pendientes", s.Nombre, enTS)
			}
			conocidos[enTS] = true
			propio, err := fs.ReadFile(goFS, path.Join(dirWSDL, a))
			if err != nil {
				add("%s: %v", s.Nombre, err)
				continue
			}
			suyo, err := fs.ReadFile(tsFS, enTS)
			if err != nil {
				add("%s: falta en TS: %v", s.Nombre, err)
				continue
			}
			if !bytes.Equal(propio, suyo) {
				add("%s: %s no es igual al de TS (%s)", s.Nombre, a, enTS)
			}
		}
		for _, w := range s.WSDL {
			out = append(out, controlarClientes(s, w, tsFS)...)
		}
	}
	enTS, err := fs.Glob(tsFS, "packages/*/wsdl/*")
	if err != nil || len(enTS) == 0 {
		add("no se encontró ningún WSDL en packages/*/wsdl de TS")
	}
	for _, p := range enTS {
		if !conocidos[p] {
			add("%s está en TS y no en la tabla", p)
		}
	}
	for _, p := range t.Pendientes {
		if !slices.Contains(enTS, p) {
			add("%s está en pendientes pero no existe en TS", p)
		}
	}
	return out
}

// controlarClientes compara las operaciones que usan los clientes de TS con las
// de la tabla, para un WSDL. Las del WSDL se leen de TS: si allá se agrega una,
// se informa.
func controlarClientes(s servicio, w wsdl, tsFS fs.FS) []string {
	donde := s.Nombre + " (" + w.Archivo + ")"
	var out []string
	if len(w.Clientes) == 0 {
		return []string{donde + ": no tiene clientes de TS"}
	}
	literales := map[string]bool{}
	for _, c := range w.Clientes {
		src, err := fs.ReadFile(tsFS, path.Join(s.PaqueteTS, c))
		if err != nil {
			return []string{fmt.Sprintf("%s: %v", donde, err)}
		}
		for _, l := range literalesTS(string(src)) {
			literales[l] = true
		}
	}
	data, err := fs.ReadFile(tsFS, path.Join(s.PaqueteTS, "wsdl", w.Archivo))
	if err != nil {
		return nil // ya informado al comparar los archivos
	}
	ops, err := operacionesWSDL(data)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", donde, err)}
	}
	for _, op := range ops {
		enGo := slices.Contains(w.Implementadas, op)
		switch {
		case literales[op] && !enGo:
			out = append(out, fmt.Sprintf("%s: TS implementa %s y Go no", donde, op))
		case !literales[op] && enGo:
			out = append(out, fmt.Sprintf("%s: Go implementa %s y TS no", donde, op))
		}
	}
	return out
}

// literalesGo devuelve los strings literales del código de un paquete, sin los
// tests.
func literalesGo(goFS fs.FS, dir string) (map[string]bool, error) {
	files, err := fs.Glob(goFS, path.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := fs.ReadFile(goFS, f)
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if v, err := strconv.Unquote(lit.Value); err == nil {
					out[v] = true
				}
			}
			return true
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("el paquete %s no tiene código", dir)
	}
	return out, nil
}
