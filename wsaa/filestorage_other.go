//go:build !unix

package wsaa

import (
	"errors"
	"io"
	"io/fs"
	"os"
)

// checkDirOwner no verifica nada: fuera de POSIX no hay uid ni permisos.
func checkDirOwner(string, string, fs.FileInfo) error { return nil }

// readTicketFile lee un archivo de ticket. found es false si no existe; data
// es nil si no es un archivo regular de hasta maxTicketFileBytes.
func readTicketFile(path string) (data []byte, found bool, err error) {
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxTicketFileBytes {
		return nil, true, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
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
