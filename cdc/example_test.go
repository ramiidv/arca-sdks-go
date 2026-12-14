package cdc_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/cdc"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

func ExampleNew() {
	cert, err := os.ReadFile("certificado.crt")
	if err != nil {
		log.Fatal(err)
	}
	key, err := os.ReadFile("clave.key")
	if err != nil {
		log.Fatal(err)
	}
	client, err := cdc.New(cdc.Config{Config: arca.Config{
		CUIT: "20123456786",
		Cert: string(cert),
		Key:  string(key),
		// Guarda el ticket de acceso entre reinicios.
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client.Status(context.Background()).OK())
}

func ExampleClient_Constatar() {
	var client *cdc.Client // ver New

	fecha, err := common.NewFecha(2026, time.March, 15)
	if err != nil {
		log.Fatal(err)
	}
	r, err := client.Constatar(context.Background(), cdc.Comprobante{
		CbteModo:        cdc.ModoCAE,
		CUITEmisor:      "30-71234567-1",
		PtoVta:          1,
		CbteTipo:        6, // factura B
		CbteNro:         150,
		CbteFch:         fecha,
		ImpTotal:        12100,
		CodAutorizacion: "73429843294823",
	})
	if err != nil {
		log.Fatal(err) // no se pudo consultar: no dice nada sobre el comprobante
	}
	if !r.Constatado() {
		fmt.Println("ARCA no lo constató:", r.Observaciones)
	}
}
