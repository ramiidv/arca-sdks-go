// Factura de exportación (WSFEX), con el reenvío del pedido si se pierde la
// respuesta.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/facturacion/exportacion
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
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
	client, err := facturacion.New(facturacion.Config{Config: arca.Config{
		CUIT:          os.Getenv("ARCA_CUIT"),
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	cotizacion, err := client.CotizacionExpo(ctx, facturacion.MonedaDolares, common.Fecha{})
	if err != nil {
		return err
	}
	cbte := facturacion.ComprobanteExpo{
		PtoVta:   1,
		CbteTipo: facturacion.FacturaE,
		TipoExpo: facturacion.ExpoBienes,
		Pais:     212, // Estados Unidos (ver PaisesExpo)
		Cliente: facturacion.ClienteExpo{
			Nombre:       "ACME Corp",
			Domicilio:    "123 Main St, New York, NY 10001",
			CUITPais:     55000002126, // personas jurídicas de Estados Unidos (ver CUITsPaisExpo)
			IDImpositivo: "12-3456789",
		},
		Moneda:     facturacion.MonedaDolares,
		Cotizacion: cotizacion.MonCotiz,
		FormaPago:  "Wire transfer, 30 days",
		Incoterms:  "FOB",
		Idioma:     facturacion.IdiomaIngles,
		Items: []facturacion.ItemExpo{
			{Codigo: "SKU-001", Descripcion: "Industrial widget", Cantidad: 100, Unidad: 7, PrecioUnitario: 10},
			{Codigo: "SKU-002", Descripcion: "Premium gasket", Cantidad: 50, Unidad: 7, PrecioUnitario: 25, Bonificacion: 50},
		},
	}

	f, err := client.FacturarExpo(ctx, cbte)
	if incierto, ok := errors.AsType[*facturacion.ResultadoInciertoExpo](err); ok {
		// El mismo pedido, con el mismo ID: si ya estaba autorizado, ARCA devuelve
		// el CAE original. En un sistema real, el intento se guarda antes de
		// reenviar.
		time.Sleep(5 * time.Second)
		i := incierto.Intento
		cbte.ID, cbte.CbteNro, cbte.Fecha = i.ID, i.CbteNro, i.Fecha
		f, err = client.FacturarExpo(ctx, cbte)
	}
	if err != nil {
		return err
	}
	fmt.Println("Autorizada:", f.CbteNro, f.CAE, f.Total)
	return nil
}
