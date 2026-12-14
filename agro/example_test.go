package agro_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/arca"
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
	client, err := agro.New(agro.Config{Config: arca.Config{
		CUIT: "20123456786",
		Cert: string(cert),
		Key:  string(key),
		// Guarda el ticket de acceso entre reinicios.
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client.Status(context.Background()).CPE.OK())
}

func ExampleCPE_EditarCPEAutomotor() {
	var client *agro.Client // ver New

	_, err := client.CPE.EditarCPEAutomotor(context.Background(), agro.EditarCPEAutomotorParams{
		NroCTG:            "010100012345",
		CUITDestinatario:  "30500011129",
		CUITChofer:        "27300000008",
		CUITTransportista: "20999888772",
		Destino:           agro.DestinoCPE{CUIT: "30500011129", CodProvincia: 12, CodLocalidad: 5244, Planta: 1938},
		PesoBruto:         41000,
		CodGrano:          23,
		// Quita el corredor y mantiene los demás intervinientes.
		CUITCorredorVentaPrimaria: agro.AnularCUIT,
		PreservarIntervinientes:   true,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleServiceError() {
	var client *agro.Client // ver New

	_, err := client.CPE.AnularCPE(context.Background(), agro.AnularCPEParams{
		CartaPorte:      agro.CartaPorteID{TipoCPE: agro.TipoCPEAutomotor, Sucursal: 1, NroOrden: 15},
		AnulacionMotivo: 3,
	})
	if rechazo, ok := errors.AsType[*agro.ServiceError](err); ok {
		for _, e := range rechazo.Errors {
			fmt.Println(e.Code, e.Msg)
		}
	}
}
