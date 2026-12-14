package mtxca_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/mtxca"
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
	client, err := mtxca.New(mtxca.Config{Config: arca.Config{
		CUIT: "20123456786",
		Cert: string(cert),
		Key:  string(key),
		// Guarda el ticket de acceso entre reinicios.
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client.Status(context.Background()).OK())
}

func ExampleClient_Autorizar() {
	var client *mtxca.Client // ver New

	// Factura A: el precio va sin IVA, y cada ítem lleva su IVA.
	a, err := client.Autorizar(context.Background(), mtxca.Comprobante{
		CodigoTipoComprobante: mtxca.FacturaA,
		NumeroPuntoVenta:      4000,
		CodigoTipoDocumento:   common.DocTipoCUIT,
		NumeroDocumento:       "30-50001091-2",
		CondicionIVAReceptor:  common.CondicionIvaResponsableInscripto,
		ImporteGravado:        200,
		ImporteSubtotal:       200,
		ImporteTotal:          242,
		CodigoMoneda:          mtxca.MonedaPesos,
		CotizacionMoneda:      1,
		CodigoConcepto:        mtxca.ConceptoProductos,
		Items: []mtxca.Item{{
			UnidadesMtx:        1,
			CodigoMtx:          "7790001000012",
			Descripcion:        "Producto",
			Cantidad:           2,
			CodigoUnidadMedida: 7, // unidades
			PrecioUnitario:     new(100.0),
			CodigoCondicionIVA: mtxca.IVA21,
			ImporteIVA:         new(42.0),
			ImporteItem:        242,
		}},
		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 42}},
	})
	if err != nil {
		log.Fatal(err) // ver Client.Recuperar
	}
	fmt.Println(a.NumeroComprobante, a.CodigoAutorizacion)
}

func ExampleClient_Recuperar() {
	var client *mtxca.Client   // ver New
	var cbte mtxca.Comprobante // ver Client.Autorizar

	ctx := context.Background()
	a, err := client.Autorizar(ctx, cbte)
	if incierto, ok := errors.AsType[*mtxca.ResultadoIncierto](err); ok {
		r, err := client.Recuperar(ctx, incierto.Intento)
		if err != nil {
			log.Fatal(err) // sigue sin saberse: guardá el intento y probá más tarde
		}
		switch r.Estado {
		case mtxca.Autorizado:
			a = r.Comprobante
		case mtxca.NoEmitido:
			// se puede enviar de nuevo con el mismo número
		case mtxca.Conflicto:
			// el número lo usó otro comprobante
		}
	}
	fmt.Println(a)
}

func ExampleComprobante_TransparenciaFiscal() {
	cbte := mtxca.Comprobante{
		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
		OtrosTributos: []mtxca.OtroTributo{{Codigo: 4, Descripcion: "Impuestos internos", BaseImponible: 100, Importe: 5}},
	}
	t := cbte.TransparenciaFiscal(nil)
	fmt.Println("IVA Contenido:", t.IVAContenido)
	fmt.Println("Otros Impuestos Nacionales Indirectos:", t.OtrosImpuestosNacionalesIndirectos)
	// Output:
	// IVA Contenido: 21
	// Otros Impuestos Nacionales Indirectos: 5
}
