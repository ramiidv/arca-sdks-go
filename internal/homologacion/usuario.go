//go:build integration

package homologacion

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// Usuario es un contribuyente de prueba, con las variables ARCA_TEST_* del
// entorno o del archivo .env de la raíz del repo (las del entorno tienen
// prioridad):
//
//   - ARCA_TEST_CUIT, ARCA_TEST_CERT y ARCA_TEST_KEY (PEM o la ruta al
//     archivo): obligatorias; sin ellas los tests se saltean.
//   - ARCA_TEST_SERVICES: servicios autorizados al certificado, separados por
//     comas. Los tests de los demás se saltean.
//   - ARCA_TEST_PERFIL: "ri" (por defecto) o "monotributo".
//   - ARCA_TEST_PTO_VTA: punto de venta (por defecto, 1).
//   - ARCA_TEST_TICKETS_DIR: dónde se guardan los tickets (por defecto,
//     arca-test-tickets en el directorio temporal).
type Usuario struct {
	CUIT        string
	Monotributo bool
	PtoVta      int

	servicios  []string
	cert, key  string
	ticketsDir string
}

var cuitRE = regexp.MustCompile(`^\d{11}$`)

// Principal devuelve el usuario de prueba, o saltea el test si no está
// configurado.
func Principal(t testing.TB) *Usuario {
	t.Helper()
	cert, key, cuit := Var(t, "CERT"), Var(t, "KEY"), Var(t, "CUIT")
	if cert == "" || key == "" || cuit == "" {
		t.Skip("faltan ARCA_TEST_CUIT, ARCA_TEST_CERT y ARCA_TEST_KEY")
	}
	u := &Usuario{CUIT: strings.ReplaceAll(cuit, "-", ""), PtoVta: 1, cert: pem(t, "CERT", cert), key: pem(t, "KEY", key), ticketsDir: Var(t, "TICKETS_DIR")}
	// Los errores nombran la variable, nunca su valor.
	if !cuitRE.MatchString(u.CUIT) {
		t.Fatal("ARCA_TEST_CUIT debe ser una CUIT de 11 dígitos")
	}
	switch Var(t, "PERFIL") {
	case "", "ri":
	case "monotributo":
		u.Monotributo = true
	default:
		t.Fatal("ARCA_TEST_PERFIL debe ser ri o monotributo")
	}
	if v := Var(t, "PTO_VTA"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			t.Fatal("ARCA_TEST_PTO_VTA debe ser un punto de venta")
		}
		u.PtoVta = n
	}
	for s := range strings.SplitSeq(Var(t, "SERVICES"), ",") {
		u.servicios = append(u.servicios, strings.TrimSpace(s))
	}
	if u.ticketsDir == "" {
		u.ticketsDir = filepath.Join(os.TempDir(), "arca-test-tickets")
	}
	return u
}

// Requiere saltea el test si el certificado no está autorizado en un servicio.
func (u *Usuario) Requiere(t testing.TB, servicio string) {
	t.Helper()
	if !slices.Contains(u.servicios, servicio) {
		t.Skipf("%s no está en ARCA_TEST_SERVICES", servicio)
	}
}

// Config devuelve la configuración de los SDK. Los tickets se conservan entre
// corridas a propósito: WSAA rechaza un login mientras el ticket anterior siga
// vigente.
func (u *Usuario) Config() arca.Config {
	return arca.Config{
		CUIT: u.CUIT, Cert: u.cert, Key: u.key,
		HTTPClient:    clienteHTTP(),
		TicketStorage: wsaa.NewFileTicketStorage(u.ticketsDir),
	}
}

// Var devuelve la variable ARCA_TEST_{nombre}, del entorno o del .env, o "".
func Var(t testing.TB, nombre string) string {
	t.Helper()
	nombre = "ARCA_TEST_" + nombre
	if v, ok := os.LookupEnv(nombre); ok {
		return strings.TrimSpace(v)
	}
	f, err := os.Open(filepath.Join(raiz(t), ".env"))
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for sc := bufio.NewScanner(f); sc.Scan(); {
		k, v, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(sc.Text()), "export "), "=")
		if ok && strings.TrimSpace(k) == nombre {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

// raiz devuelve el directorio de go.mod.
func raiz(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			t.Fatal("no se encontró go.mod")
		}
		dir = padre
	}
}

// pem devuelve el valor si ya es un PEM o, si no, el contenido del archivo. Una
// ruta relativa es respecto de la raíz del repo.
func pem(t testing.TB, nombre, v string) string {
	t.Helper()
	if strings.Contains(v, "-----BEGIN") {
		return strings.ReplaceAll(v, `\n`, "\n")
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(raiz(t), v)
	}
	b, err := os.ReadFile(v) //nolint:gosec // la ruta la indica quien corre los tests
	if err != nil {
		t.Fatalf("no se pudo leer el archivo de ARCA_TEST_%s", nombre)
	}
	return string(b)
}
