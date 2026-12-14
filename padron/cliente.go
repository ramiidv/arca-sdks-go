package padron

import (
	"context"
	"strings"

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

	// URLs propias de cada servicio (proxy, mock). Tienen que ser https://
	// (http:// solo en loopback), sin usuario ni contraseña.
	ConstanciaEndpoint string
	A4Endpoint         string
	A10Endpoint        string
	A13Endpoint        string
	A100Endpoint       string
}

// Client consulta los padrones. Se puede usar desde varias goroutines. Se crea
// con [New].
type Client struct {
	*arca.Base
	constancia, a4, a10, a13, a100 *padron
}

// New valida la configuración y crea un cliente. No usa la red.
func New(cfg Config) (*Client, error) {
	base, err := arca.New(cfg.Config, servicioConstancia.id, servicioA4.id, servicioA10.id, servicioA13.id, servicioA100.id)
	if err != nil {
		return nil, err
	}
	c := &Client{Base: base}
	for _, x := range []struct {
		dst      **padron
		servicio servicio
		override string
	}{
		{&c.constancia, servicioConstancia, cfg.ConstanciaEndpoint},
		{&c.a4, servicioA4, cfg.A4Endpoint},
		{&c.a10, servicioA10, cfg.A10Endpoint},
		{&c.a13, servicioA13, cfg.A13Endpoint},
		{&c.a100, servicioA100, cfg.A100Endpoint},
	} {
		s, err := service.New(cfg.Config, x.servicio.endpoints, x.override, x.servicio.campo, x.servicio.namespace)
		if err != nil {
			return nil, err
		}
		*x.dst = &padron{cliente: s, base: base, id: x.servicio.id}
	}
	return c, nil
}

// Estado es el de los cinco servicios.
type Estado struct {
	Constancia, A4, A10, A13, A100 arca.ServiceStatus
}

// Status consulta el estado de los servidores de ARCA, sin autenticación. La
// caída de un servicio no impide conocer el estado de los demás.
func (c *Client) Status(ctx context.Context) Estado {
	s := service.StatusOf(ctx, c.constancia.check(), c.a4.check(), c.a10.check(), c.a13.check(), c.a100.check())
	return Estado{Constancia: s[0], A4: s[1], A10: s[2], A13: s[3], A100: s[4]}
}

// padron es uno de los cinco web services. Los cinco tienen
// elementFormDefault="unqualified" y SOAPAction vacío, y solo tienen consultas.
// Las respuestas quedan como texto: muchos xs:string son numéricos ("007",
// "10.50") y los números los convierte el schema.
type padron struct {
	cliente *service.Client
	base    *arca.Base
	id      string
}

// param es un parámetro de un pedido, después de los de autenticación.
type param struct {
	nombre  string
	valores []string
}

func (p *padron) llamar(ctx context.Context, method string, params []*xmlutil.Element) (*xmlutil.Element, error) {
	res, err := p.cliente.Call(ctx, method, params, soap.ArcaOptions{Options: soap.Options{Kind: soap.Consulta, TextOnly: true}})
	if err != nil {
		return nil, errorDeServicio(err, method)
	}
	return res, nil
}

// consultar hace una consulta autenticada.
func (p *padron) consultar(ctx context.Context, method string, arg param) (*xmlutil.Element, error) {
	t, err := p.base.WSAA().AccessTicket(ctx, p.id)
	if err != nil {
		return nil, err
	}
	params := []*xmlutil.Element{
		xmlutil.NewElement("token", t.Token),
		xmlutil.NewElement("sign", t.Sign),
		xmlutil.NewElement("cuitRepresentada", p.base.CUIT()),
	}
	for _, v := range arg.valores {
		params = append(params, xmlutil.NewElement(arg.nombre, v))
	}
	return p.llamar(ctx, method, params)
}

func (p *padron) check() service.Check {
	return service.Check{Name: p.id, Dummy: func(ctx context.Context) (arca.ServerStatus, error) {
		res, err := p.llamar(ctx, "dummy", nil)
		if err != nil {
			return arca.ServerStatus{}, err
		}
		return service.ParseServerStatus(res, "dummy")
	}}
}

