package wsaa

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync/atomic"
)

const (
	// maxTicketFileBytes es el tamaño máximo de un archivo de ticket (un TA
	// real ocupa unos pocos KB).
	maxTicketFileBytes = 1024 * 1024
	ticketFileMode     = 0o600
	ticketDirMode      = 0o700
)

var unsafeKeyChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

// FileTicketStorage guarda cada ticket en un archivo JSON dentro de un
// directorio. Es compatible con FileTicketStorage del SDK de TypeScript: los
// dos leen los archivos del otro.
//
//   - La escritura es atómica y durable (archivo temporal con nombre al azar,
//     fsync y rename): un corte de luz no deja un archivo a medio escribir.
//   - Los tickets quedan en texto plano: el token y el sign dan acceso a los
//     web services de ARCA con tu CUIT. Los archivos se crean con permisos
//     0600 y el directorio con 0700.
//   - En sistemas POSIX, el directorio tiene que ser un directorio real (no un
//     symlink) y del usuario del proceso. Si el grupo u otros tienen permisos,
//     se ajustan a 0700, salvo en el directorio actual, el home o la raíz, o
//     si chmod falla: ahí se rechaza si el grupo u otros pueden escribir.
//   - Los archivos se abren sin seguir symlinks: un symlink, un FIFO, un
//     archivo de otro usuario o uno de más de 1 MB se ignora y se informa.
//   - Un archivo con JSON corrupto se borra y se informa.
//   - Si el directorio se borra mientras el proceso corre, el próximo Set lo
//     vuelve a crear.
//   - Sirve para varios procesos que comparten el directorio.
type FileTicketStorage struct {
	dir   string
	ready atomic.Bool
}

// NewFileTicketStorage devuelve un storage en el directorio dir. El
// directorio se crea (y se verifica) en el primer Set.
func NewFileTicketStorage(dir string) *FileTicketStorage {
	return &FileTicketStorage{dir: dir}
}

// Get lee el ticket de key, o nil si no hay.
func (s *FileTicketStorage) Get(_ context.Context, key string, report func(error)) (*Ticket, error) {
	ok, err := s.checkDirectory(false)
	if err != nil || !ok {
		return nil, err
	}
	path := s.pathFor(key)
	raw, found, err := readTicketFile(path)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	if raw == nil {
		reportError(report, fmt.Errorf("ticket en %s ignorado: no es un archivo regular del usuario actual de hasta %d MB",
			path, maxTicketFileBytes/(1024*1024)))
		return nil, nil
	}
	if !json.Valid(raw) {
		// Archivo corrupto: se descarta para que el próximo login lo
		// reemplace. El error del parser no se incluye: cita el contenido.
		_ = os.Remove(path)
		reportError(report, fmt.Errorf("ticket corrupto en %s (descartado): JSON inválido", path))
		return nil, nil
	}
	var t Ticket
	if json.Unmarshal(raw, &t) != nil {
		return nil, nil //nolint:nilerr // JSON válido que no es un ticket: es como si no hubiera
	}
	return &t, nil
}

func reportError(report func(error), err error) {
	if report == nil {
		return
	}
	defer func() { _ = recover() }() // un callback que falla no afecta la lectura
	report(err)
}

// Set guarda el ticket de key.
func (s *FileTicketStorage) Set(_ context.Context, key string, t Ticket) error {
	err := s.write(key, t)
	if errors.Is(err, fs.ErrNotExist) {
		// El directorio se borró después de verificarlo: se vuelve a crear.
		s.ready.Store(false)
		err = s.write(key, t)
	}
	return err
}

// Delete borra el ticket de key.
func (s *FileTicketStorage) Delete(_ context.Context, key string) error {
	err := os.Remove(s.pathFor(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// write escribe el ticket de forma atómica (temporal, fsync y rename).
func (s *FileTicketStorage) write(key string, t Ticket) (err error) {
	if _, err := s.checkDirectory(true); err != nil {
		return err
	}
	data, err := json.Marshal(t)
	if err != nil {
		return err
	}
	var rnd [16]byte
	_, _ = rand.Read(rnd[:])
	target := s.pathFor(key)
	tmp := target + "." + hex.EncodeToString(rnd[:]) + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, ticketFileMode) //nolint:gosec // la ruta sale de pathFor, que reemplaza los separadores
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
		}
	}()
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// checkDirectory verifica el directorio (y lo crea si create). Devuelve false
// si no existe y no se pidió crearlo.
func (s *FileTicketStorage) checkDirectory(create bool) (bool, error) {
	if s.ready.Load() {
		return true, nil
	}
	if create {
		if err := os.MkdirAll(s.dir, ticketDirMode); err != nil {
			return false, err
		}
	}
	info, err := os.Lstat(s.dir)
	if err != nil {
		if !create && errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	dir, _ := filepath.Abs(s.dir)
	if info.Mode()&fs.ModeSymlink != 0 {
		return false, fmt.Errorf("FileTicketStorage: %s es un symlink; usá la ruta real del directorio", dir)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("FileTicketStorage: %s no es un directorio", dir)
	}
	if err := checkDirOwner(s.dir, dir, info); err != nil {
		return false, err
	}
	s.ready.Store(true)
	return true, nil
}

// protectedDir dice si dir es el directorio actual, el home o la raíz: a
// esos nunca se les cambian los permisos.
func protectedDir(dir string) bool {
	var candidates []string
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, home)
	}
	candidates = append(candidates, filepath.VolumeName(dir)+string(filepath.Separator))
	for _, c := range candidates {
		if abs, err := filepath.Abs(c); err == nil && abs == dir {
			return true
		}
	}
	return false
}

func (s *FileTicketStorage) pathFor(key string) string {
	return filepath.Join(s.dir, unsafeKeyChars.ReplaceAllString(key, "_")+".json")
}

// String no muestra los tickets.
func (s *FileTicketStorage) String() string { return "wsaa.FileTicketStorage{" + s.dir + "}" }
