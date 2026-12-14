package agro

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

// Los pedidos completos, para compararlos con el WSDL.
type (
	authLPG struct {
		Token string `xml:"token"`
		Sign  string `xml:"sign"`
		CUIT  string `xml:"cuit"`
	}
	soloAuthLPG struct {
		Auth authLPG `xml:"auth"`
	}
	pedLiquidacionAutorizar struct {
		Auth authLPG `xml:"auth"`
		LiquidacionAutorizarParams
	}
	pedPorCOE struct {
		Auth authLPG `xml:"auth"`
		porCOE
	}
	pedPorNroOrden struct {
		Auth authLPG `xml:"auth"`
		porNroOrden
	}
	pedPorPtoEmision struct {
		Auth authLPG `xml:"auth"`
		porPtoEmision
	}
	pedAnulacionContraDocumento struct {
		Auth authLPG `xml:"auth"`
		AnulacionContraDocumentoParams
	}
	pedAjusteUnificado struct {
		Auth authLPG `xml:"auth"`
		AjusteUnificadoParams
	}
	pedAjusteContrato struct {
		Auth authLPG `xml:"auth"`
		AjusteContratoParams
	}
	pedAsociarAContrato struct {
		Auth authLPG `xml:"auth"`
		AsociarAContratoParams
	}
	pedAutorizarAnticipo struct {
		Auth authLPG `xml:"auth"`
		AutorizarAnticipoParams
	}
	pedCancelarAnticipo struct {
		Auth authLPG `xml:"auth"`
		CancelarAnticipoParams
	}
	pedPorContrato struct {
		Auth authLPG `xml:"auth"`
		porContrato
	}
	pedLiquidacionPorContrato struct {
		Auth authLPG `xml:"auth"`
		LiquidacionPorContratoParams
	}
	pedLSGAutorizar struct {
		Auth authLPG `xml:"auth"`
		LSGAutorizarParams
	}
	pedLSGAjustarXCOE struct {
		Auth authLPG `xml:"auth"`
		LSGAjustarXCOEParams
	}
	pedLSGAjustarXContrato struct {
		Auth authLPG `xml:"auth"`
		LSGAjustarXContratoParams
	}
	pedCGAutorizar struct {
		Auth authLPG `xml:"auth"`
		CGAutorizarParams
	}
	pedCGInformarCalidad struct {
		Auth authLPG `xml:"auth"`
		CGInformarCalidadParams
	}
	pedCGBuscarCTG struct {
		Auth authLPG `xml:"auth"`
		CGBuscarCTGParams
	}
	pedCGBuscarCertConSaldoDisponible struct {
		Auth authLPG `xml:"auth"`
		CGBuscarCertConSaldoDisponibleParams
	}
	pedPorProvinciaLPG struct {
		Auth authLPG `xml:"auth"`
		porProvinciaLPG
	}
	pedPorActividad struct {
		Auth authLPG `xml:"auth"`
		porActividad
	}
	pedPorGranoLPG struct {
		Auth authLPG `xml:"auth"`
		porGranoLPG
	}
)

