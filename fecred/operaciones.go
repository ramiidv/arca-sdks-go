package fecred

import (
	"context"

	"github.com/ramiidv/arca-sdks-go/common"
)

// ConsultarMontoObligadoRecepcion dice si una CUIT está obligada a recibir FCE, y
// desde qué monto, para un comprobante que se emite en la fecha indicada.
func (c *Client) ConsultarMontoObligadoRecepcion(ctx context.Context, cuit string, fechaEmision common.Fecha) (*MontoObligado, error) {
	return consultar[MontoObligado](ctx, c, "consultarMontoObligadoRecepcion", montoObligadoReq{cuit, fechaEmision}, nil)
}

// ConsultarCtasCtes devuelve una página de cuentas corrientes. Si HayMas es true,
// la siguiente se pide con NroPagina.
func (c *Client) ConsultarCtasCtes(ctx context.Context, filtro FiltroCtasCtes) (*PaginaCtasCtes, error) {
	return consultar[PaginaCtasCtes](ctx, c, "consultarCtasCtes", filtro, filtro.Fecha.reglas)
}

// ConsultarCtaCte devuelve el detalle de una cuenta corriente.
func (c *Client) ConsultarCtaCte(ctx context.Context, id IDCtaCte) (*DetalleCtaCte, error) {
	return consultar[DetalleCtaCte](ctx, c, "consultarCtaCte", idCtaCteReq{id}, nil)
}

// ConsultarComprobantes devuelve una página de facturas y notas. Si HayMas es
// true, la siguiente se pide con NroPagina.
func (c *Client) ConsultarComprobantes(ctx context.Context, filtro FiltroComprobantes) (*PaginaComprobantes, error) {
	return consultar[PaginaComprobantes](ctx, c, "consultarComprobantes", filtro, filtro.Fecha.reglas)
}

// ConsultarHistorialEstadosComprobante devuelve los estados por los que pasó un
// comprobante.
func (c *Client) ConsultarHistorialEstadosComprobante(ctx context.Context, id IDComprobante) (*HistorialComprobante, error) {
	return consultar[HistorialComprobante](ctx, c, "consultarHistorialEstadosComprobante", idComprobanteReq{id}, nil)
}

// ConsultarHistorialEstadosCtaCte devuelve los estados por los que pasó una
// cuenta corriente.
func (c *Client) ConsultarHistorialEstadosCtaCte(ctx context.Context, id IDCtaCte) (*HistorialCtaCte, error) {
	return consultar[HistorialCtaCte](ctx, c, "consultarHistorialEstadosCtaCte", idCtaCteReq{id}, nil)
}

// ObtenerRemitos devuelve los remitos asociados a un comprobante.
func (c *Client) ObtenerRemitos(ctx context.Context, id IDComprobante) ([]IDComprobante, error) {
	r, err := consultar[remitosResp](ctx, c, "obtenerRemitos", idComprobanteReq{id}, nil)
	if err != nil {
		return nil, err
	}
	return r.Remitos, nil
}

// AceptarFECred acepta una FCE. Como todas las operaciones que modifican algo en
// ARCA, nunca se reintenta. Lo que devuelve es una operación aprobada; si no, el
// error puede ser:
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA la rechazó, con los motivos en Errors y en
//     Observaciones. No se registró nada.
//   - [*common.ServiceError]: ARCA no la procesó. Ver [Reintentable].
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso o ARCA lo
//     rechazó.
//   - [*common.SoapError] o [*common.ResponseError]: si [EsIncierto] es true, no
//     se sabe si se registró: hay que consultar el estado de la cuenta
//     corriente antes de repetirla.
func (c *Client) AceptarFECred(ctx context.Context, a Aceptacion) (*Operacion, error) {
	return emitir[Operacion](ctx, c, "aceptarFECred", a, a.reglas)
}

// RechazarFECred rechaza una FCE, con uno o más motivos. Devuelve los mismos
// errores que [Client.AceptarFECred].
func (c *Client) RechazarFECred(ctx context.Context, id IDCtaCte, motivos []MotivoRechazo) (*Operacion, error) {
	return emitir[Operacion](ctx, c, "rechazarFECred", rechazarFECredReq{id, motivos}, reglasMotivos(motivos))
}

