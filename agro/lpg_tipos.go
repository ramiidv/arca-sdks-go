package agro

import "github.com/ramiidv/arca-sdks-go/common"

// LiquidacionAutorizarParams son los datos de [LPG.LiquidacionAutorizar].
type LiquidacionAutorizarParams struct {
	Liquidacion  LiquidacionLPG  `xml:"liquidacion"`
	Deducciones  []DeduccionLPG  `xml:"deducciones>deduccion" arca:"opt"`
	Retenciones  []RetencionLPG  `xml:"retenciones>retencion" arca:"opt"`
	Percepciones []PercepcionLPG `xml:"percepciones>percepcion" arca:"opt"`
}

// LiquidacionLPG es una liquidación primaria.
type LiquidacionLPG struct {
	PtoEmision           int    `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden             int64  `xml:"nroOrden" arca:"min=0"`
	NumeroContrato       int64  `xml:"numeroContrato" arca:"min=0,minEx,max=999999999999999,opt"`
	CUITComprador        string `xml:"cuitComprador" arca:"cuit"`
	NroActComprador      int    `xml:"nroActComprador" arca:"min=0,minEx,max=999999"`
	NroIngBrutoComprador int64  `xml:"nroIngBrutoComprador" arca:"min=0,max=999999999999999"`
	// CodTipoOperacion es el tipo de operación (ver
	// [LPG.TipoOperacionXActividadConsultar]). 1 es compraventa.
	CodTipoOperacion    string `xml:"codTipoOperacion" arca:"maxLen=2,noVacio"`
	EsLiquidacionPropia SiNo   `xml:"esLiquidacionPropia" arca:"values=S|N,opt"`
	EsCanje             string `xml:"esCanje" arca:"values=P|T|N,opt"`
	CodPuerto           int    `xml:"codPuerto" arca:"min=0,minEx,max=9999"`
	DesPuertoLocalidad  string `xml:"desPuertoLocalidad" arca:"maxLen=240,noVacio,opt"`
	CodGrano            int    `xml:"codGrano" arca:"min=0,minEx,max=999"`
	// PesoNetoSinCertificado y los datos de la procedencia sin certificado van solo
	// si no hay Certificados.
	PesoNetoSinCertificado                int    `xml:"pesoNetoSinCertificado" arca:"min=0,minEx,max=99999999,opt"`
	CodLocalidadProcedenciaSinCertificado int    `xml:"codLocalidadProcedenciaSinCertificado" arca:"min=0,minEx,max=999999,opt"`
	CodProvProcedenciaSinCertificado      *int   `xml:"codProvProcedenciaSinCertificado" arca:"min=0,max=99,opt"`
	CUITVendedor                          string `xml:"cuitVendedor" arca:"cuit"`
	NroIngBrutoVendedor                   int64  `xml:"nroIngBrutoVendedor" arca:"min=0,max=999999999999999"`
	ActuaCorredor                         SiNo   `xml:"actuaCorredor" arca:"values=S|N,opt"`
	LiquidaCorredor                       SiNo   `xml:"liquidaCorredor" arca:"values=S|N"`
	CUITCorredor                          string `xml:"cuitCorredor" arca:"cuit,opt"`
	// ComisionCorredor es un porcentaje.
	ComisionCorredor     *float64     `xml:"comisionCorredor" arca:"dec=2,min=0,max=99.99,opt"`
	NroIngBrutoCorredor  *int64       `xml:"nroIngBrutoCorredor" arca:"min=0,max=999999999999999,opt"`
	FechaPrecioOperacion common.Fecha `xml:"fechaPrecioOperacion" arca:"fecha"`
	PrecioRefTn          float64      `xml:"precioRefTn" arca:"dec=3,min=0,max=999999999.999"`
	CodGradoRef          Grado        `xml:"codGradoRef" arca:"values=G1|G2|G3|FG|F1|F2|F3,opt"`
	// CodGradoEnt es el grado entregado. Va este dato, FactorEnt o los dos.
	CodGradoEnt Grado `xml:"codGradoEnt" arca:"values=G1|G2|G3|FG|F1|F2|F3,opt"`
	// ValGradoEnt va solo con CodGradoEnt (ver
	// [LPG.CodigoGradoEntregadoXTipoGranoConsultar]).
	ValGradoEnt      float64  `xml:"valGradoEnt" arca:"dec=8,min=0,minEx,max=1.99999999,opt"`
	FactorEnt        float64  `xml:"factorEnt" arca:"dec=8,min=0,minEx,max=999.99999999,opt"`
	PrecioFleteTn    float64  `xml:"precioFleteTn" arca:"dec=2,min=0,max=9999999.99"`
	ContProteico     *float64 `xml:"contProteico" arca:"dec=3,min=0,max=999.999,opt"`
	AlicIVAOperacion *float64 `xml:"alicIvaOperacion" arca:"dec=4,min=0,max=100,opt"`
	// CampaniaPPal son los dos años de la campaña: 2526 es 2025/2026.
	CampaniaPPal            int                      `xml:"campaniaPPal" arca:"min=203,max=9999"`
	CodLocalidadProcedencia int                      `xml:"codLocalidadProcedencia" arca:"min=0,minEx,max=999999"`
	CodProvProcedencia      int                      `xml:"codProvProcedencia" arca:"min=0,max=99"`
	DatosAdicionales        string                   `xml:"datosAdicionales" arca:"maxLen=400,opt"`
	Certificados            []CertificadoDepositoLPG `xml:"certificados>certificado" arca:"opt"`
	Opcionales              []OpcionalLPG            `xml:"opcionales>opcional" arca:"opt"`
}

// DeduccionLPG es una deducción. Los conceptos los devuelve
// [LPG.TipoDeduccionConsultar].
type DeduccionLPG struct {
	CodigoConcepto     string   `xml:"codigoConcepto" arca:"maxLen=2,noVacio"`
	DetalleAclaratorio string   `xml:"detalleAclaratorio" arca:"maxLen=50,opt"`
	DiasAlmacenaje     *int     `xml:"diasAlmacenaje" arca:"min=0,max=9999,opt"`
	PrecioPKGdiario    *float64 `xml:"precioPKGdiario" arca:"dec=8,min=0,max=999999.99999999,opt"`
	ComisionGastosAdm  *float64 `xml:"comisionGastosAdm" arca:"dec=2,min=0,max=99.99,opt"`
	BaseCalculo        *float64 `xml:"baseCalculo" arca:"dec=8,min=0,opt"`
	AlicuotaIVA        float64  `xml:"alicuotaIva" arca:"dec=4,min=0,max=100"`
}

// RetencionLPG es una retención. Los conceptos los devuelve
// [LPG.TipoRetencionConsultar].
type RetencionLPG struct {
	CodigoConcepto              string       `xml:"codigoConcepto" arca:"maxLen=2,noVacio"`
	DetalleAclaratorio          string       `xml:"detalleAclaratorio" arca:"maxLen=50,opt"`
	BaseCalculo                 *float64     `xml:"baseCalculo" arca:"dec=11,min=0,opt"`
	Alicuota                    float64      `xml:"alicuota" arca:"dec=4,min=0,max=100"`
	NroCertificadoRetencion     *int64       `xml:"nroCertificadoRetencion" arca:"min=0,max=99999999999999,opt"`
	FechaCertificadoRetencion   common.Fecha `xml:"fechaCertificadoRetencion" arca:"fecha,opt"`
	ImporteCertificadoRetencion *float64     `xml:"importeCertificadoRetencion" arca:"dec=2,min=0,max=99999999999999999.99,opt"`
}

// PercepcionLPG es una percepción.
type PercepcionLPG struct {
	Descripcion  string  `xml:"descripcion" arca:"maxLen=50"`
	ImporteFinal float64 `xml:"importeFinal" arca:"dec=2,min=0,max=99999999999999999.99"`
}

// CertificadoDepositoLPG es un certificado de depósito que se liquida.
type CertificadoDepositoLPG struct {
	// TipoCertificadoDeposito es [CertificadoElectronico].
	TipoCertificadoDeposito  string       `xml:"tipoCertificadoDeposito" arca:"values=332"`
	NroCertificadoDeposito   int64        `xml:"nroCertificadoDeposito" arca:"min=100000000,minEx,max=999999999999"`
	PesoNeto                 int          `xml:"pesoNeto" arca:"min=0,minEx,max=99999999"`
	PesoNetoTotalCertificado int          `xml:"pesoNetoTotalCertificado" arca:"min=0,minEx,max=99999999,opt"`
	CodLocalidadProcedencia  int          `xml:"codLocalidadProcedencia" arca:"min=0,minEx,max=999999"`
	CodProvProcedencia       int          `xml:"codProvProcedencia" arca:"min=0,max=99"`
	Campania                 int          `xml:"campania" arca:"min=203,max=9999"`
	FechaCierre              common.Fecha `xml:"fechaCierre" arca:"fecha"`
}

// OpcionalLPG es un dato opcional.
type OpcionalLPG struct {
	Codigo      string `xml:"codigo" arca:"noVacio"`
	Descripcion string `xml:"descripcion" arca:"noVacio"`
}

// AjusteUnificadoParams son los datos de [LPG.LiquidacionAjustarUnificado]: va
// AjusteCredito, AjusteDebito o los dos.
type AjusteUnificadoParams struct {
	AjusteBase    AjusteBaseUnificadoLPG  `xml:"ajusteBase"`
	AjusteCredito *AjusteCreditoDebitoLPG `xml:"ajusteCredito" arca:"opt"`
	AjusteDebito  *AjusteCreditoDebitoLPG `xml:"ajusteDebito" arca:"opt"`
}

// AjusteBaseUnificadoLPG identifica un ajuste y la liquidación que ajusta.
type AjusteBaseUnificadoLPG struct {
	PtoEmision int   `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden   int64 `xml:"nroOrden" arca:"min=0"`
	// COEAjustado es el COE de la liquidación que se ajusta.
	COEAjustado  string                   `xml:"coeAjustado" arca:"id"`
	Certificados []CertificadoDepositoLPG `xml:"certificados>certificado" arca:"opt"`
	CodLocalidad int                      `xml:"codLocalidad" arca:"min=0,minEx,max=999999"`
	CodProv      int                      `xml:"codProv" arca:"min=0,max=99"`
	Fusion       *FusionLPG               `xml:"fusion" arca:"opt"`
}

