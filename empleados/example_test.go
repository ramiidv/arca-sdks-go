package empleados_test

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/empleados"
)

func ExampleNew() {
	inicio, err := common.NewFecha(2026, time.November, 2)
	if err != nil {
		log.Fatal(err)
	}
	a := empleados.New(empleados.Config{FechaReferencia: inicio})
	err = a.Alta(empleados.Registro{
		CUIL:              "20-12345678-6",
		FechaInicio:       inicio,
		ModalidadContrato: "8",
		ObraSocial:        "126205",
		Sucursal:          "1",
		Retribucion:       new(850000.5),
	})
	if err != nil {
		log.Fatal(err)
	}
	contenido, err := a.Generar() // listo para os.WriteFile
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(contenido), "bytes")
	fmt.Println(a.Lineas()[0][:45])
	// Output:
	// 132 bytes
	// 01AT20123456786 0082026/11/02          126205
}

func ExampleArchivo_Altas() {
	inicio, err := common.NewFecha(2026, time.November, 2)
	if err != nil {
		log.Fatal(err)
	}
	a := empleados.New(empleados.Config{FechaReferencia: inicio})
	err = a.Altas([]empleados.Registro{
		{CUIL: "20-12345678-6", FechaInicio: inicio, ModalidadContrato: "8", ObraSocial: "126205", Sucursal: "1"},
		{CUIL: "27-11111111-8", FechaInicio: inicio, ModalidadContrato: "8", ObraSocial: "126205"},
	})
	if e, ok := errors.AsType[*common.ValidationError](err); ok {
		for _, d := range e.Details {
			fmt.Printf("%s: %s\n", d.Field, d.Message)
		}
	}
	fmt.Println(len(a.Registros()), "registros")
	// Output:
	// [1].cuil: Dígito verificador incorrecto (esperado: 7, recibido: 8)
	// [1].sucursal: El campo "sucursal" es obligatorio para el movimiento AT
	// 0 registros
}
