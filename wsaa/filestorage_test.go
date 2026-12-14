//go:build unix

package wsaa_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

var ticketPrueba = wsaa.Ticket{Token: "T", Sign: "S", ExpirationTime: time.Now().Add(time.Hour).UTC().Truncate(time.Millisecond)}

// leerTicket lee key y devuelve lo que se informó con report.
func leerTicket(t *testing.T, s *wsaa.FileTicketStorage, key string) (*wsaa.Ticket, []error) {
	t.Helper()
	var informados []error
	got, err := s.Get(t.Context(), key, func(err error) { informados = append(informados, err) })
	if err != nil {
		t.Fatal(err)
	}
	return got, informados
}

func poner(t *testing.T, s *wsaa.FileTicketStorage, key string) {
	t.Helper()
	if err := s.Set(t.Context(), key, ticketPrueba); err != nil {
		t.Fatal(err)
	}
}

func modo(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func crearDir(t *testing.T, mode os.FileMode) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "tickets")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, mode); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestFileStorage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "tickets")
	s := wsaa.NewFileTicketStorage(dir)
	if got, _ := leerTicket(t, s, "homo:abc:wsfe"); got != nil {
		t.Error("sin directorio no hay ticket")
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("Get no tiene que crear el directorio")
	}
	poner(t, s, "homo:abc:wsfe")
	if got, _ := leerTicket(t, s, "homo:abc:wsfe"); got == nil || *got != ticketPrueba {
		t.Errorf("se leyó %v", got)
	}
	if got, _ := leerTicket(t, s, "homo:abc:wsfex"); got != nil {
		t.Error("otra key no tiene ticket")
	}
	path := filepath.Join(dir, "homo_abc_wsfe.json")
	if modo(t, path) != 0o600 || modo(t, dir) != 0o700 {
		t.Errorf("permisos %o y %o", modo(t, path), modo(t, dir))
	}

	// El directorio se borra mientras el proceso corre.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	poner(t, s, "homo:abc:wsfe")

	for range 2 { // borrar lo que no existe no es un error
		if err := s.Delete(t.Context(), "homo:abc:wsfe"); err != nil {
			t.Error(err)
		}
	}
	if got, _ := leerTicket(t, s, "homo:abc:wsfe"); got != nil {
		t.Error("no se borró")
	}
}

func TestFileStorageConcurrente(t *testing.T) {
	dir := crearDir(t, 0o755)
	s := wsaa.NewFileTicketStorage(dir)
	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() {
			if err := s.Set(t.Context(), []string{"a", "b"}[i%2], ticketPrueba); err != nil {
				t.Error(err)
			}
			if got, err := s.Get(t.Context(), "a", nil); err != nil || (got != nil && *got != ticketPrueba) {
				t.Errorf("lectura a medio escribir: %v, %v", got, err)
			}
		})
	}
	wg.Wait()
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Errorf("quedaron %v, %v", files, err)
	}
	if modo(t, dir) != 0o700 {
		t.Errorf("permisos del directorio %o", modo(t, dir))
	}
}

func TestFileStorageDirectorioRechazado(t *testing.T) {
	falla := func(t *testing.T, dir, want string) {
		t.Helper()
		s := wsaa.NewFileTicketStorage(dir)
		if err := s.Set(t.Context(), "k", ticketPrueba); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Set: %v; se esperaba %q", err, want)
		}
		if _, err := s.Get(t.Context(), "k", nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Get: %v; se esperaba %q", err, want)
		}
	}
	t.Run("symlink", func(t *testing.T) {
		destino := crearDir(t, 0o700)
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(destino, link); err != nil {
			t.Fatal(err)
		}
		falla(t, link, "symlink")
		if files, _ := os.ReadDir(destino); len(files) != 0 {
			t.Error("se escribió a través del symlink")
		}
		// El cliente lo informa y se loguea igual.
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{TicketStorage: wsaa.NewFileTicketStorage(link)}, ok("T1"))
			e.token(t, "wsfe", "T1")
			if n := e.tipos()["auth:storage-error"]; n != 2 {
				t.Errorf("%d errores de storage informados", n)
			}
		})
	})
	t.Run("de otro usuario", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("root es dueño de /usr")
		}
		falla(t, "/usr", "otro usuario")
	})
	t.Run("no es un directorio", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "archivo")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := wsaa.NewFileTicketStorage(file).Get(t.Context(), "k", nil); err == nil || !strings.Contains(err.Error(), "no es un directorio") {
			t.Error(err)
		}
	})
	t.Run("directorio actual: no se le cambian los permisos", func(t *testing.T) {
		dir := crearDir(t, 0o770)
		t.Chdir(dir)
		falla(t, dir, "pueden escribir")
		if modo(t, dir) != 0o770 {
			t.Errorf("permisos %o", modo(t, dir))
		}
		if err := os.Chmod(dir, 0o750); err != nil { //nolint:gosec // es lo que se prueba
			t.Fatal(err)
		}
		poner(t, wsaa.NewFileTicketStorage(dir), "k")
		if modo(t, dir) != 0o750 {
			t.Errorf("permisos %o", modo(t, dir))
		}
	})
}

