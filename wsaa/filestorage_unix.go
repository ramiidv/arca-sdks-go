//go:build unix

package wsaa

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"
)

// checkDirOwner verifica que el directorio sea del usuario del proceso y que
// el grupo u otros no puedan escribir en él (ajusta los permisos si puede).
func checkDirOwner(path, abs string, info fs.FileInfo) error {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	if int(st.Uid) != os.Getuid() {
		return fmt.Errorf("FileTicketStorage: %s es de otro usuario (uid %d); usá un directorio propio", abs, st.Uid)
	}
	perm := info.Mode().Perm()
	if perm&0o077 == 0 {
		return nil
	}
	restricted := !protectedDir(abs) && os.Chmod(path, ticketDirMode) == nil //nolint:gosec // 0700: es un directorio
	if !restricted && perm&0o022 != 0 {
		return fmt.Errorf("FileTicketStorage: el grupo u otros usuarios pueden escribir en %s; usá un subdirectorio propio", abs)
	}
	return nil
}

// readTicketFile lee un archivo de ticket sin seguir symlinks. found es false
// si no existe; data es nil si existe pero no es un archivo regular del
// usuario de hasta maxTicketFileBytes (symlink, FIFO, de otro usuario, grande).
func readTicketFile(path string) (data []byte, found bool, err error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0) //nolint:gosec // la ruta sale de pathFor, que reemplaza los separadores
	if err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil, false, nil
		case errors.Is(err, syscall.ELOOP), errors.Is(err, syscall.EMLINK):
			return nil, true, nil
		}
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || info.Size() > maxTicketFileBytes || (ok && int(st.Uid) != os.Getuid()) {
		return nil, true, nil
	}
	// Lectura acotada: si el archivo crece después del stat, no se lee de más.
	data, err = io.ReadAll(io.LimitReader(f, maxTicketFileBytes+1))
	if err != nil {
		return nil, false, err
	}
	if len(data) > maxTicketFileBytes {
		return nil, true, nil
	}
	if data == nil {
		data = []byte{}
	}
	return data, true, nil
}
