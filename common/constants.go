package common

// ServiceEndpoints son las URLs de un servicio en cada entorno.
type ServiceEndpoints struct {
	Testing    string
	Production string
}

// URL devuelve la de producción si production es true, o la de homologación.
func (e ServiceEndpoints) URL(production bool) string {
	if production {
		return e.Production
	}
	return e.Testing
}

// DocTipo es el tipo de documento del receptor: los valores de
// FEParamGetTiposDoc (WSFEv1).
//
// Fuente: ARCA, "Tablas del sistema" de Factura Electrónica, tabla
// "Documento identificatorio del comprador"
// (https://www.afip.gob.ar/fe/ayuda/tablas.asp), más el código 31 (manual
// WSFEv1 4.5). No existe el código 15.
type DocTipo int

// Tipos de documento.
const (
	DocTipoCIPoliciaFederal       DocTipo = 0
	DocTipoCIBuenosAires          DocTipo = 1
	DocTipoCICatamarca            DocTipo = 2
	DocTipoCICordoba              DocTipo = 3
	DocTipoCICorrientes           DocTipo = 4
	DocTipoCIEntreRios            DocTipo = 5
	DocTipoCIJujuy                DocTipo = 6
	DocTipoCIMendoza              DocTipo = 7
	DocTipoCILaRioja              DocTipo = 8
	DocTipoCISalta                DocTipo = 9
	DocTipoCISanJuan              DocTipo = 10
	DocTipoCISanLuis              DocTipo = 11
	DocTipoCISantaFe              DocTipo = 12
	DocTipoCISantiagoDelEstero    DocTipo = 13
	DocTipoCITucuman              DocTipo = 14
	DocTipoCIChaco                DocTipo = 16
	DocTipoCIChubut               DocTipo = 17
	DocTipoCIFormosa              DocTipo = 18
	DocTipoCIMisiones             DocTipo = 19
	DocTipoCINeuquen              DocTipo = 20
	DocTipoCILaPampa              DocTipo = 21
	DocTipoCIRioNegro             DocTipo = 22
	DocTipoCISantaCruz            DocTipo = 23
	DocTipoCITierraDelFuego       DocTipo = 24
	DocTipoCertificadoMigracion   DocTipo = 30
	DocTipoFondoComunInversionCNV DocTipo = 31 // solo para entidades financieras (manual WSFEv1 4.5, validaciones 10270-10272)
	DocTipoCUIT                   DocTipo = 80
	DocTipoCUIL                   DocTipo = 86
	DocTipoCDI                    DocTipo = 87
	DocTipoANSESPadron            DocTipo = 88 // "Usado por Anses para Padrón"
	DocTipoLE                     DocTipo = 89
	DocTipoLC                     DocTipo = 90
	DocTipoCIExtranjera           DocTipo = 91
	DocTipoEnTramite              DocTipo = 92
	DocTipoActaNacimiento         DocTipo = 93
	DocTipoPasaporte              DocTipo = 94
	DocTipoCIBsAsRNP              DocTipo = 95
	DocTipoDNI                    DocTipo = 96
	// DocTipoSinIdentificar: la tabla oficial lo describe como "Sin
	// identificar/venta global diaria" y FEParamGetTiposDoc como "Doc. (Otro)".
	DocTipoSinIdentificar DocTipo = 99
	// DocTipoConsumidorFinal es el consumidor final sin identificar: el mismo
	// código 99 que DocTipoSinIdentificar.
	DocTipoConsumidorFinal DocTipo = 99
)

// Provincia es el código de provincia de ARCA (SUPA), el que devuelven los
// servicios de padrón en idProvincia. No existe el código 15.
//
// Fuente: ARCA, "Tablas del sistema" de Factura Electrónica, tabla "Códigos de
// Provincia" (https://www.afip.gob.ar/fe/ayuda/tablas.asp).
type Provincia int

// Provincias.
const (
	ProvinciaCiudadAutonomaDeBuenosAires Provincia = 0
	ProvinciaBuenosAires                 Provincia = 1
	ProvinciaCatamarca                   Provincia = 2
	ProvinciaCordoba                     Provincia = 3
	ProvinciaCorrientes                  Provincia = 4
	ProvinciaEntreRios                   Provincia = 5
	ProvinciaJujuy                       Provincia = 6
	ProvinciaMendoza                     Provincia = 7
	ProvinciaLaRioja                     Provincia = 8
	ProvinciaSalta                       Provincia = 9
	ProvinciaSanJuan                     Provincia = 10
	ProvinciaSanLuis                     Provincia = 11
	ProvinciaSantaFe                     Provincia = 12
	ProvinciaSantiagoDelEstero           Provincia = 13
	ProvinciaTucuman                     Provincia = 14
	ProvinciaChaco                       Provincia = 16
	ProvinciaChubut                      Provincia = 17
	ProvinciaFormosa                     Provincia = 18
	ProvinciaMisiones                    Provincia = 19
	ProvinciaNeuquen                     Provincia = 20
	ProvinciaLaPampa                     Provincia = 21
	ProvinciaRioNegro                    Provincia = 22
	ProvinciaSantaCruz                   Provincia = 23
	ProvinciaTierraDelFuego              Provincia = 24
)

// CondicionIva es la condición frente al IVA: los valores de
// FEParamGetCondicionIvaReceptor (WSFEv1), que van en CondicionIVAReceptorId.
type CondicionIva int

// Condiciones frente al IVA.
const (
	CondicionIvaResponsableInscripto              CondicionIva = 1
	CondicionIvaExento                            CondicionIva = 4
	CondicionIvaConsumidorFinal                   CondicionIva = 5
	CondicionIvaMonotributista                    CondicionIva = 6 // Responsable Monotributo
	CondicionIvaNoCategorizado                    CondicionIva = 7
	CondicionIvaProveedorExterior                 CondicionIva = 8
	CondicionIvaClienteExterior                   CondicionIva = 9
	CondicionIvaIVALiberado                       CondicionIva = 10 // IVA Liberado – Ley N° 19.640
	CondicionIvaMonotributoSocial                 CondicionIva = 13
	CondicionIvaIVANoAlcanzado                    CondicionIva = 15
	CondicionIvaMonotributoIndependientePromovido CondicionIva = 16
)
