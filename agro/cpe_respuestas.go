package agro

import (
	"github.com/ramiidv/arca-sdks-go/common"
)

// CabeceraCPE es la cabecera de una CPE, como la devuelve ARCA.
type CabeceraCPE struct {
	TipoCartaPorte TipoCPE `xml:"tipoCartaPorte"`
	Sucursal       int     `xml:"sucursal"`
	NroOrden       int     `xml:"nroOrden"`
	// NroCTG es el número de CTG, de 12 dígitos.
	NroCTG                 string    `xml:"nroCTG" arca:"id"`
	FechaEmision           string    `xml:"fechaEmision" arca:"fechaHora"`
	Estado                 EstadoCPE `xml:"estado"`
	FechaInicioEstado      string    `xml:"fechaInicioEstado" arca:"fechaHora"`
	FechaVencimiento       string    `xml:"fechaVencimiento" arca:"fechaHora"`
	Observaciones          string    `xml:"observaciones"`
	AnulacionMotivo        int       `xml:"anulacionMotivo"`
	AnulacionObservaciones string    `xml:"anulacionObservaciones"`
}

// MetadataCPE dice qué servidor respondió y cuándo.
type MetadataCPE struct {
	Servidor  string `xml:"servidor"`
	FechaHora string `xml:"fechaHora" arca:"fechaHora"`
}

