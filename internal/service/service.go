// Package service tiene lo que comparten los clientes SOAP de los SDK: el
// endpoint según el entorno, el transporte, el ticket de acceso y el estado de
// los servidores.
package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/endpoint"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Client llama a un web service: guarda el endpoint, el namespace del WSDL y
// las opciones de transporte.
type Client struct {
	Endpoint  string
	Namespace string
	transport soap.Options
}

// New crea el cliente de un servicio. La URL es override o, si está vacío, la
// de endpoints según el entorno. field es el nombre del campo de configuración
// de override, para el error si no es una URL válida.
func New(cfg arca.Config, endpoints common.ServiceEndpoints, override, field, namespace string) (*Client, error) {
	url := endpoints.URL(cfg.Production)
	if override != "" {
		if _, err := endpoint.Validate(override, field); err != nil {
			return nil, err
		}
		url = override
	}
	return &Client{
		Endpoint:  url,
		Namespace: namespace,
		transport: soap.Options{
			Timeout:          cfg.Timeout,
			Retries:          cfg.Retries,
			RetryDelay:       cfg.RetryDelay,
			MaxResponseBytes: cfg.MaxResponseBytes,
			HTTPClient:       cfg.HTTPClient,
			Hooks:            cfg.Hooks,
		},
	}, nil
}

// Options completa las opciones de una llamada con el transporte del cliente.
func (c *Client) Options(opts soap.Options) soap.Options {
	t := c.transport
	t.SOAPAction, t.MethodName, t.Kind, t.TextOnly = opts.SOAPAction, opts.MethodName, opts.Kind, opts.TextOnly
	return t
}

// Call llama a un método del servicio y devuelve su resultado (ver
// [soap.ArcaCall]). El transporte es siempre el del cliente.
func (c *Client) Call(ctx context.Context, method string, params []*xmlutil.Element, opts soap.ArcaOptions) (*xmlutil.Element, error) {
	opts.Options = c.Options(opts.Options)
	return soap.ArcaCall(ctx, c.Endpoint, c.Namespace, method, params, opts)
}

// ParseServerStatus lee la respuesta de un método dummy: appserver, dbserver y
// authserver, con cualquier combinación de mayúsculas (AppServer en los
// servicios ASMX). Devuelve un [*common.ResponseError] si falta alguno.
func ParseServerStatus(result *xmlutil.Element, method string) (arca.ServerStatus, error) {
	var s arca.ServerStatus
	for _, f := range []struct {
		name string
		dst  *string
	}{{"appserver", &s.AppServer}, {"dbserver", &s.DBServer}, {"authserver", &s.AuthServer}} {
		for _, c := range result.Children {
			if strings.EqualFold(c.Name, f.name) {
				*f.dst = c.ScalarText(true)
			}
		}
		if *f.dst == "" {
			return arca.ServerStatus{}, &common.ResponseError{Message: fmt.Sprintf("Respuesta inválida de %s: falta %s", method, f.name)}
		}
	}
	return s, nil
}

// Check consulta el estado de un servicio.
type Check struct {
	Name  string
	Dummy func(context.Context) (arca.ServerStatus, error)
}

// StatusOf consulta varios servicios a la vez y devuelve el estado de cada uno,
// en el mismo orden. La falla de uno no impide conocer el de los demás.
func StatusOf(ctx context.Context, checks ...Check) []arca.ServiceStatus {
	out := make([]arca.ServiceStatus, len(checks))
	var wg sync.WaitGroup
	for i, c := range checks {
		wg.Go(func() {
			s, err := c.Dummy(ctx)
			if err != nil {
				out[i] = arca.ServiceStatus{Err: err}
				return
			}
			out[i].Server = s
			if !s.OK() {
				out[i].Err = &common.ResponseError{Message: fmt.Sprintf(
					"%s: servidores no disponibles (appserver=%s, dbserver=%s, authserver=%s)", c.Name, s.AppServer, s.DBServer, s.AuthServer)}
			}
		})
	}
	wg.Wait()
	return out
}
