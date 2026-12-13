package sire

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const (
	// serviceSIRE es el nombre del ticket de acceso.
	serviceSIRE   = "sire-ws"
	namespaceSIRE = "http://www.afip.gob.ar/sire/c2005/"
)

var endpointsSIRE = common.ServiceEndpoints{
	Testing:    "https://ws-aplicativos-reca.homo.afip.gob.ar/sire/ws/v1/c2005/2005",
	Production: "https://ws-aplicativos-reca.afip.gob.ar/sire/ws/v1/c2005/2005",
}

// Config es la configuración de un [Client]. CUIT es la del agente de retención.
type Config struct {
	arca.Config

	// SIREEndpoint es una URL propia del servicio (proxy, mock). Tiene que ser
	// https:// (http:// solo en loopback), sin usuario ni contraseña.
	SIREEndpoint string
}

// Client emite, anula y consulta certificados de retención. Se puede usar desde
// varias goroutines. Se crea con [New].
type Client struct {
	*arca.Base
	sire *service.Client
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceSIRE)
	if err != nil {
		return nil, err
	}
	s, err := service.New(cfg.Config, endpointsSIRE, cfg.SIREEndpoint, "sireEndpoint", namespaceSIRE)
	if err != nil {
		return nil, err
	}
	return &Client{Base: base, sire: s}, nil
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) Estado {
	const method = "dummy"
	var out Estado
	out.ServiceStatus = service.StatusOf(ctx, service.Check{Name: serviceSIRE, Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		// Los datos del ambiente vienen en el Header, que service.Client.Call no
		// devuelve.
		body, err := xmlutil.Build(&xmlutil.Element{Name: "ser:" + method, Attrs: []xmlutil.Attr{{Name: "xmlns:ser", Value: namespaceSIRE}}})
		if err != nil {
			return arca.ServerStatus{}, err
		}
		doc, err := soap.Call(ctx, c.sire.Endpoint, body, c.sire.Options(soap.Options{Kind: soap.Consulta, MethodName: method, TextOnly: true}))
		if err != nil {
			return arca.ServerStatus{}, err
		}
		h := doc.First("Envelope").First("Header").First("HeaderInfo")
		out.Ambiente, out.Fecha = h.First("ambiente").Text(), h.First("fecha").Text()
		out.VCore, out.V2005 = h.First("vCore").Text(), h.First("v2005").Text()
		res, err := soap.ExtractMethodResult(doc, method, soap.Consulta, "", true)
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, method)
	}})[0]
	return out
}

// llamar hace un pedido autenticado. El servicio tiene
// elementFormDefault="unqualified" y SOAPAction vacío. La respuesta queda como
// texto: la convierte el schema de cada operación.
func (c *Client) llamar(ctx context.Context, method string, kind soap.Kind, params ...*xmlutil.Element) (*xmlutil.Element, error) {
	t, err := c.WSAA().AccessTicket(ctx, serviceSIRE)
	if err != nil {
		return nil, err
	}
	res, err := c.sire.Call(ctx, method, append([]*xmlutil.Element{
		xmlutil.NewElement("token", t.Token),
		xmlutil.NewElement("sign", t.Sign),
		xmlutil.NewElement("cuitAgente", c.CUIT()),
	}, params...), soap.ArcaOptions{Options: soap.Options{Kind: kind, TextOnly: true}})
	if err != nil {
		return nil, errorDeSIRE(err, method)
	}
	return res, nil
}

// emision envía una emisión o una anulación: nunca se reintenta.
func (c *Client) emision(ctx context.Context, method, elemento string, datos []*xmlutil.Element) (*CertificadoEmitido, error) {
	res, err := c.llamar(ctx, method, soap.Emision, (&xmlutil.Element{Name: elemento}).Add(datos...))
	if e, ok := errors.AsType[*common.ServiceError](err); ok {
		return nil, &common.RechazoError{ServiceError: *e, Operacion: method}
	}
	if err != nil {
		return nil, err
	}
	return decodificar[CertificadoEmitido](res, method, method+"Response", true)
}

