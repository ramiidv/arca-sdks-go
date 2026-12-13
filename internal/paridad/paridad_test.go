package main

import (
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const raiz = "../.."

// El control que no necesita TS: la tabla cubre todas las operaciones de los
// WSDL y el código usa las que figuran como implementadas.
func TestTablaDelRepo(t *testing.T) {
	goFS := os.DirFS(raiz)
	tab, err := leerTabla(goFS)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range controlarGo(tab, goFS) {
		t.Error(d)
	}
	ref, err := os.ReadFile(raiz + "/testdata/REF")
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{40}\n$`).Match(ref) {
		t.Errorf("testdata/REF tiene que ser un commit: %q, %v", ref, err)
	}
}

const wsdlPrueba = `<definitions xmlns="http://schemas.xmlsoap.org/wsdl/">
  <portType name="Soap"><operation name="getPersona"/><operation name="getPersona_v2"/><operation name="dummy"/></portType>
  <portType name="HttpGet"><operation name="dummy"/></portType>
  <binding name="b"><operation name="soloEnElBinding"/></binding>
</definitions>`

// repos arma un módulo de Go y un checkout de TS que coinciden. En TS,
// getPersona es el nombre del método que llama a getPersona_v2.
func repos() (goFS, tsFS fstest.MapFS) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	goFS = fstest.MapFS{
		archivoTabla: file(`{"servicios": [{"nombre": "demo", "paqueteTS": "packages/demo", "paqueteGo": "demo", "wsdl": [{
			"archivo": "a5.wsdl", "clientes": ["src/a5.ts", "src/base.ts"], "implementadas": ["dummy", "getPersona_v2"],
			"excluidas": {"getPersona": "TS usa la v2"}}]}], "pendientes": ["packages/otro/wsdl/otro.wsdl"]}`),
		"testdata/wsdl/a5.wsdl": file(wsdlPrueba),
		"demo/demo.go":          file("package demo\n\n// Usa \"comentada\".\nfunc f() []string { return []string{\"dummy\", `getPersona_v2`} }\n"),
		"demo/demo_test.go":     file("package demo\n\nconst x = \"soloEnTests\"\n"),
	}
	tsFS = fstest.MapFS{
		"packages/demo/wsdl/a5.wsdl": file(wsdlPrueba),
		"packages/demo/src/a5.ts": file(`// No usar 'getPersona'.
			export class A5 { async getPersona(id: string) { return this.call('getPersona_v2', { id }); } }`),
		"packages/demo/src/base.ts":    file("/* `getPersona` */ export const d = () => call(`dummy`);"),
		"packages/otro/wsdl/otro.wsdl": file(wsdlPrueba),
	}
	return goFS, tsFS
}

func controlar(t *testing.T, goFS, tsFS fstest.MapFS) []string {
	t.Helper()
	tab, err := leerTabla(goFS)
	if err != nil {
		t.Fatal(err)
	}
	return append(controlarGo(tab, goFS), controlarTS(tab, goFS, tsFS)...)
}

func TestControles(t *testing.T) {
	// cambiar reemplaza un texto, que tiene que estar.
	cambiar := func(fsys fstest.MapFS, name, old, repl string) {
		s := string(fsys[name].Data)
		if !strings.Contains(s, old) {
			t.Fatalf("%s no contiene %q", name, old)
		}
		fsys[name] = &fstest.MapFile{Data: []byte(strings.Replace(s, old, repl, 1))}
	}
	const a5, tsA5 = "testdata/wsdl/a5.wsdl", "packages/demo/wsdl/a5.wsdl"
	nuevaOp := func(fsys fstest.MapFS, name string) {
		cambiar(fsys, name, `<operation name="dummy"/>`, `<operation name="dummy"/><operation name="nueva"/>`)
	}
	for nombre, c := range map[string]struct {
		cambio func(goFS, tsFS fstest.MapFS)
		want   []string
	}{
		"iguales": {func(_, _ fstest.MapFS) {}, nil},
		"un byte del WSDL": {func(g, _ fstest.MapFS) { cambiar(g, a5, "  <portType", " <portType") },
			[]string{"demo: a5.wsdl no es igual al de TS (packages/demo/wsdl/a5.wsdl)"}},
		"operación borrada de la tabla": {func(g, _ fstest.MapFS) { cambiar(g, archivoTabla, `"dummy", `, "") },
			[]string{"demo (a5.wsdl): la operación dummy del WSDL no está en la tabla", "demo (a5.wsdl): TS implementa dummy y Go no"}},
		"operación nueva en TS": {func(_, ts fstest.MapFS) {
			nuevaOp(ts, tsA5)
			cambiar(ts, "packages/demo/src/a5.ts", "getPersona_v2'", "getPersona_v2', 'nueva'")
		}, []string{"demo: a5.wsdl no es igual al de TS (packages/demo/wsdl/a5.wsdl)", "demo (a5.wsdl): TS implementa nueva y Go no"}},
		"implementada que Go no usa": {func(g, _ fstest.MapFS) { cambiar(g, "demo/demo.go", `"dummy", `, "") },
			[]string{"demo (a5.wsdl): dummy figura como implementada, pero el paquete demo no la usa"}},
		"un literal solo en los tests no cuenta": {func(g, _ fstest.MapFS) {
			cambiar(g, "demo/demo.go", `"dummy", `, "")
			cambiar(g, "demo/demo_test.go", "soloEnTests", "dummy")
		}, []string{"demo (a5.wsdl): dummy figura como implementada, pero el paquete demo no la usa"}},
		"implementada que TS no usa": {func(g, _ fstest.MapFS) {
			cambiar(g, archivoTabla, `["dummy", `, `["dummy", "getPersona", `)
			cambiar(g, archivoTabla, `"excluidas": {"getPersona": "TS usa la v2"}`, `"excluidas": {}`)
			cambiar(g, "demo/demo.go", `"dummy", `, `"dummy", "getPersona", `)
		}, []string{"demo (a5.wsdl): Go implementa getPersona y TS no"}},
		"excluida que TS implementa": {func(_, ts fstest.MapFS) { cambiar(ts, "packages/demo/src/a5.ts", "getPersona_v2'", "getPersona'") },
			[]string{"demo (a5.wsdl): TS implementa getPersona y Go no", "demo (a5.wsdl): Go implementa getPersona_v2 y TS no"}},
		"excluida sin motivo": {func(g, _ fstest.MapFS) { cambiar(g, archivoTabla, "TS usa la v2", " ") },
			[]string{"demo (a5.wsdl): getPersona está excluida sin motivo"}},
		"excluida e implementada": {func(g, _ fstest.MapFS) {
			cambiar(g, archivoTabla, `{"getPersona": "TS usa la v2"`, `{"getPersona": "x", "dummy": "x"`)
		},
			[]string{"demo (a5.wsdl): dummy está como implementada y como excluida"}},
		"operación que no existe": {func(g, _ fstest.MapFS) {
			cambiar(g, archivoTabla, `{"getPersona": "TS usa la v2"`, `{"getPersona": "x", "soloEnElBinding": "x"`)
		}, []string{"demo (a5.wsdl): soloEnElBinding está en la tabla pero no en el WSDL"}},
		"WSDL nuevo en TS": {func(_, ts fstest.MapFS) { ts["packages/nuevo/wsdl/n.wsdl"] = ts[tsA5] },
			[]string{"packages/nuevo/wsdl/n.wsdl está en TS y no en la tabla"}},
		"pendiente que no existe": {func(_, ts fstest.MapFS) { delete(ts, "packages/otro/wsdl/otro.wsdl") },
			[]string{"packages/otro/wsdl/otro.wsdl está en pendientes pero no existe en TS"}},
		"portado y pendiente": {func(g, _ fstest.MapFS) {
			cambiar(g, archivoTabla, `["packages/otro/`, `["packages/demo/wsdl/a5.wsdl", "packages/otro/`)
		}, []string{"demo: packages/demo/wsdl/a5.wsdl está en un servicio y también en pendientes"}},
		"sin el cliente de TS": {func(_, ts fstest.MapFS) { delete(ts, "packages/demo/src/base.ts") },
			[]string{"demo (a5.wsdl): open packages/demo/src/base.ts: file does not exist"}},
	} {
		t.Run(nombre, func(t *testing.T) {
			goFS, tsFS := repos()
			c.cambio(goFS, tsFS)
			if got := controlar(t, goFS, tsFS); !slices.Equal(got, c.want) {
				t.Errorf("diferencias:\n%s\nse esperaba:\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

func TestLiteralesTS(t *testing.T) {
	src := "const a = 'uno'; // 'no1'\n" +
		"/* \"no2\" */ const b = \"d\\\"os\"; call(`tres`);\n" +
		"const u = 'http://x'; const r = /['\"/]/g.test(x) ? 'cuatro' : x / 2 / 'cinco'.length;\n" +
		"const t = `a${f({ k: 'seis' }, `siete`)}b`; /'/; const z = fn(a) / 1; return /\\/'/.exec('ocho');\n" +
		"const e = ''; 'último"
	want := []string{"uno", `d\"os`, "tres", "http://x", "cuatro", "cinco", "seis", "siete", "a${f({ k: 'seis' }, `siete`)}b", "ocho", "", "último"}
	if got := literalesTS(src); !slices.Equal(got, want) {
		t.Errorf("literales %q\nse esperaba %q", got, want)
	}
}

// Ningún archivo cortado hace entrar en pánico al escáner.
func FuzzLiteralesTS(f *testing.F) {
	for _, s := range []string{"`${", "'\\", "/[", "/*", "`a${`b${'c'}`}`", "}{", "\\"} {
		f.Add(s)
	}
	f.Fuzz(func(_ *testing.T, src string) { literalesTS(src) })
}

func TestRun(t *testing.T) {
	goFS, tsFS := repos()
	goDir, tsDir := t.TempDir(), t.TempDir()
	if err := os.CopyFS(goDir, goFS); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(tsDir, tsFS); err != nil {
		t.Fatal(err)
	}
	for nombre, c := range map[string]struct {
		args []string
		want int
		out  string
	}{
		"iguales":   {[]string{"-go", goDir, "-ts", tsDir}, 0, "Sin diferencias: 1 servicios controlados"},
		"distintos": {[]string{"-go", goDir, "-ts", goDir}, 1, "- demo: "},
		"sin -ts":   {nil, 2, ""},
		"sin tabla": {[]string{"-go", tsDir, "-ts", tsDir}, 2, ""},
	} {
		var out strings.Builder
		if got := run(c.args, &out, io.Discard); got != c.want || !strings.Contains(out.String(), c.out) {
			t.Errorf("%s: %d, %q", nombre, got, out.String())
		}
	}
}
