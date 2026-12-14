// Constancia de inscripción de un receptor y su condición frente al IVA, que hay
// que informar para facturarle (RG 5616).
//
// El certificado tiene que estar autorizado para ws_sr_constancia_inscripcion.
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/padron/constancia 30712345671
//
// Con más de una CUIT, las consulta todas en un solo pedido.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
	"github.com/ramiidv/arca-sdks-go/padron"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(cuits []string) error {
	if len(cuits) == 0 {
		return errors.New("falta la CUIT")
	}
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
	client, err := padron.New(padron.Config{Config: arca.Config{
		CUIT:          os.Getenv("ARCA_CUIT"),
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	if len(cuits) > 1 {
		return lote(ctx, client, cuits)
	}

	c, err := client.Constancia(ctx, cuits[0])
	if errors.Is(err, padron.ErrInexistente) {
		return fmt.Errorf("la CUIT %s no existe", cuits[0])
	}
	if err != nil {
		return err
	}
	nombre := c.RazonSocial
	if nombre == "" {
		nombre = strings.TrimSpace(c.Apellido + " " + c.Nombre)
	}
	fmt.Println(nombre)
	if d := c.DomicilioFiscal; d != nil {
		fmt.Println("Domicilio fiscal:", d.Direccion, d.Localidad)
	}

	condicion, motivo, err := padron.CondicionIVA(c)
	if errors.Is(err, padron.ErrSinCondicionIVA) {
		// Hay que decidirlo según la operación: por ejemplo, preguntarle al
		// cliente.
		fmt.Println(err)
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Println("Condición frente al IVA:", condicion, "-", motivo)

	// La factura que le corresponde, si el emisor es responsable inscripto.
	tipo, err := facturacion.ResolverCbteTipo(common.CondicionIvaResponsableInscripto, condicion)
	if err != nil {
		return err
	}
	fmt.Println("Tipo de comprobante:", tipo)
	return nil
}

// lote consulta hasta 250 CUIT. Las que no existen y las inválidas vuelven con
// su ErrorConstancia.
func lote(ctx context.Context, client *padron.Client, cuits []string) error {
	constancias, err := client.Constancias(ctx, cuits)
	if err != nil {
		return err
	}
	for _, c := range constancias.Items {
		condicion, motivo, err := padron.CondicionIVA(&c)
		if err != nil {
			fmt.Println(c.IDPersona, err)
			continue
		}
		fmt.Println(c.IDPersona, condicion, motivo)
	}
	return nil
}
