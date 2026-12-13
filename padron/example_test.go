package padron_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/padron"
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
	client, err := padron.New(padron.Config{Config: arca.Config{
		CUIT: "20123456786",
		Cert: string(cert),
		Key:  string(key),
		// Guarda los tickets de acceso entre reinicios.
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client.Status(context.Background()).Constancia.OK())
}

func ExampleClient_Constancia() {
	var client *padron.Client // ver New

	c, err := client.Constancia(context.Background(), "30-71234567-1")
	if errors.Is(err, padron.ErrInexistente) {
		log.Fatal("la CUIT no existe")
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(c.RazonSocial, c.EstadoClave)
}

func ExampleCondicionIVA() {
	c := &padron.Constancia{
		IDPersona:   "30712345671",
		EstadoClave: padron.EstadoClaveActivo,
		RegimenGeneral: &padron.RegimenGeneral{
			Impuestos: []padron.Impuesto{{IDImpuesto: padron.ImpuestoIVA, EstadoImpuesto: "AC"}},
		},
	}
	condicion, motivo, err := padron.CondicionIVA(c)
	fmt.Println(condicion, motivo, err)
	// Output: 1 Inscripto en IVA (impuesto 30). <nil>
}

// Sin datos suficientes no supone que es consumidor final.
func ExampleCondicionIVA_sinDatos() {
	_, _, err := padron.CondicionIVA(&padron.Constancia{IDPersona: "20111111112"})
	fmt.Println(errors.Is(err, padron.ErrSinCondicionIVA))
	// Output: true
}
