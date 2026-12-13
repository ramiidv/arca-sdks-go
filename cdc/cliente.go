package cdc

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
	// serviceWSCDC es el nombre del ticket de acceso.
	serviceWSCDC   = "wscdc"
	namespaceWSCDC = "http://servicios1.afip.gob.ar/wscdc/"
)

// El manual publica servicios1.arca.gob.ar para producción, pero el certificado
// de ese host es solo para servicios1.afip.gov.ar.
var endpointsWSCDC = common.ServiceEndpoints{
	Testing:    "https://wswhomo.afip.gov.ar/WSCDC/service.asmx",
	Production: "https://servicios1.afip.gov.ar/WSCDC/service.asmx",
}

// Config es la configuración de un [Client].
type Config struct {
	arca.Config

	// WSCDCEndpoint es una URL propia del servicio (proxy, mock). Tiene que ser
	// https:// (http:// solo en loopback), sin usuario ni contraseña.
	WSCDCEndpoint string
}

// Client constata comprobantes. Se puede usar desde varias goroutines. Se crea
// con [New].
type Client struct {
	*arca.Base
	wscdc *service.Client
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, serviceWSCDC)
	if err != nil {
		return nil, err
	}
	s, err := service.New(cfg.Config, endpointsWSCDC, cfg.WSCDCEndpoint, "wscdcEndpoint", namespaceWSCDC)
	if err != nil {
		return nil, err
	}
	return &Client{Base: base, wscdc: s}, nil
}

// Status consulta el estado de los servidores de ARCA, sin autenticación.
func (c *Client) Status(ctx context.Context) arca.ServiceStatus {
	const method = "ComprobanteDummy"
	return service.StatusOf(ctx, service.Check{Name: serviceWSCDC, Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		res, err := c.llamar(ctx, method, nil)
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, method)
	}})[0]
}

// llamar hace un pedido. El servicio es ASMX, con elementFormDefault="qualified",
// y todas sus operaciones son consultas. La respuesta queda como texto: la
// convierte el schema de cada operación.
func (c *Client) llamar(ctx context.Context, method string, params []*xmlutil.Element) (*xmlutil.Element, error) {
	res, err := c.wscdc.Call(ctx, method, params, soap.ArcaOptions{
		Options:              soap.Options{Kind: soap.Consulta, TextOnly: true},
		Qualified:            true,
		SOAPActionFromMethod: true,
	})
	if err != nil {
		return nil, err
	}
	quitarVacios(res)
	return res, nil
}

// quitarVacios saca los elementos vacíos: ARCA los omite o los manda así (<Obs/>,
// <FchHasta/>) indistintamente.
func quitarVacios(e *xmlutil.Element) {
	e.Children = slices.DeleteFunc(e.Children, (*xmlutil.Element).IsEmpty)
	for _, h := range e.Children {
		quitarVacios(h)
	}
}

// consultar hace un pedido autenticado. Si ARCA responde con errores devuelve un
// *common.ServiceError, junto con la respuesta.
func (c *Client) consultar(ctx context.Context, method string, params ...*xmlutil.Element) (*xmlutil.Element, error) {
	t, err := c.WSAA().AccessTicket(ctx, serviceWSCDC)
	if err != nil {
		return nil, err
	}
	auth := (&xmlutil.Element{Name: "Auth"}).Add(
		xmlutil.NewElement("Token", t.Token),
		xmlutil.NewElement("Sign", t.Sign),
		xmlutil.NewElement("Cuit", c.CUIT()),
	)
	res, err := c.llamar(ctx, method, append([]*xmlutil.Element{auth}, params...))
	if err != nil {
		return nil, err
	}
	return res, soap.CheckServiceErrors(res, "WSCDC "+method, true)
}

func decodificar[T any](res *xmlutil.Element, path string) (*T, error) {
	out := new(T)
	if err := schema.Decode(res, out, path, schema.DecodeOptions{OmitEmptyLists: true}); err != nil {
		return nil, err
	}
	return out, nil
}

