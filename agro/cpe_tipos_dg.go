package agro

import (
	"time"
)

// DomicilioPUC identifica un domicilio (ver [CPE.ConsultarDomiciliosPorCUIT]).
type DomicilioPUC struct {
	// Tipo es 1 (fiscal) o 3 (locales y establecimientos).
	Tipo  int `xml:"tipo" arca:"values=1|3"`
	Orden int `xml:"orden"`
}

// OrigenCPEDG es el origen de una CPE automotor de derivados granarios.
type OrigenCPEDG struct {
	EsUsuarioIndustria bool `xml:"esUsuarioIndustria"`
	Planta             int  `xml:"planta" arca:"min=1,max=999999,opt"`
	// CUITTitularPlanta va solo si EsUsuarioIndustria es true.
	CUITTitularPlanta string       `xml:"cuitTitularPlanta" arca:"cuit,opt"`
	DomicilioOrigen   DomicilioPUC `xml:"domicilioOrigen"`
}

// OrigenEmisionDestinoDG es el origen de una CPE emitida en destino.
type OrigenEmisionDestinoDG struct {
	CUITOrigen      string       `xml:"cuitOrigen" arca:"cuit"`
	Planta          int          `xml:"planta" arca:"min=1,max=999999"`
	DomicilioOrigen DomicilioPUC `xml:"domicilioOrigen"`
}

// DestinoCPEDG es el destino de una CPE automotor de derivados granarios.
type DestinoCPEDG struct {
	CUIT             string       `xml:"cuit" arca:"cuit"`
	Planta           int          `xml:"planta" arca:"min=1,max=999999,opt"`
	DomicilioDestino DomicilioPUC `xml:"domicilioDestino"`
}

// DestinoPlantaCPEDG es el destino de una CPE de derivados granarios que exige
// la planta: ferroviaria o emitida en destino.
type DestinoPlantaCPEDG struct {
	CUIT             string       `xml:"cuit" arca:"cuit"`
	Planta           int          `xml:"planta" arca:"min=1,max=999999"`
	DomicilioDestino DomicilioPUC `xml:"domicilioDestino"`
}

// IntervinientesCPEDG son los intervinientes de una CPE de derivados granarios
// automotor, emitida en destino o de ductos.
type IntervinientesCPEDG struct {
	CUITRemitenteComercial string `xml:"cuitRemitenteComercial" arca:"cuit,opt"`
	CUITMercadoATermino    string `xml:"cuitMercadoATermino" arca:"cuit,opt"`
	CUITComisionista       string `xml:"cuitComisionista" arca:"cuit,opt"`
	CUITCorredor           string `xml:"cuitCorredor" arca:"cuit,opt"`
}

// IntervinientesFerroviariaCPEDG son los intervinientes de una CPE ferroviaria
// de derivados granarios.
type IntervinientesFerroviariaCPEDG struct {
	CUITRemitenteComercial string `xml:"cuitRemitenteComercial" arca:"cuit,opt"`
	CUITComisionista       string `xml:"cuitComisionista" arca:"cuit,opt"`
	CUITCorredor           string `xml:"cuitCorredor" arca:"cuit,opt"`
	CUITMercadoATermino    string `xml:"cuitMercadoATermino" arca:"cuit,opt"`
}

// IntervinientesConfirmadaCPEDG son los intervinientes que se pueden editar en
// una CPE de derivados granarios confirmada.
type IntervinientesConfirmadaCPEDG struct {
	CUITRemitenteComercial string `xml:"cuitRemitenteComercial" arca:"cuit,opt"`
	CUITComisionista       string `xml:"cuitComisionista" arca:"cuit,opt"`
	CUITCorredor           string `xml:"cuitCorredor" arca:"cuit,opt"`
}

