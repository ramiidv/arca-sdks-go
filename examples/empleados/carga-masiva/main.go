// Altas desde una planilla: si una fila es inválida no se agrega ninguna, y el
// error trae los problemas de todas.
//
//	go run ./examples/empleados/carga-masiva
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/empleados"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Por ejemplo, las filas de un CSV. Los códigos son ilustrativos.
	hoy := common.FechaDe(time.Now())
	filas := []empleados.Registro{
		{CUIL: "20123456786", FechaInicio: hoy, ModalidadContrato: "8", ObraSocial: "126205", Sucursal: "1"},
		{CUIL: "27111111117", FechaInicio: hoy, ModalidadContrato: "8", ObraSocial: "126205", Sucursal: "1"},
		{CUIL: "23987654325", FechaInicio: hoy, ModalidadContrato: "8", ObraSocial: "000208", Sucursal: "2"},
	}

	a := empleados.New(empleados.Config{})
	if err := a.Altas(filas); err != nil {
		if e, ok := errors.AsType[*common.ValidationError](err); ok {
			for _, d := range e.Details {
				fmt.Printf("%s: %s\n", d.Field, d.Message) // por ejemplo, "[2].cuil: ..."
			}
		}
		return errors.New("hay filas inválidas")
	}
	contenido, err := a.Generar()
	if err != nil {
		return err
	}
	if err := os.WriteFile("altas.txt", contenido, 0o600); err != nil {
		return err
	}
	fmt.Println("altas.txt:", len(filas), "altas")
	return nil
}
