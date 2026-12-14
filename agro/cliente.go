package agro

import (
	"context"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Config es la configuración de un [Client].
type Config struct {
	arca.Config

	// CPEEndpoint es una URL propia de WSCPE (proxy, mock). Tiene que ser
	// https:// (http:// solo en loopback), sin usuario ni contraseña.
	CPEEndpoint string
	// LPGEndpoint es una URL propia de WSLPG, con las mismas condiciones.
	LPGEndpoint string
}

// Client accede a los servicios agropecuarios. Se puede usar desde varias
// goroutines. Se crea con [New].
type Client struct {
	*arca.Base
	// CPE son las operaciones de la Carta de Porte Electrónica.
	CPE *CPE
	// LPG son las operaciones de la liquidación y la certificación de granos.
	LPG *LPG
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceCPE, serviceLPG)
	if err != nil {
		return nil, err
	}
	cpe, err := service.New(cfg.Config, endpointsCPE, cfg.CPEEndpoint, "cpeEndpoint", namespaceCPE)
	if err != nil {
		return nil, err
	}
	lpg, err := service.New(cfg.Config, endpointsLPG, cfg.LPGEndpoint, "lpgEndpoint", namespaceLPG)
	if err != nil {
		return nil, err
	}
	return &Client{Base: base, CPE: &CPE{base: base, ws: cpe}, LPG: &LPG{base: base, ws: lpg}}, nil
}

// Estado es el de cada servicio.
type Estado struct {
	CPE arca.ServiceStatus
	LPG arca.ServiceStatus
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) Estado {
	s := service.StatusOf(ctx,
		service.Check{Name: serviceCPE, Dummy: c.CPE.dummy},
		service.Check{Name: serviceLPG, Dummy: c.LPG.dummy})
	return Estado{CPE: s[0], LPG: s[1]}
}

// conReglas es un pedido con validaciones entre campos.
type conReglas interface {
	reglas(errs *[]common.ValidationErrorDetail)
}

// codificar valida un pedido y lo convierte en XML.
func codificar(operacion string, pedido any) ([]*xmlutil.Element, error) {
	var reglas func(*[]common.ValidationErrorDetail)
	if p, ok := pedido.(conReglas); ok {
		reglas = p.reglas
	}
	return schema.Encode(pedido, operacion, reglas)
}

// decodificar lee una respuesta. En una emisión, que ya está hecha, omite los
// datos secundarios que no se pueden interpretar.
func decodificar[T any](node *xmlutil.Element, path string, kind soap.Kind) (*T, error) {
	out := new(T)
	emision := kind == soap.Emision
	if err := schema.Decode(node, out, path, schema.DecodeOptions{OmitEmptyLists: true, Emision: emision, Tolerant: emision}); err != nil {
		return nil, err
	}
	return out, nil
}
