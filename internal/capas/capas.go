// Package capas controla que los imports entre los paquetes del módulo
// respeten las capas: ningún paquete importa otro del módulo que no esté
// permitido en la tabla, ni en el código ni en los tests.
package capas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
)

const modulo = "github.com/ramiidv/arca-sdks-go"

// servicios son los paquetes de cada web service; comparten la misma regla.
var servicios = []string{"facturacion", "padron", "agro", "cdc", "fecred", "mtxca", "sire", "empleados"}

// regla dice qué paquetes del módulo puede importar un paquete. Las rutas son
// relativas al módulo ("" es la raíz).
type regla struct {
	imports []string // en el código
	tests   []string // además, en sus tests
}

// reglas es la tabla de capas del plan. Un paquete que no está acá no puede
// existir: para agregar uno hay que decidir antes en qué capa va.
func reglas() map[string]regla {
	r := map[string]regla{
		"":                     {},
		"common":               {imports: []string{"internal/js"}},
		"internal/js":          {},
		"internal/xmlutil":     {imports: []string{"common", "internal/js"}},
		"internal/endpoint":    {imports: []string{"common"}},
		"internal/soap":        {imports: []string{"common", "internal/js", "internal/xmlutil", "internal/endpoint"}},
		"internal/schema":      {imports: []string{"common", "internal/js", "internal/xmlutil"}},
		"internal/xsdcontract": {imports: []string{"common", "internal/xmlutil", "internal/schema"}},
		"wsaa": {
			imports: []string{"common", "internal/xmlutil", "internal/endpoint", "internal/soap"},
			tests:   []string{"arcatest"},
		},
		"arca": {
			imports: []string{"common", "internal/xmlutil", "internal/endpoint", "internal/soap", "wsaa"},
			tests:   []string{"arcatest"},
		},
		"internal/service": {
			imports: []string{"common", "internal/xmlutil", "internal/endpoint", "internal/soap", "arca"},
			tests:   []string{"arcatest", "wsaa"},
		},
		"arcatest":                      {imports: []string{"common", "internal/xmlutil", "internal/soap", "wsaa"}},
		"internal/homologacion":         {imports: []string{"arca", "wsaa"}},
		"internal/homologacion/cruces":  {tests: []string{"common", "facturacion", "cdc", "internal/homologacion"}},
		"internal/homologacion/reporte": {imports: []string{"common", "internal/homologacion"}},
		"internal/paridad":              {},
		"internal/capas":                {},
	}
	for _, s := range servicios {
		r[s] = regla{
			imports: []string{"common", "internal/xmlutil", "internal/endpoint", "internal/soap", "internal/schema", "internal/service", "wsaa", "arca"},
			tests:   []string{"arcatest", "internal/xsdcontract", "internal/homologacion"},
		}
	}
	return r
}

// reglaEjemplos vale para todo lo que está bajo examples/: solo paquetes públicos.
var reglaEjemplos = regla{imports: append([]string{"common", "wsaa", "arca", "arcatest"}, servicios...)}

// paquete es lo que interesa de la salida de `go list -json`.
type paquete struct {
	ImportPath   string
	Imports      []string
	TestImports  []string
	XTestImports []string
}

// relativa devuelve la ruta de p relativa al módulo y si p es del módulo.
func relativa(p string) (string, bool) {
	if p == modulo {
		return "", true
	}
	rel, ok := strings.CutPrefix(p, modulo+"/")
	return rel, ok
}

// verificar devuelve una línea por cada import que la tabla no permite.
func verificar(pkgs []paquete) []string {
	tabla := reglas()
	var violaciones []string
	for _, p := range pkgs {
		rel, ok := relativa(p.ImportPath)
		if !ok {
			continue
		}
		r, ok := tabla[rel]
		if !ok && strings.HasPrefix(rel, "examples/") {
			r, ok = reglaEjemplos, true
		}
		if !ok {
			violaciones = append(violaciones, fmt.Sprintf("%s: el paquete no está en la tabla de capas", nombre(rel)))
			continue
		}
		enTests := slices.Concat(r.imports, r.tests)
		violaciones = append(violaciones, revisar(rel, "importa", p.Imports, r.imports, "")...)
		violaciones = append(violaciones, revisar(rel, "importa en sus tests", p.TestImports, enTests, "")...)
		violaciones = append(violaciones, revisar(rel, "importa en sus tests", p.XTestImports, enTests, rel)...)
	}
	slices.Sort(violaciones)
	return slices.Compact(violaciones)
}

// revisar controla una lista de imports. propio es el paquete que un test
// externo (package x_test) puede importar además de la tabla.
func revisar(rel, verbo string, imports, permitidos []string, propio string) []string {
	var out []string
	for _, imp := range imports {
		dest, ok := relativa(imp)
		if !ok || (propio != "" && dest == propio) || slices.Contains(permitidos, dest) {
			continue
		}
		out = append(out, fmt.Sprintf("%s %s %s, que la tabla de capas no permite", nombre(rel), verbo, nombre(dest)))
	}
	return out
}

func nombre(rel string) string {
	if rel == "" {
		return "(raíz)"
	}
	return rel
}

// listar corre `go list -json` sobre todo el módulo, incluidos los archivos con
// el tag integration, y devuelve los paquetes.
func listar(ctx context.Context) ([]paquete, error) {
	raiz, err := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		return nil, fmt.Errorf("go list -m: %w", err)
	}
	cmd := exec.CommandContext(ctx, "go", "list", "-json", "-tags", "integration", "./...")
	cmd.Dir = strings.TrimSpace(string(raiz))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list -json: %w: %s", err, stderr.String())
	}
	var pkgs []paquete
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p paquete
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return pkgs, nil
		} else if err != nil {
			return nil, fmt.Errorf("salida de go list: %w", err)
		}
		pkgs = append(pkgs, p)
	}
}
