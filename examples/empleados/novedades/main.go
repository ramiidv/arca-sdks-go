// Alta, baja y modificación de relaciones laborales en un archivo para
// Simplificación Registral.
//
//	go run ./examples/empleados/novedades
package main

import (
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
	hoy := common.FechaDe(time.Now())
	inicio, err := common.NewFecha(2024, time.March, 1)
	if err != nil {
		return err
	}

	// Los códigos son ilustrativos: los vigentes están en Simplificación
	// Registral, en "Ver tablas informativas de códigos".
	a := empleados.New(empleados.Config{})
	err = a.Alta(empleados.Registro{
		CUIL:              "20-12345678-6",
		FechaInicio:       hoy,
		ModalidadContrato: "8",
		ObraSocial:        "126205",
		Sucursal:          "1",
		// Estos datos se pueden completar hasta la primera liquidación.
		Actividad:            "620100",
		SituacionRevista:     "1",
		Retribucion:          new(850000.5),
		ModalidadLiquidacion: "3",
		Puesto:               "2512",
		CCT:                  "9999/99", // excluido de convenio
	})
	if err != nil {
		return err
	}
	err = a.Baja(empleados.Registro{
		CUIL:                   "27-11111111-7",
		FechaInicio:            inicio,
		FechaFin:               hoy, // la fecha de baja
		FechaTelegramaRenuncia: hoy,
	})
	if err != nil {
		return err
	}
	err = a.Modificacion(empleados.Registro{
		CUIL:        "20-34567890-6",
		FechaInicio: inicio,
		Retribucion: new(1200000.0),
	})
	if err != nil {
		return err
	}

	contenido, err := a.Generar()
	if err != nil {
		return err
	}
	if err := os.WriteFile("relaciones-laborales.txt", contenido, 0o600); err != nil {
		return err
	}
	fmt.Println("relaciones-laborales.txt:", a.Resumen())
	return nil
}