// DatosCargaCPEDG es la carga de una CPE de derivados granarios automotor o
// emitida en destino.
type DatosCargaCPEDG struct {
	CodGrano int `xml:"codGrano" arca:"min=0,max=999"`
	// CodDerivadoGranario es el código del derivado (ver
	// [CPE.ConsultarDerivadosGranarios]).
	CodDerivadoGranario int `xml:"codDerivadoGranario" arca:"min=0,max=999"`
	PesoBruto           int `xml:"pesoBruto" arca:"min=1,max=88000"`
	PesoTara            int `xml:"pesoTara" arca:"min=1,max=88000"`
	// TipoEmbalaje es el tipo de embalaje (ver [CPE.ConsultarTiposEmbalaje]). 1
	// es a granel.
	TipoEmbalaje int `xml:"tipoEmbalaje" arca:"min=1,max=99"`
	// OtroEmbalaje va solo si el tipo de embalaje es "otro".
	OtroEmbalaje string `xml:"otroEmbalaje" arca:"noVacio,opt"`
	// UnidadMedida es la unidad de medida (ver [CPE.ConsultarTiposEmbalaje]).
	UnidadMedida int `xml:"unidadMedida" arca:"min=1,max=9"`
	// CantidadUnidades y KgLitroM3 no van si el embalaje es a granel.
	CantidadUnidades int    `xml:"cantidadUnidades" arca:"min=1,max=99999,opt"`
	KgLitroM3        int    `xml:"kgLitroM3" arca:"min=1,max=99999,opt"`
	Lote             string `xml:"lote" arca:"minLen=1,maxLen=15,opt"`
	// FechaLote va solo si se informa Lote.
	FechaLote time.Time `xml:"fechaLote" arca:"opt"`
}

