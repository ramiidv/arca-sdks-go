package agro

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

// Los pedidos y las respuestas completos, para compararlos con el WSDL.
type (
	authCPE struct {
		Token            string `xml:"token"`
		Sign             string `xml:"sign"`
		CUITRepresentada string `xml:"cuitRepresentada"`
	}
	soloAuth struct {
		Auth authCPE `xml:"auth"`
	}
	con[T any] struct {
		Auth      authCPE `xml:"auth"`
		Solicitud T       `xml:"solicitud"`
	}
	directoPorCUIT struct {
		Auth authCPE `xml:"auth"`
		porCUIT
	}
	directoPorGrano struct {
		Auth authCPE `xml:"auth"`
		porGrano
	}
	directoRenspaReq struct {
		Auth authCPE `xml:"auth"`
		renspaReq
	}
	resp[T any] struct {
		Respuesta T `xml:"respuesta"`
	}
	listaCartaPorte[T any] struct {
		Items []T `xml:"cartaPorte"`
	}
	listaProvincia[T any] struct {
		Items []T `xml:"provincia"`
	}
	listaLocalidad[T any] struct {
		Items []T `xml:"localidad"`
	}
	listaGrano[T any] struct {
		Items []T `xml:"grano"`
	}
	listaPlanta[T any] struct {
		Items []T `xml:"planta"`
	}
	listaDerivadoGranario[T any] struct {
		Items []T `xml:"derivadoGranario"`
	}
	listaCategoria[T any] struct {
		Items []T `xml:"categoria"`
	}
	listaVariedad[T any] struct {
		Items []T `xml:"variedad"`
	}
	listaRenspa[T any] struct {
		Items []T `xml:"renspa"`
	}
	listaDomicilio[T any] struct {
		Items []T `xml:"domicilio"`
	}
	listaTipoEmbalaje[T any] struct {
		Items []T `xml:"tipoEmbalaje"`
	}
	listaUnidadMedida[T any] struct {
		Items []T `xml:"unidadMedida"`
	}
)

