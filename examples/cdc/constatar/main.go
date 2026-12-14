// Constatación de una factura recibida: consulta si ARCA la autorizó con el CAE
// y los datos que figuran en ella.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/cdc/constatar
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/cdc"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cert, err := os.ReadFile("certs/certificado.crt")
	if err != nil {
		return err
	}
	key, err := os.ReadFile("certs/clave.key")
	if err != nil {
		return err
	}
	cuit := os.Getenv("ARCA_CUIT")
	client, err := cdc.New(cdc.Config{Config: arca.Config{
		CUIT:          cuit,
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	fecha, err := common.NewFecha(2026, time.March, 15)
	if err != nil {
		return err
	}
	r, err := client.Constatar(ctx, cdc.Comprobante{
		CbteModo:        cdc.ModoCAE,
		CUITEmisor:      "30-71234567-1", // el proveedor
		PtoVta:          1,
		CbteTipo:        1, // factura A
		CbteNro:         150,
		CbteFch:         fecha,
		ImpTotal:        12100,
		CodAutorizacion: "73429843294823",
		DocTipoReceptor: new(common.DocTipoCUIT),
		DocNroReceptor:  common.NormalizeCUIT(cuit),
	})
	if err != nil {
		return err
	}
	if r.Constatado() {
		fmt.Println("ARCA autorizó el comprobante.")
	} else {
		fmt.Println("ARCA no constató el comprobante:")
	}
	for _, o := range r.Observaciones {
		fmt.Printf("  [%d] %s\n", o.Code, o.Msg)
	}
	return nil
}