func TestContratoLPG(t *testing.T) {
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[pedLiquidacionAutorizar]("liquidacionReq"),
		xsdcontract.Resp[LiquidacionResultado]("LpgLiqReturnType"),
		xsdcontract.Req[pedPorCOE]("liqConsXCoeReq"),
		xsdcontract.Resp[LiquidacionConsultaResultado]("LpgLiqConsReturnType"),
		xsdcontract.Req[pedPorNroOrden]("liqConsXNroOrdenReq"),
		xsdcontract.Req[pedPorPtoEmision]("liqUltNroOrdenReq"),
		xsdcontract.Resp[ultNroOrdenLPGResp]("LpgLiqUltNroOrdenReturnType"),
		xsdcontract.Req[pedAnulacionContraDocumento]("LpgAnularContraDocumentoReq"),
		xsdcontract.Req[pedAjusteUnificado]("ajustarUnificadoReq"),
		xsdcontract.Resp[AjusteUnificadoResultado]("LpgAjusteUnificadoReturnType"),
		xsdcontract.Req[pedAjusteContrato]("ajustarContratoReq"),
		xsdcontract.Resp[AjusteContratoResultado]("LpgAjusteContratoReturnType"),
		xsdcontract.Req[pedAsociarAContrato]("asociarLiqAContratoReq"),
		xsdcontract.Req[pedAutorizarAnticipo]("LpgAutorizarAnticipoReq"),
		xsdcontract.Req[pedCancelarAnticipo]("LpgCancelarAnticipoReqType"),
		xsdcontract.Req[pedPorCOE]("ajusteXCoeConsReq"),
		xsdcontract.Resp[AjusteConsultaResultado]("LpgAjusteConsReturnType"),
		xsdcontract.Req[pedPorNroOrden]("ajusteXNroOrdenConsReq"),
		xsdcontract.Req[pedPorContrato]("ajustePorContratoConsultarReq"),
		xsdcontract.Req[pedLiquidacionPorContrato]("liquidacionPorContratoConsultarReq"),
		xsdcontract.Resp[coeRelacionadosResp]("LpgLiqPorContratoConsReturnType"),
		xsdcontract.Req[pedLSGAutorizar]("lsgAutorizarReq"),
		xsdcontract.Resp[LSGAutorizarResultado]("LsgReturnType"),
		xsdcontract.Req[pedPorCOE]("LpgLiqConsXCoeReqType"),
		xsdcontract.Resp[LSGConsultaResultado]("LsgConsultaReturnType"),
		xsdcontract.Req[pedPorNroOrden]("lsgConsultarXNroOrdenReq"),
		xsdcontract.Req[pedPorPtoEmision]("lsgConsultarUltimoNroOrdenReq"),
		xsdcontract.Req[pedLiquidacionPorContrato]("lsgConsultarXContratoReq"),
		xsdcontract.Req[pedAnulacionContraDocumento]("LsgAnularContraDocumentoReq"),
		xsdcontract.Req[pedLSGAjustarXCOE]("lsgAjustarXCoeReq"),
		xsdcontract.Resp[LSGAjusteResultado]("LsgAjustarXCoeContratoReturnType"),
		xsdcontract.Req[pedLSGAjustarXContrato]("lsgAjustarXContratoReq"),
		xsdcontract.Req[pedAsociarAContrato]("lsgAsociarAContratoReq"),
		xsdcontract.Req[pedCGAutorizar]("cgAutorizarReq"),
		xsdcontract.Resp[CertificacionResultado]("CgAutorizarReturnType"),
		xsdcontract.Req[pedCGInformarCalidad]("CgInformarCalidadReq"),
		xsdcontract.Resp[CertificacionConsultaResultado]("CgConsultarReturnType"),
		xsdcontract.Req[pedPorCOE]("cgConsultarXCoeReq"),
		xsdcontract.Req[pedPorNroOrden]("CgConsultarXNroOrdenReq"),
		xsdcontract.Req[pedPorPtoEmision]("cgConsultarUltimoNroOrdenReq"),
		xsdcontract.Req[pedCGBuscarCTG]("cgBuscarCtgReq"),
		xsdcontract.Resp[ctgResp]("CgBuscarCtgReturnType"),
		xsdcontract.Req[pedCGBuscarCertConSaldoDisponible]("cgBuscarCertConSaldoDisponibleReq"),
		xsdcontract.Resp[certificadoResp]("CgBuscarCertConSaldoDisponibleReturnType"),
		xsdcontract.Req[pedPorCOE]("cgSolicitarAnulacionReq"),
		xsdcontract.Resp[AnulacionCertificacionResultado]("CgSolicitarAnulacionReturnType"),
		xsdcontract.Req[pedPorCOE]("cgConfirmarAnulacionReq"),
		xsdcontract.Req[soloAuthLPG]("provinciasReq"),
		xsdcontract.Resp[tablaProvincias]("LpgProvinciasReturnType"),
		xsdcontract.Req[pedPorProvinciaLPG]("localidadReq"),
		xsdcontract.Resp[tablaLocalidades]("LpgLocalidadesReturnType"),
		xsdcontract.Req[pedPorActividad]("tipoOperacionReq"),
		xsdcontract.Resp[tablaTiposOperacion]("LpgTipoOperacionReturnType"),
		xsdcontract.Req[soloAuthLPG]("puertoReq"),
		xsdcontract.Resp[tablaPuertos]("LpgPuertoReturnType"),
		xsdcontract.Req[soloAuthLPG]("tipoActividadReq"),
		xsdcontract.Resp[tablaTiposActividad]("LpgTipoActividadReturnType"),
		xsdcontract.Req[soloAuthLPG]("tipoActividadRepresentadoReq"),
		xsdcontract.Req[soloAuthLPG]("tipoCertificadoDepReq"),
		xsdcontract.Resp[tablaTiposCertDep]("LpgTipoCertDepReturnType"),
		xsdcontract.Req[soloAuthLPG]("tipoRetencionReq"),
		xsdcontract.Resp[tablaTiposRetencion]("LpgTipoRetencionReturnType"),
		xsdcontract.Req[soloAuthLPG]("tipoDeduccionReq"),
		xsdcontract.Resp[tablaTiposDeduccion]("LpgTipoDeduccionReturnType"),
		xsdcontract.Req[soloAuthLPG]("tipoGranoReq"),
		xsdcontract.Resp[tablaGranos]("LpgTipoGranoReturnType"),
		xsdcontract.Req[soloAuthLPG]("gradoReferenciaReq"),
		xsdcontract.Resp[tablaGradosRef]("LpgGradoRefReturnType"),
		xsdcontract.Req[soloAuthLPG]("campaniaReq"),
		xsdcontract.Resp[tablaCampanias]("LpgCampaniaReturnType"),
		xsdcontract.Req[pedPorGranoLPG]("gradoEntregadoReq"),
		xsdcontract.Resp[tablaGradoEnt]("LpgGradoEntReturnType"),
	}, "../testdata/wsdl/wslpg.wsdl")
}
