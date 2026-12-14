package facturacion

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

func TestContratoWSFE(t *testing.T) {
	xsdcontract.Run(t, []xsdcontract.Case{
		// Auth lo arma el cliente aparte.
		xsdcontract.Req[Detalle]("FECAEDetRequest"),
		xsdcontract.Req[DetalleCAEA]("FECAEADetRequest"),
		xsdcontract.Req[feCAEReq]("FECAERequest"),
		xsdcontract.Req[feCAEARegInfReq]("FECAEARequest"),
		xsdcontract.Req[ultimoReq]("FECompUltimoAutorizado"),
		xsdcontract.Req[consultarReq]("FECompConsultar"),
		xsdcontract.Req[caeaReq]("FECAEASolicitar"),
		xsdcontract.Req[caeaReq]("FECAEAConsultar"),
		xsdcontract.Req[sinMovInformarReq]("FECAEASinMovimientoInformar"),
		xsdcontract.Req[sinMovConsultarReq]("FECAEASinMovimientoConsultar"),
		xsdcontract.Req[cotizacionReq]("FEParamGetCotizacion"),
		xsdcontract.Req[condicionIvaReq]("FEParamGetCondicionIvaReceptor"),

		xsdcontract.Resp[RespuestaCAE]("FECAEResponse"),
		xsdcontract.Resp[RespuestaCAEA]("FECAEAResponse"),
		xsdcontract.Resp[ultimoResp]("FERecuperaLastCbteResponse"),
		xsdcontract.Resp[consultarResp]("FECompConsultaResponse"),
		xsdcontract.Resp[regXReqResp]("FERegXReqResponse"),
		xsdcontract.Resp[caeaResp]("FECAEAGetResponse"),
		xsdcontract.Resp[sinMovConsResp]("FECAEASinMovConsResponse"),
		xsdcontract.Resp[RespuestaSinMovimiento]("FECAEASinMovResponse"),
		xsdcontract.Resp[cotizacionResp]("FECotizacionResponse"),
		xsdcontract.Resp[tiposCbteResp]("CbteTipoResponse"),
		xsdcontract.Resp[tiposConceptoResp]("ConceptoTipoResponse"),
		xsdcontract.Resp[tiposDocResp]("DocTipoResponse"),
		xsdcontract.Resp[tiposIvaResp]("IvaTipoResponse"),
		xsdcontract.Resp[tiposTributoResp]("FETributoResponse"),
		xsdcontract.Resp[tiposOpcionalResp]("OpcionalTipoResponse"),
		xsdcontract.Resp[monedasResp]("MonedaResponse"),
		xsdcontract.Resp[condicionesIvaResp]("CondicionIvaReceptorResponse"),
		xsdcontract.Resp[ptosVentaResp]("FEPtoVentaResponse"),
		xsdcontract.Resp[paisesResp]("FEPaisResponse"),
		xsdcontract.Resp[actividadesResp]("FEActividadesResponse"),
	}, "../testdata/wsdl/wsfev1.wsdl")
}

func TestContratoWSFEX(t *testing.T) {
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[SolicitudExpo]("ClsFEXRequest"),
		// Token, Sign y Cuit los agrega el cliente.
		xsdcontract.Req[ultimoExpoReq]("ClsFEX_LastCMP", "Cuit"),
		xsdcontract.Req[consultarExpoReq]("FEXGetCMP"),
		xsdcontract.Req[cotizacionExpoReq]("FEXGetPARAM_Ctz"),
		xsdcontract.Req[permisoReq]("FEXCheck_Permiso"),
		xsdcontract.Req[monedasCotizadasReq]("FEXGetPARAM_MON_CON_COTIZACION"),

		xsdcontract.Resp[autorizarExpoResp]("FEXResponseAuthorize"),
		xsdcontract.Resp[consultarExpoResp]("FEXGetCMPResponse"),
		xsdcontract.Resp[ultimoExpoResp]("FEXResponseLast_CMP"),
		xsdcontract.Resp[ultimoIDResp]("FEXResponse_LastID"),
		xsdcontract.Resp[cotizacionExpoResp]("FEXResponse_Ctz"),
		xsdcontract.Resp[permisoResp]("FEXResponse_CheckPermiso"),
		xsdcontract.Resp[cbtesExpoResp]("FEXResponse_Cbte_Tipo"),
		xsdcontract.Resp[tiposExpoResp]("FEXResponse_Tex"),
		xsdcontract.Resp[incotermsResp]("FEXResponse_Inc"),
		xsdcontract.Resp[idiomasResp]("FEXResponse_Idi"),
		xsdcontract.Resp[unidadesResp]("FEXResponse_Umed"),
		xsdcontract.Resp[monedasExpoResp]("FEXResponse_Mon"),
		xsdcontract.Resp[opcionalesExpoResp]("FEXResponse_Opc"),
		xsdcontract.Resp[paisesExpoResp]("FEXResponse_DST_pais"),
		xsdcontract.Resp[cuitsPaisResp]("FEXResponse_DST_cuit"),
		xsdcontract.Resp[monedasCotizadasResp]("FEXResponse_Mon_CON_COTIZACION"),
		xsdcontract.Resp[ptosVentaExpoResp]("FEXResponse_PtoVenta"),
		xsdcontract.Resp[actividadesExpoResp]("FEXResponse_Actividades"),
	}, "../testdata/wsdl/wsfexv1.wsdl")
}
