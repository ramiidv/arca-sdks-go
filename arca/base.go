package arca

import (
	"context"
	"fmt"
	"slices"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/endpoint"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// Base es lo que tienen en común los clientes de todos los SDK: la CUIT
// representada, el entorno y el cliente de WSAA. Cada SDK la incluye en su
// cliente; no hace falta crearla a mano.
type Base struct {
	cuit       string
	production bool
	wsaa       *wsaa.Client
	services   []string
}

// New valida la configuración y crea la base de un SDK, con un cliente de WSAA
// nuevo o el de cfg.WSAA. services son los servicios de WSAA que usa el SDK
// (ej: "wsfe"). Devuelve un [*common.ValidationError] si algún dato es inválido
// o si cfg.WSAA es de otro entorno.
func New(cfg Config, services ...string) (*Base, error) {
	cuit, err := common.ValidateCUIT(cfg.CUIT)
	if err != nil {
		return nil, err
	}
	if err := (soap.Options{
		Timeout: cfg.Timeout, Retries: cfg.Retries, RetryDelay: cfg.RetryDelay, MaxResponseBytes: cfg.MaxResponseBytes,
	}).Validate(); err != nil {
		return nil, err
	}
	if cfg.WSAAEndpoint != "" {
		if _, err := endpoint.Validate(cfg.WSAAEndpoint, "wsaaEndpoint"); err != nil {
			return nil, err
		}
	}
	client := cfg.WSAA
	if client != nil {
		if err := checkSharedWSAA(client, cfg.Production); err != nil {
			return nil, err
		}
	} else if client, err = wsaa.New(cfg.wsaaConfig()); err != nil {
		return nil, err
	}
	return &Base{cuit: cuit, production: cfg.Production, wsaa: client, services: slices.Clone(services)}, nil
}

// checkSharedWSAA controla que un cliente de WSAA compartido sea del mismo
// entorno que el SDK: un ticket de homologación no sirve en producción, ni al
// revés. Con un endpoint propio (proxy, mock) no se puede saber, así que no se
// controla.
func checkSharedWSAA(client *wsaa.Client, production bool) error {
	official := client.Endpoint() == wsaa.EndpointProduction || client.Endpoint() == wsaa.EndpointTesting
	if !official || client.Production() == production {
		return nil
	}
	env := func(production bool) string {
		if production {
			return "producción"
		}
		return "homologación"
	}
	return &common.ValidationError{
		Message: fmt.Sprintf("El cliente de WSAA compartido (Config.WSAA) es de %s pero el SDK está configurado para %s "+
			"(Production: %t). Usá el mismo valor de Production en los dos.", env(client.Production()), env(production), production),
		Field:   "wsaa",
		Details: []common.ValidationErrorDetail{{Field: "wsaa", Message: "entorno distinto al del SDK", Value: client.Production()}},
	}
}

// CUIT devuelve la CUIT representada, con 11 dígitos.
func (b *Base) CUIT() string { return b.cuit }

// Production dice si el SDK usa el entorno de producción.
func (b *Base) Production() bool { return b.production }

// WSAA devuelve el cliente de WSAA. Se puede compartir con otros SDK con
// Config.WSAA.
func (b *Base) WSAA() *wsaa.Client { return b.wsaa }

// ClearAuthCache borra los tickets de acceso de los servicios de este SDK, en
// memoria y en el TicketStorage. Vale la advertencia de
// [wsaa.Client.ClearTicket].
func (b *Base) ClearAuthCache(ctx context.Context) {
	for _, s := range b.services {
		b.wsaa.ClearTicket(ctx, s)
	}
}
