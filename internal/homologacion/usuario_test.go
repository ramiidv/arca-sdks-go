package homologacion

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func base(cambios map[string]string) map[string]string {
	vars := map[string]string{"ARCA_TEST_CUIT": "20-12345678-6", "ARCA_TEST_CERT": "no-existe.crt", "ARCA_TEST_KEY": "no-existe.key"}
	maps.Copy(vars, cambios)
	return vars
}

func TestLeerUsuario(t *testing.T) {
	u, err := LeerUsuario(base(nil), false)
	if err != nil {
		t.Fatal(err)
	}
	if u.CUIT != "20123456786" || u.DocNro() != 20123456786 || u.Monotributo || !u.SinPerfil || u.PtoVta != 1 || len(u.Servicios) != 0 ||
		filepath.Base(u.ticketsDir) != "arca-test-tickets" {
		t.Errorf("valores por defecto: %+v", u)
	}
	u, err = LeerUsuario(base(map[string]string{
		"ARCA_TEST_PERFIL": "monotributo", "ARCA_TEST_SERVICES": " wsfe, ,wscdc,", "ARCA_TEST_PTO_VTA": "3", "ARCA_TEST_TICKETS_DIR": "t",
	}), false)
	if err != nil {
		t.Fatal(err)
	}
	if !u.Monotributo || u.SinPerfil || u.PtoVta != 3 || !slices.Equal(u.Servicios, []string{"wsfe", "wscdc"}) || u.ticketsDir != "t" {
		t.Errorf("%+v", u)
	}

	for _, falta := range []string{"ARCA_TEST_CUIT", "ARCA_TEST_CERT", "ARCA_TEST_KEY"} {
		if u, err := LeerUsuario(base(map[string]string{falta: ""}), false); u != nil || err != nil {
			t.Errorf("sin %s: %v, %v", falta, u, err)
		}
	}
	// Los errores nombran la variable y no muestran la CUIT.
	for variable, valor := range map[string]string{"CUIT": "2012345678", "PERFIL": "exento", "PTO_VTA": "0"} {
		_, err := LeerUsuario(base(map[string]string{"ARCA_TEST_" + variable: valor}), false)
		if err == nil || !strings.HasPrefix(err.Error(), "ARCA_TEST_"+variable+" ") || strings.Contains(err.Error(), "2012345678") {
			t.Errorf("%s=%s: %v", variable, valor, err)
		}
	}
}

func TestLeerContraparte(t *testing.T) {
	if u, err := LeerUsuario(base(nil), true); u != nil || err != nil {
		t.Errorf("las del principal no son de la contraparte: %v, %v", u, err)
	}
	vars := map[string]string{}
	for k, v := range base(nil) {
		vars[strings.Replace(k, "ARCA_TEST_", "ARCA_TEST_CONTRAPARTE_", 1)] = v
	}
	if u, err := LeerUsuario(vars, true); err != nil || u == nil || u.CUIT != "20123456786" {
		t.Errorf("contraparte: %v, %v", u, err)
	}
}

func TestCombinar(t *testing.T) {
	env := "# comentario\nARCA_TEST_CUIT=1\nexport ARCA_TEST_KEY = \"una ruta\"\r\nOTRA=x\nARCA_TEST_SERVICES='wsfe'\nARCA_TEST_PERFIL\n"
	got := combinar(env, []string{"ARCA_TEST_CUIT= 2 ", "HOME=/x", "ARCA_TEST_SERVICES="})
	want := map[string]string{"ARCA_TEST_CUIT": "2", "ARCA_TEST_KEY": "una ruta", "ARCA_TEST_SERVICES": ""}
	if !maps.Equal(got, want) {
		t.Errorf("%v", got)
	}
}

func TestPEM(t *testing.T) {
	if got, err := pem(`-----BEGIN X-----\nAAAA`); err != nil || got != "-----BEGIN X-----\nAAAA" {
		t.Errorf("%q, %v", got, err)
	}
	if got, err := pem("go.mod"); err != nil || !strings.HasPrefix(got, "module ") {
		t.Errorf("ruta desde la raíz: %q, %v", got, err)
	}
	if _, err := pem(filepath.Join(t.TempDir(), "no-existe")); err == nil {
		t.Error("un archivo que no existe no dio error")
	}
}

// Los hosts permitidos son los de homologación de los servicios del SDK.
func TestHosts(t *testing.T) {
	dir, err := raiz()
	if err != nil {
		t.Fatal(err)
	}
	archivos, err := filepath.Glob(filepath.Join(dir, "*", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	// El host completo: padron arma el suyo por partes, y es uno de los otros.
	testing := regexp.MustCompile(`Testing(?::| =)\s+"https://([\w-]+\.[^/"]+)`)
	var encontrados []string
	for _, f := range archivos {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f) //nolint:gosec // archivos del repo
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range testing.FindAllStringSubmatch(string(b), -1) {
			encontrados = append(encontrados, m[1])
		}
	}
	slices.Sort(encontrados)
	if got, want := slices.Compact(encontrados), slices.Sorted(slices.Values(hosts)); !slices.Equal(got, want) {
		t.Errorf("hosts de los servicios:\n  %v\nhosts permitidos:\n  %v", got, want)
	}
}
