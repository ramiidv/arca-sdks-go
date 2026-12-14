// Command reporte corre los tests contra el entorno de homologación de ARCA y
// escribe el resultado en homologacion-reporte.md, para poder compartirlo.
//
// Uso, desde la raíz del módulo, con las variables de [homologacion.Usuario]:
//
//	go run ./internal/homologacion/reporte
//
// El reporte no lleva CUIT, certificado, clave, tokens, CAE ni mensajes de error,
// que pueden traer datos del contribuyente: solo la fecha, el commit, la versión
// de Go, el perfil, los servicios autorizados y el resultado de cada test. La
// salida completa se muestra solo en la terminal.
//
// Termina con 1 si falla algún test y con 2 si no se pudo escribir el reporte.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

const salida = "homologacion-reporte.md"

func main() { os.Exit(codigo()) }

func codigo() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ok, err := run(ctx, os.Stdout)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "Reporte de homologación no generado:", err)
		return 2
	}
	if !ok {
		return 1
	}
	return 0
}

func run(ctx context.Context, stdout io.Writer) (ok bool, err error) {
	vars, err := homologacion.Variables()
	if err != nil {
		return false, err
	}
	usuarios, err := leerUsuarios(vars)
	if err != nil {
		return false, err
	}

	// -p 1: los paquetes comparten los tickets y la numeración. -count=1: sin
	// resultados guardados.
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-p", "1", "-count", "1", "-tags", "integration", "-run", "^TestHomologacion$", "./...")
	cmd.Stderr = os.Stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	eventos, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	paquetes, errLectura := leerEventos(eventos, stdout)
	errTests := cmd.Wait() // los tests que fallan ya están en paquetes
	if errLectura != nil {
		return false, errLectura
	}

	interrumpida := ctx.Err() != nil
	ctx = context.WithoutCancel(ctx)
	commit, err := git(ctx, "rev-parse", "--short", "HEAD")
	if err != nil {
		commit = "desconocido"
	}
	cambios, _ := git(ctx, "status", "--porcelain", "--untracked-files=no")
	texto, err := corrida{
		usuarios: usuarios, paquetes: paquetes, fecha: common.FechaDe(time.Now()), commit: commit, sucio: cambios != "",
		interrumpida: interrumpida, version: runtime.Version(),
	}.reporte(vars)
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(salida, []byte(texto), 0o600); err != nil {
		return false, err
	}
	_, _ = fmt.Fprintf(stdout, "\nReporte de homologación: %s (sin CUIT ni certificados)\n", salida)
	return errTests == nil, nil
}

func git(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", args...).Output() //nolint:gosec // los argumentos son los de arriba
	return strings.TrimSpace(string(out)), err
}