func TestContratoCPE(t *testing.T) {
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[con[AutorizarCPEAutomotorParams]]("AutorizarCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEAutomotorDetalle]]("AutorizarCPEAutomotorResp"),
		xsdcontract.Req[con[ConsultarCPEParams]]("ConsultarCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEAutomotorDetalle]]("ConsultarCPEAutomotorResp"),
		xsdcontract.Req[con[EditarCPEAutomotorParams]]("EditarCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEAutomotorResp"),
		xsdcontract.Req[con[EditarCPEConfirmadaParams]]("EditarCPEConfirmadaAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEConfirmadaAutomotorResp"),
		xsdcontract.Req[con[SolicitanteCartaPorteParams]]("ConfirmarArriboCPEReq"),
		xsdcontract.Resp[resp[CPEResultado]]("ConfirmarArriboCPEResp"),
		xsdcontract.Req[con[ConfirmacionDefinitivaCPEAutomotorParams]]("ConfirmacionDefinitivaCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("ConfirmacionDefinitivaCPEAutomotorResp"),
		xsdcontract.Req[con[SolicitanteCartaPorteParams]]("DescargadoDestinoCPEReq"),
		xsdcontract.Resp[resp[CPEResultado]]("DescargadoDestinoCPEResp"),
		xsdcontract.Req[con[RechazoCPEParams]]("RechazoCPEReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RechazoCPEResp"),
		xsdcontract.Req[con[AnularCPEParams]]("AnularCPEReq"),
		xsdcontract.Resp[resp[CPEResultado]]("AnularCPEResp"),
		xsdcontract.Req[con[NuevoDestinoDestinatarioCPEAutomotorParams]]("NuevoDestinoDestinatarioCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("NuevoDestinoDestinatarioCPEAutomotorResp"),
		xsdcontract.Req[con[RegresoOrigenCPEAutomotorParams]]("RegresoOrigenCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RegresoOrigenCPEAutomotorResp"),
		xsdcontract.Req[con[DesvioCPEAutomotorParams]]("DesvioCPEAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("DesvioCPEAutomotorResp"),
		xsdcontract.Req[con[InformarContingenciaParams]]("InformarContingenciaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("InformarContingenciaResp"),
		xsdcontract.Req[con[CerrarContingenciaCPEParams]]("CerrarContingenciaCPEReq"),
		xsdcontract.Resp[resp[CPEResultado]]("CerrarContingenciaCPEResp"),
		xsdcontract.Req[con[AutorizarCPEFerroviariaParams]]("AutorizarCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEFerroviariaDetalle]]("AutorizarCPEFerroviariaResp"),
		xsdcontract.Req[con[ConsultarCPEParams]]("ConsultarCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEFerroviariaDetalle]]("ConsultarCPEFerroviariaResp"),
		xsdcontract.Req[con[EditarCPEFerroviariaParams]]("EditarCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEFerroviariaResp"),
		xsdcontract.Req[con[EditarCPEConfirmadaParams]]("EditarCPEConfirmadaFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEConfirmadaFerroviariaResp"),
		xsdcontract.Req[con[ConfirmacionDefinitivaCPEFerroviariaParams]]("ConfirmacionDefinitivaCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("ConfirmacionDefinitivaCPEFerroviariaResp"),
		xsdcontract.Req[con[NuevoDestinoDestinatarioCPEFerroviariaParams]]("NuevoDestinoDestinatarioCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("NuevoDestinoDestinatarioCPEFerroviariaResp"),
		xsdcontract.Req[con[RegresoOrigenCPEFerroviariaParams]]("RegresoOrigenCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RegresoOrigenCPEFerroviariaResp"),
		xsdcontract.Req[con[DesvioCPEFerroviariaParams]]("DesvioCPEFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("DesvioCPEFerroviariaResp"),
		xsdcontract.Req[con[AutorizarCPEAutomotorDGParams]]("AutorizarCPEAutomotorDGReq"),
		xsdcontract.Resp[resp[CPEAutomotorDGDetalle]]("AutorizarCPEAutomotorDGResp"),
		xsdcontract.Req[con[ConsultarCPEDGParams]]("ConsultarCPEAutomotorDGReq"),
		xsdcontract.Resp[resp[CPEAutomotorDGDetalle]]("ConsultarCPEAutomotorDGResp"),
		xsdcontract.Req[con[EditarCPEDGAutomotorParams]]("EditarCPEDGAutomotorReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEDGAutomotorResp"),
		xsdcontract.Req[con[EditarCPEDGConfirmadaParams]]("EditarCPEConfirmadaAutomotorDgReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEConfirmadaAutomotorDgResp"),
		xsdcontract.Req[con[ConfirmacionDefinitivaCPEAutomotorDGParams]]("ConfirmacionDefinitivaCPEAutomotorDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("ConfirmacionDefinitivaCPEAutomotorDGResp"),
		xsdcontract.Req[con[DesvioCPEAutomotorDGParams]]("DesvioCPEAutomotorDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("DesvioCPEAutomotorDGResp"),
		xsdcontract.Req[con[NuevoDestinoDestinatarioCPEAutomotorDGParams]]("NuevoDestinoDestinatarioCPEAutomotorDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("NuevoDestinoDestinatarioCPEAutomotorDGResp"),
		xsdcontract.Req[con[RegresoOrigenCPEAutomotorDGParams]]("RegresoOrigenCPEAutomotorDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RegresoOrigenCPEAutomotorDGResp"),
		xsdcontract.Req[con[AutorizarCPEFerroviariaDGParams]]("AutorizarCPEFerroviariaDGReq"),
		xsdcontract.Resp[resp[CPEFerroviariaDGDetalle]]("AutorizarCPEFerroviariaDGResp"),
		xsdcontract.Req[con[ConsultarCPEDGParams]]("ConsultarCPEFerroviariaDGReq"),
		xsdcontract.Resp[resp[CPEFerroviariaDGDetalle]]("ConsultarCPEFerroviariaDGResp"),
		xsdcontract.Req[con[EditarCPEDGFerroviariaParams]]("EditarCPEDGFerroviariaReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEDGFerroviariaResp"),
		xsdcontract.Req[con[EditarCPEDGConfirmadaParams]]("EditarCPEConfirmadaFerroviariaDgReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEConfirmadaFerroviariaDgResp"),
		xsdcontract.Req[con[ConfirmacionDefinitivaCPEFerroviariaDGParams]]("ConfirmacionDefinitivaCPEFerroviariaDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("ConfirmacionDefinitivaCPEFerroviariaDGResp"),
		xsdcontract.Req[con[DesvioCPEFerroviariaDGParams]]("DesvioCPEFerroviariaDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("DesvioCPEFerroviariaDGResp"),
		xsdcontract.Req[con[NuevoDestinoDestinatarioCPEFerroviariaDGParams]]("NuevoDestinoDestinatarioCPEFerroviariaDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("NuevoDestinoDestinatarioCPEFerroviariaDGResp"),
		xsdcontract.Req[con[RegresoOrigenCPEFerroviariaDGParams]]("RegresoOrigenCPEFerroviariaDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RegresoOrigenCPEFerroviariaDGResp"),
		xsdcontract.Req[con[porPlanta]]("ConsultarCPEDGPendienteActivacionReq"),
		xsdcontract.Resp[resp[listaCartaPorte[CPEDGPendiente]]]("ConsultarCPEDGPendienteActivacionResp"),
		xsdcontract.Req[con[SolicitanteCartaPorteParams]]("AceptarEmisionDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("AceptarEmisionDGResp"),
		xsdcontract.Req[con[SolicitanteCartaPorteParams]]("RechazarEmisionDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RechazarEmisionDGResp"),
		xsdcontract.Req[con[AutorizarCPEEmisionDestinoDGParams]]("AutorizarCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEEmisionDestinoDGDetalle]]("AutorizarCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[ConsultarCPEDGParams]]("ConsultarCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEEmisionDestinoDGDetalle]]("ConsultarCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[porPlanta]]("ConsultarCPEEmitidasDestinoDGPendientesActivacionReq"),
		xsdcontract.Resp[resp[listaCartaPorte[CPEDGPendiente]]]("ConsultarCPEEmitidasDestinoDGPendientesActivacionResp"),
		xsdcontract.Req[con[SolicitanteDestinoCartaPorteParams]]("AceptarEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("AceptarEmisionDestinoDGResp"),
		xsdcontract.Req[con[SolicitanteDestinoCartaPorteParams]]("RechazarEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RechazarEmisionDestinoDGResp"),
		xsdcontract.Req[con[AnularCPEEmisionDestinoDGParams]]("AnularCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("AnularCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[InformarContingenciaEmisionDestinoDGParams]]("InformarContingenciaEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("InformarContingenciaEmisionDestinoDGResp"),
		xsdcontract.Req[con[CerrarContingenciaCPEEmisionDestinoDGParams]]("CerrarContingenciaCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("CerrarContingenciaCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[SolicitanteDestinoCartaPorteParams]]("DescargadoDestinoCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("DescargadoDestinoCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[NuevoDestinoDestinatarioCPEEmisionDestinoDGParams]]("NuevoDestinoDestinatarioCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("NuevoDestinoDestinatarioCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[RegresoOrigenCPEEmisionDestinoDGParams]]("RegresoOrigenCPEEmisionDestinoDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("RegresoOrigenCPEEmisionDestinoDGResp"),
		xsdcontract.Req[con[ConsultarCPEDuctosParams]]("ConsultarCPEDuctosReq"),
		xsdcontract.Resp[resp[CPEDuctosDetalle]]("ConsultarCPEDuctosResp"),
		xsdcontract.Req[con[EditarCPEDGDuctosParams]]("EditarCPEDGDuctosReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEDGDuctosResp"),
		xsdcontract.Req[con[EditarCPEDGConfirmadaParams]]("EditarCPEConfirmadaDuctosReq"),
		xsdcontract.Resp[resp[CPEResultado]]("EditarCPEConfirmadaDuctosResp"),
		xsdcontract.Req[con[ConfirmacionDefinitivaCPEDuctosDGParams]]("ConfirmacionDefinitivaCPEDuctosDGReq"),
		xsdcontract.Resp[resp[CPEResultado]]("ConfirmacionDefinitivaCPEDuctosDGResp"),
		xsdcontract.Req[con[ConsultarCPEPorDestinoParams]]("ConsultarCPEPorDestinoReq"),
		xsdcontract.Resp[resp[listaCartaPorte[CPEResumen]]]("ConsultarCPEPorDestinoResp"),
		xsdcontract.Req[con[ConsultarCPEPendientesParams]]("ConsultarCPEPPendientesDeResolucionReq"),
		xsdcontract.Resp[resp[listaCartaPorte[CPEResumen]]]("ConsultarCPEPPendientesDeResolucionResp"),
		xsdcontract.Req[con[porOperativo]]("ConsultaCPEFerroviariaPorNroOperativoReq"),
		xsdcontract.Resp[resp[OperativoFerroviarioCPE]]("ConsultaCPEFerroviariaPorNroOperativoResp"),
		xsdcontract.Req[con[ultNroOrdenReq]]("ConsultarUltNroOrdenReq"),
		xsdcontract.Resp[resp[ultNroOrdenResp]]("ConsultarUltNroOrdenResp"),
		xsdcontract.Req[soloAuth]("ConsultarProvinciasReq"),
		xsdcontract.Resp[resp[listaProvincia[CodigoDescripcion]]]("ConsultarProvinciasResp"),
		xsdcontract.Req[con[porProvincia]]("ConsultarLocalidadesPorProvinciaReq"),
		xsdcontract.Resp[resp[listaLocalidad[CodigoDescripcion]]]("ConsultarLocalidadesPorProvinciaResp"),
		xsdcontract.Req[soloAuth]("ConsultarTiposGranoReq"),
		xsdcontract.Resp[resp[listaGrano[CodigoDescripcion]]]("ConsultarTiposGranoResp"),
		xsdcontract.Req[con[porCUIT]]("ConsultarPlantasReq"),
		xsdcontract.Resp[resp[listaPlanta[PlantaCPE]]]("ConsultarPlantasResp"),
		xsdcontract.Req[con[porCUIT]]("ConsultarPlantasDGReq"),
		xsdcontract.Resp[resp[listaPlanta[PlantaDGCPE]]]("ConsultarPlantasDGResp"),
		xsdcontract.Req[soloAuth]("ConsultarDerivadosGranariosReq"),
		xsdcontract.Resp[resp[listaDerivadoGranario[DerivadoGranarioCPE]]]("ConsultarDerivadosGranariosResp"),
		xsdcontract.Req[con[porCUIT]]("ConsultarLocalidadesProductorReq"),
		xsdcontract.Resp[resp[listaLocalidad[LocalidadProductorCPE]]]("ConsultarLocalidadesProductorResp"),
		xsdcontract.Req[soloAuth]("ConsultarCategoriasSemillasReq"),
		xsdcontract.Resp[resp[listaCategoria[CodigoDescripcion]]]("ConsultarCategoriasSemillasResp"),
		xsdcontract.Req[directoPorGrano]("ConsultarVariedadesSemillasReq"),
		xsdcontract.Resp[resp[listaVariedad[VariedadSemillaCPE]]]("ConsultarVariedadesSemillasResp"),
		xsdcontract.Req[directoRenspaReq]("ConsultarRenspaReq"),
		xsdcontract.Resp[resp[listaRenspa[RenspaCPE]]]("ConsultarRenspaRes"),
		xsdcontract.Req[directoPorCUIT]("ConsultarDomiciliosPorCUITReq"),
		xsdcontract.Resp[resp[listaDomicilio[DomicilioCPE]]]("ConsultarDomiciliosPorCUITResp"),
		xsdcontract.Req[soloAuth]("ConsultarTiposEmbalajeReq"),
		xsdcontract.Resp[resp[listaTipoEmbalaje[TipoEmbalajeCPE]]]("ConsultarTiposEmbalajeResp"),
		xsdcontract.Req[soloAuth]("ConsultarUnidadesMedidaReq"),
		xsdcontract.Resp[resp[listaUnidadMedida[CodigoDescripcion]]]("ConsultarUnidadesMedidaResp"),
	}, "../testdata/wsdl/wscpe.wsdl")
}
