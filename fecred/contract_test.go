package fecred

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

func TestContrato(t *testing.T) {
	const auth = "authRequest" // lo agrega el cliente a todos los pedidos
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[montoObligadoReq]("consultarMontoObligadoRecepcionRequest", auth),
		xsdcontract.Req[FiltroCtasCtes]("consultarCtasCtesRequest", auth),
		xsdcontract.Req[idCtaCteReq]("consultarCtaCteRequest", auth),
		xsdcontract.Req[FiltroComprobantes]("consultarComprobantesRequest", auth),
		xsdcontract.Req[idComprobanteReq]("consultarHistorialEstadosComprobanteRequest", auth),
		xsdcontract.Req[idCtaCteReq]("consultarHistorialEstadosCtaCteRequest", auth),
		xsdcontract.Req[idComprobanteReq]("obtenerRemitosRequest", auth),
		xsdcontract.Req[Aceptacion]("aceptarFECredRequest", auth),
		xsdcontract.Req[rechazarFECredReq]("rechazarFECredRequest", auth),
		xsdcontract.Req[cancelacionTotalReq]("informarCancelacionTotalFECredRequest", auth),
		xsdcontract.Req[opcionTransferenciaReq]("modificarOpcionTransferenciaRequest", auth),
		xsdcontract.Req[informarFacturaReq]("informarFacturaAgtDptoCltvRequest", auth),
		xsdcontract.Req[rechazarNotaDCReq]("rechazarNotaDCRequest", auth),
		xsdcontract.Req[FiltroFacturasAgente]("consultarFacturasAgtDptoCltvRequest", auth),
		xsdcontract.Req[sinParametros]("consultarCuentasEnAgtDptoCltvRequest", auth),
		xsdcontract.Req[sinParametros]("consultarTiposRetencionesRequest", auth),
		xsdcontract.Req[sinParametros]("consultarTiposFormasCancelacionRequest", auth),
		xsdcontract.Req[sinParametros]("consultarTiposMotivosRechazoRequest", auth),
		xsdcontract.Req[sinParametros]("consultarTiposAjustesOperacionRequest", auth),

		xsdcontract.Resp[MontoObligado]("ConsultarMontoObligadoRecepcionReturnType"),
		xsdcontract.Resp[PaginaCtasCtes]("ConsultarCtasCtesReturnType"),
		xsdcontract.Resp[DetalleCtaCte]("ConsultarCtaCteReturnType"),
		xsdcontract.Resp[PaginaComprobantes]("ConsultarCmpReturnType"),
		xsdcontract.Resp[HistorialComprobante]("ConsultarHistorialEstadosComprobanteReturnType"),
		xsdcontract.Resp[HistorialCtaCte]("consultarHistorialEstadosCtaCteReturnType"),
		xsdcontract.Resp[remitosResp]("ObtenerRemitosReturnType"),
		xsdcontract.Resp[Operacion]("OperacionFECredReturnType"),
		xsdcontract.Resp[OperacionNota]("RechazarNotaDCReturnType"),
		xsdcontract.Resp[CuentasEnAgente]("ConsultarCuentasEnAgtDptoCltvReturnType"),
		xsdcontract.Resp[FacturasAgente]("ConsultarFacturasAgtDptoCltvReturnType"),
		xsdcontract.Resp[tiposRetencionesResp]("ConsultarTiposRetencionesReturnType"),
		xsdcontract.Resp[codigosResp]("ConsultarCodigoDescripcionReturnType"),
		xsdcontract.Resp[observacionesResp]("OperacionFECredReturnType"),
	}, "../testdata/wsdl/wsfecred.wsdl")
}
