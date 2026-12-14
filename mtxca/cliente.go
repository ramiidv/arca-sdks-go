package mtxca

import (
	"context"
	"fmt"
	"math"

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

	// WSMTXCAEndpoint es una URL propia de WSMTXCA (proxy, mock). Tiene que ser
	// https:// (http:// solo en loopback), sin usuario ni contraseña.
	WSMTXCAEndpoint string
	// MontoIdentificacionConsumidorFinal es el total en pesos desde el que un
	// comprobante a consumidor final sin identificar se rechaza sin consultar a
	// ARCA, al autorizar con CAE. Por defecto,
	// [common.MontoIdentificacionConsumidorFinal]. math.Inf(1) desactiva el
	// control. En moneda extranjera sin cotización no se controla.
	MontoIdentificacionConsumidorFinal float64
	// OnEvento recibe el aviso general que ARCA puede agregar a cualquier
	// respuesta (por ejemplo, un mantenimiento programado) y el método que lo
	// trajo, también en las consultas que devuelven una lista o un número y en
	// los rechazos. Tiene que ser seguro para uso concurrente. Un panic suyo se
	// ignora.
	OnEvento func(evento CodigoDescripcion, metodo string)
}

// Client es el cliente de WSMTXCA. Se puede usar desde varias goroutines. Se crea
// con [New].
type Client struct {
	*arca.Base
	wsmtxca  *service.Client
	tope     float64
	onEvento func(CodigoDescripcion, string)
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceWSMTXCA)
	if err != nil {
		return nil, err
	}
	tope := cfg.MontoIdentificacionConsumidorFinal
	if tope == 0 {
		tope = common.MontoIdentificacionConsumidorFinal
	}
	if math.IsNaN(tope) || tope < 0 {
		d := common.ErrorMontoIdentificacion(tope)
		return nil, &common.ValidationError{
			Message: "Validación: " + d.Field + " " + d.Message,
			Field:   d.Field,
			Details: []common.ValidationErrorDetail{*d},
		}
	}
	wsmtxca, err := service.New(cfg.Config, endpointsWSMTXCA, cfg.WSMTXCAEndpoint, "wsmtxcaEndpoint", namespaceWSMTXCA)
	if err != nil {
		return nil, err
	}
	return &Client{Base: base, wsmtxca: wsmtxca, tope: tope, onEvento: cfg.OnEvento}, nil
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) arca.ServiceStatus {
	return service.StatusOf(ctx, service.Check{Name: serviceWSMTXCA, Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		res, err := c.llamar(ctx, "dummy", nil, soap.Consulta)
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, "dummy")
	}})[0]
}

// llamar hace una llamada; sin params (dummy) el Body va vacío. WSMTXCA es
// unqualified y las respuestas quedan como texto: las convierte el schema de cada
// operación.
func (c *Client) llamar(ctx context.Context, method string, params []*xmlutil.Element, kind soap.Kind) (*xmlutil.Element, error) {
	res, err := c.wsmtxca.Call(ctx, method, params, soap.ArcaOptions{
		Options:              soap.Options{Kind: kind, TextOnly: true},
		RequestElement:       method + "Request",
		EmptyBody:            len(params) == 0,
		SOAPActionFromMethod: true,
	})
	if err != nil {
		return nil, err
	}
	c.notificar(res, method)
	return res, nil
}

// notificar pasa a OnEvento el evento de una respuesta. Un evento ilegible se
// ignora.
func (c *Client) notificar(res *xmlutil.Element, method string) {
	var r struct {
		Evento *CodigoDescripcion `xml:"evento"`
	}
	if c.onEvento == nil || schema.Decode(res, &r, method, schema.DecodeOptions{}) != nil || r.Evento == nil {
		return
	}
	defer func() { _ = recover() }() // un callback que falla no afecta la operación
	c.onEvento(*r.Evento, method)
}

// conAuth agrega a los parámetros el elemento authRequest, que va primero en
// todos los pedidos, con un ticket vigente.
func (c *Client) conAuth(ctx context.Context, params []*xmlutil.Element) ([]*xmlutil.Element, error) {
	t, err := c.WSAA().AccessTicket(ctx, serviceWSMTXCA)
	if err != nil {
		return nil, err
	}
	auth := (&xmlutil.Element{Name: "authRequest"}).Add(
		xmlutil.NewElement("token", t.Token),
		xmlutil.NewElement("sign", t.Sign),
		xmlutil.NewElement("cuitRepresentada", c.CUIT()),
	)
	return append([]*xmlutil.Element{auth}, params...), nil
}