// AjusteCreditoDebitoLPG es la parte a crédito o a débito de un ajuste
// unificado.
type AjusteCreditoDebitoLPG struct {
	Certificados              []CertificadoAjustadoLPG `xml:"certificados>certificado" arca:"opt"`
	DiferenciaPesoNeto        int                      `xml:"diferenciaPesoNeto" arca:"min=0,max=99999998"`
	DiferenciaPrecioOperacion float64                  `xml:"diferenciaPrecioOperacion" arca:"dec=3,min=0,max=999999999.999"`
	CodGrado                  Grado                    `xml:"codGrado" arca:"values=G1|G2|G3|FG|F1|F2|F3,opt"`
	ValGrado                  float64                  `xml:"valGrado" arca:"dec=8,min=0,minEx,max=1.99999999,opt"`
	Factor                    float64                  `xml:"factor" arca:"dec=8,min=0,minEx,max=999.99999999,opt"`
	DiferenciaPrecioFleteTn   float64                  `xml:"diferenciaPrecioFleteTn" arca:"dec=2,min=0,max=9999999.99"`
	DatosAdicionales          string                   `xml:"datosAdicionales" arca:"maxLen=400,opt"`
	Opcionales                []OpcionalLPG            `xml:"opcionales>opcional" arca:"opt"`
	ConceptoImporteIVA0       string                   `xml:"conceptoImporteIva0" arca:"maxLen=200,opt"`
	ImporteAjustarIVA0        *float64                 `xml:"importeAjustarIva0" arca:"dec=2,min=0,max=999999999999.98,opt"`
	ConceptoImporteIVA105     string                   `xml:"conceptoImporteIva105" arca:"maxLen=200,opt"`
	ImporteAjustarIVA105      *float64                 `xml:"importeAjustarIva105" arca:"dec=2,min=0,max=999999999999.98,opt"`
	ConceptoImporteIVA21      string                   `xml:"conceptoImporteIva21" arca:"maxLen=200,opt"`
	ImporteAjustarIVA21       *float64                 `xml:"importeAjustarIva21" arca:"dec=2,min=0,max=999999999999.98,opt"`
	Deducciones               []DeduccionLPG           `xml:"deducciones>deduccion" arca:"opt"`
	Retenciones               []RetencionLPG           `xml:"retenciones>retencion" arca:"opt"`
}

