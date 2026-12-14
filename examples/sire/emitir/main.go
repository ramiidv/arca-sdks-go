// Emisión de un certificado de retención de IVA. Si la respuesta se pierde, lo
// busca en ARCA en lugar de volver a emitirlo.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/sire/emitir
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/sire"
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
	client, err := sire.New(sire.Config{Config: arca.Config{
		CUIT:          os.Getenv("ARCA_CUIT"), // el agente de retención
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	retencion := time.Now()
	certificado := sire.Certificado{
		// El número de la orden de pago: único, y guardado antes de emitir.
		CodigoTrazabilidad: "OP-2026-000123",
		Regimen:            831,
		Condicion:          sire.Inscripto,
		FechaRetencion:     retencion,
		ImporteRetencion:   2100,
		ImporteBaseCalculo: 20000,
		TipoComprobante:    sire.Factura,
		FechaComprobante:   common.FechaDe(retencion),
		NumeroComprobante:  "00003-00008497",
		ImporteComprobante: 24200,
		CUITRetenido:       "30-50001091-2",
	}
	emitido, err := client.Emitir(ctx, certificado)
	if sire.EsIncierto(err) {
		log.Println("No se sabe si se emitió:", err)
		// ARCA puede seguir procesando el pedido original.
		time.Sleep(5 * time.Second)
		return buscar(ctx, client, certificado)
	}
	if err != nil {
		return err // no se emitió
	}
	fmt.Println("Emitido:", emitido.CertificadoNro, emitido.CodigoSeguridad)
	return nil
}

// buscar averigua si un certificado quedó emitido.
func buscar(ctx context.Context, client *sire.Client, c sire.Certificado) error {
	certs, err := client.ConsultarPorComprobante(ctx, sire.ConsultaComprobante{
		Periodo:           common.FechaDe(c.FechaRetencion).String()[:6],
		TipoComprobante:   c.TipoComprobante,
		NumeroComprobante: c.NumeroComprobante,
	})
	if err != nil {
		return fmt.Errorf("todavía no se sabe si se emitió: %w", err)
	}
	for _, e := range certs {
		if e.CodigoTrazabilidad == c.CodigoTrazabilidad {
			fmt.Println("Emitido:", e.NumeroCertificado)
			return nil
		}
	}
	fmt.Println("ARCA no lo tiene: se puede volver a emitir")
	return nil
}
