package capas

import (
	"slices"
	"strings"
	"testing"
)

// TestModulo controla los imports reales de todo el módulo.
func TestModulo(t *testing.T) {
	pkgs, err := listar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) == 0 {
		t.Fatal("go list no devolvió paquetes")
	}
	for _, v := range verificar(pkgs) {
		t.Error(v)
	}
}

func TestVerificar(t *testing.T) {
	m := func(rel string) string { return modulo + "/" + rel }
	casos := []struct {
		nombre string
		pkg    paquete
		falla  string // fragmento del error esperado; vacío si no hay error
	}{
		{"common importa wsaa", paquete{ImportPath: m("common"), Imports: []string{m("wsaa")}}, "common importa wsaa"},
		{"la librería estándar no cuenta", paquete{ImportPath: m("common"), Imports: []string{"fmt", "time"}}, ""},
		{"wsaa importa soap", paquete{ImportPath: m("wsaa"), Imports: []string{m("internal/soap")}}, ""},
		{"wsaa importa arca", paquete{ImportPath: m("wsaa"), Imports: []string{m("arca")}}, "wsaa importa arca"},
		{"wsaa usa arcatest en tests externos", paquete{ImportPath: m("wsaa"), XTestImports: []string{m("wsaa"), m("arcatest")}}, ""},
		{"wsaa usa arcatest en el código", paquete{ImportPath: m("wsaa"), Imports: []string{m("arcatest")}}, "wsaa importa arcatest"},
		{"common usa arcatest en tests", paquete{ImportPath: m("common"), TestImports: []string{m("arcatest")}}, "common importa en sus tests arcatest"},
		{"servicio usa arca y schema", paquete{ImportPath: m("padron"), Imports: []string{m("arca"), m("internal/schema")}}, ""},
		{"servicio importa otro servicio", paquete{ImportPath: m("cdc"), Imports: []string{m("facturacion")}}, "cdc importa facturacion"},
		{"servicio usa xsdcontract en tests", paquete{ImportPath: m("sire"), XTestImports: []string{m("internal/xsdcontract")}}, ""},
		{"servicio usa xsdcontract en el código", paquete{ImportPath: m("sire"), Imports: []string{m("internal/xsdcontract")}}, "sire importa internal/xsdcontract"},
		{"ejemplo con paquetes públicos", paquete{ImportPath: m("examples/factura"), Imports: []string{m("facturacion"), m("arca")}}, ""},
		{"ejemplo con un paquete interno", paquete{ImportPath: m("examples/factura"), Imports: []string{m("internal/soap")}}, "examples/factura importa internal/soap"},
		{"herramienta importa el módulo", paquete{ImportPath: m("internal/paridad"), Imports: []string{m("common")}}, "internal/paridad importa common"},
		{"paquete fuera de la tabla", paquete{ImportPath: m("nuevo")}, "nuevo: el paquete no está en la tabla"},
		{"paquete de otro módulo", paquete{ImportPath: "example.com/otro", Imports: []string{m("internal/soap")}}, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := verificar([]paquete{c.pkg})
			if c.falla == "" {
				if len(got) > 0 {
					t.Fatalf("no esperaba errores; got %q", got)
				}
				return
			}
			if !slices.ContainsFunc(got, func(v string) bool { return strings.Contains(v, c.falla) }) {
				t.Fatalf("esperaba un error con %q; got %q", c.falla, got)
			}
		})
	}
}