// FusionLPG son los datos de la CUIT anterior a una fusión.
type FusionLPG struct {
	NroIngBrutos int64 `xml:"nroIngBrutos" arca:"min=0,max=999999999999999"`
	NroActividad int   `xml:"nroActividad" arca:"min=0,minEx,max=999999"`
}

// CertificadoAjustadoLPG es el ajuste de un certificado.
type CertificadoAjustadoLPG struct {
	COE          string `xml:"coe" arca:"id"`
	PesoAjustado int    `xml:"pesoAjustado" arca:"min=0,minEx,max=99999999"`
}

// AjusteContratoParams son los datos de [LPG.LiquidacionAjustarContrato]: va
// AjusteCredito, AjusteDebito o los dos.
type AjusteContratoParams struct {
	AjusteBase    AjusteBaseContratoLPG `xml:"ajusteBase"`
	AjusteCredito *AjustePorImporteLPG  `xml:"ajusteCredito" arca:"opt"`
	AjusteDebito  *AjustePorImporteLPG  `xml:"ajusteDebito" arca:"opt"`
}

// AjusteBaseContratoLPG identifica un ajuste y el contrato que ajusta.
type AjusteBaseContratoLPG struct {
	PtoEmision         int                      `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden           int64                    `xml:"nroOrden" arca:"min=0"`
	NroContrato        int64                    `xml:"nroContrato" arca:"min=0,minEx,max=999999999999999"`
	Certificados       []CertificadoDepositoLPG `xml:"certificados>certificado" arca:"opt"`
	Actividad          int                      `xml:"actividad" arca:"min=0,minEx,max=999999"`
	CodGrano           int                      `xml:"codGrano" arca:"min=0,minEx,max=999"`
	CUITVendedor       string                   `xml:"cuitVendedor" arca:"cuit"`
	CUITCorredor       string                   `xml:"cuitCorredor" arca:"cuit,opt"`
	CUITComprador      string                   `xml:"cuitComprador" arca:"cuit"`
	PrecioRefTn        float64                  `xml:"precioRefTn" arca:"dec=3,min=0,max=999999999.999"`
	CodGradoEnt        Grado                    `xml:"codGradoEnt" arca:"values=G1|G2|G3|FG|F1|F2|F3"`
	ValGradoEnt        float64                  `xml:"valGradoEnt" arca:"dec=8,min=0,minEx,max=1.99999999"`
	PrecioFleteTn      float64                  `xml:"precioFleteTn" arca:"dec=2,min=0,max=9999999.99"`
	CodPuerto          int                      `xml:"codPuerto" arca:"min=0,minEx,max=9999"`
	DesPuertoLocalidad string                   `xml:"desPuertoLocalidad" arca:"maxLen=240,noVacio,opt"`
	CodLocalidad       int                      `xml:"codLocalidad" arca:"min=0,minEx,max=999999"`
	CodProv            int                      `xml:"codProv" arca:"min=0,max=99"`
}

// AjustePorImporteLPG es la parte a crédito o a débito de un ajuste por
// contrato.
type AjustePorImporteLPG struct {
	DatosAdicionales      string         `xml:"datosAdicionales" arca:"maxLen=400,opt"`
	Opcionales            []OpcionalLPG  `xml:"opcionales>opcional" arca:"opt"`
	ConceptoImporteIVA0   string         `xml:"conceptoImporteIva0" arca:"maxLen=200,opt"`
	ImporteAjustarIVA0    *float64       `xml:"importeAjustarIva0" arca:"dec=2,min=0,max=999999999999.98,opt"`
	ConceptoImporteIVA105 string         `xml:"conceptoImporteIva105" arca:"maxLen=200,opt"`
	ImporteAjustarIVA105  *float64       `xml:"importeAjustarIva105" arca:"dec=2,min=0,max=999999999999.98,opt"`
	ConceptoImporteIVA21  string         `xml:"conceptoImporteIva21" arca:"maxLen=200,opt"`
	ImporteAjustarIVA21   *float64       `xml:"importeAjustarIva21" arca:"dec=2,min=0,max=999999999999.98,opt"`
	Deducciones           []DeduccionLPG `xml:"deducciones>deduccion" arca:"opt"`
	Retenciones           []RetencionLPG `xml:"retenciones>retencion" arca:"opt"`
}

// AutorizarAnticipoParams son los datos de [LPG.LPGAutorizarAnticipo].
type AutorizarAnticipoParams struct {
	Anticipo AnticipoLPG `xml:"anticipo"`
}

// AnticipoLPG es un anticipo, con sus retenciones y deducciones.
type AnticipoLPG struct {
	Liquidacion LiquidacionAnticipoLPG `xml:"liquidacion"`
	Retenciones []RetencionLPG         `xml:"retenciones>retencion" arca:"opt"`
	Deducciones []DeduccionLPG         `xml:"deducciones>deduccion" arca:"opt"`
}

// LiquidacionAnticipoLPG es la liquidación de un anticipo.
type LiquidacionAnticipoLPG struct {
	PtoEmision             int          `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden               int64        `xml:"nroOrden" arca:"min=0"`
	CUITComprador          string       `xml:"cuitComprador" arca:"cuit"`
	NroActComprador        int          `xml:"nroActComprador" arca:"min=0,minEx,max=999999"`
	NroIngBrutoComprador   int64        `xml:"nroIngBrutoComprador" arca:"min=0,max=999999999999999"`
	CodTipoOperacion       string       `xml:"codTipoOperacion" arca:"maxLen=2,noVacio"`
	NroContrato            int64        `xml:"nroContrato" arca:"min=0,minEx,max=999999999999999,opt"`
	CodPuerto              int          `xml:"codPuerto" arca:"min=0,minEx,max=9999"`
	DescPuertoLocalidad    string       `xml:"descPuertoLocalidad" arca:"maxLen=240,noVacio,opt"`
	CodGrano               int          `xml:"codGrano" arca:"min=0,minEx,max=999"`
	PesoNetoSinCertificado int          `xml:"pesoNetoSinCertificado" arca:"min=0,minEx,max=99999999"`
	CUITVendedor           string       `xml:"cuitVendedor" arca:"cuit"`
	NroIngBrutoVendedor    int64        `xml:"nroIngBrutoVendedor" arca:"min=0,max=999999999999999"`
	ActuaCorredor          SiNo         `xml:"actuaCorredor" arca:"values=S|N,opt"`
	LiquidaCorredor        SiNo         `xml:"liquidaCorredor" arca:"values=S|N"`
	CUITCorredor           string       `xml:"cuitCorredor" arca:"cuit,opt"`
	ComisionCorredor       *float64     `xml:"comisionCorredor" arca:"dec=2,min=0,max=99.99,opt"`
	NroIngBrutoCorredor    *int64       `xml:"nroIngBrutoCorredor" arca:"min=0,max=999999999999999,opt"`
	FechaPrecioOperacion   common.Fecha `xml:"fechaPrecioOperacion" arca:"fecha"`
	PrecioRefTn            float64      `xml:"precioRefTn" arca:"dec=3,min=0,max=999999999.999"`
	AlicIVAOperacion       *float64     `xml:"alicIvaOperacion" arca:"dec=4,min=0,max=100,opt"`
	// CampaniaPpal son los dos años de la campaña: 2526 es 2025/2026.
	CampaniaPpal       int           `xml:"campaniaPpal" arca:"min=203,max=9999"`
	CodLocProcedencia  int           `xml:"codLocProcedencia" arca:"min=0,minEx,max=999999"`
	CodProvProcedencia int           `xml:"codProvProcedencia" arca:"min=0,max=99"`
	DatosAdicionales   string        `xml:"datosAdicionales" arca:"maxLen=400,opt"`
	Opcionales         []OpcionalLPG `xml:"opcionales>opcional" arca:"opt"`
}