// CPEResultado es el resultado de una operación que modifica una CPE.
type CPEResultado struct {
	Cabecera CabeceraCPE `xml:"cabecera"`
	// PDF es la constancia, en base64. Está vacío si ARCA no pudo generarla.
	PDF      string       `xml:"pdf" arca:"base64"`
	Metadata *MetadataCPE `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// RetiroProductorCPERespuesta es el remitente comercial productor de una CPE,
// como lo devuelve ARCA.
type RetiroProductorCPERespuesta struct {
	CUITRemitenteComercialProductor string `xml:"cuitRemitenteComercialProductor" arca:"cuit"`
}

// DestinoCPERespuesta es el destino de una CPE, como lo devuelve ARCA.
type DestinoCPERespuesta struct {
	CUIT                string `xml:"cuit" arca:"cuit"`
	CodProvincia        *int   `xml:"codProvincia"`
	CodLocalidad        int    `xml:"codLocalidad"`
	Planta              int    `xml:"planta"`
	PlantaObservaciones string `xml:"plantaObservaciones"`
	DomicilioDestino    string `xml:"domicilioDestino"`
}

// CPEAutomotorDetalle es una CPE automotor.
type CPEAutomotorDetalle struct {
	Cabecera                   CabeceraCPE                          `xml:"cabecera"`
	Origen                     *OrigenAutomotorCPERespuesta         `xml:"origen"`
	CorrespondeRetiroProductor bool                                 `xml:"correspondeRetiroProductor"`
	RetiroProductor            *RetiroProductorCPERespuesta         `xml:"retiroProductor"`
	Intervinientes             *IntervinientesAutomotorCPERespuesta `xml:"intervinientes"`
	DatosCarga                 *DatosCargaAutomotorCPERespuesta     `xml:"datosCarga"`
	Destino                    *DestinoCPERespuesta                 `xml:"destino"`
	Destinatario               *DestinatarioCPERespuesta            `xml:"destinatario"`
	Transporte                 *TransporteAutomotorCPERespuesta     `xml:"transporte"`
	PDF                        string                               `xml:"pdf" arca:"base64"`
	Metadata                   *MetadataCPE                         `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// OrigenAutomotorCPERespuesta es el origen de una CPE automotor, como lo
// devuelve ARCA.
type OrigenAutomotorCPERespuesta struct {
	CUIT           string                      `xml:"cuit" arca:"cuit"`
	CodProvincia   *int                        `xml:"codProvincia"`
	CodLocalidad   int                         `xml:"codLocalidad"`
	NroRenspa      string                      `xml:"nroRenspa"`
	Domicilio      string                      `xml:"domicilio"`
	Planta         int                         `xml:"planta"`
	PlantaAFIP     string                      `xml:"plantaAFIP"`
	CoordenadasGPS *CoordenadasGPSCPERespuesta `xml:"coordenadasGPS"`
}

// IntervinientesAutomotorCPERespuesta son los intervinientes de una CPE
// automotor, como los devuelve ARCA.
type IntervinientesAutomotorCPERespuesta struct {
	CUITRemitenteComercialVentaPrimaria    string `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit"`
	CUITRemitenteComercialVentaSecundaria  string `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit"`
	CUITRemitenteComercialVentaSecundaria2 string `xml:"cuitRemitenteComercialVentaSecundaria2" arca:"cuit"`
	CUITMercadoATermino                    string `xml:"cuitMercadoATermino" arca:"cuit"`
	CUITCorredorVentaPrimaria              string `xml:"cuitCorredorVentaPrimaria" arca:"cuit"`
	CUITCorredorVentaSecundaria            string `xml:"cuitCorredorVentaSecundaria" arca:"cuit"`
	CUITRepresentanteEntregador            string `xml:"cuitRepresentanteEntregador" arca:"cuit"`
	CUITRepresentanteRecibidor             string `xml:"cuitRepresentanteRecibidor" arca:"cuit"`
}

// DatosCargaAutomotorCPERespuesta es la carga de una CPE automotor, como la
// devuelve ARCA.
type DatosCargaAutomotorCPERespuesta struct {
	CodGrano          int                  `xml:"codGrano"`
	Semilla           *SemillaCPERespuesta `xml:"semilla"`
	PesoBruto         int                  `xml:"pesoBruto"`
	PesoTara          int                  `xml:"pesoTara"`
	Cosecha           int                  `xml:"cosecha"`
	PesoBrutoDescarga int                  `xml:"pesoBrutoDescarga"`
	PesoTaraDescarga  int                  `xml:"pesoTaraDescarga"`
	TipoEmbalaje      int                  `xml:"tipoEmbalaje"`
	OtroEmbalaje      string               `xml:"otroEmbalaje"`
	UnidadMedida      int                  `xml:"unidadMedida"`
	CantidadUnidades  int                  `xml:"cantidadUnidades"`
	KgLitroM3         int                  `xml:"kgLitroM3"`
	Lote              string               `xml:"lote"`
}

// DestinatarioCPERespuesta es el destinatario de una CPE, como lo devuelve
// ARCA.
type DestinatarioCPERespuesta struct {
	CUIT string `xml:"cuit" arca:"cuit"`
}

// TransporteAutomotorCPERespuesta es el transporte de una CPE automotor, como
// lo devuelve ARCA.
type TransporteAutomotorCPERespuesta struct {
	CUITTransportista      string   `xml:"cuitTransportista" arca:"cuit"`
	Dominio                []string `xml:"dominio"`
	FechaHoraPartida       string   `xml:"fechaHoraPartida" arca:"fechaHora"`
	KmRecorrer             int      `xml:"kmRecorrer"`
	CodigoTurno            string   `xml:"codigoTurno"`
	CUITChofer             string   `xml:"cuitChofer" arca:"cuit"`
	TarifaReferencia       float64  `xml:"tarifaReferencia" arca:"dec=2"`
	Tarifa                 float64  `xml:"tarifa" arca:"dec=2"`
	CUITPagadorFlete       string   `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete string   `xml:"cuitIntermediarioFlete" arca:"cuit"`
	MercaderiaFumigada     bool     `xml:"mercaderiaFumigada"`
}

// CoordenadasGPSCPERespuesta es la ubicación del origen de una CPE, como la
// devuelve ARCA.
type CoordenadasGPSCPERespuesta struct {
	Latitud                 string `xml:"latitud"`
	Longitud                string `xml:"longitud"`
	UbicacionGeoreferencial string `xml:"ubicacionGeoreferencial"`
}

// SemillaCPERespuesta es la semilla de una CPE, como la devuelve ARCA.
type SemillaCPERespuesta struct {
	PresentacionInase int `xml:"presentacionInase"`
	CategoriaSemilla  int `xml:"categoriaSemilla"`
	VariedadSemilla   int `xml:"variedadSemilla"`
}

// CPEFerroviariaDetalle es una CPE ferroviaria.
type CPEFerroviariaDetalle struct {
	Cabecera                   CabeceraCPE                            `xml:"cabecera"`
	Origen                     *OrigenFerroviariaCPERespuesta         `xml:"origen"`
	CorrespondeRetiroProductor bool                                   `xml:"correspondeRetiroProductor"`
	RetiroProductor            *RetiroProductorCPERespuesta           `xml:"retiroProductor"`
	Intervinientes             *IntervinientesFerroviariaCPERespuesta `xml:"intervinientes"`
	DatosCarga                 *DatosCargaFerroviariaCPERespuesta     `xml:"datosCarga"`
	Destino                    *DestinoCPERespuesta                   `xml:"destino"`
	Destinatario               *DestinatarioCPERespuesta              `xml:"destinatario"`
	Transporte                 *TransporteFerroviariaCPERespuesta     `xml:"transporte"`
	PDF                        string                                 `xml:"pdf" arca:"base64"`
	Metadata                   *MetadataCPE                           `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// OrigenFerroviariaCPERespuesta es el origen de una CPE ferroviaria, como lo
// devuelve ARCA.
type OrigenFerroviariaCPERespuesta struct {
	CUIT               string `xml:"cuit" arca:"cuit"`
	EsUsuarioIndustria bool   `xml:"esUsuarioIndustria"`
	CodProvincia       *int   `xml:"codProvincia"`
	CodLocalidad       int    `xml:"codLocalidad"`
	Domicilio          string `xml:"domicilio"`
	Planta             int    `xml:"planta"`
	CUITTitularPlanta  string `xml:"cuitTitularPlanta" arca:"cuit"`
}

// IntervinientesFerroviariaCPERespuesta son los intervinientes de una CPE
// ferroviaria, como los devuelve ARCA.
type IntervinientesFerroviariaCPERespuesta struct {
	CUITRemitenteComercial                 string `xml:"cuitRemitenteComercial" arca:"cuit"`
	CUITRemitenteComercialVentaPrimaria    string `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit"`
	CUITRemitenteComercialVentaSecundaria  string `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit"`
	CUITRemitenteComercialVentaSecundaria2 string `xml:"cuitRemitenteComercialVentaSecundaria2" arca:"cuit"`
	CUITMercadoATermino                    string `xml:"cuitMercadoATermino" arca:"cuit"`
	CUITCorredorVentaPrimaria              string `xml:"cuitCorredorVentaPrimaria" arca:"cuit"`
	CUITCorredorVentaSecundaria            string `xml:"cuitCorredorVentaSecundaria" arca:"cuit"`
	CUITRepresentanteEntregador            string `xml:"cuitRepresentanteEntregador" arca:"cuit"`
	CUITRepresentanteRecibidor             string `xml:"cuitRepresentanteRecibidor" arca:"cuit"`
	CUITComisionista                       string `xml:"cuitComisionista" arca:"cuit"`
	CUITCorredor                           string `xml:"cuitCorredor" arca:"cuit"`
}

// DatosCargaFerroviariaCPERespuesta es la carga de una CPE ferroviaria, como la
// devuelve ARCA.
type DatosCargaFerroviariaCPERespuesta struct {
	CodGrano            int    `xml:"codGrano"`
	CodDerivadoGranario int    `xml:"codDerivadoGranario"`
	Cosecha             int    `xml:"cosecha"`
	PesoBruto           int    `xml:"pesoBruto"`
	PesoTara            int    `xml:"pesoTara"`
	PesoBrutoDescarga   int    `xml:"pesoBrutoDescarga"`
	PesoTaraDescarga    int    `xml:"pesoTaraDescarga"`
	TipoEmbalaje        int    `xml:"tipoEmbalaje"`
	OtroEmbalaje        string `xml:"otroEmbalaje"`
	UnidadMedida        int    `xml:"unidadMedida"`
	CantidadUnidades    int    `xml:"cantidadUnidades"`
	KgLitroM3           int    `xml:"kgLitroM3"`
	Lote                string `xml:"lote"`
	FechaLote           string `xml:"fechaLote" arca:"fechaHora"`
}

// TransporteFerroviariaCPERespuesta es el transporte de una CPE ferroviaria,
// como lo devuelve ARCA.
type TransporteFerroviariaCPERespuesta struct {
	CUITTransportista       string             `xml:"cuitTransportista" arca:"cuit"`
	CUITTransportistaTramo2 string             `xml:"cuitTransportistaTramo2" arca:"cuit"`
	NroVagon                int                `xml:"nroVagon"`
	NroPrecinto             []string           `xml:"nroPrecinto"`
	NroOperativo            int64              `xml:"nroOperativo"`
	Ramal                   *RamalCPERespuesta `xml:"ramal"`
	FechaHoraPartidaTren    string             `xml:"fechaHoraPartidaTren" arca:"fechaHora"`
	KmRecorrer              int                `xml:"kmRecorrer"`
	CUITPagadorFlete        string             `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITConductor           string             `xml:"cuitConductor" arca:"cuit"`
	CUITConductorTramo2     string             `xml:"cuitConductorTramo2" arca:"cuit"`
	Tarifa                  float64            `xml:"tarifa" arca:"dec=2"`
	CUITIntermediarioFlete  string             `xml:"cuitIntermediarioFlete" arca:"cuit"`
	MercaderiaFumigada      bool               `xml:"mercaderiaFumigada"`
}

// RamalCPERespuesta es el ramal de una CPE, como lo devuelve ARCA.
type RamalCPERespuesta struct {
	Codigo      int    `xml:"codigo"`
	Descripcion string `xml:"descripcion"`
}

// CPEResumen es el resumen de una CPE.
type CPEResumen struct {
	TipoCartaPorte          TipoCPE   `xml:"tipoCartaPorte"`
	NroCTG                  string    `xml:"nroCTG" arca:"id"`
	FechaPartida            string    `xml:"fechaPartida" arca:"fechaHora"`
	Estado                  EstadoCPE `xml:"estado"`
	FechaUltimaModificacion string    `xml:"fechaUltimaModificacion" arca:"fechaHora"`
}

// OperativoFerroviarioCPE son las CPE de un operativo ferroviario.
type OperativoFerroviarioCPE struct {
	Fecha                   string                    `xml:"fecha" arca:"fechaHora"`
	CUITTransportista       string                    `xml:"cuitTransportista" arca:"cuit"`
	CUITTransportistaTramo2 string                    `xml:"cuitTransportistaTramo2" arca:"cuit"`
	NroOperativo            int64                     `xml:"nroOperativo"`
	CartaPorte              []CPEOperativoFerroviario `xml:"cartaPorte"`
	PDF                     string                    `xml:"pdf" arca:"base64"`
	Metadata                *MetadataCPE              `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// CPEOperativoFerroviario es una CPE de un operativo ferroviario.
type CPEOperativoFerroviario struct {
	NroCTG      string   `xml:"nroCTG" arca:"id"`
	NroVagon    string   `xml:"nroVagon"`
	Grano       int      `xml:"grano"`
	NroPrecinto []string `xml:"nroPrecinto"`
	PesoBruto   int      `xml:"pesoBruto"`
	PesoTara    int      `xml:"pesoTara"`
}

// PlantaCPE es una planta habilitada.
type PlantaCPE struct {
	NroPlanta               int    `xml:"nroPlanta"`
	CodProvincia            *int   `xml:"codProvincia"`
	CodLocalidad            int    `xml:"codLocalidad"`
	Latitud                 string `xml:"latitud"`
	Longitud                string `xml:"longitud"`
	UbicacionGeoreferencial string `xml:"ubicacionGeoreferencial"`
}

// CoordenadaCPE es una coordenada, como la devuelve ARCA.
type CoordenadaCPE struct {
	Grados     string `xml:"grados"`
	Minutos    string `xml:"minutos"`
	Segundos   string `xml:"segundos"`
	Coordenada string `xml:"coordenada"`
}

// LocalidadProductorCPE es una localidad (campo) de un productor.
type LocalidadProductorCPE struct {
	Codigo      string                    `xml:"codigo"`
	Descripcion string                    `xml:"descripcion"`
	Coordenadas []CoordenadasProductorCPE `xml:"coordenadas"`
}

// CoordenadasProductorCPE es la ubicación de un campo de un productor.
type CoordenadasProductorCPE struct {
	Latitud                 *CoordenadaCPE `xml:"latitud"`
	Longitud                *CoordenadaCPE `xml:"longitud"`
	UbicacionGeoreferencial string         `xml:"ubicacionGeoreferencial"`
}

// VariedadSemillaCPE es una variedad de semilla.
type VariedadSemillaCPE struct {
	Codigo      string `xml:"codigo" arca:"req"`
	Descripcion string `xml:"descripcion" arca:"req"`
	Grano       int    `xml:"grano" arca:"req"`
}

// RenspaCPE es un RENSPA de un productor.
type RenspaCPE struct {
	NroRenspa   string `xml:"nroRenspa"`
	Descripcion string `xml:"descripcion"`
}

// DomicilioCPE es un domicilio de una CUIT. Tipo y Orden lo identifican en un
// [DomicilioPUC].
type DomicilioCPE struct {
	Tipo        int    `xml:"tipo"`
	Orden       int    `xml:"orden"`
	Descripcion string `xml:"descripcion"`
}

// CodigoDescripcion es un ítem de una tabla de ARCA.
type CodigoDescripcion struct {
	Codigo      string `xml:"codigo" arca:"req"`
	Descripcion string `xml:"descripcion" arca:"req"`
}

// TipoEmbalajeCPE es un tipo de embalaje.
type TipoEmbalajeCPE struct {
	Codigo      string `xml:"codigo" arca:"req"`
	Descripcion string `xml:"descripcion" arca:"req"`
	// UnidadMedida son las unidades que admite el embalaje.
	UnidadMedida []CodigoDescripcion `xml:"unidadMedida"`
}

// CPEFerroviariaDGDetalle es una CPE ferroviaria de derivados granarios.
type CPEFerroviariaDGDetalle struct {
	Cabecera       CabeceraCPE                            `xml:"cabecera"`
	Origen         *OrigenFerroviariaCPERespuesta         `xml:"origen"`
	Intervinientes *IntervinientesFerroviariaCPERespuesta `xml:"intervinientes"`
	DatosCarga     *DatosCargaFerroviariaCPERespuesta     `xml:"datosCarga"`
	Destino        *DestinoCPERespuesta                   `xml:"destino"`
	Destinatario   *DestinatarioCPERespuesta              `xml:"destinatario"`
	Transporte     *TransporteFerroviariaCPERespuesta     `xml:"transporte"`
	PDF            string                                 `xml:"pdf" arca:"base64"`
	Metadata       *MetadataCPE                           `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// IntervinientesCPEDGRespuesta son los intervinientes de una CPE de derivados
// granarios, como los devuelve ARCA.
type IntervinientesCPEDGRespuesta struct {
	CUITRemitenteComercial string `xml:"cuitRemitenteComercial" arca:"cuit"`
	CUITMercadoATermino    string `xml:"cuitMercadoATermino" arca:"cuit"`
	CUITComisionista       string `xml:"cuitComisionista" arca:"cuit"`
	CUITCorredor           string `xml:"cuitCorredor" arca:"cuit"`
}

// CPEAutomotorDGDetalle es una CPE automotor de derivados granarios.
type CPEAutomotorDGDetalle struct {
	Cabecera       CabeceraCPE                        `xml:"cabecera"`
	Origen         *OrigenAutomotorCPEDGRespuesta     `xml:"origen"`
	Intervinientes *IntervinientesCPEDGRespuesta      `xml:"intervinientes"`
	DatosCarga     *DatosCargaAutomotorCPEDGRespuesta `xml:"datosCarga"`
	Destino        *DestinoCPERespuesta               `xml:"destino"`
	Destinatario   *DestinatarioCPERespuesta          `xml:"destinatario"`
	Transporte     *TransporteAutomotorCPEDGRespuesta `xml:"transporte"`
	PDF            string                             `xml:"pdf" arca:"base64"`
	Metadata       *MetadataCPE                       `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// OrigenAutomotorCPEDGRespuesta es el origen de una CPE automotor de derivados
// granarios, como lo devuelve ARCA.
type OrigenAutomotorCPEDGRespuesta struct {
	EsUsuarioIndustria  bool   `xml:"esUsuarioIndustria"`
	Planta              int    `xml:"planta"`
	PlantaObservaciones string `xml:"plantaObservaciones"`
	CUITTitularPlanta   string `xml:"cuitTitularPlanta" arca:"cuit"`
	DomicilioOrigen     string `xml:"domicilioOrigen"`
	CUITOrigen          string `xml:"cuitOrigen" arca:"cuit"`
}

// DatosCargaAutomotorCPEDGRespuesta es la carga de una CPE automotor de
// derivados granarios, como la devuelve ARCA.
type DatosCargaAutomotorCPEDGRespuesta struct {
	CodGrano            int    `xml:"codGrano"`
	CodDerivadoGranario int    `xml:"codDerivadoGranario"`
	PesoBruto           int    `xml:"pesoBruto"`
	PesoTara            int    `xml:"pesoTara"`
	PesoBrutoDescarga   int    `xml:"pesoBrutoDescarga"`
	PesoTaraDescarga    int    `xml:"pesoTaraDescarga"`
	TipoEmbalaje        int    `xml:"tipoEmbalaje"`
	OtroEmbalaje        string `xml:"otroEmbalaje"`
	UnidadMedida        int    `xml:"unidadMedida"`
	CantidadUnidades    int    `xml:"cantidadUnidades"`
	KgLitroM3           int    `xml:"kgLitroM3"`
	Lote                string `xml:"lote"`
	FechaLote           string `xml:"fechaLote" arca:"fechaHora"`
}

// TransporteAutomotorCPEDGRespuesta es el transporte de una CPE automotor de
// derivados granarios, como lo devuelve ARCA.
type TransporteAutomotorCPEDGRespuesta struct {
	CUITTransportista      string   `xml:"cuitTransportista" arca:"cuit"`
	Dominio                []string `xml:"dominio"`
	FechaHoraPartida       string   `xml:"fechaHoraPartida" arca:"fechaHora"`
	KmRecorrer             int      `xml:"kmRecorrer"`
	CUITChofer             string   `xml:"cuitChofer" arca:"cuit"`
	Tarifa                 float64  `xml:"tarifa" arca:"dec=2"`
	TarifaReferencia       float64  `xml:"tarifaReferencia" arca:"dec=2"`
	CUITPagadorFlete       string   `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete string   `xml:"cuitIntermediarioFlete" arca:"cuit"`
}

// CPEEmisionDestinoDGDetalle es una CPE de derivados granarios emitida en
// destino.
type CPEEmisionDestinoDGDetalle struct {
	Cabecera       CabeceraCPE                          `xml:"cabecera"`
	Origen         *OrigenEmisionDestinoCPEDGRespuesta  `xml:"origen"`
	Intervinientes *IntervinientesCPEDGRespuesta        `xml:"intervinientes"`
	DatosCarga     *DatosCargaAutomotorCPEDGRespuesta   `xml:"datosCarga"`
	Destino        *DestinoEmisionDestinoCPEDGRespuesta `xml:"destino"`
	Destinatario   *DestinatarioCPERespuesta            `xml:"destinatario"`
	Transporte     *TransporteAutomotorCPEDGRespuesta   `xml:"transporte"`
	PDF            string                               `xml:"pdf" arca:"base64"`
	Metadata       *MetadataCPE                         `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// OrigenEmisionDestinoCPEDGRespuesta es el origen de una CPE emitida en
// destino, como lo devuelve ARCA.
type OrigenEmisionDestinoCPEDGRespuesta struct {
	Planta          int    `xml:"planta"`
	DomicilioOrigen string `xml:"domicilioOrigen"`
	CUITOrigen      string `xml:"cuitOrigen" arca:"cuit"`
}

// DestinoEmisionDestinoCPEDGRespuesta es el destino de una CPE emitida en
// destino, como lo devuelve ARCA.
type DestinoEmisionDestinoCPEDGRespuesta struct {
	CUIT              string `xml:"cuit" arca:"cuit"`
	Planta            int    `xml:"planta"`
	DomicilioDestino  string `xml:"domicilioDestino"`
	CUITTitularPlanta string `xml:"cuitTitularPlanta" arca:"cuit"`
}

// CPEDuctosDetalle es una CPE de derivados granarios por ductos.
type CPEDuctosDetalle struct {
	Cabecera       CabeceraCPE                     `xml:"cabecera"`
	Origen         *OrigenDuctosCPEDGRespuesta     `xml:"origen"`
	Intervinientes *IntervinientesCPEDGRespuesta   `xml:"intervinientes"`
	DatosCarga     *DatosCargaDuctosCPEDGRespuesta `xml:"datosCarga"`
	Destino        *DestinoDuctosCPEDGRespuesta    `xml:"destino"`
	Destinatario   *DestinatarioCPERespuesta       `xml:"destinatario"`
	PDF            string                          `xml:"pdf" arca:"base64"`
	Metadata       *MetadataCPE                    `xml:"metadata"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 550,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// OrigenDuctosCPEDGRespuesta es el origen de una CPE de ductos, como lo
// devuelve ARCA.
type OrigenDuctosCPEDGRespuesta struct {
	EsUsuarioIndustria bool   `xml:"esUsuarioIndustria"`
	Planta             int    `xml:"planta"`
	CUITTitularPlanta  string `xml:"cuitTitularPlanta" arca:"cuit"`
	DomicilioOrigen    string `xml:"domicilioOrigen"`
	CUITOrigen         string `xml:"cuitOrigen" arca:"cuit"`
}

// DatosCargaDuctosCPEDGRespuesta es la carga de una CPE de ductos, como la
// devuelve ARCA.
type DatosCargaDuctosCPEDGRespuesta struct {
	CodGrano            int    `xml:"codGrano"`
	CodDerivadoGranario int    `xml:"codDerivadoGranario"`
	Cosecha             int    `xml:"cosecha"`
	PesoBrutoDescarga   int    `xml:"pesoBrutoDescarga"`
	PesoTaraDescarga    int    `xml:"pesoTaraDescarga"`
	TipoEmbalaje        int    `xml:"tipoEmbalaje"`
	OtroEmbalaje        string `xml:"otroEmbalaje"`
	UnidadMedida        int    `xml:"unidadMedida"`
	PesoBruto           int    `xml:"pesoBruto"`
	Lote                string `xml:"lote"`
	FechaLote           string `xml:"fechaLote" arca:"fechaHora"`
}

// DestinoDuctosCPEDGRespuesta es el destino de una CPE de ductos, como lo
// devuelve ARCA.
type DestinoDuctosCPEDGRespuesta struct {
	CUIT                 string `xml:"cuit" arca:"cuit"`
	CodProvincia         *int   `xml:"codProvincia"`
	CodLocalidad         int    `xml:"codLocalidad"`
	Planta               int    `xml:"planta"`
	DomicilioDestino     string `xml:"domicilioDestino"`
	FechaHoraInicioEnvio string `xml:"fechaHoraInicioEnvio" arca:"fechaHora"`
	FechaHoraFinEnvio    string `xml:"fechaHoraFinEnvio" arca:"fechaHora"`
}

// CPEDGPendiente es una CPE de derivados granarios pendiente de aceptación.
type CPEDGPendiente struct {
	TipoCartaPorte  TipoCPE `xml:"tipoCartaPorte"`
	Sucursal        int     `xml:"sucursal"`
	NroOrden        int     `xml:"nroOrden"`
	CUITSolicitante string  `xml:"cuitSolicitante" arca:"cuit"`
	FechaPartida    string  `xml:"fechaPartida" arca:"fechaHora"`
}

// DerivadoGranarioCPE es un derivado granario.
type DerivadoGranarioCPE struct {
	// GranoPadre es el código del grano del que deriva.
	GranoPadre            int    `xml:"granoPadre"`
	GranoPadreDescripcion string `xml:"granoPadreDescripcion"`
	Codigo                int    `xml:"codigo" arca:"req"`
	Descripcion           string `xml:"descripcion" arca:"req"`
}

// PlantaDGCPE es una planta de derivados granarios.
type PlantaDGCPE struct {
	NroPlanta   int    `xml:"nroPlanta"`
	Actividad   int    `xml:"actividad"`
	ConPlantaDG string `xml:"conPlantaDG"`
	SinPlantaDG string `xml:"sinPlantaDG"`
}