// decodificar lee una respuesta, o una parte. En una emisión, el error es
// incierto: ARCA pudo haberla registrado.
func decodificar[T any](node *xmlutil.Element, method, path string, emision bool) (*T, error) {
	out := new(T)
	err := schema.Decode(node, out, path, schema.DecodeOptions{Error: func(msg string) error {
		return &common.ResponseError{Message: "SIRE " + method + ": " + msg, Uncertain: emision}
	}})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Emitir emite un certificado de retención. Nunca se reintenta. Si no devuelve
// el certificado, el error puede ser:
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA lo rechazó. El motivo está en Errors.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso o ARCA lo
//     rechazó.
//   - [*common.SoapError] o [*common.ResponseError]: con Uncertain en true, no se
//     sabe si se emitió (ver [EsIncierto]); en false, el pedido no llegó a ARCA.
//
// Volver a enviar el mismo pedido puede emitir otro certificado, aunque lleve el
// mismo CodigoTrazabilidad: antes hay que buscar el primero con
// [Client.ConsultarPorComprobante].
func (c *Client) Emitir(ctx context.Context, cert Certificado) (*CertificadoEmitido, error) {
	datos, err := cert.pedido() // antes de pedir el ticket
	if err != nil {
		return nil, err
	}
	return c.emision(ctx, OperacionEmitir, "certificado", datos)
}

// Anular anula un certificado y devuelve el de anulación. Nunca se reintenta, y
// devuelve los mismos errores que [Client.Emitir]. Si el resultado es incierto,
// consultá el certificado con [Client.Consultar] y revisá su Estado.
func (c *Client) Anular(ctx context.Context, a Anulacion) (*CertificadoEmitido, error) {
	datos, err := a.pedido()
	if err != nil {
		return nil, err
	}
	return c.emision(ctx, OperacionAnular, "certificadoAnulacion", datos)
}

// Consultar devuelve un certificado emitido por el agente, por su número de 25
// dígitos (consultarCertificadoPorNumero). Si ARCA no lo tiene, el error es
// [ErrNoConsta].
func (c *Client) Consultar(ctx context.Context, numeroCertificado string) (*CertificadoConsultado, error) {
	const method = "consultarCertificadoPorNumero"
	datos, err := schema.Encode(numeroReq{strings.TrimSpace(numeroCertificado)}, method, nil)
	if err != nil {
		return nil, err
	}
	l, err := c.consultar(ctx, method, datos)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		const msg = "No consta en nuestras bases el Certificado informado"
		return nil, &common.ServiceError{Message: "SIRE " + method + ": " + msg, Errors: []common.ServiceErrorDetail{{Msg: msg}}, Cause: ErrNoConsta}
	}
	return &l[0], nil
}

// ConsultarPorComprobante devuelve los certificados que emitió el agente para un
// comprobante en un período (consultarCertificadoPorComprobante). Si no hay
// ninguno, la lista está vacía. Sirve para averiguar si se registró una emisión
// con resultado incierto.
func (c *Client) ConsultarPorComprobante(ctx context.Context, consulta ConsultaComprobante) ([]CertificadoConsultado, error) {
	datos, err := consulta.pedido()
	if err != nil {
		return nil, err
	}
	return c.consultar(ctx, "consultarCertificadoPorComprobante", datos)
}

// consultar hace una consulta. Que el certificado no conste es una lista vacía.
func (c *Client) consultar(ctx context.Context, method string, datos []*xmlutil.Element) ([]CertificadoConsultado, error) {
	res, err := c.llamar(ctx, method, soap.Consulta, datos...)
	if e, ok := errors.AsType[*common.ServiceError](err); ok && noConstaRE.MatchString(e.Message) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []CertificadoConsultado
	for _, n := range certificados(res) {
		cert, err := decodificar[CertificadoConsultado](n, method, method+"Response.certificado", false)
		if err != nil {
			return nil, err
		}
		out = append(out, *cert)
	}
	return out, nil
}

// certificados devuelve los de una respuesta, sin los vacíos. El XSD los declara
// como <certificados>, uno por certificado, y el manual los muestra como
// <certificado> o <certificados><certificado>.
func certificados(res *xmlutil.Element) []*xmlutil.Element {
	var out []*xmlutil.Element
	for _, n := range slices.Concat(res.All("certificado"), res.All("certificados")) {
		if hijos := n.All("certificado"); len(hijos) > 0 {
			out = append(out, hijos...)
		} else {
			out = append(out, n)
		}
	}
	return slices.DeleteFunc(out, func(e *xmlutil.Element) bool { return len(e.Children) == 0 })
}
