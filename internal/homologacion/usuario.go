package homologacion

import (
	"errors"
	"fmt"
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
	// SinPerfil dice que no se indicó el perfil y se asumió un responsable
	// inscripto.
	SinPerfil bool
	PtoVta    int
	// Servicios son los autorizados al certificado.
	Servicios []string

	cert, key  string
	ticketsDir string
}

var cuitRE = regexp.MustCompile(`^\d{11}$`)

// Prefijos de las variables de cada usuario.
const (
	prefijo            = "ARCA_TEST_"
	prefijoContraparte = prefijo + "CONTRAPARTE_"
)

// Principal devuelve el usuario de prueba, o saltea el test si no está
// configurado.
func Principal(t testing.TB) *Usuario {
	t.Helper()
	u := usuario(t, variables(t), prefijo)
	if u == nil {
		t.Skip("faltan ARCA_TEST_CUIT, ARCA_TEST_CERT y ARCA_TEST_KEY")
	}
	return u
}

// Cruce devuelve un responsable inscripto y un monotributista, para las pruebas
// que necesitan a los dos: el principal y la contraparte, que tiene las mismas
// variables con el prefijo ARCA_TEST_CONTRAPARTE_. Saltea el test si falta alguno.
func Cruce(t testing.TB) (ri, mono *Usuario) {
	t.Helper()
	ri = Principal(t)
	mono = usuario(t, variables(t), prefijoContraparte)
	if mono == nil || ri.Monotributo == mono.Monotributo {
		t.Skip("hacen falta un responsable inscripto y un monotributista: uno en ARCA_TEST_* y el otro en ARCA_TEST_CONTRAPARTE_*")
	}
	if ri.Monotributo {
		ri, mono = mono, ri
	}
	return ri, mono
}

func variables(t testing.TB) map[string]string {
	t.Helper()
	vars, err := Variables()
	if err != nil {
		t.Fatal(err)
	}
	return vars
}

// usuario devuelve el usuario con el prefijo indicado y su certificado, o nil si
// no está configurado.
func usuario(t testing.TB, vars map[string]string, prefijo string) *Usuario {
	t.Helper()
	u, err := LeerUsuario(vars, prefijo == prefijoContraparte)
	if err != nil {
		t.Fatal(err)
	}
	if u == nil {
		return nil
	}
	for nombre, dst := range map[string]*string{"CERT": &u.cert, "KEY": &u.key} {
		if *dst, err = pem(vars[prefijo+nombre]); err != nil {
			t.Fatalf("%s%s: %v", prefijo, nombre, err)
		}
	}
	return u
}

// LeerUsuario lee de las variables al usuario principal o a la contraparte, sin
// abrir el certificado ni la clave. Devuelve nil si falta el certificado, la clave
// o la CUIT. Los errores nombran la variable, nunca su valor.
func LeerUsuario(vars map[string]string, contraparte bool) (*Usuario, error) {
	p := prefijo
	if contraparte {
		p = prefijoContraparte
	}
	if vars[p+"CERT"] == "" || vars[p+"KEY"] == "" || vars[p+"CUIT"] == "" {
		return nil, nil
	}
	u := &Usuario{CUIT: strings.ReplaceAll(vars[p+"CUIT"], "-", ""), PtoVta: 1, ticketsDir: vars[p+"TICKETS_DIR"]}
	if !cuitRE.MatchString(u.CUIT) {
		return nil, fmt.Errorf("%sCUIT debe ser una CUIT de 11 dígitos", p)
	}
	switch vars[p+"PERFIL"] {
	case "":
		u.SinPerfil = true
	case "ri":
	case "monotributo":
		u.Monotributo = true
	default:
		return nil, fmt.Errorf("%sPERFIL debe ser ri o monotributo", p)
	}
	if v := vars[p+"PTO_VTA"]; v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("%sPTO_VTA debe ser un punto de venta", p)
		}
		u.PtoVta = n
	}
	for s := range strings.SplitSeq(vars[p+"SERVICES"], ",") {
		if s = strings.TrimSpace(s); s != "" {
			u.Servicios = append(u.Servicios, s)
		}
	}
	if u.ticketsDir == "" {
		u.ticketsDir = filepath.Join(os.TempDir(), "arca-test-tickets")
	}
	return u, nil
}

// DocNro es la CUIT como número, para usarla de receptor.
func (u *Usuario) DocNro() int64 {
	n, _ := strconv.ParseInt(u.CUIT, 10, 64) // siempre son 11 dígitos
	return n
}

// Requiere saltea el test si el certificado no está autorizado en un servicio.
func (u *Usuario) Requiere(t testing.TB, servicio string) {
	t.Helper()
	if !slices.Contains(u.Servicios, servicio) {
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
	return variables(t)[prefijo+nombre]
}

// Variables devuelve las ARCA_TEST_* del entorno y del .env de la raíz del repo.
func Variables() (map[string]string, error) {
	dir, err := raiz()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(dir, ".env")) //nolint:gosec // siempre es el .env del repo
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return combinar(string(b), os.Environ()), nil
}

// combinar junta las ARCA_TEST_* de un .env y del entorno, que tiene prioridad.
func combinar(env string, entorno []string) map[string]string {
	vars := map[string]string{}
	for linea := range strings.Lines(env) {
		k, v, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(linea), "export "), "=")
		if k = strings.TrimSpace(k); ok && strings.HasPrefix(k, prefijo) {
			vars[k] = strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	for _, e := range entorno {
		if k, v, _ := strings.Cut(e, "="); strings.HasPrefix(k, prefijo) {
			vars[k] = strings.TrimSpace(v)
		}
	}
	return vars
}

// raiz devuelve el directorio de go.mod.
func raiz() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "", errors.New("no se encontró go.mod")
		}
		dir = padre
	}
}

// pem devuelve el valor si ya es un PEM o, si no, el contenido del archivo. Una
// ruta relativa es respecto de la raíz del repo.
func pem(v string) (string, error) {
	if strings.Contains(v, "-----BEGIN") {
		return strings.ReplaceAll(v, `\n`, "\n"), nil
	}
	if !filepath.IsAbs(v) {
		dir, err := raiz()
		if err != nil {
			return "", err
		}
		v = filepath.Join(dir, v)
	}
	b, err := os.ReadFile(v) //nolint:gosec // la ruta la indica quien corre los tests
	if err != nil {
		return "", errors.New("no se pudo leer el archivo")
	}
	return string(b), nil
}
