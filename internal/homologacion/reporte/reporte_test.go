package main

import (
	"maps"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

func vars(cambios map[string]string) map[string]string {
	v := map[string]string{
		"ARCA_TEST_CUIT": "20-12345678-6", "ARCA_TEST_CERT": "certs/ri.crt", "ARCA_TEST_KEY": "certs/ri.key",
		"ARCA_TEST_PERFIL": "ri", "ARCA_TEST_SERVICES": "wsfe,wscdc",
	}
	maps.Copy(v, cambios)
	return v
}

func contraparte(perfil string) map[string]string {
	return vars(map[string]string{
		"ARCA_TEST_CONTRAPARTE_CUIT": "27111111111", "ARCA_TEST_CONTRAPARTE_CERT": "x", "ARCA_TEST_CONTRAPARTE_KEY": "x",
		"ARCA_TEST_CONTRAPARTE_PERFIL": perfil, "ARCA_TEST_CONTRAPARTE_SERVICES": "wsfe",
	})
}

const salidaDeTests = `
{"Action":"start","Package":"m/cdc"}
{"Action":"run","Package":"m/cdc","Test":"TestHomologacion"}
{"Action":"run","Package":"m/cdc","Test":"TestHomologacion/Status"}
{"Action":"output","Package":"m/cdc","Test":"TestHomologacion/Status","Output":"=== RUN   Status\n"}
{"Action":"pass","Package":"m/cdc","Test":"TestHomologacion/Status"}
{"Action":"skip","Package":"m/cdc","Test":"TestHomologacion"}
{"Action":"pass","Package":"m/cdc"}
{"Action":"pass","Package":"m/common"}
{"Action":"skip","Package":"m/examples/x"}
{"Action":"run","Package":"m/facturacion","Test":"TestHomologacion"}
{"Action":"run","Package":"m/facturacion","Test":"TestHomologacion/factura_A_|_B"}
{"Action":"fail","Package":"m/facturacion","Test":"TestHomologacion/factura_A_|_B"}
{"Action":"run","Package":"m/facturacion","Test":"TestHomologacion/notas"}
{"Action":"run","Package":"m/facturacion","Test":"TestHomologacion/notas/crédito"}
{"Action":"fail","Package":"m/facturacion","Test":"TestHomologacion"}
{"Action":"fail","Package":"m/facturacion"}
{"Action":"run","Package":"m/padron","Test":"TestHomologacion"}
{"Action":"skip","Package":"m/padron","Test":"TestHomologacion"}
{"Action":"pass","Package":"m/padron"}
{"Action":"run","Package":"m/sire","Test":"TestHomologacion"}
{"Action":"run","Package":"m/sire","Test":"TestHomologacion/Status"}
{"Action":"pass","Package":"m/sire","Test":"TestHomologacion/Status"}
{"Action":"fail","Package":"m/sire","Test":"TestHomologacion"}
{"Action":"fail","Package":"m/sire"}
{"ImportPath":"m/agro","Action":"build-output","Output":"no compila\n"}
{"ImportPath":"m/agro","Action":"build-fail"}
{"Action":"fail","Package":"m/agro","FailedBuild":"m/agro"}
`

func generar(t *testing.T, v map[string]string, c corrida) (string, error) {
	t.Helper()
	u, err := leerUsuarios(v)
	if err != nil {
		t.Fatal(err)
	}
	fecha, err := common.ParseFecha("2026-11-19")
	if err != nil {
		t.Fatal(err)
	}
	c.usuarios, c.fecha, c.commit, c.version = u, fecha, "abc1234", "go1.27.5"
	return c.reporte(v)
}

func TestReporte(t *testing.T) {
	var texto strings.Builder
	paquetes, err := leerEventos(strings.NewReader(salidaDeTests), &texto)
	if err != nil {
		t.Fatal(err)
	}
	if texto.String() != "=== RUN   Status\nno compila\n" {
		t.Errorf("salida de los tests: %q", texto.String())
	}
	got, err := generar(t, vars(nil), corrida{paquetes: paquetes})
	if err != nil {
		t.Fatal(err)
	}
	const want = `### 2026-11-19 · ri

- Commit: ` + "`abc1234`" + `
- Go: go1.27.5
- Servicios autorizados: wscdc, wsfe
- Resultado: 2 pasaron, 4 fallaron, 2 salteados

<details><summary>Detalle por test</summary>

| Paquete | Test | Resultado |
| --- | --- | --- |
| cdc | (los demás) | salteado |
| cdc | Status | pasó |
| facturacion | factura A \| B | falló |
| facturacion | notas/crédito | no terminó |
| padron | TestHomologacion | salteado |
| sire | TestHomologacion | falló |
| sire | Status | pasó |
| agro | (paquete) | falló |

</details>
`
	if got != want {
		t.Errorf("reporte:\n%s", got)
	}
}

func TestReporteConCruces(t *testing.T) {
	got, err := generar(t, contraparte("monotributo"), corrida{sucio: true, interrumpida: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"### 2026-11-19 · ri + monotributo (cruces)\n", "autorizados: ri: wscdc, wsfe; monotributo: wsfe\n",
		"(con cambios sin commitear)", "La corrida se interrumpió",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en:\n%s", want, got)
		}
	}
	// Con dos del mismo perfil no hay cruces.
	if got, err = generar(t, contraparte("ri"), corrida{}); err != nil || !strings.Contains(got, "· ri\n") {
		t.Errorf("%v\n%s", err, got)
	}
}

func TestReporteSinDatosPrivados(t *testing.T) {
	for _, nombre := range []string{
		"a 20123456786", "a 20-12345678-6", "a 30712345671", "x30-71234567-1", "a 27-11111111-1", "-----BEGIN CERTIFICATE-----",
	} {
		p := []paquete{{ruta: "m/cdc", tests: []test{{nombre: nombre, resultado: paso}}}}
		if got, err := generar(t, contraparte("monotributo"), corrida{paquetes: p}); err == nil {
			t.Errorf("%s: se generó\n%s", nombre, got)
		}
	}
}

func TestLeerUsuariosIncompletos(t *testing.T) {
	for want, v := range map[string]map[string]string{
		"faltan ARCA_TEST_CERT":                 vars(map[string]string{"ARCA_TEST_KEY": ""}),
		"falta ARCA_TEST_PERFIL":                vars(map[string]string{"ARCA_TEST_PERFIL": ""}),
		"ARCA_TEST_PERFIL debe":                 vars(map[string]string{"ARCA_TEST_PERFIL": "exento"}),
		"falta ARCA_TEST_CONTRAPARTE_PERFIL":    contraparte(""),
		"ARCA_TEST_CONTRAPARTE_PERFIL debe ser": contraparte("exento"),
	} {
		if _, err := leerUsuarios(v); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("error %v, se esperaba %q", err, want)
		}
	}
}

func TestLeerEventosInvalidos(t *testing.T) {
	if _, err := leerEventos(strings.NewReader("FAIL"), &strings.Builder{}); err == nil {
		t.Error("una salida que no es JSON no dio error")
	}
}
