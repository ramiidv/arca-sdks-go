// Consultas de WSMTXCA: las tablas para armar un comprobante, el último
// autorizado y los CAEA del mes.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/mtxca/consultas
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/mtxca"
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
	client, err := mtxca.New(mtxca.Config{Config: arca.Config{
		CUIT:          os.Getenv("ARCA_CUIT"),
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	unidades, err := client.UnidadesMedida(ctx)
	if err != nil {
		return err
	}
	fmt.Println("Unidades de medida:")
	for _, u := range unidades {
		fmt.Printf("  %d  %s\n", u.Codigo, u.Descripcion)
	}
	condiciones, err := client.CondicionesIVAReceptor(ctx, mtxca.FacturaB)
	if err != nil {
		return err
	}
	fmt.Println("Condiciones frente al IVA del receptor de una factura B:")
	for _, c := range condiciones {
		fmt.Printf("  %d  %s\n", c.Codigo, c.Descripcion)
	}

	cotizacion, err := client.Cotizacion(ctx, mtxca.MonedaDolares, common.Fecha{}) // la de hoy
	if err != nil {
		return err
	}
	if cotizacion.Valor == 0 {
		fmt.Println("Todavía no hay cotización del dólar para hoy.")
	} else {
		fmt.Println("Dólar:", cotizacion.Valor)
	}

	puntos, err := client.PuntosVentaCAE(ctx)
	if err != nil {
		return err
	}
	for _, p := range puntos {
		ultimo, err := client.UltimoComprobante(ctx, p.NumeroPuntoVenta, mtxca.FacturaB)
		if err != nil {
			return err
		}
		fmt.Printf("Punto de venta %d: última factura B, %d\n", p.NumeroPuntoVenta, ultimo)
		if ultimo == 0 {
			continue
		}
		c, err := client.ConsultarComprobante(ctx, p.NumeroPuntoVenta, mtxca.FacturaB, ultimo)
		if err != nil {
			return err
		}
		fmt.Printf("  total %.2f, %d ítems, CAE %s\n", c.ImporteTotal, len(c.Items), c.CodigoAutorizacion)
	}

	hoy := common.FechaDe(client.WSAA().Now())
	desde, err := common.NewFecha(hoy.Year(), hoy.Month(), 1)
	if err != nil {
		return err
	}
	otorgados, err := client.ConsultarCAEAEntreFechas(ctx, desde, hoy)
	if err != nil {
		return err
	}
	for _, c := range otorgados {
		fmt.Printf("CAEA %s: del %s al %s, se informa hasta el %s\n", c.CAEA, c.FechaDesde, c.FechaHasta, c.FechaTopeInforme)
	}
	return nil
}
