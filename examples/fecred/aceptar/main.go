// Gestión de las FCE recibidas: lista las que están pendientes de aceptar y
// acepta una, por el total de su saldo.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs. Sin argumentos, solo
// lista; con un código de cuenta corriente, la acepta:
//
//	go run ./examples/fecred/aceptar
//	go run ./examples/fecred/aceptar 1234567890
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/fecred"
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
	client, err := fecred.New(fecred.Config{Config: arca.Config{
		CUIT:          os.Getenv("ARCA_CUIT"),
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}
	if len(os.Args) > 1 {
		return aceptar(ctx, client, fecred.IDCtaCte{CodCtaCte: os.Args[1]})
	}
	return listar(ctx, client)
}

func listar(ctx context.Context, client *fecred.Client) error {
	filtro := fecred.FiltroCtasCtes{Rol: fecred.RolReceptor, EstadoCtaCte: fecred.CtaCteModificable}
	for filtro.NroPagina = 1; ; filtro.NroPagina++ {
		pagina, err := client.ConsultarCtasCtes(ctx, filtro)
		if err != nil {
			return err
		}
		for _, cta := range pagina.CtasCtes {
			f := cta.IDFacturaCredito
			fmt.Printf("%s: %d %05d-%08d de %s, saldo %.2f %s\n",
				cta.CodCtaCte, f.CodTipoCmp, f.PtoVta, f.NroCmp, f.CUITEmisor, cta.Saldo, cta.CodMoneda)
		}
		if !pagina.HayMas {
			return nil
		}
	}
}

func aceptar(ctx context.Context, client *fecred.Client, id fecred.IDCtaCte) error {
	r, err := client.ConsultarCtaCte(ctx, id)
	if err != nil {
		return err
	}
	if r.CtaCte == nil {
		return fmt.Errorf("ARCA no devolvió la cuenta corriente: %v", r.Observaciones)
	}

	op, err := client.AceptarFECred(ctx, fecred.Aceptacion{
		IDCtaCte:            id,
		SaldoAceptado:       &r.CtaCte.Saldo,
		CodMoneda:           r.CtaCte.CodMoneda,
		CotizacionMonedaUlt: r.CtaCte.CotizacionMonedaUlt,
	})
	if rechazo, ok := errors.AsType[*common.RechazoError](err); ok {
		for _, d := range append(rechazo.Errors, rechazo.Observaciones...) {
			fmt.Printf("  [%d] %s\n", d.Code, d.Msg)
		}
		return errors.New("ARCA rechazó la aceptación")
	}
	if fecred.EsIncierto(err) {
		// Pudo haberse registrado: no hay que repetirla sin mirar el estado.
		r, errConsulta := client.ConsultarCtaCte(ctx, id)
		if errConsulta != nil || r.CtaCte == nil {
			return errors.Join(err, errConsulta)
		}
		fmt.Println("No llegó la respuesta. La cuenta corriente está en estado", r.CtaCte.EstadoCtaCte.Estado)
		return nil
	}
	if err != nil {
		return err // no se registró nada
	}
	fmt.Println("Aceptada.")
	for _, o := range op.Observaciones {
		fmt.Printf("  [%d] %s\n", o.Codigo, o.Descripcion)
	}
	return nil
}
