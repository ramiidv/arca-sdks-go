package agro

import "github.com/ramiidv/arca-sdks-go/common"

// CGAutorizarParams son los datos de [LPG.CGAutorizar]. Además de la cabecera
// va un solo bloque, según Cabecera.TipoCertificado:
//
//   - [CertificadoPrimaria]: Primaria.
//   - [CertificadoRetiro] y [CertificadoTransferencia]: RetiroTransferencia.
//   - [CertificadoPreexistente]: Preexistente o, si es de una fusión,
//     PreexistenteFusion.
type CGAutorizarParams struct {
	Cabecera            CabeceraCG             `xml:"cabecera"`
	Primaria            *PrimariaCG            `xml:"primaria" arca:"opt"`
	RetiroTransferencia *RetiroTransferenciaCG `xml:"retiroTransferencia" arca:"opt"`
	Preexistente        *PreexistenteCG        `xml:"preexistente" arca:"opt"`
	PreexistenteFusion  *PreexistenteFusionCG  `xml:"preexistenteFusion" arca:"opt"`
}

// CabeceraCG es la cabecera de una certificación.
type CabeceraCG struct {
	TipoCertificado        TipoCertificado `xml:"tipoCertificado" arca:"values=P|R|T|E"`
	PtoEmision             int             `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden               int64           `xml:"nroOrden" arca:"min=0"`
	NroIngBrutoDepositario int64           `xml:"nroIngBrutoDepositario" arca:"min=0,max=999999999999999"`
	// TitularGrano es "P" (propio) o "T" (de un tercero).
	TitularGrano           string `xml:"titularGrano" arca:"values=P|T"`
	CUITDepositante        string `xml:"cuitDepositante" arca:"cuit,opt"`
	NroIngBrutoDepositante *int64 `xml:"nroIngBrutoDepositante" arca:"min=0,max=999999999999999,opt"`
	CodGrano               int    `xml:"codGrano" arca:"min=0,minEx,max=999"`
	Campania               int    `xml:"campania" arca:"min=203,max=9999"`
	// CUITCorredor es [SinCorredor] si no interviene ninguno.
	CUITCorredor     string `xml:"cuitCorredor" arca:"cuit,values=0,opt"`
	DatosAdicionales string `xml:"datosAdicionales" arca:"maxLen=400,opt"`
}

// PrimariaCG son los datos de una certificación primaria.
type PrimariaCG struct {
	NroActDepositario            int                       `xml:"nroActDepositario" arca:"min=0,minEx,max=999999"`
	CTG                          []CTGPrimariaCG           `xml:"ctg" arca:"opt,minItems=0"`
	CartaPorteFerroviaria        []CartaPorteFerroviariaCG `xml:"cartaPorteFerroviaria" arca:"opt,minItems=0"`
	DescripcionTipoGrano         string                    `xml:"descripcionTipoGrano" arca:"maxLen=20"`
	MontoAlmacenaje              float64                   `xml:"montoAlmacenaje" arca:"dec=2,min=0,max=99999999.99"`
	MontoAcarreo                 float64                   `xml:"montoAcarreo" arca:"dec=2,min=0,max=99999999.99"`
	MontoGastosGenerales         float64                   `xml:"montoGastosGenerales" arca:"dec=2,min=0,max=99999999.99"`
	MontoZarandeo                float64                   `xml:"montoZarandeo" arca:"dec=2,min=0,max=99999999.99"`
	PorcentajeSecadoDe           float64                   `xml:"porcentajeSecadoDe" arca:"dec=2,min=0,max=100"`
	PorcentajeSecadoA            float64                   `xml:"porcentajeSecadoA" arca:"dec=2,min=0,max=100"`
	MontoSecado                  float64                   `xml:"montoSecado" arca:"dec=2,min=0,max=99999999.99"`
	MontoPorCadaPuntoExceso      float64                   `xml:"montoPorCadaPuntoExceso" arca:"dec=2,min=0,max=99999999.99"`
	MontoOtros                   float64                   `xml:"montoOtros" arca:"dec=2,min=0,max=99999999.99"`
	Calidad                      *CalidadCG                `xml:"calidad" arca:"opt"`
	PesoNetoMermaVolatil         float64                   `xml:"pesoNetoMermaVolatil" arca:"dec=2,min=0,max=99999999.99"`
	ServiciosFormaDePago         string                    `xml:"serviciosFormaDePago" arca:"maxLen=20,opt"`
	ServiciosOtros               *float64                  `xml:"serviciosOtros" arca:"dec=2,min=0,max=99999999.99,opt"`
	ServiciosConceptosNoGravados *float64                  `xml:"serviciosConceptosNoGravados" arca:"dec=2,min=0,max=99999999.99,opt"`
	ServiciosPercepcionesIVA     *float64                  `xml:"serviciosPercepcionesIVA" arca:"dec=2,min=0,max=99999999.99,opt"`
	ServiciosOtrasPercepciones   *float64                  `xml:"serviciosOtrasPercepciones" arca:"dec=2,min=0,max=99999999.99,opt"`
}

// RetiroTransferenciaCG son los datos de un certificado de retiro o de
// transferencia.
type RetiroTransferenciaCG struct {
	CertificadoDeposito      CertificadoDepositoCG `xml:"certificadoDeposito"`
	NroActDepositario        int                   `xml:"nroActDepositario" arca:"min=0,minEx,max=999999"`
	CUITReceptor             string                `xml:"cuitReceptor" arca:"cuit,opt"`
	NroCartaPorteAUtilizar   string                `xml:"nroCartaPorteAUtilizar" arca:"noVacio,opt"`
	NroCTG                   string                `xml:"nroCTG" arca:"id,opt"`
	DescripcionCausaJudicial string                `xml:"descripcionCausaJudicial" arca:"maxLen=400,opt"`
}

// PreexistenteCG son los datos de un certificado preexistente.
type PreexistenteCG struct {
	NroPlanta                                   int          `xml:"nroPlanta" arca:"min=0,minEx,max=999999"`
	TipoCertificadoDepositoPreexistente         int          `xml:"tipoCertificadoDepositoPreexistente" arca:"min=0,minEx,max=9"`
	NroCertificadoDepositoPreexistente          int64        `xml:"nroCertificadoDepositoPreexistente" arca:"min=0,minEx,max=999999999999"`
	CACCertificadoDepositoPreexistente          int64        `xml:"cacCertificadoDepositoPreexistente" arca:"min=0,minEx,max=99999999999999"`
	FechaEmisionCertificadoDepositoPreexistente common.Fecha `xml:"fechaEmisionCertificadoDepositoPreexistente" arca:"fecha"`
	PesoNeto                                    float64      `xml:"pesoNeto" arca:"dec=3,min=0,minEx,max=99999999.999"`
}

// PreexistenteFusionCG son los datos de un certificado preexistente de una
// fusión.
type PreexistenteFusionCG struct {
	NroPlanta                                   int          `xml:"nroPlanta" arca:"min=0,minEx,max=999999"`
	NroCertificadoDepositoPreexistente          int64        `xml:"nroCertificadoDepositoPreexistente" arca:"min=0,minEx,max=999999999999"`
	FechaEmisionCertificadoDepositoPreexistente common.Fecha `xml:"fechaEmisionCertificadoDepositoPreexistente" arca:"fecha"`
	PesoNeto                                    float64      `xml:"pesoNeto" arca:"dec=3,min=0,max=99999999.999"`
}

// CTGPrimariaCG es una carta de porte que se certifica, con sus mermas.
type CTGPrimariaCG struct {
	NroCTG                       string  `xml:"nroCTG" arca:"id"`
	NroCartaDePorte              string  `xml:"nroCartaDePorte" arca:"noVacio"`
	PesoNetoConfirmadoDefinitivo float64 `xml:"pesoNetoConfirmadoDefinitivo" arca:"dec=2,min=0,max=99999999.99"`
	PorcentajeSecadoHumedad      float64 `xml:"porcentajeSecadoHumedad" arca:"dec=2,min=0,max=100"`
	ImporteSecado                float64 `xml:"importeSecado" arca:"dec=2,min=0,max=99999999.99"`
	PesoNetoMermaSecado          float64 `xml:"pesoNetoMermaSecado" arca:"dec=2,min=0,max=99999999.99"`
	TarifaSecado                 float64 `xml:"tarifaSecado" arca:"dec=2,min=0,max=99999999.99"`
	ImporteZarandeo              float64 `xml:"importeZarandeo" arca:"dec=2,min=0,max=99999999.99"`
	PesoNetoMermaZarandeo        float64 `xml:"pesoNetoMermaZarandeo" arca:"dec=2,min=0,max=99999999.99"`
	TarifaZarandeo               float64 `xml:"tarifaZarandeo" arca:"dec=2,min=0,max=99999999.99"`
}

// CartaPorteFerroviariaCG es una carta de porte ferroviaria que se certifica,
// con sus mermas.
type CartaPorteFerroviariaCG struct {
	NroCartaPorte                int     `xml:"nroCartaPorte" arca:"min=0,minEx,max=999999999"`
	PesoNetoConfirmadoDefinitivo float64 `xml:"pesoNetoConfirmadoDefinitivo" arca:"dec=2,min=0,max=99999999.99"`
	PorcentajeSecadoHumedad      float64 `xml:"porcentajeSecadoHumedad" arca:"dec=2,min=0,max=100"`
	ImporteSecado                float64 `xml:"importeSecado" arca:"dec=2,min=0,max=99999999.99"`
	PesoNetoMermaSecado          float64 `xml:"pesoNetoMermaSecado" arca:"dec=2,min=0,max=99999999.99"`
	TarifaSecado                 float64 `xml:"tarifaSecado" arca:"dec=2,min=0,max=99999999.99"`
	ImporteZarandeo              float64 `xml:"importeZarandeo" arca:"dec=2,min=0,max=99999999.99"`
	PesoNetoMermaZarandeo        float64 `xml:"pesoNetoMermaZarandeo" arca:"dec=2,min=0,max=99999999.99"`
	TarifaZarandeo               float64 `xml:"tarifaZarandeo" arca:"dec=2,min=0,max=99999999.99"`
}

// CalidadCG es la calidad de una certificación primaria.
type CalidadCG struct {
	AnalisisMuestra int64 `xml:"analisisMuestra" arca:"min=0,minEx,max=9999999999"`
	NroBoletin      int64 `xml:"nroBoletin" arca:"min=0,minEx,max=9999999999"`
	// CodGrado es el grado. Va este dato, ValorFactor o los dos.
	CodGrado Grado `xml:"codGrado" arca:"values=G1|G2|G3|FG|F1|F2|F3,opt"`
	// ValorGrado es obligatorio con los grados FG y F1 a F3, y no va
	// con G1 a G3.
	ValorGrado             float64            `xml:"valorGrado" arca:"dec=2,min=0,minEx,max=1.99,opt"`
	ValorContProteico      float64            `xml:"valorContProteico" arca:"dec=2,min=0,max=999.99"`
	ValorFactor            float64            `xml:"valorFactor" arca:"dec=8,min=0,minEx,max=999.99999999,opt"`
	DetalleMuestraAnalisis []DetalleMuestraCG `xml:"detalleMuestraAnalisis" arca:"opt,minItems=0"`
}

// CertificadoDepositoCG es el certificado de depósito del que se retira o
// transfiere.
type CertificadoDepositoCG struct {
	COECertificadoDeposito string `xml:"coeCertificadoDeposito" arca:"id"`
	PesoNeto               int    `xml:"pesoNeto" arca:"min=0,minEx,max=99999999"`
}

// DetalleMuestraCG es un rubro del análisis de una muestra.
type DetalleMuestraCG struct {
	DescripcionRubro string `xml:"descripcionRubro" arca:"maxLen=400"`
	// TipoRubro es "B" (bonificación) o "R" (rebaja).
	TipoRubro  string  `xml:"tipoRubro" arca:"values=B|R"`
	Porcentaje float64 `xml:"porcentaje" arca:"dec=2,min=0,max=100"`
	Valor      float64 `xml:"valor" arca:"dec=2,min=0,max=999.99"`
}

// CGInformarCalidadParams son los datos de [LPG.CGInformarCalidad].
type CGInformarCalidadParams struct {
	// COE es el de la certificación primaria.
	COE     string    `xml:"coe" arca:"id"`
	Calidad CalidadCG `xml:"calidad"`
}

// CGBuscarCTGParams son los filtros de [LPG.CGBuscarCTG].
type CGBuscarCTGParams struct {
	TipoCertificado TipoCertificado `xml:"tipoCertificado" arca:"values=P|R|T|E"`
	CUITDepositante string          `xml:"cuitDepositante" arca:"cuit"`
	NroPlanta       int             `xml:"nroPlanta" arca:"min=0,minEx,max=999999,opt"`
	CodGrano        int             `xml:"codGrano" arca:"min=0,minEx,max=999"`
	Campania        int             `xml:"campania" arca:"min=203,max=9999"`
	NroCTG          string          `xml:"nroCtg" arca:"id,opt"`
	// TipoCTG es "CTG", "FC" o "CPE".
	TipoCTG                 string       `xml:"tipoCtg" arca:"values=CTG|FC|CPE,opt"`
	NroCartaPorte           string       `xml:"nroCartaPorte" arca:"noVacio,opt"`
	FechaConfirmacionCTGDes common.Fecha `xml:"fechaConfirmacionCtgDes" arca:"fecha,opt"`
	FechaConfirmacionCTGHas common.Fecha `xml:"fechaConfirmacionCtgHas" arca:"fecha,opt"`
}

// CGBuscarCertConSaldoDisponibleParams son los filtros de
// [LPG.CGBuscarCertConSaldoDisponible].
type CGBuscarCertConSaldoDisponibleParams struct {
	CUITDepositante string       `xml:"cuitDepositante" arca:"cuit"`
	CodGrano        int          `xml:"codGrano" arca:"min=0,minEx,max=999"`
	Campania        int          `xml:"campania" arca:"min=203,max=9999"`
	COE             string       `xml:"coe" arca:"id,opt"`
	FechaEmisionDes common.Fecha `xml:"fechaEmisionDes" arca:"fecha,opt"`
	FechaEmisionHas common.Fecha `xml:"fechaEmisionHas" arca:"fecha,opt"`
}
