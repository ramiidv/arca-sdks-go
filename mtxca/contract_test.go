package mtxca

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

func TestContratoWSMTXCA(t *testing.T) {
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[Comprobante]("ComprobanteType"),
		xsdcontract.Req[solicitudCAEA]("SolicitudCAEAType"),
		xsdcontract.Req[ultimoReq]("ConsultaUltimoComprobanteAutorizadoRequestType"),
		xsdcontract.Req[consultarReq]("ConsultaComprobanteRequestType"),
		xsdcontract.Req[condicionesReceptorReq]("ConsultaCondicionesIVARequestType"),
		// authRequest lo agrega el cliente.
		xsdcontract.Req[cotizacionReq]("ConsultarCotizacionMonedaRequestType", "authRequest"),
		xsdcontract.Req[entreFechasReq]("ConsultarCAEAEntreFechasRequestType", "authRequest"),
		xsdcontract.Req[conCAEA]("ConsultarCAEARequestType", "authRequest"),
		xsdcontract.Req[conCAEA]("InformarCAEANoUtilizadoRequestType", "authRequest"),
		xsdcontract.Req[conCAEA]("ConsultarPtosVtaCAEANoInformadosRequestType", "authRequest"),
		xsdcontract.Req[conCAEAPtoVta]("InformarCAEANoUtilizadoPtoVtaRequestType", "authRequest"),

		xsdcontract.Resp[resultadoResp]("AutorizarComprobanteResponseType"),
		xsdcontract.Resp[autorizarResp]("AutorizarComprobanteResponseType"),
		xsdcontract.Resp[autorizarResp]("AutorizarAjusteIVAResponseType"),
		xsdcontract.Resp[resultadoResp]("InformarComprobanteCAEAResponseType"),
		xsdcontract.Resp[informarResp]("InformarComprobanteCAEAResponseType"),
		xsdcontract.Resp[informarResp]("InformarAjusteIVACAEAResponseType"),
		xsdcontract.Resp[CAEANoUtilizado]("InformarCAEANoUtilizadoResponseType"),
		xsdcontract.Resp[CAEANoUtilizadoPtoVta]("InformarCAEANoUtilizadoPtoVtaResponseType"),
		xsdcontract.Resp[CAEA]("CAEAResponseType"),
		xsdcontract.Resp[caeaResp]("SolicitarCAEAResponseType"),
		xsdcontract.Resp[caeaResp]("ConsultarCAEAResponseType"),
		xsdcontract.Resp[entreFechasResp]("ConsultarCAEAEntreFechasResponseType"),
		xsdcontract.Resp[ultimoResp]("ConsultarUltimoComprobanteAutorizadoResponseType"),
		xsdcontract.Resp[consultarResp]("ConsultarComprobanteResponseType"),
		xsdcontract.Resp[cotizacionResp]("ConsultarCotizacionMonedaResponseType"),
		xsdcontract.Resp[tiposComprobanteResp]("ConsultarTiposComprobanteResponseType"),
		xsdcontract.Resp[tiposDocumentoResp]("ConsultarTiposDocumentoResponseType"),
		xsdcontract.Resp[alicuotasIVAResp]("ConsultarAlicuotasIVAResponseType"),
		xsdcontract.Resp[condicionesIVAResp]("ConsultarCondicionesIVAResponseType"),
		xsdcontract.Resp[condicionesReceptorResp]("ConsultarCondicionesIVAReceptorResponseType"),
		xsdcontract.Resp[unidadesMedidaResp]("ConsultarUnidadesMedidaResponseType"),
		xsdcontract.Resp[tiposTributoResp]("ConsultarTiposTributoResponseType"),
		xsdcontract.Resp[tiposDatosAdicionalesResp]("ConsultarTiposDatosAdicionalesResponseType"),
		xsdcontract.Resp[monedasResp]("ConsultarMonedasResponseType"),
		xsdcontract.Resp[puntosVentaResp]("ConsultarPuntosVentaResponseType"),
		xsdcontract.Resp[noInformadosResp]("ConsultarPtosVtaCAEANoInformadosResponseType"),
		xsdcontract.Resp[actividadesResp]("ConsultarActividadesVigentesResponseType"),
	}, "../testdata/wsdl/wsmtxca.wsdl")
}
