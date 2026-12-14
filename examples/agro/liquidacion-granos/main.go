// Liquidación primaria de granos: la autoriza, guarda la constancia en PDF y, si
// no se sabe cómo terminó, averigua si quedó autorizada.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/agro/liquidacion-granos
package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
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
	cuit := os.Getenv("ARCA_CUIT")
	client, err := agro.New(agro.Config{Config: arca.Config{
		CUIT:          cuit,
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	const ptoEmision = 1
	ultimo, err := client.LPG.LiquidacionUltimoNroOrdenConsultar(ctx, ptoEmision)
	if err != nil {
		return err
	}
	fechaPrecio, err := common.ParseFecha("2026-10-30")
	if err != nil {
		return err
	}
	// Los códigos son ilustrativos: los válidos salen de las tablas, por ejemplo
	// TipoGranoConsultar o PuertoConsultar.
	coe, err := autorizar(ctx, client, agro.LiquidacionAutorizarParams{
		Liquidacion: agro.LiquidacionLPG{
			PtoEmision:           ptoEmision,
			NroOrden:             ultimo + 1,
			CUITComprador:        cuit,
			NroActComprador:      40,
			NroIngBrutoComprador: 901234567,
			CodTipoOperacion:     "1", // compraventa
			EsLiquidacionPropia:  agro.No,
			EsCanje:              "N",
			CodPuerto:            14,
			DesPuertoLocalidad:   "Rosario",
			CodGrano:             31,
			CUITVendedor:         "30712345671",
			NroIngBrutoVendedor:  900123,
			ActuaCorredor:        agro.No,
			LiquidaCorredor:      agro.No,
			FechaPrecioOperacion: fechaPrecio,
			PrecioRefTn:          250000,
			CodGradoEnt:          agro.GradoG2,
			ValGradoEnt:          1,
			FactorEnt:            100,
			AlicIVAOperacion:     new(10.5),
			CampaniaPPal:         2526,

			CodLocalidadProcedencia: 3,
			CodProvProcedencia:      1,

			// Sin certificados de depósito, van el peso y la procedencia.
			PesoNetoSinCertificado:                30000,
			CodLocalidadProcedenciaSinCertificado: 3,
			CodProvProcedenciaSinCertificado:      new(1),
		},
		Deducciones: []agro.DeduccionLPG{{CodigoConcepto: "CO", DetalleAclaratorio: "Comisión", ComisionGastosAdm: new(1.5), AlicuotaIVA: 21}},
		Retenciones: []agro.RetencionLPG{{CodigoConcepto: "RG", BaseCalculo: new(7500000.0), Alicuota: 2}},
	})
	if err != nil {
		return err
	}
	fmt.Println("COE:", coe)

	liq, err := client.LPG.LiquidacionXCOEConsultar(ctx, coe, true)
	if err != nil {
		return err
	}
	fmt.Printf("Estado: %s, neto a pagar: %.2f\n", liq.Autorizacion.Estado, liq.Autorizacion.TotalNetoAPagar)
	if liq.PDF == "" {
		return nil // ARCA no la pudo generar: se puede pedir más tarde
	}
	pdf, err := base64.StdEncoding.DecodeString(liq.PDF)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Base("lpg-"+coe+".pdf"), pdf, 0o600)
}

// autorizar autoriza una liquidación y devuelve su COE. Si el resultado es
// incierto, la busca.
func autorizar(ctx context.Context, client *agro.Client, p agro.LiquidacionAutorizarParams) (string, error) {
	r, err := client.LPG.LiquidacionAutorizar(ctx, p)
	if err == nil {
		return r.Autorizacion.COE, nil
	}
	if !agro.EsIncierto(err) {
		return "", err
	}
	log.Println("No se sabe si se autorizó:", err)
	time.Sleep(5 * time.Second) // ARCA puede seguir procesando el pedido

	l := p.Liquidacion
	ultimo, err := client.LPG.LiquidacionUltimoNroOrdenConsultar(ctx, l.PtoEmision)
	if err != nil {
		return "", fmt.Errorf("todavía no se sabe si se autorizó: %w", err)
	}
	if ultimo < l.NroOrden {
		return "", fmt.Errorf("no se autorizó: se puede volver a enviar con el número de orden %d", l.NroOrden)
	}
	c, err := client.LPG.LiquidacionXNroOrdenConsultar(ctx, l.PtoEmision, l.NroOrden)
	if err != nil {
		return "", fmt.Errorf("todavía no se sabe si se autorizó: %w", err)
	}
	// Otro proceso pudo haber usado el mismo número de orden.
	if c.Liquidacion == nil || c.Liquidacion.CUITVendedor != common.NormalizeCUIT(l.CUITVendedor) ||
		c.Liquidacion.CodGrano != l.CodGrano || c.Liquidacion.PesoNetoSinCertificado != l.PesoNetoSinCertificado {
		return "", fmt.Errorf("el número de orden %d es de otra liquidación (COE %s)", l.NroOrden, c.Autorizacion.COE)
	}
	return c.Autorizacion.COE, nil
}