func TestFileStorageArchivoIgnorado(t *testing.T) {
	for name, tc := range map[string]struct {
		preparar func(dir, path string) error
		want     string
	}{
		"symlink": {func(dir, path string) error { return os.Symlink(filepath.Join(dir, "otro.json"), path) }, "ignorado"},
		"FIFO":    {func(_, path string) error { return syscall.Mkfifo(path, 0o600) }, "ignorado"},
		"más de 1 MB": {func(_, path string) error {
			data, err := json.Marshal(map[string]any{
				"token": "T", "sign": "S", "expirationTime": ticketPrueba.ExpirationTime, "pad": strings.Repeat("x", 1<<20)})
			if err != nil {
				return err
			}
			return os.WriteFile(path, data, 0o600)
		}, "hasta 1 MB"},
		"JSON corrupto": {func(_, path string) error { return os.WriteFile(path, []byte("CONTENIDO_SECRETO{"), 0o600) }, "corrupto"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "tickets")
			s := wsaa.NewFileTicketStorage(dir)
			poner(t, s, "otro")
			path := filepath.Join(dir, "k.json")
			if err := tc.preparar(dir, path); err != nil {
				t.Fatal(err)
			}
			got, informados := leerTicket(t, s, "k")
			if got != nil || len(informados) != 1 || !strings.Contains(informados[0].Error(), tc.want) ||
				strings.Contains(informados[0].Error(), "CONTENIDO") {
				t.Errorf("%v, %v", got, informados)
			}
			if _, err := os.Lstat(path); (err != nil) != (name == "JSON corrupto") {
				t.Errorf("solo se borra el JSON corrupto: %v", err)
			}
			// Un ticket nuevo lo reemplaza sin tocar el destino del symlink.
			poner(t, s, "k")
			if got, _ := leerTicket(t, s, "k"); got == nil || *got != ticketPrueba {
				t.Errorf("no se reemplazó: %v", got)
			}
		})
	}
}

// TestFileStorageCorruptoEnElCliente: el cliente informa el archivo corrupto y
// el ticket nuevo lo reemplaza.
func TestFileStorageCorruptoEnElCliente(t *testing.T) {
	dir := crearDir(t, 0o700)
	synctest.Test(t, func(t *testing.T) {
		s := wsaa.NewFileTicketStorage(dir)
		e := nuevo(t, wsaa.Config{TicketStorage: s}, ok("T1"))
		path := filepath.Join(dir, strings.ReplaceAll(e.TicketKey("wsfe"), ":", "_")+".json")
		if err := os.WriteFile(path, []byte("no es json"), 0o600); err != nil {
			t.Fatal(err)
		}
		e.token(t, "wsfe", "T1")
		if se, ok := e.eventos[0].(common.StorageErrorEvent); !ok || se.Operation != common.StorageGet || se.Service != "wsfe" {
			t.Errorf("eventos %v", e.eventos)
		}
		if got, _ := leerTicket(t, s, e.TicketKey("wsfe")); got == nil || got.Token != "T1" {
			t.Errorf("guardado %v", got)
		}
	})
}

// La clave no puede salir del directorio ni meter caracteres especiales en el
// nombre del archivo. Es el mismo nombre que usa el SDK de TypeScript.
func TestFileStorageNombreDelArchivo(t *testing.T) {
	base := t.TempDir()
	s := wsaa.NewFileTicketStorage(filepath.Join(base, "tickets"))
	const key = `homo:abc/../../x\y:ws fe*?`
	poner(t, s, key)
	for dir, want := range map[string]string{base: "tickets", filepath.Join(base, "tickets"): "homo_abc_.._.._x_y_ws_fe__.json"} {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 || entries[0].Name() != want {
			t.Errorf("%s: %v, %v; se esperaba solo %q", dir, entries, err, want)
		}
	}
	if got, informados := leerTicket(t, s, key); got == nil || got.Token != ticketPrueba.Token || len(informados) > 0 {
		t.Errorf("%v, %v", got, informados)
	}
}
