package sire_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/sire"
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
	client, err := sire.New(sire.Config{Config: arca.Config{
		CUIT: "20123456786", // el agente de retención
		Cert: string(cert),
		Key:  string(key),
		// Guarda el ticket de acceso entre reinicios.
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}
	estado := client.Status(context.Background())
	fmt.Println(estado.OK(), estado.Ambiente)
}

func ExampleClient_Emitir() {
	var client *sire.Client // ver New

	retencion := time.Now()
	emitido, err := client.Emitir(context.Background(), sire.Certificado{
		CodigoTrazabilidad: "OP-2026-000123", // tu identificador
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
	})
	if sire.EsIncierto(err) {
		log.Fatal("no se sabe si se emitió: buscarlo con ConsultarPorComprobante antes de volver a enviarlo")
	}
	if err != nil {
		log.Fatal(err) // no se emitió
	}
	fmt.Println(emitido.CertificadoNro, emitido.CodigoSeguridad)
}

func ExampleClient_Anular() {
	var client *sire.Client // ver New

	const numero = "2005000000000000000012345"
	_, err := client.Anular(context.Background(), sire.Anulacion{
		NumeroCertificado: numero,
		MotivoAnulacion:   sire.MotivoCUITErronea,
	})
	if sire.EsIncierto(err) {
		// Estado dice si quedó anulado.
		cert, err := client.Consultar(context.Background(), numero)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(cert.Estado)
		return
	}
	if err != nil {
		log.Fatal(err) // no se anuló
	}
}

func ExampleClient_Consultar() {
	var client *sire.Client // ver New

	cert, err := client.Consultar(context.Background(), "2005000000000000000012345")
	if errors.Is(err, sire.ErrNoConsta) {
		fmt.Println("ARCA no tiene ese certificado")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cert.Estado, cert.CUITRetenido, cert.ImporteRetencion)
}
