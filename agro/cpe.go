package agro

import (
	"context"
	"fmt"
	"strings"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const (
	// serviceCPE es el nombre del ticket de acceso.
	serviceCPE   = "wscpe"
	namespaceCPE = "https://serviciosjava.afip.gob.ar/wscpe/"
)

var endpointsCPE = common.ServiceEndpoints{
	Testing:    "https://cpea-ws-qaext.afip.gob.ar/wscpe/services/soap",
	Production: "https://cpea-ws.afip.gob.ar/wscpe/services/soap",
}

var servicioCPE = servicio{nombre: "WSCPE", admitido: 550, sinRegistros: 800}

// CPE son las operaciones de WSCPE, la Carta de Porte Electrónica: los circuitos
// automotor y ferroviario de granos, los de derivados granarios (los terminados
// en DG: automotor, ferroviaria, emitida en destino y ductos) y las consultas.
//
// Las operaciones que crean o modifican una CPE son emisiones: no se reintentan.
// Si no se sabe si ARCA procesó una, [EsIncierto] es true.
//
// Las consultas que devuelven una lista la devuelven vacía si no hay resultados.
type CPE struct {
	base *arca.Base
	ws   *service.Client
}

// elementos son los elementos del pedido y de la respuesta de las operaciones en
// las que no son <Operacion>Req y <Operacion>Resp.
var elementos = map[string][2]string{
	"consultarRenspa":                  {"ConsultarRenspaReq", "ConsultarRenspaRes"},
	"editarCPEDGConfirmadaAutomotor":   {"EditarCPEConfirmadaAutomotorDgReq", "EditarCPEConfirmadaAutomotorDgResp"},
	"editarCPEDGConfirmadaFerroviaria": {"EditarCPEConfirmadaFerroviariaDgReq", "EditarCPEConfirmadaFerroviariaDgResp"},
}

// llamar hace un pedido y devuelve el elemento <respuesta>, sin controlar los
// errores de negocio.
func (c *CPE) llamar(ctx context.Context, operacion string, params []*xmlutil.Element, opts soap.ArcaOptions) (*xmlutil.Element, error) {
	base := strings.ToUpper(operacion[:1]) + operacion[1:]
	opts.RequestElement, opts.ResponseElement = base+"Req", base+"Resp"
	if e, ok := elementos[operacion]; ok {
		opts.RequestElement, opts.ResponseElement = e[0], e[1]
	}
	opts.TextOnly = true
	opts.SOAPActionFromMethod = true
	res, err := c.ws.Call(ctx, operacion, params, opts)
	if err != nil {
		return nil, err
	}
	r := res.All("respuesta")
	if len(r) != 1 || (!r[0].IsObject() && r[0].HasText()) {
		return nil, respuestaSin(operacion, "<respuesta>", opts.Kind)
	}
	return r[0], nil
}

func respuestaSin(operacion, dato string, kind soap.Kind) error {
	return &common.ResponseError{
		Message:   servicioCPE.nombre + " " + operacion + ": la respuesta no tiene " + dato,
		Uncertain: kind == soap.Emision,
	}
}

// pedir hace un pedido autenticado.
func (c *CPE) pedir(ctx context.Context, operacion string, kind soap.Kind, params ...*xmlutil.Element) (*xmlutil.Element, error) {
	t, err := c.base.WSAA().AccessTicket(ctx, serviceCPE)
	if err != nil {
		return nil, err
	}
	auth := (&xmlutil.Element{Name: "auth"}).Add(
		xmlutil.NewElement("token", t.Token),
		xmlutil.NewElement("sign", t.Sign),
		xmlutil.NewElement("cuitRepresentada", c.base.CUIT()),
	)
	return c.llamar(ctx, operacion, append([]*xmlutil.Element{auth}, params...), soap.ArcaOptions{Options: soap.Options{Kind: kind}})
}

// solicitud valida un pedido y lo pone en el elemento <solicitud>.
func solicitud(operacion string, pedido any) (*xmlutil.Element, error) {
	campos, err := codificar(operacion, pedido)
	if err != nil {
		return nil, err
	}
	return (&xmlutil.Element{Name: "solicitud"}).Add(campos...), nil
}

// ejecutar hace una operación que responde un T y devuelve la respuesta, sin
// decodificar, y los errores que no la rechazan. crea indica que la operación es
// la autorización de una CPE.
func (c *CPE) ejecutar(ctx context.Context, operacion string, kind soap.Kind, pedido any, crea bool) (*xmlutil.Element, []common.ServiceErrorDetail, error) {
	s, err := solicitud(operacion, pedido) // antes de pedir el ticket
	if err != nil {
		return nil, nil, err
	}
	node, err := c.pedir(ctx, operacion, kind, s)
	if err != nil {
		return nil, nil, err
	}
	ctg := texto(node, "cabecera", "nroCTG")
	// En las operaciones sobre una CPE que ya existe la cabecera es la de esa CPE,
	// no dice nada de la operación.
	incierto := crea && (ctg != "" || texto(node, "cabecera", "estado") != "")
	advertencias, err := servicioCPE.controlar(erroresDe(node), operacion, ctg, incierto)
	return node, advertencias, err
}

// operar hace una operación sobre una CPE que ya existe.
func (c *CPE) operar(ctx context.Context, operacion string, pedido any) (*CPEResultado, error) {
	node, advertencias, err := c.ejecutar(ctx, operacion, soap.Emision, pedido, false)
	if err != nil {
		return nil, err
	}
	r, err := decodificar[CPEResultado](node, operacion+".respuesta", soap.Emision)
	if err != nil {
		return nil, err
	}
	r.Advertencias = advertencias
	return r, nil
}

// detalle es el de cualquier tipo de CPE.
type detalle[T any] interface {
	*T
	nroCTG() string
	advertir(advertencias []common.ServiceErrorDetail)
}

// autorizar crea una CPE.
func autorizar[T any, D detalle[T]](ctx context.Context, c *CPE, operacion string, pedido any) (*T, error) {
	return pedirDetalle[T, D](ctx, c, operacion, soap.Emision, pedido)
}

// consultar devuelve el detalle de una CPE.
func consultar[T any, D detalle[T]](ctx context.Context, c *CPE, operacion string, pedido any) (*T, error) {
	return pedirDetalle[T, D](ctx, c, operacion, soap.Consulta, pedido)
}

func pedirDetalle[T any, D detalle[T]](ctx context.Context, c *CPE, operacion string, kind soap.Kind, pedido any) (*T, error) {
	node, advertencias, err := c.ejecutar(ctx, operacion, kind, pedido, kind == soap.Emision)
	if err != nil {
		return nil, err
	}
	r, err := decodificar[T](node, operacion+".respuesta", kind)
	if err != nil {
		return nil, err
	}
	if D(r).nroCTG() == "" {
		return nil, respuestaSin(operacion, "cabecera.nroCTG", kind)
	}
	D(r).advertir(advertencias)
	return r, nil
}

// lista hace una consulta que devuelve una lista. item es el nombre de cada
// elemento.
func lista[T any](ctx context.Context, c *CPE, operacion, item string, params ...*xmlutil.Element) ([]T, error) {
	node, err := c.pedir(ctx, operacion, soap.Consulta, params...)
	if err != nil {
		return nil, err
	}
	errs := erroresDe(node)
	if servicioCPE.soloSinRegistros(errs) {
		return nil, nil
	}
	if _, err := servicioCPE.controlar(errs, operacion, "", false); err != nil {
		return nil, err
	}
	var out []T
	for i, e := range node.All(item) {
		if e.IsNil() {
			continue
		}
		var x T
		path := fmt.Sprintf("%s.respuesta.%s[%d]", operacion, item, i)
		if err := schema.Decode(e, &x, path, schema.DecodeOptions{OmitEmptyLists: true}); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, nil
}

// listaCon es lista con un pedido en el elemento <solicitud>.
func listaCon[T any](ctx context.Context, c *CPE, operacion, item string, pedido any) ([]T, error) {
	s, err := solicitud(operacion, pedido)
	if err != nil {
		return nil, err
	}
	return lista[T](ctx, c, operacion, item, s)
}

// listaDirecta es lista con un pedido cuyos campos van sin <solicitud>.
func listaDirecta[T any](ctx context.Context, c *CPE, operacion, item string, pedido any) ([]T, error) {
	campos, err := codificar(operacion, pedido)
	if err != nil {
		return nil, err
	}
	return lista[T](ctx, c, operacion, item, campos...)
}

func (c *CPE) dummy(ctx context.Context) (arca.ServerStatus, error) {
	const operacion = "dummy"
	res, err := c.llamar(ctx, operacion, nil, soap.ArcaOptions{EmptyBody: true, Options: soap.Options{Kind: soap.Consulta}})
	if err != nil {
		return arca.ServerStatus{}, err
	}
	return service.ParseServerStatus(res, operacion)
}

func (d *CPEAutomotorDetalle) nroCTG() string                         { return d.Cabecera.NroCTG }
func (d *CPEAutomotorDetalle) advertir(a []common.ServiceErrorDetail) { d.Advertencias = a }

func (d *CPEFerroviariaDetalle) nroCTG() string                         { return d.Cabecera.NroCTG }
func (d *CPEFerroviariaDetalle) advertir(a []common.ServiceErrorDetail) { d.Advertencias = a }

func (d *CPEAutomotorDGDetalle) nroCTG() string                         { return d.Cabecera.NroCTG }
func (d *CPEAutomotorDGDetalle) advertir(a []common.ServiceErrorDetail) { d.Advertencias = a }

func (d *CPEFerroviariaDGDetalle) nroCTG() string                         { return d.Cabecera.NroCTG }
func (d *CPEFerroviariaDGDetalle) advertir(a []common.ServiceErrorDetail) { d.Advertencias = a }

func (d *CPEEmisionDestinoDGDetalle) nroCTG() string                         { return d.Cabecera.NroCTG }
func (d *CPEEmisionDestinoDGDetalle) advertir(a []common.ServiceErrorDetail) { d.Advertencias = a }

func (d *CPEDuctosDetalle) nroCTG() string                         { return d.Cabecera.NroCTG }
func (d *CPEDuctosDetalle) advertir(a []common.ServiceErrorDetail) { d.Advertencias = a }
