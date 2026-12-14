package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run devuelve 0 si no hay diferencias, 1 si las hay y 2 si no pudo comparar.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("paridad", flag.ContinueOnError)
	flags.SetOutput(stderr)
	ts := flags.String("ts", "", "directorio con el checkout de arca-sdks (obligatorio)")
	goDir := flags.String("go", ".", "raíz de este módulo")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *ts == "" {
		_, _ = fmt.Fprintln(stderr, "paridad: falta -ts")
		return 2
	}
	goFS, tsFS := os.DirFS(*goDir), os.DirFS(*ts)
	t, err := leerTabla(goFS)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "paridad:", err)
		return 2
	}
	diferencias := append(controlarGo(t, goFS), controlarTS(t, goFS, tsFS)...)
	for _, d := range diferencias {
		_, _ = fmt.Fprintln(stdout, "- "+d)
	}
	if len(diferencias) > 0 {
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Sin diferencias: %d servicios controlados, %d archivos pendientes.\n", len(t.Servicios), len(t.Pendientes))
	return 0
}