// consultar hace una consulta autenticada y decodifica la respuesta en un T. req
// son los parámetros (nil si no lleva); elemento, si no está vacío, es el que los
// contiene.
func consultar[T any](ctx context.Context, c *Client, method, elemento string, req any) (*T, error) {
	var params []*xmlutil.Element
	if req != nil {
		var err error
		if params, err = schema.Encode(req, method, nil); err != nil {
			return nil, err
		}
	}
	if elemento != "" {
		params = []*xmlutil.Element{{Name: elemento, Children: params}}
	}
	params, err := c.conAuth(ctx, params)
	if err != nil {
		return nil, err
	}
	res, err := c.llamar(ctx, method, params, soap.Consulta)
	if err != nil {
		return nil, err
	}
	if err := erroresDe(res, method); err != nil {
		return nil, err
	}
	out := new(T)
	if err := schema.Decode(res, out, method, schema.DecodeOptions{OmitEmptyLists: true}); err != nil {
		return nil, err
	}
	return out, nil
}

// erroresDe devuelve los errores de una respuesta (arrayErrores) como un
// [*common.ServiceError], o nil si no trae.
func erroresDe(res *xmlutil.Element, method string) error {
	return soap.CheckServiceErrors(res, "WSMTXCA "+method, true)
}

// UltimoComprobante devuelve el número del último comprobante autorizado o
// informado para el punto de venta y el tipo, o 0 si no hay ninguno.
func (c *Client) UltimoComprobante(ctx context.Context, ptoVta int, tipo CbteTipo) (int64, error) {
	r, err := consultar[ultimoResp](ctx, c, "consultarUltimoComprobanteAutorizado", "consultaUltimoComprobanteAutorizadoRequest",
		ultimoReq{CodigoTipoComprobante: tipo, NumeroPuntoVenta: ptoVta})
	if err != nil {
		if soloCodigo(err, codigoSinComprobantes) {
			return 0, nil
		}
		return 0, err
	}
	return r.NumeroComprobante, nil
}

// ConsultarComprobante devuelve los datos que tiene ARCA de un comprobante
// autorizado con CAE o informado con CAEA. Si no existe, el error es un
// [*common.ServiceError].
func (c *Client) ConsultarComprobante(ctx context.Context, ptoVta int, tipo CbteTipo, nro int64) (*ComprobanteAutorizado, error) {
	const method = "consultarComprobante"
	r, err := consultar[consultarResp](ctx, c, method, "consultaComprobanteRequest",
		consultarReq{CodigoTipoComprobante: tipo, NumeroPuntoVenta: ptoVta, NumeroComprobante: nro})
	if err != nil {
		return nil, err
	}
	return &ComprobanteAutorizado{Comprobante: r.Comprobante, Observaciones: r.Observaciones, Evento: r.Evento}, nil
}

// URLQR devuelve la URL del QR que va en el comprobante impreso (RG 4892). opts
// puede ser nil. Si el comprobante se autorizó sin CotizacionMoneda (con
// CancelaEnMismaMonedaExtranjera "S"), usá el que devuelve
// [Client.ConsultarComprobante].
func (c *Client) URLQR(cbte *ComprobanteAutorizado, opts *common.QROptions) (string, error) {
	fail := func(campo, motivo string, valor any) (string, error) {
		return "", &common.ValidationError{
			Message: fmt.Sprintf("QR: %s: %s", campo, motivo),
			Field:   campo,
			Details: []common.ValidationErrorDetail{{Field: campo, Message: motivo, Value: valor}},
		}
	}
	if t := cbte.CodigoTipoAutorizacion; t != "E" && t != "A" {
		return fail("codigoTipoAutorizacion", `debe ser "E" (CAE) o "A" (CAEA)`, t)
	}
	if cbte.FechaEmision.IsZero() {
		return fail("fechaEmision", "es obligatoria para el QR", nil)
	}
	cotizacion := cbte.CotizacionMoneda
	if cotizacion == 0 {
		if cbte.CodigoMoneda != MonedaPesos {
			return fail("cotizacionMoneda", "es obligatoria para el QR (consultala con ConsultarComprobante)", nil)
		}
		cotizacion = 1
	}
	in := common.QRInput{
		Fecha:      cbte.FechaEmision,
		CUIT:       c.CUIT(),
		PtoVta:     cbte.NumeroPuntoVenta,
		TipoCmp:    int(cbte.CodigoTipoComprobante),
		NroCmp:     cbte.NumeroComprobante,
		Importe:    cbte.ImporteTotal,
		Moneda:     cbte.CodigoMoneda,
		Ctz:        cotizacion,
		NroDocRec:  sinGuiones(cbte.NumeroDocumento),
		TipoCodAut: cbte.CodigoTipoAutorizacion,
		CodAut:     cbte.CodigoAutorizacion,
	}
	if cbte.CodigoTipoDocumento != 0 {
		in.TipoDocRec = new(int(cbte.CodigoTipoDocumento))
	}
	return common.GenerarURLQR(in, opts)
}