// CancelarAnticipoParams son los datos de [LPG.LPGCancelarAnticipo].
type CancelarAnticipoParams struct {
	// COE es el del anticipo.
	COE string `xml:"coe" arca:"id"`
	// PtoEmision y NroOrden son los de la liquidación nueva.
	PtoEmision int   `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden   int64 `xml:"nroOrden" arca:"min=0"`
	// PDF pide la constancia.
	PDF bool `xml:"pdf" arca:"siNo"`
}

// AnulacionContraDocumentoParams son los datos de
// [LPG.LPGAnularContraDocumento] y [LPG.LSGAnularContraDocumento].
type AnulacionContraDocumentoParams struct {
	AnulacionBase AnulacionBaseLPG `xml:"anulacionBase"`
}

// AnulacionBaseLPG identifica un contradocumento y la liquidación que anula.
type AnulacionBaseLPG struct {
	// PuntoEmision y NroOrden son los del contradocumento.
	PuntoEmision int   `xml:"puntoEmision" arca:"min=1,max=9999"`
	NroOrden     int64 `xml:"nroOrden" arca:"min=0"`
	// COEAnular es el COE de la liquidación que se anula.
	COEAnular string `xml:"coeAnular" arca:"id"`
}

// LiquidacionPorContratoParams son los datos de
// [LPG.LiquidacionPorContratoConsultar] y [LPG.LSGConsultarXContrato].
type LiquidacionPorContratoParams struct {
	NroContrato   int64  `xml:"nroContrato" arca:"min=0,minEx,max=999999999999999"`
	CUITComprador string `xml:"cuitComprador" arca:"cuit"`
	CUITVendedor  string `xml:"cuitVendedor" arca:"cuit"`
	CUITCorredor  string `xml:"cuitCorredor" arca:"cuit,opt"`
	CodGrano      int    `xml:"codGrano" arca:"min=0,minEx,max=999"`
}

// AsociarAContratoParams son los datos de [LPG.AsociarLiquidacionAContrato] y
// [LPG.LSGAsociarAContrato].
type AsociarAContratoParams struct {
	COE           string `xml:"coe" arca:"id"`
	NroContrato   int64  `xml:"nroContrato" arca:"min=0,minEx,max=999999999999999"`
	CUITComprador string `xml:"cuitComprador" arca:"cuit"`
	CUITVendedor  string `xml:"cuitVendedor" arca:"cuit"`
	CUITCorredor  string `xml:"cuitCorredor" arca:"cuit,opt"`
	CodGrano      int    `xml:"codGrano" arca:"min=0,minEx,max=999"`
}
