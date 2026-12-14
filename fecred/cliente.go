package fecred

import (
	"context"
	"slices"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const (
	// serviceWSFECRED es el nombre del ticket de acceso.
	serviceWSFECRED = "wsfecred"
	namespace       = "http://ar.gob.afip.wsfecred/FECredService/"
)

var endpointsWSFECRED = common.ServiceEndpoints{
	Testing:    "https://fwshomo.afip.gob.ar/wsfecred/FECredService",
	Production: "https://serviciosjava.afip.gob.ar/wsfecred/FECredService",
}

// Config es la configuración de un [Client].
type Config struct {
	arca.Config

	// WSFECREDEndpoint es una URL propia del servicio (proxy, mock). Tiene que
	// ser https:// (http:// solo en loopback), sin usuario ni contraseña.
	WSFECREDEndpoint string
}

// Client consulta y opera sobre Facturas de Crédito Electrónicas (FCE). Se puede
// usar desde varias goroutines. Se crea con [New].
type Client struct {
	*arca.Base
	wsfecred *service.Client
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceWSFECRED)
	if err != nil {
		return nil, err
	}
	s, err := service.New(cfg.Config, endpointsWSFECRED, cfg.WSFECREDEndpoint, "wsfecredEndpoint", namespace)
	if err != nil {
		return nil, err
	}
	return &Client{Base: base, wsfecred: s}, nil
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) arca.ServiceStatus {
	const method = "dummy"
	return service.StatusOf(ctx, service.Check{Name: serviceWSFECRED, Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		res, err := c.wsfecred.Call(ctx, method, nil, soap.ArcaOptions{
			Options:              soap.Options{Kind: soap.Consulta, TextOnly: true},
			EmptyBody:            true,
			SOAPActionFromMethod: true,
		})
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, method)
	}})[0]
}

// reglas son las validaciones de un pedido que no son del tipo de cada campo.
type reglas = func(*[]common.ValidationErrorDetail)

// consultar hace una consulta. req son los campos del pedido, sin authRequest.
func consultar[T any](ctx context.Context, c *Client, method string, req any, extra reglas) (*T, error) {
	return llamar[T](ctx, c, method, req, extra, soap.Consulta)
}

// emitir hace una operación que modifica algo en ARCA: nunca se reintenta.
func emitir[T any](ctx context.Context, c *Client, method string, req any, extra reglas) (*T, error) {
	return llamar[T](ctx, c, method, req, extra, soap.Emision)
}

func llamar[T any](ctx context.Context, c *Client, method string, req any, extra reglas, kind soap.Kind) (*T, error) {
	campos, err := schema.Encode(req, method, extra) // antes de pedir el ticket
	if err != nil {
		return nil, err
	}
	t, err := c.WSAA().AccessTicket(ctx, serviceWSFECRED)
	if err != nil {
		return nil, err
	}
	auth := (&xmlutil.Element{Name: "authRequest"}).Add(
		xmlutil.NewElement("token", t.Token),
		xmlutil.NewElement("sign", t.Sign),
		xmlutil.NewElement("cuitRepresentada", c.CUIT()),
	)
	// La respuesta queda como texto: la convierte el schema de cada operación.
	res, err := c.wsfecred.Call(ctx, method, append([]*xmlutil.Element{auth}, campos...), soap.ArcaOptions{
		Options:              soap.Options{Kind: kind, TextOnly: true},
		RequestElement:       method + "Request",
		SOAPActionFromMethod: true,
	})
	if err != nil {
		return nil, errorDeAutenticacion(err)
	}
	unirObservaciones(res)
	if err := errorDeARCA(res, method, kind); err != nil {
		return nil, err
	}
	out := new(T)
	if err := schema.Decode(res, out, method, schema.DecodeOptions{Emision: kind == soap.Emision, OmitEmptyLists: true}); err != nil {
		return nil, err
	}
	return out, nil
}

// unirObservaciones deja las observaciones en los dos arrays con los que las
// nombra ARCA: el manual y el WSDL los tienen cruzados en algunas operaciones.
func unirObservaciones(res *xmlutil.Element) {
	nombres := []string{"arrayObservaciones", "arrayObservacion"}
	var items []*xmlutil.Element
	for _, n := range nombres {
		for _, array := range res.All(n) {
			items = append(items, array.All("codigoDescripcion")...)
		}
	}
	if len(items) == 0 {
		return
	}
	res.Children = slices.DeleteFunc(res.Children, func(e *xmlutil.Element) bool { return slices.Contains(nombres, e.Name) })
	for _, n := range nombres {
		res.Add(&xmlutil.Element{Name: n, Children: items})
	}
}
