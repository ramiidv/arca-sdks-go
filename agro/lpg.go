package agro

import (
	"context"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const (
	// serviceLPG es el nombre del ticket de acceso.
	serviceLPG   = "wslpg"
	namespaceLPG = "http://serviciosjava.afip.gob.ar/wslpg/"
)

var endpointsLPG = common.ServiceEndpoints{
	Testing:    "https://fwshomo.afip.gov.ar/wslpg/LpgService",
	Production: "https://serviciosjava.afip.gob.ar/wslpg/LpgService",
}

var servicioLPG = servicio{nombre: "WSLPG", admitido: 1021, sinRegistros: 600}

// LPG son las operaciones de WSLPG: la liquidación primaria de granos, con sus
// ajustes y anticipos; la liquidación secundaria (LSG); la certificación
// primaria (CG), y las tablas.
//
// Las operaciones que autorizan, ajustan, asocian, anulan o informan la calidad
// son emisiones: no se reintentan. Si no se sabe si ARCA procesó una,
// [EsIncierto] es true.
//
// Las consultas que devuelven una lista la devuelven vacía si no hay resultados.
type LPG struct {
	base *arca.Base
	ws   *service.Client
}

// opLPG es una operación de WSLPG y sus elementos del pedido y la respuesta.
type opLPG struct {
	nombre, pedido, respuesta string
	// contenido es el elemento de la respuesta que tiene el resultado, si no es
	// el de siempre.
	contenido string
}

// lpgOp arma una operación con la respuesta de nombre habitual.
func lpgOp(nombre, pedido string) opLPG {
	return opLPG{nombre: nombre, pedido: pedido, respuesta: strings.TrimSuffix(pedido, "Req") + "Resp"}
}

// pedir hace un pedido autenticado y devuelve el resultado, sin controlar los
// errores de negocio. pedido es nil en las operaciones sin datos.
func (l *LPG) pedir(ctx context.Context, op opLPG, kind soap.Kind, pedido any) (*xmlutil.Element, error) {
	var campos []*xmlutil.Element
	if pedido != nil {
		var err error
		if campos, err = codificar(op.nombre, pedido); err != nil { // antes de pedir el ticket
			return nil, err
		}
	}
	t, err := l.base.WSAA().AccessTicket(ctx, serviceLPG)
	if err != nil {
		return nil, err
	}
	auth := (&xmlutil.Element{Name: "auth"}).Add(
		xmlutil.NewElement("token", t.Token),
		xmlutil.NewElement("sign", t.Sign),
		xmlutil.NewElement("cuit", l.base.CUIT()),
	)
	res, err := l.llamar(ctx, op, append([]*xmlutil.Element{auth}, campos...), soap.ArcaOptions{Options: soap.Options{Kind: kind}})
	if err != nil || op.contenido == "" {
		return res, err
	}
	c := res.All(op.contenido)
	if len(c) != 1 || c[0].IsNil() || (!c[0].IsObject() && c[0].HasText()) {
		return nil, servicioLPG.respuestaSin(op.nombre, "<"+op.contenido+">", kind)
	}
	return c[0], nil
}

func (l *LPG) llamar(ctx context.Context, op opLPG, params []*xmlutil.Element, opts soap.ArcaOptions) (*xmlutil.Element, error) {
	opts.RequestElement, opts.ResponseElement = op.pedido, op.respuesta
	opts.TextOnly = true
	opts.SOAPActionFromMethod = true
	return l.ws.Call(ctx, op.nombre, params, opts)
}

func (l *LPG) dummy(ctx context.Context) (arca.ServerStatus, error) {
	op := opLPG{nombre: "dummy", respuesta: "dummyResp"}
	res, err := l.llamar(ctx, op, nil, soap.ArcaOptions{EmptyBody: true, Options: soap.Options{Kind: soap.Consulta}})
	if err != nil {
		return arca.ServerStatus{}, err
	}
	return service.ParseServerStatus(res, op.nombre)
}

// tipoLPG dice si una operación es una consulta o una emisión, y de qué tipo.
type tipoLPG int

const (
	consultaLPG tipoLPG = iota
	// creaLPG genera un comprobante: si la respuesta trae errores y también el
	// COE, no se sabe si quedó hecha.
	creaLPG
	// modificaLPG opera sobre un comprobante que ya existe: el COE de la
	// respuesta es el que se informó, no dice nada de la operación.
	modificaLPG
)

func (t tipoLPG) kind() soap.Kind {
	if t == consultaLPG {
		return soap.Consulta
	}
	return soap.Emision
}

// resultadoLPG es el resultado de cualquier operación de WSLPG.
type resultadoLPG[T any] interface {
	*T
	// rutaCOE es dónde está el COE, que es obligatorio. Es nil si el resultado no
	// lleva uno.
	rutaCOE() []string
	advertir(advertencias []common.ServiceErrorDetail)
}

// ejecutarLPG hace una operación que responde un T.
func ejecutarLPG[T any, R resultadoLPG[T]](ctx context.Context, l *LPG, op opLPG, tipo tipoLPG, pedido any) (*T, error) {
	node, err := l.pedir(ctx, op, tipo.kind(), pedido)
	if err != nil {
		return nil, err
	}
	ruta := R(new(T)).rutaCOE()
	coe := ""
	if ruta != nil {
		coe = texto(node, ruta...)
	}
	advertencias, err := servicioLPG.controlar(erroresDe(node), op.nombre, coe, tipo == creaLPG && coe != "")
	if err != nil {
		return nil, err
	}
	r, err := decodificar[T](node, op.nombre, tipo.kind())
	if err != nil {
		return nil, err
	}
	if ruta != nil && coe == "" {
		dato := ruta[0]
		if len(ruta) > 1 {
			dato += "." + ruta[1]
		}
		return nil, servicioLPG.respuestaSin(op.nombre, dato, tipo.kind())
	}
	R(r).advertir(advertencias)
	return r, nil
}

// listaLPG hace una consulta que devuelve una lista en un T. Si no hay
// resultados, el T está vacío.
func listaLPG[T any](ctx context.Context, l *LPG, op opLPG, pedido any) (*T, error) {
	node, err := l.pedir(ctx, op, soap.Consulta, pedido)
	if err != nil {
		return nil, err
	}
	errs := erroresDe(node)
	if servicioLPG.soloSinRegistros(errs) {
		return new(T), nil
	}
	if _, err := servicioLPG.controlar(errs, op.nombre, "", false); err != nil {
		return nil, err
	}
	return decodificar[T](node, op.nombre, soap.Consulta)
}

// Pedidos y respuestas de las consultas con uno o dos datos.
type (
	porCOE struct {
		COE string `xml:"coe" arca:"id"`
		PDF bool   `xml:"pdf" arca:"siNo,opt"`
	}
	porNroOrden struct {
		PtoEmision int   `xml:"ptoEmision" arca:"min=1,max=9999"`
		NroOrden   int64 `xml:"nroOrden" arca:"min=0"`
	}
	porPtoEmision struct {
		PtoEmision int `xml:"ptoEmision" arca:"min=1,max=9999"`
	}
	porContrato struct {
		NroContrato int64 `xml:"nroContrato" arca:"min=0,minEx,max=999999999999999"`
	}
	ultNroOrdenLPGResp struct {
		NroOrden int64 `xml:"nroOrden" arca:"req"`
	}
	coeRelacionadosResp struct {
		COE []string `xml:"coeRelacionados>coe" arca:"id"`
	}
)

func (l *LPG) ultimoNroOrden(ctx context.Context, op opLPG, ptoEmision int) (int64, error) {
	node, err := l.pedir(ctx, op, soap.Consulta, porPtoEmision{ptoEmision})
	if err != nil {
		return 0, err
	}
	if _, err := servicioLPG.controlar(erroresDe(node), op.nombre, "", false); err != nil {
		return 0, err
	}
	r, err := decodificar[ultNroOrdenLPGResp](node, op.nombre, soap.Consulta)
	if err != nil {
		return 0, err
	}
	return r.NroOrden, nil
}

func (l *LPG) coeRelacionados(ctx context.Context, op opLPG, p LiquidacionPorContratoParams) ([]string, error) {
	op.contenido = "liqPorContratoCons"
	r, err := listaLPG[coeRelacionadosResp](ctx, l, op, p)
	if err != nil {
		return nil, err
	}
	return r.COE, nil
}

// anularCertificacion exige que la respuesta traiga algún dato: el estado es
// opcional, pero sin nada no se sabe si ARCA procesó la anulación.
func (l *LPG) anularCertificacion(ctx context.Context, op opLPG, coe string, conPDF bool) (*AnulacionCertificacionResultado, error) {
	node, err := l.pedir(ctx, op, soap.Emision, porCOE{coe, conPDF})
	if err != nil {
		return nil, err
	}
	advertencias, err := servicioLPG.controlar(erroresDe(node), op.nombre, "", false)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(node.Children, func(e *xmlutil.Element) bool { return e.Name != "oReturn" }) {
		return nil, servicioLPG.respuestaSin(op.nombre, "<oReturn> con datos", soap.Emision)
	}
	r, err := decodificar[AnulacionCertificacionResultado](node, op.nombre, soap.Emision)
	if err != nil {
		return nil, err
	}
	r.Advertencias = advertencias
	return r, nil
}

var (
	rutaAutorizacion     = []string{"autorizacion", "coe"}
	rutaAjuste           = []string{"ajusteUnificado", "coe"}
	rutaAjusteContrato   = []string{"ajusteContrato", "coe"}
	rutaAjusteSecundaria = []string{"coe"}
)

func (*LiquidacionResultado) rutaCOE() []string                        { return rutaAutorizacion }
func (r *LiquidacionResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*LiquidacionConsultaResultado) rutaCOE() []string                        { return rutaAutorizacion }
func (r *LiquidacionConsultaResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*AjusteUnificadoResultado) rutaCOE() []string                        { return rutaAjuste }
func (r *AjusteUnificadoResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*AjusteContratoResultado) rutaCOE() []string                        { return rutaAjusteContrato }
func (r *AjusteContratoResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*AjusteConsultaResultado) rutaCOE() []string                        { return rutaAjuste }
func (r *AjusteConsultaResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*LSGAutorizarResultado) rutaCOE() []string                        { return rutaAutorizacion }
func (r *LSGAutorizarResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*LSGConsultaResultado) rutaCOE() []string                        { return nil }
func (r *LSGConsultaResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*LSGAjusteResultado) rutaCOE() []string                        { return rutaAjusteSecundaria }
func (r *LSGAjusteResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*CertificacionResultado) rutaCOE() []string                        { return rutaAutorizacion }
func (r *CertificacionResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }

func (*CertificacionConsultaResultado) rutaCOE() []string                        { return rutaAutorizacion }
func (r *CertificacionConsultaResultado) advertir(a []common.ServiceErrorDetail) { r.Advertencias = a }
