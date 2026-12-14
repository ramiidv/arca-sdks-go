// Emisión segura: el intento se guarda antes de enviar la factura, así, si el
// proceso se corta o la respuesta se pierde, siempre se puede saber si quedó
// autorizada.
//
// Con ARCA_CUIT, y el certificado y la clave en ./certs:
//
//	go run ./examples/facturacion/emision-segura
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// archivo hace de base de datos: guarda el último intento.
const archivo = "intento.json"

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
	client, err := facturacion.New(facturacion.Config{Config: arca.Config{
		CUIT:          os.Getenv("ARCA_CUIT"),
		Cert:          string(cert),
		Key:           string(key),
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		return err
	}

	// Si quedó un intento de una ejecución anterior, hay que resolverlo primero.
	b, err := os.ReadFile(archivo)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err // puede haber un intento pendiente: no se emite sin leerlo
	}
	if err == nil {
		var pendiente facturacion.Intento
		if err := json.Unmarshal(b, &pendiente); err != nil {
			return err
		}
		return resolver(ctx, client, pendiente)
	}

	ultimo, err := client.UltimoComprobante(ctx, 1, facturacion.FacturaB)
	if err != nil {
		return err
	}
	cbte := facturacion.Comprobante{
		PtoVta:   1,
		CbteTipo: facturacion.FacturaB,
		CbteNro:  ultimo + 1,
		// Con la fecha fija, el intento y lo que se envía coinciden aunque pase
		// la medianoche.
		Fecha: common.FechaDe(client.WSAA().Now()),
		Items: []facturacion.Item{{Total: 1210, IVA: facturacion.Iva21}},
	}
	armado, err := client.Armar(cbte)
	if err != nil {
		return err
	}
	b, err = json.Marshal(armado.Intento)
	if err != nil {
		return err
	}
	if err := os.WriteFile(archivo, b, 0o600); err != nil {
		return err
	}

	f, err := client.Facturar(ctx, cbte)
	if errors.Is(err, facturacion.ErrResultadoIncierto) || facturacion.RequiereRecuperacion(err) {
		// ARCA puede seguir procesando el pedido original.
		time.Sleep(5 * time.Second)
		return resolver(ctx, client, armado.Intento)
	}
	// Con cualquier otro error no se emitió nada.
	if quitar := os.Remove(archivo); err != nil || quitar != nil {
		return errors.Join(err, quitar)
	}
	fmt.Println("Autorizada:", f.CbteNro, f.CAE)
	return nil
}

func resolver(ctx context.Context, client *facturacion.Client, intento facturacion.Intento) error {
	r, err := client.Recuperar(ctx, intento)
	if errors.Is(err, common.ErrRechazo) {
		// ARCA tiene el comprobante como rechazado: no quedó autorizado.
		return errors.Join(err, os.Remove(archivo))
	}
	if err != nil {
		return err // el intento sigue guardado: se resuelve en la próxima ejecución
	}
	switch r.Estado {
	case facturacion.Autorizado:
		fmt.Println("Recuperada:", r.Factura.CbteNro, r.Factura.CAE)
	case facturacion.NoEmitido:
		fmt.Println("No se emitió: se puede enviar de nuevo con el número", intento.CbteNro)
	case facturacion.Conflicto:
		fmt.Printf("El número %d lo usó otro comprobante\n", intento.CbteNro)
	}
	return os.Remove(archivo)
}
