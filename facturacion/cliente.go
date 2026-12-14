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
	// WSFEXEndpoint es una URL propia de WSFEX (exportación), con las mismas
	// condiciones.
	WSFEXEndpoint string
	// ParamCacheTTL es cuánto se guardan en memoria las tablas de parámetros
	// ([Client.TiposComprobante], [Client.Monedas], etc.). Por defecto, 24
	// horas; un valor negativo desactiva el caché. Los puntos de venta y las
	// cotizaciones nunca se guardan.
	ParamCacheTTL time.Duration
	// MontoIdentificacionConsumidorFinal es el total en pesos desde el que un
	// comprobante a consumidor final sin identificar se rechaza sin consultar a
	// ARCA, al autorizar con CAE. Por defecto,
	// [common.MontoIdentificacionConsumidorFinal].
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
	wsfe     servicio
	wsfex    servicio
	params   paramCache
	cuit     int64
	tope     float64
	tributos []TributoTipo
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceWSFE, serviceWSFEX)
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
	wsfex, err := service.New(cfg.Config, endpointsWSFEX, cfg.WSFEXEndpoint, "wsfexEndpoint", namespaceWSFEX)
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
		wsfe:     servicio{wsfe, serviceWSFE, errorWSFE},
		wsfex:    servicio{wsfex, serviceWSFEX, errorWSFEX},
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

// contextoCAEA es el contexto sin el control del tope de identificación: un
// comprobante de contingencia ya existe y hay que poder informarlo.
func (c *Client) contextoCAEA() contexto {
	cc := c.contexto()
	cc.tope = math.Inf(1)
	return cc
}

// Estado es el de los servicios de factura electrónica.
type Estado struct {
	// WSFE es el de WSFEv1 (mercado interno).
	WSFE arca.ServiceStatus
	// WSFEX es el de WSFEX (exportación).
	WSFEX arca.ServiceStatus
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) Estado {
	s := service.StatusOf(ctx, c.wsfe.check("FEDummy"), c.wsfex.check("FEXDummy"))
	return Estado{WSFE: s[0], WSFEX: s[1]}
}

// servicio es uno de los dos web services: los dos son ASMX con
// elementFormDefault="qualified". Las respuestas quedan como texto: las convierte
// el schema de cada operación.
type servicio struct {
	cliente *service.Client
	// nombre es el del ticket de acceso.
	nombre string
	// errorDe devuelve el error con el que ARCA rechazó el pedido, o nil.
	errorDe func(*xmlutil.Element) error
}

func (s servicio) llamar(ctx context.Context, method string, params []*xmlutil.Element, kind soap.Kind) (*xmlutil.Element, error) {
	return s.cliente.Call(ctx, method, params, soap.ArcaOptions{
		Options:              soap.Options{Kind: kind, TextOnly: true},
		Qualified:            true,
		SOAPActionFromMethod: true,
	})
}

func (s servicio) check(dummy string) service.Check {
	return service.Check{Name: s.nombre, Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		res, err := s.llamar(ctx, dummy, nil, soap.Consulta)
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, dummy)
	}}
}

// auth devuelve el elemento Auth, que va primero en todos los pedidos, con un
// ticket vigente del servicio.
func (c *Client) auth(ctx context.Context, s servicio) (*xmlutil.Element, error) {
	t, err := c.WSAA().AccessTicket(ctx, s.nombre)
	if err != nil {
		return nil, err
	}
	return (&xmlutil.Element{Name: "Auth"}).Add(
		xmlutil.NewElement("Token", t.Token),
		xmlutil.NewElement("Sign", t.Sign),
		xmlutil.NewElement("Cuit", c.CUIT()),
	), nil
}

// consultar hace una consulta autenticada a un servicio y decodifica la
// respuesta en un T. req son los parámetros (nil si no lleva). Si ARCA responde
// con errores devuelve un *WSFEError, o un *common.AuthError si son de
// autenticación.
func consultar[T any](ctx context.Context, c *Client, s servicio, method string, req any) (*T, error) {
	var params []*xmlutil.Element
	if req != nil {
		var err error
		if params, err = schema.Encode(req, method, nil); err != nil {
			return nil, err
		}
	}
	auth, err := c.auth(ctx, s)
	if err != nil {
		return nil, err
	}
	pedido := append([]*xmlutil.Element{auth}, params...)
	if _, ok := req.(ultimoExpoReq); ok {
		// FEXGetLast_CMP lleva los parámetros dentro de Auth.
		pedido = []*xmlutil.Element{auth.Add(params...)}
	}
	res, err := s.llamar(ctx, method, pedido, soap.Consulta)
	if err != nil {
		return nil, err
	}
	if err := s.errorDe(res); err != nil {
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

// errorWSFE es el error con el que WSFEv1 rechazó el pedido, o nil.
func errorWSFE(res *xmlutil.Element) error { return errorDeNegocio(erroresDe(res), erroresAuthWSFE) }

// errorDeNegocio devuelve e como error: nil si es nil, o un *common.AuthError si
// tiene alguno de los códigos de autenticación.
func errorDeNegocio(e *WSFEError, codigosAuth []int) error {
	switch {
	case e == nil:
		return nil
	case tieneCodigo(e.Errors, codigosAuth...):
		return authErrorDe(e, codigosAuth)
	}
	return e
}

// sinCampo es el error de una consulta cuya respuesta no trae un campo
// obligatorio.
func sinCampo(method, campo string) error {
	return &common.ResponseError{Message: "Respuesta de " + method + " sin " + campo}
}
