package facturacion

import (
	"context"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Config es la configuración de un [Client]. Salvo [arca.Config], el valor cero
// de cada campo usa el valor por defecto.
type Config struct {
	arca.Config

	// WSFEEndpoint es una URL propia de WSFEv1 (proxy, mock). Tiene que ser
	// https:// (http:// solo en loopback), sin usuario ni contraseña.
	WSFEEndpoint string
	// ParamCacheTTL es cuánto se guardan en memoria las tablas de parámetros
	// ([Client.TiposComprobante], [Client.Monedas], etc.). Por defecto, 24
	// horas; un valor negativo desactiva el caché. Los puntos de venta y las
	// cotizaciones nunca se guardan.
	ParamCacheTTL time.Duration
	// MontoIdentificacionConsumidorFinal es el total en pesos desde el que un
	// comprobante a consumidor final sin identificar se rechaza sin consultar a
	// ARCA. Por defecto, [common.MontoIdentificacionConsumidorFinal].
	// math.Inf(1) desactiva el control. En moneda extranjera sin cotización no
	// se controla: lo rechaza ARCA con el error 10015.
	MontoIdentificacionConsumidorFinal float64
	// TributosTransparenciaFiscal son los tributos que cuentan como "Otros
	// Impuestos Nacionales Indirectos" en [Importes]. nil: los nacionales y los
	// internos. Una lista vacía deja esos importes en 0.
	TributosTransparenciaFiscal []TributoTipo
}

const paramCacheTTL = 24 * time.Hour

// Client es el cliente de factura electrónica. Se puede usar desde varias
// goroutines. Se crea con [New].
type Client struct {
	*arca.Base
	wsfe     *service.Client
	params   paramCache
	cuit     int64
	tope     float64
	tributos []TributoTipo
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceWSFE)
	if err != nil {
		return nil, err
	}
	tope := cfg.MontoIdentificacionConsumidorFinal
	if tope == 0 {
		tope = common.MontoIdentificacionConsumidorFinal
	}
	if math.IsNaN(tope) || tope < 0 {
		d := common.ErrorMontoIdentificacion(tope)
		return nil, invalido(d.Field, tope, "%s %s", d.Field, d.Message)
	}
	wsfe, err := service.New(cfg.Config, endpointsWSFE, cfg.WSFEEndpoint, "wsfeEndpoint", namespaceWSFE)
	if err != nil {
		return nil, err
	}
	ttl := cfg.ParamCacheTTL
	if ttl == 0 {
		ttl = paramCacheTTL
	}
	cuit, err := strconv.ParseInt(base.CUIT(), 10, 64)
	if err != nil {
		return nil, invalido("cuit", nil, "cuit no es un número")
	}
	return &Client{
		Base:     base,
		wsfe:     wsfe,
		params:   paramCache{ttl: ttl},
		cuit:     cuit,
		tope:     tope,
		tributos: slices.Clone(cfg.TributosTransparenciaFiscal),
	}, nil
}

// contexto devuelve los datos que usan las validaciones, con la fecha de hoy
// según el reloj de ARCA.
func (c *Client) contexto() contexto {
	return contexto{cuit: c.cuit, hoy: common.FechaDe(c.WSAA().Now()), tope: c.tope, tributos: c.tributos}
}

// Estado es el de los servicios de factura electrónica.
type Estado struct {
	// WSFE es el de WSFEv1 (mercado interno).
	WSFE arca.ServiceStatus
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) Estado {
	s := service.StatusOf(ctx, service.Check{Name: "wsfe", Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		res, err := c.llamarWSFE(ctx, "FEDummy", nil, soap.Consulta)
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, "FEDummy")
	}})
	return Estado{WSFE: s[0]}
}

// llamarWSFE llama a un método de WSFEv1, un servicio ASMX con
// elementFormDefault="qualified". La respuesta queda como texto: la convierte
// el schema de cada operación.
func (c *Client) llamarWSFE(ctx context.Context, method string, params []*xmlutil.Element, kind soap.Kind) (*xmlutil.Element, error) {
	return c.wsfe.Call(ctx, method, params, soap.ArcaOptions{
		Options:              soap.Options{Kind: kind, TextOnly: true},
		Qualified:            true,
		SOAPActionFromMethod: true,
	})
}

// auth devuelve el elemento Auth, que va primero en todos los pedidos, con un
// ticket vigente de service.
func (c *Client) auth(ctx context.Context, service string) (*xmlutil.Element, error) {
	t, err := c.WSAA().AccessTicket(ctx, service)
	if err != nil {
		return nil, err
	}
	return (&xmlutil.Element{Name: "Auth"}).Add(
		xmlutil.NewElement("Token", t.Token),
		xmlutil.NewElement("Sign", t.Sign),
		xmlutil.NewElement("Cuit", c.CUIT()),
	), nil
}

// consultar hace una consulta autenticada a WSFEv1 y decodifica la respuesta en
// un T. req son los parámetros (nil si no lleva). Si ARCA responde con errores
// devuelve un *WSFEError, o un *common.AuthError si son de autenticación.
func consultar[T any](ctx context.Context, c *Client, method string, req any) (*T, error) {
	var params []*xmlutil.Element
	if req != nil {
		var err error
		if params, err = schema.Encode(req, method, nil); err != nil {
			return nil, err
		}
	}
	auth, err := c.auth(ctx, serviceWSFE)
	if err != nil {
		return nil, err
	}
	res, err := c.llamarWSFE(ctx, method, append([]*xmlutil.Element{auth}, params...), soap.Consulta)
	if err != nil {
		return nil, err
	}
	if err := errorWSFE(res); err != nil {
		return nil, err
	}
	out := new(T)
	if err := schema.Decode(res, out, method, schema.DecodeOptions{OmitEmptyLists: true}); err != nil {
		return nil, err
	}
	return out, nil
}

// erroresDe devuelve los Errors de una respuesta de WSFEv1, o nil si no trae.
func erroresDe(res *xmlutil.Element) *WSFEError {
	if errs := soap.ExtractServiceErrors(res, true); len(errs) > 0 {
		return newWSFEError("WSFE", errs)
	}
	return nil
}

// errorWSFE es el error con el que ARCA rechazó el pedido, o nil.
func errorWSFE(res *xmlutil.Element) error {
	e := erroresDe(res)
	switch {
	case e == nil:
		return nil
	case tieneCodigo(e.Errors, erroresAuthWSFE...):
		return authErrorDe(e, erroresAuthWSFE)
	}
	return e
}

// sinCampo es el error de una consulta cuya respuesta no trae un campo
// obligatorio.
func sinCampo(method, campo string) error {
	return &common.ResponseError{Message: "Respuesta de " + method + " sin " + campo}
}
