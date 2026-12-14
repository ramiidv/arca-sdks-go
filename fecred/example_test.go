package fecred_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/fecred"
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
	client, err := fecred.New(fecred.Config{Config: arca.Config{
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

func ExampleClient_ConsultarMontoObligadoRecepcion() {
	var client *fecred.Client // ver New

	fecha, err := common.NewFecha(2026, time.November, 1)
	if err != nil {
		log.Fatal(err)
	}
	r, err := client.ConsultarMontoObligadoRecepcion(context.Background(), "30-71234567-1", fecha)
	if err != nil {
		log.Fatal(err)
	}
	switch {
	case r.Obligado == nil:
		fmt.Println("ARCA no lo informa:", r.Observaciones)
	case *r.Obligado && r.MontoDesde != nil:
		fmt.Printf("Obligada a recibir FCE desde $%.2f\n", *r.MontoDesde)
	case *r.Obligado:
		fmt.Println("Obligada a recibir FCE")
	default:
		fmt.Println("No está obligada")
	}
}

func ExampleClient_AceptarFECred() {
	var client *fecred.Client // ver New
	ctx := context.Background()
	id := fecred.IDCtaCte{CodCtaCte: "1234567890"}

	_, err := client.AceptarFECred(ctx, fecred.Aceptacion{
		IDCtaCte:            id,
		SaldoAceptado:       new(121000.0),
		CodMoneda:           "PES",
		CotizacionMonedaUlt: 1,
	})
	if rechazo, ok := errors.AsType[*common.RechazoError](err); ok {
		log.Fatal("ARCA la rechazó: ", rechazo.Errors, rechazo.Observaciones)
	}
	if fecred.EsIncierto(err) {
		// Pudo haberse registrado: hay que mirar el estado antes de repetirla.
		h, err := client.ConsultarHistorialEstadosCtaCte(ctx, id)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(h.Estados)
		return
	}
	if err != nil {
		log.Fatal(err) // no se registró nada
	}
	fmt.Println("Aceptada")
}
