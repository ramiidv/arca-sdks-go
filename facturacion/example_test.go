package facturacion_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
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
	client, err := facturacion.New(facturacion.Config{Config: arca.Config{
		CUIT: "20123456786",
		Cert: string(cert),
		Key:  string(key),
		// Guarda el ticket de acceso entre reinicios.
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client.Status(context.Background()).WSFE.OK())
}

func ExampleClient_Facturar() {
	var client *facturacion.Client // ver New
	ctx := context.Background()

	f, err := client.Facturar(ctx, facturacion.Comprobante{
		PtoVta:       1,
		CbteTipo:     facturacion.FacturaA,
		Items:        []facturacion.Item{{Neto: 1000, IVA: facturacion.Iva21}},
		DocTipo:      new(common.DocTipoCUIT),
		DocNro:       30500010912,
		CondicionIVA: common.CondicionIvaResponsableInscripto,
	})
	if rechazo, ok := errors.AsType[*common.RechazoError](err); ok {
		log.Fatalf("ARCA rechazó la factura: %v", rechazo.Observaciones)
	}
	if err != nil {
		log.Fatal(err)
	}
	qr, err := client.URLQR(f, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(f.CbteNro, f.CAE, f.CAEVencimiento, qr)
}

// Un comprobante de servicios lleva el período y el vencimiento del pago.
func ExampleClient_Facturar_servicios() {
	var client *facturacion.Client // ver New
	hoy := common.FechaDe(client.WSAA().Now())

	f, err := client.Facturar(context.Background(), facturacion.Comprobante{
		PtoVta:   1,
		CbteTipo: facturacion.FacturaB,
		Items:    []facturacion.Item{{Total: 50000, IVA: facturacion.Iva21}},
		Servicio: &facturacion.Servicio{Desde: hoy, Hasta: hoy},
		VtoPago:  hoy,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(f.CAE)
}

func ExampleClient_NotaCredito() {
	var client *facturacion.Client // ver New

	// El tipo sale del comprobante original: de una factura B, una nota de crédito B.
	original := facturacion.ComprobanteRef{Tipo: facturacion.FacturaB, PtoVta: 1, Nro: 150}
	nc, err := client.NotaCredito(context.Background(), original, facturacion.Comprobante{
		PtoVta: 1,
		Items:  []facturacion.Item{{Total: 121, IVA: facturacion.Iva21}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(nc.CbteNro, nc.CAE)
}

func ExampleClient_Recuperar() {
	var client *facturacion.Client // ver New
	ctx := context.Background()

	cbte := facturacion.Comprobante{
		PtoVta:   1,
		CbteTipo: facturacion.FacturaB,
		Items:    []facturacion.Item{{Total: 1210, IVA: facturacion.Iva21}},
	}
	_, err := client.Facturar(ctx, cbte)
	incierto, ok := errors.AsType[*facturacion.ResultadoIncierto](err)
	if !ok {
		return
	}
	// ARCA puede seguir procesando el pedido original.
	time.Sleep(5 * time.Second)
	r, err := client.Recuperar(ctx, incierto.Intento)
	if err != nil {
		log.Fatal(err)
	}
	switch r.Estado {
	case facturacion.Autorizado:
		fmt.Println("autorizada:", r.Factura.CAE)
	case facturacion.NoEmitido:
		fmt.Println("no se emitió: se puede reintentar con el número", incierto.Intento.CbteNro)
	case facturacion.Conflicto:
		fmt.Println("ese número lo usó otro comprobante")
	}
}

func ExampleClient_FacturarExpo() {
	var client *facturacion.Client // ver New
	ctx := context.Background()

	cbte := facturacion.ComprobanteExpo{
		PtoVta:   3,
		CbteTipo: facturacion.FacturaE,
		TipoExpo: facturacion.ExpoServicios,
		Pais:     212, // Estados Unidos
		Cliente: facturacion.ClienteExpo{
			Nombre:    "ACME Corp",
			Domicilio: "123 Main St, New York",
			CUITPais:  55000002126,
		},
		Moneda:     facturacion.MonedaDolares,
		Cotizacion: 1200,
		FormaPago:  "Transferencia a 30 días",
		Items: []facturacion.ItemExpo{
			{Descripcion: "Desarrollo de software", Cantidad: 40, Unidad: 7, PrecioUnitario: 50},
		},
	}
	f, err := client.FacturarExpo(ctx, cbte)
	if incierto, ok := errors.AsType[*facturacion.ResultadoInciertoExpo](err); ok {
		// Reenviar el mismo pedido: si ya estaba autorizado, ARCA devuelve el CAE
		// original.
		i := incierto.Intento
		cbte.ID, cbte.CbteNro, cbte.Fecha = i.ID, i.CbteNro, i.Fecha
		f, err = client.FacturarExpo(ctx, cbte)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(f.CbteNro, f.CAE, f.Reproceso)
}

func ExampleClient_FacturarCAEA() {
	var client *facturacion.Client // ver New
	ctx := context.Background()

	caea, err := client.SolicitarCAEA(ctx, "202612", 1)
	if err != nil {
		log.Fatal(err)
	}
	// Más tarde, informar el comprobante que se entregó durante la contingencia.
	generado := time.Date(2026, 12, 3, 14, 32, 10, 0, common.UbicacionAR())
	f, err := client.FacturarCAEA(ctx, caea.CAEA, facturacion.Comprobante{
		PtoVta:   5,
		CbteTipo: facturacion.FacturaB,
		CbteNro:  120,
		Items:    []facturacion.Item{{Total: 1210, IVA: facturacion.Iva21}},
	}, generado)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(f.CAE, f.TipoCodAut)
}

func ExampleResolverCbteTipo() {
	tipo, err := facturacion.ResolverCbteTipo(common.CondicionIvaResponsableInscripto, common.CondicionIvaConsumidorFinal)
	if err != nil {
		log.Fatal(err)
	}
	nota, _ := tipo.NotaCredito()
	fmt.Println(tipo == facturacion.FacturaB, nota == facturacion.NotaCreditoB)
	// Output: true true
}

func ExampleCalcularTotales() {
	imp, iva, err := facturacion.CalcularTotales([]facturacion.Item{
		{Neto: 1000, IVA: facturacion.Iva21},
		{Total: 1105, IVA: facturacion.Iva10Coma5},
	}, facturacion.OpcionesTotales{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(imp.Neto, imp.IVA, imp.Total)
	for _, a := range iva {
		fmt.Println(a.BaseImp, a.Importe)
	}
	// Output:
	// 2000 315 2315
	// 1000 210
	// 1000 105
}
