// Carta de porte automotor: la autoriza, guarda la constancia en PDF y, si no se
// sabe cómo terminó, averigua si quedó autorizada.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/agro/carta-de-porte
package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"time"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

const cuitDestino = "30500011129" // la planta de destino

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

	const sucursal = 1
	nroOrden, err := client.CPE.SiguienteNroOrden(ctx, sucursal, agro.TipoCPEAutomotor)
	if err != nil {
		return err
	}
	cpe, err := autorizar(ctx, client, agro.AutorizarCPEAutomotorParams{
		Cabecera:           agro.CabeceraAutomotorCPE{TipoCP: agro.TipoCPEAutomotor, CUITSolicitante: cuit, Sucursal: sucursal, NroOrden: nroOrden},
		Origen:             agro.OrigenCPEAutomotor{Productor: &agro.OrigenProductorCPE{CodProvincia: 1, CodLocalidad: 10270}},
		EsSolicitanteCampo: true,
		DatosCarga:         agro.DatosCargaAutomotorCPE{CodGrano: 23, Cosecha: 2526, PesoBruto: 42000, PesoTara: 12000},
		Destino:            agro.DestinoCPE{CUIT: cuitDestino, CodProvincia: 12, CodLocalidad: 5244, Planta: 1938},
		Destinatario:       agro.DestinatarioCPE{CUIT: cuitDestino},
		Transporte: agro.TransporteAutomotorCPE{
			CUITTransportista: "20999888772",
			Dominio:           []string{"AB123CD"},
			FechaHoraPartida:  time.Now().Add(time.Hour),
			KmRecorrer:        250,
			CUITChofer:        "27300000008",
			Tarifa:            new(1500.5),
			CUITPagadorFlete:  "30712345671",
		},
	})
	if err != nil {
		return err
	}
	fmt.Println("CTG:", cpe.Cabecera.NroCTG, "estado:", cpe.Cabecera.Estado.Descripcion())
	for _, a := range cpe.Advertencias {
		log.Printf("Advertencia %d: %s", a.Code, a.Msg)
	}
	if cpe.PDF == "" {
		return nil // se puede pedir más tarde con ConsultarCPEAutomotor
	}
	pdf, err := base64.StdEncoding.DecodeString(cpe.PDF)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Base("cpe-"+cpe.Cabecera.NroCTG+".pdf"), pdf, 0o600)
}

// autorizar autoriza una carta de porte. Si el resultado es incierto, la busca.
func autorizar(ctx context.Context, client *agro.Client, p agro.AutorizarCPEAutomotorParams) (*agro.CPEAutomotorDetalle, error) {
	cpe, err := client.CPE.AutorizarCPEAutomotor(ctx, p)
	if !agro.EsIncierto(err) {
		return cpe, err
	}
	log.Println("No se sabe si se autorizó:", err)
	time.Sleep(5 * time.Second) // ARCA puede seguir procesando el pedido

	cab := p.Cabecera
	ultimo, err := client.CPE.ConsultarUltNroOrden(ctx, cab.Sucursal, cab.TipoCP)
	if err != nil {
		return nil, fmt.Errorf("todavía no se sabe si se autorizó: %w", err)
	}
	if ultimo < cab.NroOrden {
		return nil, fmt.Errorf("no se autorizó: se puede volver a enviar con el número de orden %d", cab.NroOrden)
	}
	cpe, err = client.CPE.ConsultarCPEAutomotor(ctx, agro.ConsultarCPEParams{
		CartaPorte: &agro.CartaPorteID{TipoCPE: cab.TipoCP, Sucursal: cab.Sucursal, NroOrden: cab.NroOrden},
	})
	if err != nil {
		return nil, fmt.Errorf("todavía no se sabe si se autorizó: %w", err)
	}
	if !esLaMisma(cpe, p) {
		return nil, fmt.Errorf("el número de orden %d es de otra carta de porte (CTG %s)", cab.NroOrden, cpe.Cabecera.NroCTG)
	}
	return cpe, nil
}

// esLaMisma dice si cpe es la que se intentó autorizar: otro proceso pudo haber
// usado el mismo número de orden.
func esLaMisma(cpe *agro.CPEAutomotorDetalle, p agro.AutorizarCPEAutomotorParams) bool {
	if cpe.Destino == nil || cpe.Transporte == nil || cpe.DatosCarga == nil {
		return false
	}
	return cpe.Destino.CUIT == common.NormalizeCUIT(p.Destino.CUIT) &&
		cpe.Destino.Planta == p.Destino.Planta &&
		slices.Equal(cpe.Transporte.Dominio, p.Transporte.Dominio) &&
		cpe.DatosCarga.PesoBruto == p.DatosCarga.PesoBruto
}
