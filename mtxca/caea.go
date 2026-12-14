package mtxca

import (
	"context"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// SolicitarCAEA pide un CAEA para una quincena: periodo es AAAAMM y orden, 1 o 2.
// Nunca se reintenta.
//
// Si ARCA no lo otorga devuelve un [*common.ServiceError]. Un
// [*common.SoapError] o un [*common.ResponseError] con Uncertain en true indica
// que no se sabe si lo otorgó: verificalo con [Client.ConsultarCAEAEntreFechas].
func (c *Client) SolicitarCAEA(ctx context.Context, periodo string, orden int) (*CAEA, error) {
	const method = "solicitarCAEA"
	params, err := schema.Encode(solicitudCAEA{Periodo: periodo, Orden: orden}, method, nil)
	if err != nil {
		return nil, err
	}
	if params, err = c.conAuth(ctx, []*xmlutil.Element{{Name: "solicitudCAEA", Children: params}}); err != nil {
		return nil, err
	}
	res, err := c.llamar(ctx, method, params, soap.Emision)
	if err != nil {
		return nil, err
	}
	if err := erroresDe(res, method); err != nil {
		return nil, err
	}
	r := new(caeaResp)
	if err := schema.Decode(res, r, method, schema.DecodeOptions{Emision: true, OmitEmptyLists: true}); err != nil {
		return nil, err
	}
	r.CAEA.Evento = r.Evento
	return &r.CAEA, nil
}

// ConsultarCAEA devuelve los datos de un CAEA otorgado.
func (c *Client) ConsultarCAEA(ctx context.Context, caea string) (*CAEA, error) {
	r, err := consultar[caeaResp](ctx, c, "consultarCAEA", "", conCAEA{CAEA: caea})
	if err != nil {
		return nil, err
	}
	r.CAEA.Evento = r.Evento
	return &r.CAEA, nil
}

// ConsultarCAEAEntreFechas devuelve los CAEA otorgados con vigencia entre dos
// fechas. Está vacío si no hay ninguno.
func (c *Client) ConsultarCAEAEntreFechas(ctx context.Context, desde, hasta common.Fecha) ([]CAEA, error) {
	r, err := consultar[entreFechasResp](ctx, c, "consultarCAEAEntreFechas", "", entreFechasReq{FechaDesde: desde, FechaHasta: hasta})
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// InformarComprobanteCAEA informa un comprobante emitido en contingencia con un
// CAEA, que va en CodigoAutorizacion. Tiene que llevar NumeroComprobante y
// FechaHoraGen. Antes de enviarlo valida las reglas del manual (ver
// [Client.ValidarCAEA]). Nunca se reintenta. Devuelve los mismos errores que
// [Client.Autorizar].
func (c *Client) InformarComprobanteCAEA(ctx context.Context, cbte Comprobante) (*ComprobanteAutorizado, error) {
	return c.informar(ctx, OperacionCAEA, cbte, (*reglas).caea)
}

// InformarAjusteIVACAEA informa un ajuste de IVA emitido con un CAEA, que va en
// CodigoAutorizacion. Tiene que llevar NumeroComprobante y FechaHoraGen. Valida
// solo el formato de los campos y los CUIT. Nunca se reintenta. Devuelve los
// mismos errores que [Client.Autorizar].
func (c *Client) InformarAjusteIVACAEA(ctx context.Context, cbte Comprobante) (*ComprobanteAutorizado, error) {
	return c.informar(ctx, OperacionAjusteIVACAEA, cbte, (*reglas).fechaHoraGen)
}

func (c *Client) informar(ctx context.Context, operacion string, cbte Comprobante, aplicar func(*reglas)) (*ComprobanteAutorizado, error) {
	params, err := c.codificar(&cbte, true, aplicar)
	if err != nil {
		return nil, err
	}
	res, r, err := emitir[informarResp](ctx, c, operacion, []*xmlutil.Element{{Name: "comprobanteCAEARequest", Children: params}}, new(cbte.Intento()))
	if err != nil {
		return nil, err
	}
	a := res.Comprobante
	cbte.CodigoTipoComprobante, cbte.NumeroPuntoVenta, cbte.NumeroComprobante = a.CodigoTipoComprobante, a.NumeroPuntoVenta, a.NumeroComprobante
	cbte.CodigoTipoAutorizacion, cbte.CodigoAutorizacion = "A", a.CAEA
	return &ComprobanteAutorizado{
		Comprobante: cbte, Resultado: r.Resultado, FechaProceso: res.FechaProceso,
		Observaciones: r.Observaciones, Evento: r.Evento,
	}, nil
}

// ValidarCAEA controla, sin enviarlo ni usar la red, un comprobante para informar
// con CAEA: el formato de los campos y las reglas del manual de WSMTXCA por las
// que ARCA rechazaría el informe. No controla las sumas de los importes: ARCA
// solo las observa. Devuelve un [*common.ValidationError] con todos los
// problemas.
func (c *Client) ValidarCAEA(cbte Comprobante) error {
	_, err := c.codificar(&cbte, true, (*reglas).caea)
	return err
}

// InformarCAEANoUtilizado informa que un CAEA no se usó en ningún punto de venta.
// Nunca se reintenta.
//
// Si ARCA lo rechaza devuelve un [*common.RechazoError]. Un [*common.SoapError]
// o un [*common.ResponseError] con Uncertain en true indica que no se sabe si
// quedó informado: verificalo con [Client.PuntosVentaCAEANoInformados].
func (c *Client) InformarCAEANoUtilizado(ctx context.Context, caea string) (*CAEANoUtilizado, error) {
	return informarNoUtilizado[CAEANoUtilizado](ctx, c, OperacionNoUtilizado, conCAEA{CAEA: caea})
}

// InformarCAEANoUtilizadoPtoVta informa que un CAEA no se usó en un punto de
// venta. Nunca se reintenta. Devuelve los mismos errores que
// [Client.InformarCAEANoUtilizado].
func (c *Client) InformarCAEANoUtilizadoPtoVta(ctx context.Context, caea string, ptoVta int) (*CAEANoUtilizadoPtoVta, error) {
	return informarNoUtilizado[CAEANoUtilizadoPtoVta](ctx, c, OperacionNoUtilizadoPtoVta, conCAEAPtoVta{CAEA: caea, NumeroPuntoVenta: ptoVta})
}

func informarNoUtilizado[T any](ctx context.Context, c *Client, operacion string, req any) (*T, error) {
	params, err := schema.Encode(req, operacion, nil)
	if err != nil {
		return nil, err
	}
	res, _, err := emitir[T](ctx, c, operacion, params, nil)
	return res, err
}

// PuntosVentaCAEANoInformados devuelve los puntos de venta que todavía no
// informaron movimientos para un CAEA. Está vacío si no hay ninguno.
func (c *Client) PuntosVentaCAEANoInformados(ctx context.Context, caea string) ([]PuntoVenta, error) {
	r, err := consultar[noInformadosResp](ctx, c, "consultarPtosVtaCAEANoInformados", "", conCAEA{CAEA: caea})
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}
