package padron

import "github.com/ramiidv/arca-sdks-go/common"

// servicio son los datos de un web service de padrón.
type servicio struct {
	// id es el del ticket de acceso.
	id        string
	namespace string
	endpoints common.ServiceEndpoints
	// campo es el de Config con su URL propia, para los errores.
	campo string
}

// El manual de la constancia de inscripción (v4.1) publica los hosts
// awshomo.arca.gob.ar y aws.arca.gob.ar. Estos son los del WSDL de los cinco
// servicios, y responden igual.
func persona(padron, id string) servicio {
	const ruta = ".afip.gov.ar/sr-padron/webservices/personaService"
	return servicio{
		id:        id,
		namespace: "http://a" + padron + ".soap.ws.server.puc.sr/",
		endpoints: common.ServiceEndpoints{Testing: "https://awshomo" + ruta + "A" + padron, Production: "https://aws" + ruta + "A" + padron},
		campo:     "a" + padron + "Endpoint",
	}
}

var (
	servicioConstancia = persona("5", "ws_sr_constancia_inscripcion")
	servicioA4         = persona("4", "ws_sr_padron_a4")
	servicioA10        = persona("10", "ws_sr_padron_a10")
	servicioA13        = persona("13", "ws_sr_padron_a13")
	servicioA100       = servicio{
		id:        "ws_sr_padron_a100",
		namespace: "http://a100.soap.ws.server.pucParam.sr/",
		endpoints: common.ServiceEndpoints{
			Testing:    "https://awshomo.afip.gov.ar/sr-parametros/webservices/parameterServiceA100",
			Production: "https://aws.afip.gov.ar/sr-parametros/webservices/parameterServiceA100",
		},
		campo: "a100Endpoint",
	}
)

// MaxConstancias es cuántas CUIT admite [Client.Constancias] (manual de la
// constancia v4.1, §3.3).
const MaxConstancias = 250

// Tipos de persona que informa ARCA.
const (
	TipoPersonaFisica   = "FISICA"
	TipoPersonaJuridica = "JURIDICA"
)

// Estados de la clave que documentan los manuales.
const (
	EstadoClaveActivo   = "ACTIVO"
	EstadoClaveInactivo = "INACTIVO"
)

// Tipos de domicilio.
const (
	DomicilioFiscal    = "FISCAL"
	DomicilioLegalReal = "LEGAL/REAL"
	// DomicilioLocales solo lo informa A4.
	DomicilioLocales = "LOCALES Y ESTABLECIMIENTOS"
)

// ImpuestoID es el código de un impuesto en el padrón.
type ImpuestoID int

// Impuestos más comunes.
const (
	ImpuestoGananciasSociedades ImpuestoID = 10
	ImpuestoGananciasPersonas   ImpuestoID = 11
	ImpuestoMonotributo         ImpuestoID = 20
	ImpuestoMonotributoAutonomo ImpuestoID = 21
	ImpuestoIVA                 ImpuestoID = 30
	ImpuestoIVAExento           ImpuestoID = 32 // A4 informa la exención como impuesto 30 en estado EXENTO.
	ImpuestoIVANoInscripto      ImpuestoID = 33 // Categoría eliminada (Ley 25.865).
	ImpuestoIVANoAlcanzado      ImpuestoID = 34
	ImpuestoBienesPersonales    ImpuestoID = 180
	ImpuestoEmpleador           ImpuestoID = 301
	ImpuestoAutonomos           ImpuestoID = 308
)

// Coleccion es el nombre de una tabla de [Client.Parametros].
type Coleccion string

// Tablas del manual de A100 (v2.1, anexo 5.1).
const (
	ColeccionProvincia                   Coleccion = "SUPA.E_PROVINCIA"
	ColeccionTipoDocumento               Coleccion = "SUPA.TIPO_DOCUMENTO"
	ColeccionTipoDomicilio               Coleccion = "SUPA.TIPO_DOMICILIO"
	ColeccionTipoClave                   Coleccion = "SUPA.TIPO_CLAVE_IDENTIFICACION"
	ColeccionTipoEmpresaJuridica         Coleccion = "SUPA.TIPO_EMPRESA_JURIDICA"
	ColeccionTipoEmpresaJuridicaSubgrupo Coleccion = "SUPA.TIPO_EMPRESA_JURI_SUBGRUPO"
	ColeccionTipoRelacion                Coleccion = "SUPA.TIPO_RELACION"
	ColeccionTipoSubtipoRelacion         Coleccion = "SUPA.TIPO_SUBTIPO_RELACION"
	ColeccionTipoComponenteSociedad      Coleccion = "SUPA.TIPO_COMPONENTE_SOCIEDAD"
	ColeccionTipoRelacionComponenteSoc   Coleccion = "SUPA.TIPO_RELACION_COMPONENTE_SOC"
	ColeccionTipoEmail                   Coleccion = "SUPA.TIPO_EMAIL"
	ColeccionTipoTelefono                Coleccion = "SUPA.TIPO_TELEFONO"
	ColeccionTipoResidencia              Coleccion = "SUPA.TIPO_RESIDENCIA"
	ColeccionTipoDatoAdicionalDomicilio  Coleccion = "SUPA.TIPO_DATO_ADICIONAL_DOMICILIO"
	ColeccionOrganismoInformante         Coleccion = "SUPA.E_ORGANISMO_INFORMANTE"
	ColeccionOrganismoControl            Coleccion = "SUPA.E_ORGANISMO_CONTROL"
	ColeccionProvinciaSociedadOrg        Coleccion = "SUPA.A_PROVINCIA_SOCIEDAD_ORG"
	ColeccionSexo                        Coleccion = "E_SEXO"
	ColeccionCalle                       Coleccion = "PUC_PARAM.T_CALLE"
	ColeccionLocalidad                   Coleccion = "PUC_PARAM.T_LOCALIDAD"
	ColeccionAutonomoMonotributo         Coleccion = "SUPA.E_AUTONOMO_MONOTRIBUTO"
	ColeccionRegimen                     Coleccion = "SUPA.E_REGIMEN"
	ColeccionTipoRegimen                 Coleccion = "SUPA.TIPO_REGIMEN"
	ColeccionCaracterizacion             Coleccion = "SUPA.E_CARACTERIZACION"
	ColeccionTipoArchivo                 Coleccion = "SUPA.TIPO_ARCHIVO"
	ColeccionActividadRubro              Coleccion = "SUPA.A_ACTIVIDAD_RUBRO"
	ColeccionRubroActividad              Coleccion = "SUPA.E_RUBRO_ACTIVIDAD"
	// ColeccionActividadOcupacional son las que no incluye el nomenclador F.150.
	ColeccionActividadOcupacional Coleccion = "SUPA.E_ACTIVIDAD_OCUPACIONAL"
)