// InformarCancelacionTotalFECred informa que se canceló el total de una FCE
// aceptada, con una o más formas de cancelación (ver
// [Client.ConsultarTiposFormasCancelacion]). Devuelve los mismos errores que
// [Client.AceptarFECred].
func (c *Client) InformarCancelacionTotalFECred(ctx context.Context, id IDCtaCte, importe float64, formas []CodigoDescripcion) (*Operacion, error) {
	return emitir[Operacion](ctx, c, "informarCancelacionTotalFECred", cancelacionTotalReq{id, formas, importe}, reglasFormasCancelacion(formas))
}

// RechazarNotaDC rechaza una nota de débito o de crédito asociada a una FCE.
// Devuelve los mismos errores que [Client.AceptarFECred].
func (c *Client) RechazarNotaDC(ctx context.Context, id IDComprobante, motivos []MotivoRechazo) (*OperacionNota, error) {
	return emitir[OperacionNota](ctx, c, "rechazarNotaDC", rechazarNotaDCReq{id, motivos}, reglasMotivos(motivos))
}

// ModificarOpcionTransferencia cambia la opción de transferencia de una FCE.
// Devuelve los mismos errores que [Client.AceptarFECred].
func (c *Client) ModificarOpcionTransferencia(ctx context.Context, id IDCtaCte, opcion OpcionTransferencia) (*Operacion, error) {
	return emitir[Operacion](ctx, c, "modificarOpcionTransferencia", opcionTransferenciaReq{id, opcion}, nil)
}

// InformarFacturaAgtDptoCltv informa una FCE a un Agente de Depósito Colectivo,
// para negociarla. Devuelve los mismos errores que [Client.AceptarFECred].
func (c *Client) InformarFacturaAgtDptoCltv(ctx context.Context, id IDCtaCte, cuenta CuentaEnAgente) (*Operacion, error) {
	return emitir[Operacion](ctx, c, "informarFacturaAgtDptoCltv", informarFacturaReq{id, cuenta}, nil)
}

// ConsultarCuentasEnAgtDptoCltv devuelve las cuentas de la CUIT de la
// configuración en Agentes de Depósito Colectivo.
func (c *Client) ConsultarCuentasEnAgtDptoCltv(ctx context.Context) (*CuentasEnAgente, error) {
	return consultar[CuentasEnAgente](ctx, c, "consultarCuentasEnAgtDptoCltv", sinParametros{}, nil)
}

// ConsultarFacturasAgtDptoCltv devuelve las facturas informadas a Agentes de
// Depósito Colectivo.
func (c *Client) ConsultarFacturasAgtDptoCltv(ctx context.Context, filtro FiltroFacturasAgente) (*FacturasAgente, error) {
	return consultar[FacturasAgente](ctx, c, "consultarFacturasAgtDptoCltv", filtro, filtro.Fecha.reglas)
}

// ConsultarTiposRetenciones devuelve los porcentajes de retención de cada
// jurisdicción.
func (c *Client) ConsultarTiposRetenciones(ctx context.Context) ([]TipoRetencion, error) {
	r, err := consultar[tiposRetencionesResp](ctx, c, "consultarTiposRetenciones", sinParametros{}, nil)
	if err != nil {
		return nil, err
	}
	return r.Tipos, nil
}

// ConsultarTiposFormasCancelacion devuelve las formas de cancelación.
func (c *Client) ConsultarTiposFormasCancelacion(ctx context.Context) ([]CodigoDescripcion, error) {
	return c.tabla(ctx, "consultarTiposFormasCancelacion")
}

// ConsultarTiposMotivosRechazo devuelve los motivos de rechazo.
func (c *Client) ConsultarTiposMotivosRechazo(ctx context.Context) ([]CodigoDescripcion, error) {
	return c.tabla(ctx, "consultarTiposMotivosRechazo")
}

// ConsultarTiposAjustesOperacion devuelve los tipos de ajuste.
func (c *Client) ConsultarTiposAjustesOperacion(ctx context.Context) ([]CodigoDescripcion, error) {
	return c.tabla(ctx, "consultarTiposAjustesOperacion")
}

func (c *Client) tabla(ctx context.Context, method string) ([]CodigoDescripcion, error) {
	r, err := consultar[codigosResp](ctx, c, method, sinParametros{}, nil)
	if err != nil {
		return nil, err
	}
	return r.Codigos, nil
}