// TransporteAutomotorCPEDG es el transporte de una CPE automotor de derivados
// granarios.
type TransporteAutomotorCPEDG struct {
	CUITTransportista string `xml:"cuitTransportista" arca:"cuit"`
	// Dominio son las patentes, hasta 3.
	Dominio                []string  `xml:"dominio" arca:"minLen=6,maxLen=7,maxItems=3"`
	FechaHoraPartida       time.Time `xml:"fechaHoraPartida"`
	KmRecorrer             int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
	CUITChofer             string    `xml:"cuitChofer" arca:"cuit"`
	Tarifa                 *float64  `xml:"tarifa" arca:"dec=2,min=0,max=9999999.99,opt"`
	CUITPagadorFlete       string    `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete string    `xml:"cuitIntermediarioFlete" arca:"cuit,opt"`
}

// TransporteAutomotorModificaCPEDG son los datos del nuevo viaje de una CPE
// automotor de derivados granarios.
type TransporteAutomotorModificaCPEDG struct {
	FechaHoraPartida time.Time `xml:"fechaHoraPartida"`
	KmRecorrer       int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
}

// AutorizarCPEAutomotorDGParams son los datos de [CPE.AutorizarCPEAutomotorDG].
type AutorizarCPEAutomotorDGParams struct {
	Cabecera       CabeceraAutomotorCPEDG   `xml:"cabecera"`
	Origen         OrigenCPEDG              `xml:"origen"`
	Intervinientes *IntervinientesCPEDG     `xml:"intervinientes" arca:"opt"`
	DatosCarga     DatosCargaCPEDG          `xml:"datosCarga"`
	Destino        DestinoCPEDG             `xml:"destino"`
	Destinatario   DestinatarioCPE          `xml:"destinatario"`
	Transporte     TransporteAutomotorCPEDG `xml:"transporte"`
	Observaciones  string                   `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// CabeceraAutomotorCPEDG es la cabecera de una CPE de derivados granarios
// automotor o emitida en destino.
type CabeceraAutomotorCPEDG struct {
	TipoCP   TipoCPE `xml:"tipoCP" arca:"min=1,max=999"`
	Sucursal int     `xml:"sucursal" arca:"min=0,max=99999"`
	NroOrden int     `xml:"nroOrden" arca:"min=1,max=99999999"`
}

// AutorizarCPEEmisionDestinoDGParams son los datos de
// [CPE.AutorizarCPEEmisionDestinoDG].
type AutorizarCPEEmisionDestinoDGParams struct {
	Cabecera       CabeceraAutomotorCPEDG   `xml:"cabecera"`
	Origen         OrigenEmisionDestinoDG   `xml:"origen"`
	Intervinientes *IntervinientesCPEDG     `xml:"intervinientes" arca:"opt"`
	DatosCarga     DatosCargaCPEDG          `xml:"datosCarga"`
	Destino        DestinoPlantaCPEDG       `xml:"destino"`
	Destinatario   DestinatarioCPE          `xml:"destinatario"`
	Transporte     TransporteAutomotorCPEDG `xml:"transporte"`
	Observaciones  string                   `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// AutorizarCPEFerroviariaDGParams son los datos de
// [CPE.AutorizarCPEFerroviariaDG].
type AutorizarCPEFerroviariaDGParams struct {
	Cabecera       CabeceraFerroviariaCPEDG        `xml:"cabecera"`
	Origen         OrigenPlantaCPEDG               `xml:"origen"`
	Intervinientes *IntervinientesFerroviariaCPEDG `xml:"intervinientes" arca:"opt"`
	DatosCarga     DatosCargaFerroviariaCPEDG      `xml:"datosCarga"`
	Destino        DestinoPlantaCPEDG              `xml:"destino"`
	Destinatario   DestinatarioCPE                 `xml:"destinatario"`
	Transporte     TransporteFerroviariaCPEDG      `xml:"transporte"`
	Observaciones  string                          `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// CabeceraFerroviariaCPEDG es la cabecera de una CPE ferroviaria de derivados
// granarios.
type CabeceraFerroviariaCPEDG struct {
	Sucursal int `xml:"sucursal" arca:"min=0,max=99999"`
	NroOrden int `xml:"nroOrden" arca:"min=1,max=99999999"`
}

// OrigenPlantaCPEDG es el origen de una CPE ferroviaria de derivados granarios.
type OrigenPlantaCPEDG struct {
	EsUsuarioIndustria bool         `xml:"esUsuarioIndustria"`
	Planta             int          `xml:"planta" arca:"min=1,max=999999"`
	CUITTitularPlanta  string       `xml:"cuitTitularPlanta" arca:"cuit,opt"`
	DomicilioOrigen    DomicilioPUC `xml:"domicilioOrigen"`
}

// DatosCargaFerroviariaCPEDG es la carga de una CPE ferroviaria de derivados
// granarios.
type DatosCargaFerroviariaCPEDG struct {
	CodGrano            int       `xml:"codGrano" arca:"min=0,max=999"`
	CodDerivadoGranario int       `xml:"codDerivadoGranario" arca:"min=0,max=999"`
	PesoBruto           int       `xml:"pesoBruto" arca:"min=1,max=88000"`
	PesoTara            int       `xml:"pesoTara" arca:"min=1,max=88000"`
	TipoEmbalaje        int       `xml:"tipoEmbalaje" arca:"min=1,max=99"`
	OtroEmbalaje        string    `xml:"otroEmbalaje" arca:"minLen=1,maxLen=140,opt"`
	UnidadMedida        int       `xml:"unidadMedida" arca:"min=1,max=9"`
	CantidadUnidades    int       `xml:"cantidadUnidades" arca:"min=1,max=99999,opt"`
	KgLitroM3           int       `xml:"kgLitroM3" arca:"min=1,max=99999,opt"`
	Lote                string    `xml:"lote" arca:"minLen=1,maxLen=15,opt"`
	FechaLote           time.Time `xml:"fechaLote" arca:"opt"`
}

// TransporteFerroviariaCPEDG es el transporte de una CPE ferroviaria de
// derivados granarios.
type TransporteFerroviariaCPEDG struct {
	CUITTransportista       string    `xml:"cuitTransportista" arca:"cuit"`
	CUITTransportistaTramo2 string    `xml:"cuitTransportistaTramo2" arca:"cuit,opt"`
	NroVagon                int       `xml:"nroVagon" arca:"min=1,max=99999999"`
	NroPrecinto             []string  `xml:"nroPrecinto" arca:"minLen=1,maxLen=20,maxItems=10"`
	NroOperativo            int64     `xml:"nroOperativo" arca:"min=1,max=9999999999"`
	Ramal                   RamalCPE  `xml:"ramal"`
	FechaHoraPartidaTren    time.Time `xml:"fechaHoraPartidaTren"`
	KmRecorrer              int       `xml:"kmRecorrer" arca:"min=1,max=99999"`
	CUITConductor           string    `xml:"cuitConductor" arca:"cuit,opt"`
	CUITConductorTramo2     string    `xml:"cuitConductorTramo2" arca:"cuit,opt"`
	Tarifa                  *float64  `xml:"tarifa" arca:"dec=2,min=0,max=9999999.99,opt"`
	CUITPagadorFlete        string    `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete  string    `xml:"cuitIntermediarioFlete" arca:"cuit,opt"`
}

// ConsultarCPEDGParams identifica la CPE de derivados granarios que se
// consulta: CartaPorte o NroCTG.
type ConsultarCPEDGParams struct {
	CartaPorte        *CartaPorteID `xml:"cartaPorte" arca:"opt"`
	CUITSolicitante   string        `xml:"cuitSolicitante" arca:"cuit,opt"`
	CUITTitularPlanta string        `xml:"cuitTitularPlanta" arca:"cuit,opt"`
	NroCTG            string        `xml:"nroCTG" arca:"id,opt"`
}

// ConsultarCPEDuctosParams identifica la CPE de ductos que se consulta:
// CartaPorte o NroCTG.
type ConsultarCPEDuctosParams struct {
	CartaPorte      *CartaPorteID `xml:"cartaPorte" arca:"opt"`
	CUITSolicitante string        `xml:"cuitSolicitante" arca:"cuit,opt"`
	NroCTG          string        `xml:"nroCTG" arca:"id,opt"`
}

// EditarCPEDGAutomotorParams son los datos de [CPE.EditarCPEDGAutomotor].
type EditarCPEDGAutomotorParams struct {
	NroCTG                 string               `xml:"nroCTG" arca:"id"`
	CUITTransportista      string               `xml:"cuitTransportista" arca:"cuit,opt"`
	CUITChofer             string               `xml:"cuitChofer" arca:"cuit,opt"`
	CodGrano               *int                 `xml:"codGrano" arca:"min=0,max=999,opt"`
	CodDerivadoGranario    *int                 `xml:"codDerivadoGranario" arca:"min=0,max=999,opt"`
	UnidadMedida           int                  `xml:"unidadMedida" arca:"min=1,max=9,opt"`
	TipoEmbalaje           int                  `xml:"tipoEmbalaje" arca:"min=1,max=99,opt"`
	OtroEmbalaje           string               `xml:"otroEmbalaje" arca:"noVacio,opt"`
	CantidadUnidades       int                  `xml:"cantidadUnidades" arca:"min=1,max=99999,opt"`
	KgLitroM3              int                  `xml:"kgLitroM3" arca:"min=1,max=99999,opt"`
	Intervinientes         *IntervinientesCPEDG `xml:"intervinientes" arca:"opt"`
	Destino                *DestinoCPEDG        `xml:"destino" arca:"opt"`
	CUITDestinatario       string               `xml:"cuitDestinatario" arca:"cuit,opt"`
	Tarifa                 *float64             `xml:"tarifa" arca:"dec=2,min=0,max=9999999.99,opt"`
	CUITPagadorFlete       string               `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete string               `xml:"cuitIntermediarioFlete" arca:"cuit,opt"`
	KmRecorrer             int                  `xml:"kmRecorrer" arca:"min=1,max=99999"`
	PesoBruto              int                  `xml:"pesoBruto" arca:"min=1,max=88000,opt"`
	// Dominio son las patentes, hasta 3.
	Dominio       []string `xml:"dominio" arca:"minLen=6,maxLen=7,opt,minItems=0,maxItems=3"`
	Observaciones string   `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// EditarCPEDGFerroviariaParams son los datos de [CPE.EditarCPEDGFerroviaria].
type EditarCPEDGFerroviariaParams struct {
	NroCTG                  string `xml:"nroCTG" arca:"id"`
	CUITTransportista       string `xml:"cuitTransportista" arca:"cuit,opt"`
	CUITConductor           string `xml:"cuitConductor" arca:"cuit,opt"`
	CUITTransportistaTramo2 string `xml:"cuitTransportistaTramo2" arca:"cuit,opt"`
	CUITConductorTramo2     string `xml:"cuitConductorTramo2" arca:"cuit,opt"`
	NroVagon                int    `xml:"nroVagon" arca:"min=1,max=99999999,opt"`
	// NroPrecinto son los precintos, de 1 a 10.
	NroPrecinto            []string                        `xml:"nroPrecinto" arca:"minLen=1,maxLen=20,maxItems=10"`
	NroOperativo           int64                           `xml:"nroOperativo" arca:"min=1,max=9999999999"`
	Ramal                  RamalCPE                        `xml:"ramal"`
	CodGrano               *int                            `xml:"codGrano" arca:"min=0,max=999,opt"`
	CodDerivadoGranario    *int                            `xml:"codDerivadoGranario" arca:"min=0,max=999,opt"`
	UnidadMedida           int                             `xml:"unidadMedida" arca:"min=1,max=9,opt"`
	TipoEmbalaje           int                             `xml:"tipoEmbalaje" arca:"min=1,max=99,opt"`
	OtroEmbalaje           string                          `xml:"otroEmbalaje" arca:"noVacio,opt"`
	CantidadUnidades       int                             `xml:"cantidadUnidades" arca:"min=1,max=99999,opt"`
	KgLitroM3              int                             `xml:"kgLitroM3" arca:"min=1,max=99999,opt"`
	Intervinientes         *IntervinientesFerroviariaCPEDG `xml:"intervinientes" arca:"opt"`
	CUITDestinatario       string                          `xml:"cuitDestinatario" arca:"cuit,opt"`
	Destino                *DestinoPlantaCPEDG             `xml:"destino" arca:"opt"`
	Tarifa                 *float64                        `xml:"tarifa" arca:"dec=2,min=0,max=9999999.99,opt"`
	CUITPagadorFlete       string                          `xml:"cuitPagadorFlete" arca:"cuit"`
	CUITIntermediarioFlete string                          `xml:"cuitIntermediarioFlete" arca:"cuit,opt"`
	KmRecorrer             int                             `xml:"kmRecorrer" arca:"min=1,max=99999"`
	PesoBruto              int                             `xml:"pesoBruto" arca:"min=1,max=88000,opt"`
	Observaciones          string                          `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// EditarCPEDGDuctosParams son los datos de [CPE.EditarCPEDGDuctos].
type EditarCPEDGDuctosParams struct {
	NroCTG              string               `xml:"nroCTG" arca:"id"`
	CodGrano            *int                 `xml:"codGrano" arca:"min=0,max=999,opt"`
	CodDerivadoGranario *int                 `xml:"codDerivadoGranario" arca:"min=0,max=999,opt"`
	UnidadMedida        int                  `xml:"unidadMedida" arca:"min=1,max=9,opt"`
	TipoEmbalaje        int                  `xml:"tipoEmbalaje" arca:"min=1,max=99,opt"`
	Intervinientes      *IntervinientesCPEDG `xml:"intervinientes" arca:"opt"`
	CUITDestinatario    string               `xml:"cuitDestinatario" arca:"cuit,opt"`
	Observaciones       string               `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// EditarCPEDGConfirmadaParams son los datos de
// [CPE.EditarCPEDGConfirmadaAutomotor], [CPE.EditarCPEDGConfirmadaFerroviaria]
// y [CPE.EditarCPEConfirmadaDuctos].
type EditarCPEDGConfirmadaParams struct {
	NroCTG         string                         `xml:"nroCTG" arca:"id"`
	Intervinientes *IntervinientesConfirmadaCPEDG `xml:"intervinientes" arca:"opt"`
	Observaciones  string                         `xml:"observaciones" arca:"maxLen=2000,opt"`
}

// ConfirmacionDefinitivaCPEAutomotorDGParams son los datos de
// [CPE.ConfirmacionDefinitivaCPEAutomotorDG].
type ConfirmacionDefinitivaCPEAutomotorDGParams struct {
	CUITSolicitante   string       `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte        CartaPorteID `xml:"cartaPorte"`
	PesoBrutoDescarga int          `xml:"pesoBrutoDescarga" arca:"min=1,max=88000"`
	PesoTaraDescarga  int          `xml:"pesoTaraDescarga" arca:"min=1,max=88000"`
}

// ConfirmacionDefinitivaCPEFerroviariaDGParams son los datos de
// [CPE.ConfirmacionDefinitivaCPEFerroviariaDG].
type ConfirmacionDefinitivaCPEFerroviariaDGParams struct {
	CUITSolicitante   string       `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte        CartaPorteID `xml:"cartaPorte"`
	PesoBrutoDescarga int          `xml:"pesoBrutoDescarga" arca:"min=1,max=88000"`
	PesoTaraDescarga  int          `xml:"pesoTaraDescarga" arca:"min=1,max=88000"`
	RamalDescarga     RamalCPE     `xml:"ramalDescarga"`
}

// ConfirmacionDefinitivaCPEDuctosDGParams son los datos de
// [CPE.ConfirmacionDefinitivaCPEDuctosDG].
type ConfirmacionDefinitivaCPEDuctosDGParams struct {
	CUITSolicitante string       `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte      CartaPorteID `xml:"cartaPorte"`
	// PesoBrutoDescarga va en kilogramos.
	PesoBrutoDescarga int `xml:"pesoBrutoDescarga" arca:"min=1,max=9999999"`
}

// DesvioCPEAutomotorDGParams son los datos de [CPE.DesvioCPEAutomotorDG].
type DesvioCPEAutomotorDGParams struct {
	CUITSolicitante string                           `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte      CartaPorteID                     `xml:"cartaPorte"`
	Destino         DestinoCPEDG                     `xml:"destino"`
	Transporte      TransporteAutomotorModificaCPEDG `xml:"transporte"`
}

// DesvioCPEFerroviariaDGParams son los datos de [CPE.DesvioCPEFerroviariaDG].
type DesvioCPEFerroviariaDGParams struct {
	CUITSolicitante string                           `xml:"cuitSolicitante" arca:"cuit"`
	CartaPorte      CartaPorteID                     `xml:"cartaPorte"`
	Destino         DestinoPlantaCPEDG               `xml:"destino"`
	Transporte      TransporteFerroviariaModificaCPE `xml:"transporte"`
}

// NuevoDestinoDestinatarioCPEAutomotorDGParams son los datos de
// [CPE.NuevoDestinoDestinatarioCPEAutomotorDG].
type NuevoDestinoDestinatarioCPEAutomotorDGParams struct {
	CartaPorte   CartaPorteID                     `xml:"cartaPorte"`
	Destino      DestinoCPEDG                     `xml:"destino"`
	Destinatario *DestinatarioCPE                 `xml:"destinatario" arca:"opt"`
	Transporte   TransporteAutomotorModificaCPEDG `xml:"transporte"`
}

// NuevoDestinoDestinatarioCPEFerroviariaDGParams son los datos de
// [CPE.NuevoDestinoDestinatarioCPEFerroviariaDG].
type NuevoDestinoDestinatarioCPEFerroviariaDGParams struct {
	CartaPorte   CartaPorteID                     `xml:"cartaPorte"`
	Destino      DestinoPlantaCPEDG               `xml:"destino"`
	Destinatario *DestinatarioCPE                 `xml:"destinatario" arca:"opt"`
	Transporte   TransporteFerroviariaModificaCPE `xml:"transporte"`
}

// RegresoOrigenCPEAutomotorDGParams son los datos de
// [CPE.RegresoOrigenCPEAutomotorDG].
type RegresoOrigenCPEAutomotorDGParams struct {
	CartaPorte       CartaPorteID                     `xml:"cartaPorte"`
	Transporte       TransporteAutomotorModificaCPEDG `xml:"transporte"`
	Planta           int                              `xml:"planta" arca:"min=1,max=999999,opt"`
	DomicilioDestino *DomicilioPUC                    `xml:"domicilioDestino" arca:"opt"`
	CUITDestinatario string                           `xml:"cuitDestinatario" arca:"cuit,opt"`
}

// RegresoOrigenCPEFerroviariaDGParams son los datos de
// [CPE.RegresoOrigenCPEFerroviariaDG].
type RegresoOrigenCPEFerroviariaDGParams struct {
	CartaPorte       CartaPorteID                     `xml:"cartaPorte"`
	Transporte       TransporteFerroviariaModificaCPE `xml:"transporte"`
	Planta           int                              `xml:"planta" arca:"min=1,max=999999,opt"`
	DomicilioDestino *DomicilioPUC                    `xml:"domicilioDestino" arca:"opt"`
	CUITDestinatario string                           `xml:"cuitDestinatario" arca:"cuit"`
}

// SolicitanteDestinoCartaPorteParams son los datos de las operaciones sobre una
// CPE emitida en destino que solo piden el solicitante, el destino y la CPE.
type SolicitanteDestinoCartaPorteParams struct {
	CUITSolicitante string       `xml:"cuitSolicitante" arca:"cuit"`
	CUITDestino     string       `xml:"cuitDestino" arca:"cuit"`
	CartaPorte      CartaPorteID `xml:"cartaPorte"`
}

// AnularCPEEmisionDestinoDGParams son los datos de
// [CPE.AnularCPEEmisionDestinoDG].
type AnularCPEEmisionDestinoDGParams struct {
	CartaPorte             CartaPorteID `xml:"cartaPorte"`
	CUITDestino            string       `xml:"cuitDestino" arca:"cuit"`
	AnulacionMotivo        int          `xml:"anulacionMotivo" arca:"min=1,max=3,opt"`
	AnulacionObservaciones string       `xml:"anulacionObservaciones" arca:"minLen=1,maxLen=100,opt"`
}

// InformarContingenciaEmisionDestinoDGParams son los datos de
// [CPE.InformarContingenciaEmisionDestinoDG].
type InformarContingenciaEmisionDestinoDGParams struct {
	CartaPorte   CartaPorteID    `xml:"cartaPorte"`
	CUITDestino  string          `xml:"cuitDestino" arca:"cuit"`
	Contingencia ContingenciaCPE `xml:"contingencia"`
}

// CerrarContingenciaCPEEmisionDestinoDGParams son los datos de
// [CPE.CerrarContingenciaCPEEmisionDestinoDG].
//
// Concepto es A para reactivar la CPE y descargar en destino, B para extender
// el cierre de la contingencia o C para desactivarla definitivamente.
type CerrarContingenciaCPEEmisionDestinoDGParams struct {
	CartaPorte            CartaPorteID            `xml:"cartaPorte"`
	CUITDestino           string                  `xml:"cuitDestino" arca:"cuit"`
	Concepto              string                  `xml:"concepto" arca:"values=A|B|C"`
	ReactivacionDestino   *ReactivacionDestinoCPE `xml:"reactivacionDestino" arca:"opt"`
	MotivoDesactivacionCP *MotivoDesactivacionCPE `xml:"motivoDesactivacionCP" arca:"opt"`
}

// NuevoDestinoDestinatarioCPEEmisionDestinoDGParams son los datos de
// [CPE.NuevoDestinoDestinatarioCPEEmisionDestinoDG].
type NuevoDestinoDestinatarioCPEEmisionDestinoDGParams struct {
	CartaPorte   CartaPorteID                     `xml:"cartaPorte"`
	CUITDestino  string                           `xml:"cuitDestino" arca:"cuit"`
	Destino      DestinoCPEDG                     `xml:"destino"`
	Destinatario *DestinatarioCPE                 `xml:"destinatario" arca:"opt"`
	Transporte   TransporteAutomotorModificaCPEDG `xml:"transporte"`
}

// RegresoOrigenCPEEmisionDestinoDGParams son los datos de
// [CPE.RegresoOrigenCPEEmisionDestinoDG].
type RegresoOrigenCPEEmisionDestinoDGParams struct {
	CartaPorte  CartaPorteID                     `xml:"cartaPorte"`
	CUITDestino string                           `xml:"cuitDestino" arca:"cuit"`
	Transporte  TransporteAutomotorModificaCPEDG `xml:"transporte"`
	Planta      int                              `xml:"planta" arca:"min=1,max=999999,opt"`
}
