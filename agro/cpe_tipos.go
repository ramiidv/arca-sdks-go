package agro

import (
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// CartaPorteID identifica una carta de porte.
type CartaPorteID struct {
	// TipoCPE es el tipo de carta de porte.
	TipoCPE  TipoCPE `xml:"tipoCPE" arca:"min=1,max=999"`
	Sucursal int     `xml:"sucursal" arca:"min=0,max=99999"`
	NroOrden int     `xml:"nroOrden" arca:"min=1,max=99999999"`
}

// DestinoCPE es el destino de una CPE de granos.
type DestinoCPE struct {
	CUIT           string `xml:"cuit" arca:"cuit"`
	EsDestinoCampo bool   `xml:"esDestinoCampo"`
	CodProvincia   int    `xml:"codProvincia"`
	CodLocalidad   int    `xml:"codLocalidad"`
	Planta         int    `xml:"planta" arca:"min=1,max=999999,opt"`
}

// DestinatarioCPE es el destinatario de una CPE.
type DestinatarioCPE struct {
	CUIT string `xml:"cuit" arca:"cuit"`
}

// RetiroProductorCPE es el remitente comercial productor. Va si corresponde el
// retiro del productor.
type RetiroProductorCPE struct {
	CUITRemitenteComercialProductor string `xml:"cuitRemitenteComercialProductor" arca:"cuit"`
}

// IntervinientesCPE son los intervinientes de una CPE de granos.
type IntervinientesCPE struct {
	CUITRemitenteComercialVentaPrimaria    string `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria  string `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria2 string `xml:"cuitRemitenteComercialVentaSecundaria2" arca:"cuit,opt"`
	CUITMercadoATermino                    string `xml:"cuitMercadoATermino" arca:"cuit,opt"`
	CUITCorredorVentaPrimaria              string `xml:"cuitCorredorVentaPrimaria" arca:"cuit,opt"`
	CUITCorredorVentaSecundaria            string `xml:"cuitCorredorVentaSecundaria" arca:"cuit,opt"`
	CUITRepresentanteEntregador            string `xml:"cuitRepresentanteEntregador" arca:"cuit,opt"`
	CUITRepresentanteRecibidor             string `xml:"cuitRepresentanteRecibidor" arca:"cuit,opt"`
}

// CoordenadaGMS es una coordenada en grados, minutos y segundos.
type CoordenadaGMS struct {
	Grados   string `xml:"grados" arca:"noVacio"`
	Minutos  string `xml:"minutos" arca:"noVacio"`
	Segundos string `xml:"segundos" arca:"noVacio"`
}

// OrigenCPEAutomotor es el origen de una CPE automotor: Operador si sale de una
// planta, o Productor si sale de un campo.
type OrigenCPEAutomotor struct {
	Operador  *OrigenOperadorCPE  `xml:"operador" arca:"opt"`
	Productor *OrigenProductorCPE `xml:"productor" arca:"opt"`
}

// OrigenOperadorCPE es el origen en una planta.
type OrigenOperadorCPE struct {
	CodProvincia int `xml:"codProvincia"`
	CodLocalidad int `xml:"codLocalidad"`
	Planta       int `xml:"planta" arca:"min=1,max=999999"`
}

// OrigenProductorCPE es el origen en un campo.
type OrigenProductorCPE struct {
	CodProvincia   int                `xml:"codProvincia"`
	CodLocalidad   int                `xml:"codLocalidad"`
	NroRenspa      string             `xml:"nroRenspa" arca:"pattern='^\\d{2}\\.\\d{3}\\.\\d\\.\\d{5}/\\d{2}$',msg='formato nn.nnn.n.nnnnn/nn (error 2153)',opt"`
	CoordenadasGPS *CoordenadasGPSCPE `xml:"coordenadasGPS" arca:"opt"`
}

// CoordenadasGPSCPE es la ubicación de un campo.
type CoordenadasGPSCPE struct {
	Latitud                 CoordenadaGMS `xml:"latitud"`
	Longitud                CoordenadaGMS `xml:"longitud"`
	UbicacionGeoreferencial string        `xml:"ubicacionGeoreferencial" arca:"noVacio,opt"`
}

// SemillaCPE son los datos de la semilla.
type SemillaCPE struct {
	PresentacionInase int  `xml:"presentacionInase" arca:"min=200000,max=999999"`
	CategoriaSemilla  int  `xml:"categoriaSemilla"`
	VariedadSemilla   *int `xml:"variedadSemilla" arca:"opt"`
}

// TransporteAutomotorModificaCPE son los datos del nuevo viaje de una CPE
// automotor.
type TransporteAutomotorModificaCPE struct {
	FechaHoraPartida time.Time `xml:"fechaHoraPartida"`
	KmRecorrer       int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
	CodigoTurno      string    `xml:"codigoTurno" arca:"minLen=1,maxLen=30,pattern='^[A-Za-z0-9_/-]+( [A-Za-z0-9_/-]+)*$',msg='alfanumérico con -, _, / y espacios intermedios (error 2244)',opt"`
}

// RamalCPE es un ramal ferroviario: 1 Roca, 2 Sarmiento, 3 Mitre, 4 Urquiza, 5
// Belgrano, 6 San Martín y 99 otro.
type RamalCPE struct {
	Codigo      int    `xml:"codigo" arca:"min=1,max=99"`
	Descripcion string `xml:"descripcion" arca:"minLen=1,maxLen=50,opt"`
}

// TransporteFerroviariaModificaCPE son los datos del nuevo viaje de una CPE
// ferroviaria.
type TransporteFerroviariaModificaCPE struct {
	Ramal                RamalCPE  `xml:"ramal"`
	FechaHoraPartidaTren time.Time `xml:"fechaHoraPartidaTren"`
	KmRecorrer           int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
}

// AutorizarCPEAutomotorParams son los datos de [CPE.AutorizarCPEAutomotor].
type AutorizarCPEAutomotorParams struct {
	Cabecera                   CabeceraAutomotorCPE   `xml:"cabecera"`
	Origen                     OrigenCPEAutomotor     `xml:"origen"`
	CorrespondeRetiroProductor bool                   `xml:"correspondeRetiroProductor"`
	EsSolicitanteCampo         bool                   `xml:"esSolicitanteCampo"`
	RetiroProductor            *RetiroProductorCPE    `xml:"retiroProductor" arca:"opt"`
	Intervinientes             *IntervinientesCPE     `xml:"intervinientes" arca:"opt"`
	DatosCarga                 DatosCargaAutomotorCPE `xml:"datosCarga"`
	Destino                    DestinoCPE             `xml:"destino"`
	Destinatario               DestinatarioCPE        `xml:"destinatario"`
	Transporte                 TransporteAutomotorCPE `xml:"transporte"`
	Observaciones              string                 `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// CabeceraAutomotorCPE es la cabecera de una CPE automotor.
type CabeceraAutomotorCPE struct {
	// TipoCP es [TipoCPEAutomotor] o [TipoCPEAutomotorFleteCorto].
	TipoCP          TipoCPE `xml:"tipoCP" arca:"min=1,max=999"`
	CUITSolicitante string  `xml:"cuitSolicitante" arca:"cuit"`
	Sucursal        int     `xml:"sucursal" arca:"min=0,max=99999"`
	NroOrden        int     `xml:"nroOrden" arca:"min=1,max=99999999"`
}

// DatosCargaAutomotorCPE es la carga de una CPE automotor.
type DatosCargaAutomotorCPE struct {
	CodGrano int `xml:"codGrano" arca:"min=0,max=999"`
	// Cosecha son los dos años de la campaña: 2526 es 2025/2026.
	Cosecha   int         `xml:"cosecha" arca:"min=1000,max=9999"`
	Semilla   *SemillaCPE `xml:"semilla" arca:"opt"`
	PesoBruto int         `xml:"pesoBruto" arca:"min=1,max=88000"`
	PesoTara  int         `xml:"pesoTara" arca:"min=1,max=88000"`
}

// TransporteAutomotorCPE es el transporte de una CPE automotor.
type TransporteAutomotorCPE struct {
	CUITTransportista string `xml:"cuitTransportista" arca:"cuit"`
	// Dominio son las patentes, hasta 3.
	Dominio                []string  `xml:"dominio" arca:"minLen=6,maxLen=7,maxItems=3"`
	FechaHoraPartida       time.Time `xml:"fechaHoraPartida"`
	KmRecorrer             int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
	CodigoTurno            string    `xml:"codigoTurno" arca:"minLen=1,maxLen=30,pattern='^[A-Za-z0-9_/-]+( [A-Za-z0-9_/-]+)*$',msg='alfanumérico con -, _, / y espacios intermedios (error 2244)',opt"`
	CUITChofer             string    `xml:"cuitChofer" arca:"cuit"`
	Tarifa                 *float64  `xml:"tarifa" arca:"dec=2,min=0,max=9999999.99,opt"`
	CUITPagadorFlete       string    `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete string    `xml:"cuitIntermediarioFlete" arca:"cuit,opt"`
	MercaderiaFumigada     bool      `xml:"mercaderiaFumigada"`
}

// AutorizarCPEFerroviariaParams son los datos de [CPE.AutorizarCPEFerroviaria].
type AutorizarCPEFerroviariaParams struct {
	Cabecera                   CabeceraFerroviariaCPE   `xml:"cabecera"`
	CorrespondeRetiroProductor bool                     `xml:"correspondeRetiroProductor"`
	RetiroProductor            *RetiroProductorCPE      `xml:"retiroProductor" arca:"opt"`
	Intervinientes             *IntervinientesCPE       `xml:"intervinientes" arca:"opt"`
	DatosCarga                 DatosCargaFerroviariaCPE `xml:"datosCarga"`
	Destino                    DestinoCPE               `xml:"destino"`
	Destinatario               DestinatarioCPE          `xml:"destinatario"`
	Transporte                 TransporteFerroviariaCPE `xml:"transporte"`
	Observaciones              string                   `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// CabeceraFerroviariaCPE es la cabecera de una CPE ferroviaria.
type CabeceraFerroviariaCPE struct {
	Sucursal int `xml:"sucursal" arca:"min=0,max=99999"`
	NroOrden int `xml:"nroOrden" arca:"min=1,max=99999999"`
	Planta   int `xml:"planta" arca:"min=1,max=999999"`
}

// DatosCargaFerroviariaCPE es la carga de una CPE ferroviaria.
type DatosCargaFerroviariaCPE struct {
	CodGrano  int `xml:"codGrano" arca:"min=0,max=999"`
	Cosecha   int `xml:"cosecha" arca:"min=1000,max=9999"`
	PesoBruto int `xml:"pesoBruto" arca:"min=1,max=88000"`
	PesoTara  int `xml:"pesoTara" arca:"min=1,max=88000"`
}

// TransporteFerroviariaCPE es el transporte de una CPE ferroviaria.
type TransporteFerroviariaCPE struct {
	CUITTransportista       string    `xml:"cuitTransportista" arca:"cuit"`
	CUITTransportistaTramo2 string    `xml:"cuitTransportistaTramo2" arca:"cuit,opt"`
	NroVagon                int       `xml:"nroVagon" arca:"min=1,max=99999999"`
	NroPrecinto             []string  `xml:"nroPrecinto" arca:"minLen=1,maxLen=20"`
	NroOperativo            int64     `xml:"nroOperativo" arca:"min=1,max=9999999999"`
	Ramal                   RamalCPE  `xml:"ramal"`
	FechaHoraPartidaTren    time.Time `xml:"fechaHoraPartidaTren"`
	KmRecorrer              int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
	CUITPagadorFlete        string    `xml:"cuitPagadorFlete" arca:"cuit,opt"`
	MercaderiaFumigada      bool      `xml:"mercaderiaFumigada"`
}

// ConsultarCPEParams identifica la CPE que se consulta: CartaPorte o NroCTG.
type ConsultarCPEParams struct {
	CUITSolicitante string        `xml:"cuitSolicitante" arca:"cuit,opt"`
	CartaPorte      *CartaPorteID `xml:"cartaPorte" arca:"opt"`
	NroCTG          string        `xml:"nroCTG" arca:"id,opt"`
}

// EditarCPEAutomotorParams son los datos de [CPE.EditarCPEAutomotor].
//
// ARCA anula las CUIT opcionales que no se informan. Para mantenerlas, pasalas
// o usá PreservarIntervinientes.
type EditarCPEAutomotorParams struct {
	NroCTG                                 string     `xml:"nroCTG" arca:"id"`
	CUITRemitenteComercialVentaPrimaria    string     `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria  string     `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria2 string     `xml:"cuitRemitenteComercialVentaSecundaria2" arca:"cuit,opt"`
	CUITCorredorVentaPrimaria              string     `xml:"cuitCorredorVentaPrimaria" arca:"cuit,opt"`
	CUITCorredorVentaSecundaria            string     `xml:"cuitCorredorVentaSecundaria" arca:"cuit,opt"`
	CUITDestinatario                       string     `xml:"cuitDestinatario" arca:"cuit"`
	CUITChofer                             string     `xml:"cuitChofer" arca:"cuit"`
	CUITTransportista                      string     `xml:"cuitTransportista" arca:"cuit"`
	Destino                                DestinoCPE `xml:"destino"`
	Cosecha                                int        `xml:"cosecha" arca:"min=1000,max=9999,opt"`
	PesoBruto                              int        `xml:"pesoBruto" arca:"min=1,max=88000"`
	CodGrano                               int        `xml:"codGrano" arca:"min=0,max=999"`
	Dominio                                []string   `xml:"dominio" arca:"minLen=6,maxLen=7,opt,minItems=0,maxItems=3"`
	KmRecorrer                             int        `xml:"kmRecorrer" arca:"min=1,max=99999,opt"`
	Tarifa                                 *float64   `xml:"tarifa" arca:"dec=2,min=0,max=9999999.99,opt"`
	Observaciones                          string     `xml:"observaciones" arca:"minLen=1,maxLen=140,opt"`
	// PreservarIntervinientes consulta la CPE y completa con las CUIT vigentes las
	// opcionales que están vacías. Para quitar una, usá [AnularCUIT]. Si la
	// consulta falla, la edición no se envía.
	PreservarIntervinientes bool `xml:"-"`
}

// EditarCPEFerroviariaParams son los datos de [CPE.EditarCPEFerroviaria].
//
// ARCA anula las CUIT opcionales que no se informan. Para mantenerlas, pasalas
// o usá PreservarIntervinientes.
type EditarCPEFerroviariaParams struct {
	NroCTG                                 string      `xml:"nroCTG" arca:"id"`
	CUITDestinatario                       string      `xml:"cuitDestinatario" arca:"cuit,opt"`
	CUITRemitenteComercialVentaPrimaria    string      `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria  string      `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria2 string      `xml:"cuitRemitenteComercialVentaSecundaria2" arca:"cuit,opt"`
	CUITCorredorVentaPrimaria              string      `xml:"cuitCorredorVentaPrimaria" arca:"cuit,opt"`
	CUITCorredorVentaSecundaria            string      `xml:"cuitCorredorVentaSecundaria" arca:"cuit,opt"`
	CUITTransportista                      string      `xml:"cuitTransportista" arca:"cuit,opt"`
	Destino                                *DestinoCPE `xml:"destino" arca:"opt"`
	NroVagon                               int         `xml:"nroVagon" arca:"min=1,max=99999999,opt"`
	PesoBruto                              int         `xml:"pesoBruto" arca:"min=1,max=88000"`
	CodGrano                               int         `xml:"codGrano" arca:"min=0,max=999"`
	// PreservarIntervinientes consulta la CPE y completa con las CUIT vigentes las
	// opcionales que están vacías. Para quitar una, usá [AnularCUIT]. Si la
	// consulta falla, la edición no se envía.
	PreservarIntervinientes bool `xml:"-"`
}

// EditarCPEConfirmadaParams son los datos de [CPE.EditarCPEConfirmadaAutomotor]
// y [CPE.EditarCPEConfirmadaFerroviaria].
//
// ARCA anula las CUIT opcionales que no se informan. Para mantenerlas, pasalas
// o usá PreservarIntervinientes.
type EditarCPEConfirmadaParams struct {
	NroCTG         string                      `xml:"nroCTG" arca:"id"`
	Intervinientes IntervinientesConfirmadaCPE `xml:"intervinientes"`
	// PreservarIntervinientes consulta la CPE y completa con las CUIT vigentes las
	// opcionales que están vacías. Para quitar una, usá [AnularCUIT]. Si la
	// consulta falla, la edición no se envía.
	PreservarIntervinientes bool `xml:"-"`
}

// IntervinientesConfirmadaCPE son los intervinientes que se pueden editar en
// una CPE confirmada.
type IntervinientesConfirmadaCPE struct {
	CUITCorredorVentaPrimaria             string `xml:"cuitCorredorVentaPrimaria" arca:"cuit,opt"`
	CUITCorredorVentaSecundaria           string `xml:"cuitCorredorVentaSecundaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaPrimaria   string `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria string `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit,opt"`
	CUITRemitenteComercialProductor       string `xml:"cuitRemitenteComercialProductor" arca:"cuit,opt"`
}

// AnularCPEParams son los datos de [CPE.AnularCPE].
type AnularCPEParams struct {
	CartaPorte             CartaPorteID `xml:"cartaPorte"`
	AnulacionMotivo        int          `xml:"anulacionMotivo" arca:"min=1,max=3,opt"`
	AnulacionObservaciones string       `xml:"anulacionObservaciones" arca:"minLen=1,maxLen=100,opt"`
}

// RechazoCPEParams son los datos de [CPE.RechazoCPE].
type RechazoCPEParams struct {
	CUITSolicitante      string       `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte           CartaPorteID `xml:"cartaPorte"`
	RechazoMotivo        int          `xml:"rechazoMotivo" arca:"min=1,max=3,opt"`
	RechazoObservaciones string       `xml:"rechazoObservaciones" arca:"minLen=1,maxLen=100,opt"`
}

// SolicitanteCartaPorteParams son los datos de las operaciones que solo piden
// el solicitante y la CPE.
type SolicitanteCartaPorteParams struct {
	CUITSolicitante string       `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte      CartaPorteID `xml:"cartaPorte"`
}

// ConfirmacionDefinitivaCPEAutomotorParams son los datos de
// [CPE.ConfirmacionDefinitivaCPEAutomotor].
type ConfirmacionDefinitivaCPEAutomotorParams struct {
	CUITSolicitante   string                              `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte        CartaPorteID                        `xml:"cartaPorte"`
	Intervinientes    *IntervinientesDescargaAutomotorCPE `xml:"intervinientes" arca:"opt"`
	PesoBrutoDescarga int                                 `xml:"pesoBrutoDescarga" arca:"min=1,max=88000"`
	PesoTaraDescarga  int                                 `xml:"pesoTaraDescarga" arca:"min=1,max=88000"`
}

// IntervinientesDescargaAutomotorCPE son los intervinientes de la descarga de
// una CPE automotor.
type IntervinientesDescargaAutomotorCPE struct {
	CUITRepresentanteRecibidor string `xml:"cuitRepresentanteRecibidor" arca:"cuit,opt"`
}

// ConfirmacionDefinitivaCPEFerroviariaParams son los datos de
// [CPE.ConfirmacionDefinitivaCPEFerroviaria].
type ConfirmacionDefinitivaCPEFerroviariaParams struct {
	CUITSolicitante   string                                `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte        CartaPorteID                          `xml:"cartaPorte"`
	Intervinientes    *IntervinientesDescargaFerroviariaCPE `xml:"intervinientes" arca:"opt"`
	Destinatario      *DestinatarioCPE                      `xml:"destinatario" arca:"opt"`
	PesoBrutoDescarga int                                   `xml:"pesoBrutoDescarga" arca:"min=1,max=88000"`
	PesoTaraDescarga  int                                   `xml:"pesoTaraDescarga" arca:"min=1,max=88000"`
	RamalDescarga     RamalCPE                              `xml:"ramalDescarga"`
}

// IntervinientesDescargaFerroviariaCPE son los intervinientes de la descarga de
// una CPE ferroviaria.
type IntervinientesDescargaFerroviariaCPE struct {
	CUITRemitenteComercialVentaPrimaria    string `xml:"cuitRemitenteComercialVentaPrimaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria  string `xml:"cuitRemitenteComercialVentaSecundaria" arca:"cuit,opt"`
	CUITRemitenteComercialVentaSecundaria2 string `xml:"cuitRemitenteComercialVentaSecundaria2" arca:"cuit,opt"`
	CUITCorredorVentaPrimaria              string `xml:"cuitCorredorVentaPrimaria" arca:"cuit,opt"`
	CUITCorredorVentaSecundaria            string `xml:"cuitCorredorVentaSecundaria" arca:"cuit,opt"`
	CUITRepresentanteRecibidor             string `xml:"cuitRepresentanteRecibidor" arca:"cuit,opt"`
}

// NuevoDestinoDestinatarioCPEAutomotorParams son los datos de
// [CPE.NuevoDestinoDestinatarioCPEAutomotor].
type NuevoDestinoDestinatarioCPEAutomotorParams struct {
	CartaPorte   CartaPorteID                   `xml:"cartaPorte"`
	Destino      DestinoCPE                     `xml:"destino"`
	Destinatario *DestinatarioCPE               `xml:"destinatario" arca:"opt"`
	Transporte   TransporteAutomotorModificaCPE `xml:"transporte"`
}

// NuevoDestinoDestinatarioCPEFerroviariaParams son los datos de
// [CPE.NuevoDestinoDestinatarioCPEFerroviaria].
type NuevoDestinoDestinatarioCPEFerroviariaParams struct {
	CartaPorte   CartaPorteID                     `xml:"cartaPorte"`
	Destino      DestinoCPE                       `xml:"destino"`
	Destinatario *DestinatarioCPE                 `xml:"destinatario" arca:"opt"`
	Transporte   TransporteFerroviariaModificaCPE `xml:"transporte"`
}

// RegresoOrigenCPEAutomotorParams son los datos de
// [CPE.RegresoOrigenCPEAutomotor].
type RegresoOrigenCPEAutomotorParams struct {
	CartaPorte CartaPorteID                   `xml:"cartaPorte"`
	Transporte TransporteAutomotorModificaCPE `xml:"transporte"`
}

// RegresoOrigenCPEFerroviariaParams son los datos de
// [CPE.RegresoOrigenCPEFerroviaria].
type RegresoOrigenCPEFerroviariaParams struct {
	CartaPorte CartaPorteID                     `xml:"cartaPorte"`
	Transporte TransporteFerroviariaModificaCPE `xml:"transporte"`
}

// DesvioCPEAutomotorParams son los datos de [CPE.DesvioCPEAutomotor].
type DesvioCPEAutomotorParams struct {
	CUITSolicitante string                         `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte      CartaPorteID                   `xml:"cartaPorte"`
	Destino         DestinoDesvioAutomotorCPE      `xml:"destino"`
	Transporte      TransporteAutomotorModificaCPE `xml:"transporte"`
}

// DestinoDesvioAutomotorCPE es la planta a la que se desvía una CPE automotor.
type DestinoDesvioAutomotorCPE struct {
	CUIT           string `xml:"cuit" arca:"cuit"`
	CodProvincia   int    `xml:"codProvincia"`
	CodLocalidad   int    `xml:"codLocalidad"`
	Planta         int    `xml:"planta" arca:"min=1,max=999999"`
	EsDestinoCampo bool   `xml:"esDestinoCampo"`
}

// DesvioCPEFerroviariaParams son los datos de [CPE.DesvioCPEFerroviaria].
type DesvioCPEFerroviariaParams struct {
	CUITSolicitante string                           `xml:"cuitSolicitante" arca:"cuit,opt"`
	CartaPorte      CartaPorteID                     `xml:"cartaPorte"`
	Destino         DestinoDesvioFerroviariaCPE      `xml:"destino"`
	Transporte      TransporteFerroviariaModificaCPE `xml:"transporte"`
}

// DestinoDesvioFerroviariaCPE es la planta a la que se desvía una CPE
// ferroviaria.
type DestinoDesvioFerroviariaCPE struct {
	CUIT         string `xml:"cuit" arca:"cuit"`
	CodProvincia int    `xml:"codProvincia"`
	CodLocalidad int    `xml:"codLocalidad"`
	Planta       int    `xml:"planta" arca:"min=1,max=999999"`
}

// InformarContingenciaParams son los datos de [CPE.InformarContingencia].
type InformarContingenciaParams struct {
	CartaPorte   CartaPorteID    `xml:"cartaPorte"`
	Contingencia ContingenciaCPE `xml:"contingencia"`
}

// ContingenciaCPE es el motivo de una contingencia. Concepto depende del tipo
// de CPE:
//
//   - Automotor, automotor de derivados y emitida en destino: A siniestro, B
//     imposibilidad de tránsito por zona desfavorable, C desperfecto mecánico, D
//     accidente, E demora de descarga, F otro.
//   - Ferroviaria, de granos o derivados: A siniestro del vagón, B
//     descarrilamiento, C imposibilidad de tránsito, D desperfecto mecánico, E
//     accidente ferroviario, F demora de descarga, G otro.
//   - Ductos: A siniestro, C desperfecto mecánico, D accidente, E demora de
//     descarga, F otro.
type ContingenciaCPE struct {
	Concepto    string `xml:"concepto" arca:"values=A|B|C|D|E|F|G"`
	Descripcion string `xml:"descripcion" arca:"minLen=1,maxLen=140,opt"`
}

// CerrarContingenciaCPEParams son los datos de [CPE.CerrarContingenciaCPE].
//
// Concepto es A para reactivar la CPE y descargar en destino, B para extender
// el cierre de la contingencia o C para desactivarla definitivamente.
type CerrarContingenciaCPEParams struct {
	CartaPorte            CartaPorteID            `xml:"cartaPorte"`
	Concepto              string                  `xml:"concepto" arca:"values=A|B|C"`
	ReactivacionDestino   *ReactivacionDestinoCPE `xml:"reactivacionDestino" arca:"opt"`
	MotivoDesactivacionCP *MotivoDesactivacionCPE `xml:"motivoDesactivacionCP" arca:"opt"`
}

// ReactivacionDestinoCPE son los datos para reactivar una CPE y descargar en
// destino.
type ReactivacionDestinoCPE struct {
	CUITTransportista string `xml:"cuitTransportista" arca:"cuit,opt"`
	NroOperativo      int64  `xml:"nroOperativo" arca:"min=1,max=9999999999,opt"`
}

// MotivoDesactivacionCPE es el motivo por el que se desactiva una CPE: A
// destrucción del vagón o vehículo, B destrucción de la carga, C otro.
type MotivoDesactivacionCPE struct {
	Concepto    string `xml:"concepto" arca:"values=A|B|C"`
	Descripcion string `xml:"descripcion" arca:"minLen=1,maxLen=140,opt"`
}

// ConsultarCPEPorDestinoParams son los datos de [CPE.ConsultarCPEPorDestino].
type ConsultarCPEPorDestinoParams struct {
	Planta            int          `xml:"planta" arca:"min=1,max=999999"`
	FechaPartidaDesde common.Fecha `xml:"fechaPartidaDesde" arca:"fecha"`
	FechaPartidaHasta common.Fecha `xml:"fechaPartidaHasta" arca:"fecha"`
	TipoCartaPorte    TipoCPE      `xml:"tipoCartaPorte" arca:"min=1,opt"`
}

// ConsultarCPEPendientesParams son los datos de
// [CPE.ConsultarCPEPPendientesDeResolucion].
type ConsultarCPEPendientesParams struct {
	// Perfil es "S" para las CPE en las que sos solicitante o "D" para las que
	// tienen destino en tu CUIT.
	Perfil string `xml:"perfil" arca:"values=S|D"`
	Planta int    `xml:"planta" arca:"min=1,max=999999,opt"`
}