// Constatar consulta si ARCA autorizó un comprobante, propio o de un tercero,
// con los datos indicados (ComprobanteConstatar).
//
// Que ARCA no lo constate no es un error: es la respuesta. Ver
// [Constatacion.Constatado].
func (c *Client) Constatar(ctx context.Context, cbte Comprobante) (*Constatacion, error) {
	const method = "ComprobanteConstatar"
	req, err := cbte.pedido() // antes de pedir el ticket
	if err != nil {
		return nil, err
	}
	res, err := c.consultar(ctx, method, (&xmlutil.Element{Name: "CmpReq"}).Add(req...))
	if err != nil {
		return nil, err
	}
	out, err := decodificar[Constatacion](res, method)
	if err != nil {
		return nil, err
	}
	if out.Resultado != "A" && out.Resultado != "R" {
		return nil, &common.ResponseError{Message: "Respuesta inválida: " + method + `.Resultado desconocido "` + out.Resultado + `"`}
	}
	out.Observaciones, out.Eventos = sinCodigo0(out.Observaciones), sinCodigo0(out.Eventos)
	if r := res.First("CmpResp"); r != nil {
		out.Comprobante, err = decodificar[ComprobanteConstatado](r, method+".CmpResp")
		// En un rechazo puede venir incompleto: lo que importa son las
		// observaciones.
		if err != nil && out.Constatado() {
			return nil, err
		}
	}
	return out, nil
}

// sinCodigo0 saca los mensajes con código 0: ARCA manda uno cuando no hay
// ninguno.
func sinCodigo0(l []Mensaje) []Mensaje {
	l = slices.DeleteFunc(l, func(m Mensaje) bool { return m.Code == 0 })
	if len(l) == 0 {
		return nil
	}
	return l
}

// Modalidades devuelve las modalidades de autorización: CAE, CAI y CAEA
// (ComprobantesModalidadConsultar).
func (c *Client) Modalidades(ctx context.Context) (*Lista[Modalidad], error) {
	return tabla(ctx, c, "ComprobantesModalidadConsultar", func(r *modalidadesResp) []Modalidad { return r.Items })
}

// TiposComprobante devuelve los tipos de comprobante que se pueden constatar
// (ComprobantesTipoConsultar).
func (c *Client) TiposComprobante(ctx context.Context) (*Lista[TipoComprobante], error) {
	return tabla(ctx, c, "ComprobantesTipoConsultar", func(r *tiposComprobanteResp) []TipoComprobante { return r.Items })
}

// TiposDocumento devuelve los tipos de documento (DocumentosTipoConsultar).
func (c *Client) TiposDocumento(ctx context.Context) (*Lista[Tipo], error) {
	return tabla(ctx, c, "DocumentosTipoConsultar", func(r *tiposDocumentoResp) []Tipo { return r.Items })
}

// TiposOpcional devuelve los ID que admite [Comprobante].Opcionales
// (OpcionalesTipoConsultar). La lista puede estar vacía.
func (c *Client) TiposOpcional(ctx context.Context) (*Lista[Tipo], error) {
	return tabla(ctx, c, "OpcionalesTipoConsultar", func(r *tiposOpcionalResp) []Tipo { return r.Items })
}

// tabla consulta una tabla de parámetros. R es la respuesta, e items, sus ítems.
func tabla[T, R any](ctx context.Context, c *Client, method string, items func(*R) []T) (*Lista[T], error) {
	res, err := c.consultar(ctx, method)
	if err != nil && !sinResultados(err) {
		return nil, err
	}
	r, err := decodificar[R](res, method)
	if err != nil {
		return nil, err
	}
	e, err := decodificar[eventosResp](res, method)
	if err != nil {
		return nil, err
	}
	return &Lista[T]{Items: items(r), Eventos: sinCodigo0(e.Eventos)}, nil
}

// sinResultados dice si err es el 503 "Sin Resultados", con el que ARCA responde
// que una tabla está vacía. El 503 también es un error de infraestructura, así
// que se exige el texto.
func sinResultados(err error) bool {
	e, ok := errors.AsType[*common.ServiceError](err)
	if !ok {
		return false
	}
	return !slices.ContainsFunc(e.Errors, func(d common.ServiceErrorDetail) bool {
		esSinResultados := d.Code == 503 && strings.HasPrefix(strings.ToLower(strings.TrimSpace(d.Msg)), "sin resultados")
		return !esSinResultados && (d.Code != 0 || d.RawCode != "")
	})
}
