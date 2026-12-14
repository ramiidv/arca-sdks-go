// Factura B con detalle de ítems: pide el CAE, arma el QR y, si la respuesta se
// pierde, averigua si la factura quedó autorizada.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/mtxca/factura-con-items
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
	"github.com/ramiidv/arca-sdks-go/mtxca"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// ptoVta es un punto de venta "Codificación de Productos - Web Services".
const ptoVta = 4000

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

	ultimo, err := client.UltimoComprobante(ctx, ptoVta, mtxca.FacturaB)
	if err != nil {
		return err
	}
	cbte := mtxca.Comprobante{
		CodigoTipoComprobante: mtxca.FacturaB,
		NumeroPuntoVenta:      ptoVta,
		NumeroComprobante:     ultimo + 1,
		FechaEmision:          common.FechaDe(client.WSAA().Now()),
		CondicionIVAReceptor:  common.CondicionIvaConsumidorFinal,
		ImporteGravado:        100,
		ImporteExento:         100,
		ImporteSubtotal:       200,
		ImporteTotal:          221,
		CodigoMoneda:          mtxca.MonedaPesos,
		CotizacionMoneda:      1,
		CodigoConcepto:        mtxca.ConceptoProductos,
		Items: []mtxca.Item{
			{
				UnidadesMtx:        1,
				CodigoMtx:          "7790001000012",
				Codigo:             "P0001",
				Descripcion:        "Producto gravado",
				Cantidad:           1,
				CodigoUnidadMedida: 7,          // unidades
				PrecioUnitario:     new(121.0), // con IVA
				CodigoCondicionIVA: mtxca.IVA21,
				ImporteItem:        121,
			},
			{
				UnidadesMtx:        1,
				CodigoMtx:          "7790001000029",
				Codigo:             "P0002",
				Descripcion:        "Producto exento",
				Cantidad:           2,
				CodigoUnidadMedida: 7,
				PrecioUnitario:     new(50.0),
				CodigoCondicionIVA: mtxca.Exento,
				ImporteItem:        100,
			},
		},
		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
	}

	// En un sistema real, guardá cbte.Intento() antes de enviar: así el
	// resultado se puede averiguar aunque el proceso se corte.
	a, err := client.Autorizar(ctx, cbte)
	if errors.Is(err, mtxca.ErrResultadoIncierto) || mtxca.RequiereRecuperacion(err) {
		// ARCA puede seguir procesando el pedido original.
		time.Sleep(5 * time.Second)
		a, err = recuperar(ctx, client, cbte.Intento())
	}
	if rechazo, ok := errors.AsType[*common.RechazoError](err); ok {
		for _, e := range rechazo.Errors {
			fmt.Printf("Rechazada: [%d] %s\n", e.Code, e.Msg)
		}
		return nil
	}
	if err != nil {
		return err
	}

	fmt.Printf("Factura %d autorizada: CAE %s, vence el %s\n", a.NumeroComprobante, a.CodigoAutorizacion, a.FechaVencimiento)
	for _, o := range a.Observaciones {
		fmt.Printf("  [%d] %s\n", o.Codigo, o.Descripcion)
	}
	url, err := client.URLQR(a, nil)
	if err != nil {
		return err
	}
	fmt.Println("QR:", url)
	return nil
}

// recuperar averigua si un intento quedó autorizado.
func recuperar(ctx context.Context, client *mtxca.Client, intento mtxca.Intento) (*mtxca.ComprobanteAutorizado, error) {
	r, err := client.Recuperar(ctx, intento)
	if err != nil {
		return nil, err
	}
	switch r.Estado {
	case mtxca.Autorizado:
		return r.Comprobante, nil
	case mtxca.Conflicto:
		return nil, fmt.Errorf("el número %d lo usó otro comprobante", intento.NumeroComprobante)
	default:
		return nil, fmt.Errorf("no se emitió: se puede enviar de nuevo con el número %d", intento.NumeroComprobante)
	}
}