// decodificar lee una respuesta, o una parte, en un T.
func decodificar[T any](node *xmlutil.Element, path string) (*T, error) {
	out := new(T)
	err := schema.Decode(node, out, path, schema.DecodeOptions{OmitEmptyLists: true, Error: respuestaInvalida})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func respuestaInvalida(msg string) error {
	return &common.ResponseError{Message: strings.Replace(msg, "Respuesta inválida:", "Respuesta inválida de ARCA:", 1)}
}

// consultarPersona consulta una persona por CUIT y la devuelve con la metadata
// de la respuesta.
func consultarPersona[T any](ctx context.Context, p *padron, method, cuit string) (*T, *Metadata, error) {
	id, err := common.ValidateCUIT(cuit)
	if err != nil {
		return nil, nil, err
	}
	res, err := p.consultar(ctx, method, param{"idPersona", []string{id}})
	if err != nil {
		return nil, nil, err
	}
	r, err := decodificar[personaReturn[T]](res, method+".personaReturn")
	if err != nil {
		return nil, nil, err
	}
	return &r.Persona, r.Metadata, nil
}

// PersonaA4 devuelve los datos completos de una CUIT o CUIL (padrón A4), con o
// sin guiones.
func (c *Client) PersonaA4(ctx context.Context, cuit string) (*PersonaA4, error) {
	p, m, err := consultarPersona[PersonaA4](ctx, c.a4, "getPersona", cuit)
	if err != nil {
		return nil, err
	}
	p.Metadata = m
	return p, nil
}

// PersonaA10 devuelve los datos básicos de una CUIT o CUIL (padrón A10), con o
// sin guiones.
func (c *Client) PersonaA10(ctx context.Context, cuit string) (*PersonaA10, error) {
	p, m, err := consultarPersona[PersonaA10](ctx, c.a10, "getPersona", cuit)
	if err != nil {
		return nil, err
	}
	p.Metadata = m
	return p, nil
}

// PersonaA13 devuelve los datos básicos de una CUIT o CUIL (padrón A13), con o
// sin guiones. También responde si la clave está inactiva: ver EstadoClave.
func (c *Client) PersonaA13(ctx context.Context, cuit string) (*PersonaA13, error) {
	return c.personaA13(ctx, "getPersonaV2", cuit)
}

// PersonaActivaA13 es como [Client.PersonaA13], pero si la clave está inactiva
// devuelve [ErrInactiva].
func (c *Client) PersonaActivaA13(ctx context.Context, cuit string) (*PersonaA13, error) {
	return c.personaA13(ctx, "getPersona", cuit)
}

func (c *Client) personaA13(ctx context.Context, method, cuit string) (*PersonaA13, error) {
	p, m, err := consultarPersona[PersonaA13](ctx, c.a13, method, cuit)
	if err != nil {
		return nil, err
	}
	p.Metadata = m
	return p, nil
}

// CUITsPorDocumento devuelve las CUIT y CUIL de un número de documento (padrón
// A13). Acepta puntos, espacios y guiones.
func (c *Client) CUITsPorDocumento(ctx context.Context, documento string) (*Lista[string], error) {
	const method = "getIdPersonaListByDocumento"
	doc, err := normalizarDocumento(documento)
	if err != nil {
		return nil, err
	}
	res, err := c.a13.consultar(ctx, method, param{"documento", []string{doc}})
	if err != nil {
		return nil, err
	}
	r, err := decodificar[idPersonaListReturn](res, method+".idPersonaListReturn")
	if err != nil {
		return nil, err
	}
	return &Lista[string]{Items: r.IDPersona, Metadata: r.Metadata}, nil
}

// normalizarDocumento quita puntos, espacios y guiones.
func normalizarDocumento(documento string) (string, error) {
	doc := strings.Map(func(r rune) rune {
		if r == '.' || r == '-' || strings.ContainsRune(" \t\r\n", r) {
			return -1
		}
		return r
	}, documento)
	if len(doc) == 0 || len(doc) > 11 || strings.Trim(doc, "0123456789") != "" {
		return "", invalido("documento", documento, "El documento debe tener entre 1 y 11 dígitos")
	}
	return doc, nil
}

func invalido(field string, value any, msg string) error {
	return &common.ValidationError{Message: "Validación: " + msg, Field: field, Details: []common.ValidationErrorDetail{{Field: field, Message: msg, Value: value}}}
}

// Parametros devuelve una tabla del padrón A100. Los valores son textos, tal
// cual los envía ARCA ("007", "10.50").
func (c *Client) Parametros(ctx context.Context, coleccion Coleccion) (*Lista[Parametro], error) {
	const method = "getParameterCollectionByName"
	nombre := strings.TrimSpace(string(coleccion))
	if nombre == "" {
		return nil, invalido("coleccion", string(coleccion), "Falta el nombre de la colección")
	}
	res, err := c.a100.consultar(ctx, method, param{"collectionName", []string{nombre}})
	if err != nil {
		return nil, err
	}
	r, err := decodificar[parameterCollectionReturn](res, method+".parameterCollectionReturn")
	if err != nil {
		return nil, err
	}
	return &Lista[Parametro]{Items: r.Coleccion.Parametros, Metadata: r.Metadata}, nil
}
