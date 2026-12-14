package agro

import "github.com/ramiidv/arca-sdks-go/common"

// LiquidacionResultado es una liquidación o un anticipo que autorizó ARCA.
type LiquidacionResultado struct {
	Autorizacion LiquidacionAutorizadaLPG `xml:"autorizacion"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// LiquidacionAutorizadaLPG son los datos de la autorización de una liquidación.
type LiquidacionAutorizadaLPG struct {
	PtoEmision            int                      `xml:"ptoEmision"`
	NroOrden              int64                    `xml:"nroOrden"`
	CodTipoOperacion      string                   `xml:"codTipoOperacion"`
	CodTipoAjuste         string                   `xml:"codTipoAjuste"`
	NroOpComercial        int64                    `xml:"nroOpComercial"`
	FechaLiquidacion      string                   `xml:"fechaLiquidacion" arca:"fecha"`
	PrecioOperacion       float64                  `xml:"precioOperacion" arca:"dec=3"`
	SubTotal              float64                  `xml:"subTotal" arca:"dec=2"`
	ImporteIVA            float64                  `xml:"importeIva" arca:"dec=2"`
	OperacionConIVA       float64                  `xml:"operacionConIva" arca:"dec=2"`
	TotalPesoNeto         int                      `xml:"totalPesoNeto"`
	Percepciones          []PercepcionLPGRespuesta `xml:"percepciones>percepcion"`
	TotalPercepcion       float64                  `xml:"totalPercepcion" arca:"dec=2"`
	Deducciones           []DeduccionLiquidadaLPG  `xml:"deducciones>deduccionReturn"`
	TotalDeduccion        float64                  `xml:"totalDeduccion" arca:"dec=2"`
	Retenciones           []RetencionLiquidadaLPG  `xml:"retenciones>retencionReturn"`
	TotalRetencion        float64                  `xml:"totalRetencion" arca:"dec=2"`
	TotalRetencionAFIP    float64                  `xml:"totalRetencionAfip" arca:"dec=2"`
	TotalOtrasRetenciones float64                  `xml:"totalOtrasRetenciones" arca:"dec=2"`
	TotalNetoAPagar       float64                  `xml:"totalNetoAPagar" arca:"dec=2"`
	// TotalIVARG4310 es el IVA según la RG 4310/18.
	TotalIVARG4310          float64 `xml:"totalIvaRg4310_18" arca:"dec=2"`
	TotalPagoSegunCondicion float64 `xml:"totalPagoSegunCondicion" arca:"dec=2"`
	// COE es el Código de Operación Electrónico.
	COE            string `xml:"coe" arca:"id"`
	COEAjustado    string `xml:"coeAjustado" arca:"id"`
	NumeroContrato int64  `xml:"numeroContrato"`
	Estado         string `xml:"estado"`
}

// PercepcionLPGRespuesta es una percepción, como la devuelve ARCA.
type PercepcionLPGRespuesta struct {
	Descripcion  string  `xml:"descripcion"`
	BaseCalculo  float64 `xml:"baseCalculo" arca:"dec=2"`
	Alicuota     float64 `xml:"alicuota" arca:"dec=4"`
	ImporteFinal float64 `xml:"importeFinal" arca:"dec=2"`
}

// DeduccionLiquidadaLPG es una deducción con los importes que calculó ARCA.
type DeduccionLiquidadaLPG struct {
	Deduccion        *DeduccionLPGRespuesta `xml:"deduccion"`
	ImporteIVA       float64                `xml:"importeIva" arca:"dec=2"`
	ImporteDeduccion float64                `xml:"importeDeduccion" arca:"dec=2"`
}

// RetencionLiquidadaLPG es una retención con el importe que calculó ARCA.
type RetencionLiquidadaLPG struct {
	Retencion        *RetencionLPGRespuesta `xml:"retencion"`
	ImporteRetencion float64                `xml:"importeRetencion" arca:"dec=2"`
}

// DeduccionLPGRespuesta es una deducción, como la devuelve ARCA.
type DeduccionLPGRespuesta struct {
	CodigoConcepto     string  `xml:"codigoConcepto"`
	DetalleAclaratorio string  `xml:"detalleAclaratorio"`
	DiasAlmacenaje     int     `xml:"diasAlmacenaje"`
	PrecioPKGdiario    float64 `xml:"precioPKGdiario" arca:"dec=8"`
	ComisionGastosAdm  float64 `xml:"comisionGastosAdm" arca:"dec=2"`
	BaseCalculo        float64 `xml:"baseCalculo" arca:"dec=8"`
	AlicuotaIVA        float64 `xml:"alicuotaIva" arca:"dec=4"`
}

// RetencionLPGRespuesta es una retención, como la devuelve ARCA.
type RetencionLPGRespuesta struct {
	CodigoConcepto              string  `xml:"codigoConcepto"`
	DetalleAclaratorio          string  `xml:"detalleAclaratorio"`
	BaseCalculo                 float64 `xml:"baseCalculo" arca:"dec=11"`
	Alicuota                    float64 `xml:"alicuota" arca:"dec=4"`
	NroCertificadoRetencion     int64   `xml:"nroCertificadoRetencion"`
	FechaCertificadoRetencion   string  `xml:"fechaCertificadoRetencion" arca:"fecha"`
	ImporteCertificadoRetencion float64 `xml:"importeCertificadoRetencion" arca:"dec=2"`
}

// LiquidacionConsultaResultado es una liquidación con su autorización.
type LiquidacionConsultaResultado struct {
	Liquidacion  *LiquidacionConsultadaLPG `xml:"liquidacion"`
	Autorizacion LiquidacionAutorizadaLPG  `xml:"autorizacion"`
	// PDF es la constancia, en base64. Viene si se pidió y ARCA pudo generarla.
	PDF string `xml:"pdf" arca:"base64"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// LiquidacionConsultadaLPG es una liquidación primaria, como la devuelve ARCA.
type LiquidacionConsultadaLPG struct {
	PtoEmision                            int                               `xml:"ptoEmision"`
	NroOrden                              int64                             `xml:"nroOrden"`
	NumeroContrato                        int64                             `xml:"numeroContrato"`
	CUITComprador                         string                            `xml:"cuitComprador" arca:"cuit"`
	NroActComprador                       int                               `xml:"nroActComprador"`
	NroIngBrutoComprador                  int64                             `xml:"nroIngBrutoComprador"`
	CodTipoOperacion                      string                            `xml:"codTipoOperacion"`
	EsLiquidacionPropia                   SiNo                              `xml:"esLiquidacionPropia"`
	EsCanje                               string                            `xml:"esCanje"`
	CodPuerto                             int                               `xml:"codPuerto"`
	DesPuertoLocalidad                    string                            `xml:"desPuertoLocalidad"`
	CodGrano                              int                               `xml:"codGrano"`
	PesoNetoSinCertificado                int                               `xml:"pesoNetoSinCertificado"`
	CodLocalidadProcedenciaSinCertificado int                               `xml:"codLocalidadProcedenciaSinCertificado"`
	CodProvProcedenciaSinCertificado      *int                              `xml:"codProvProcedenciaSinCertificado"`
	CUITVendedor                          string                            `xml:"cuitVendedor" arca:"cuit"`
	NroIngBrutoVendedor                   int64                             `xml:"nroIngBrutoVendedor"`
	ActuaCorredor                         SiNo                              `xml:"actuaCorredor"`
	LiquidaCorredor                       SiNo                              `xml:"liquidaCorredor"`
	CUITCorredor                          string                            `xml:"cuitCorredor" arca:"cuit"`
	ComisionCorredor                      float64                           `xml:"comisionCorredor" arca:"dec=2"`
	NroIngBrutoCorredor                   int64                             `xml:"nroIngBrutoCorredor"`
	FechaPrecioOperacion                  string                            `xml:"fechaPrecioOperacion" arca:"fecha"`
	PrecioRefTn                           float64                           `xml:"precioRefTn" arca:"dec=3"`
	CodGradoRef                           Grado                             `xml:"codGradoRef"`
	CodGradoEnt                           Grado                             `xml:"codGradoEnt"`
	ValGradoEnt                           float64                           `xml:"valGradoEnt" arca:"dec=8"`
	FactorEnt                             float64                           `xml:"factorEnt" arca:"dec=8"`
	PrecioFleteTn                         float64                           `xml:"precioFleteTn" arca:"dec=2"`
	ContProteico                          float64                           `xml:"contProteico" arca:"dec=3"`
	AlicIVAOperacion                      float64                           `xml:"alicIvaOperacion" arca:"dec=4"`
	CampaniaPPal                          int                               `xml:"campaniaPPal"`
	CodLocalidadProcedencia               int                               `xml:"codLocalidadProcedencia"`
	CodProvProcedencia                    *int                              `xml:"codProvProcedencia"`
	DatosAdicionales                      string                            `xml:"datosAdicionales"`
	Certificados                          []CertificadoDepositoLPGRespuesta `xml:"certificados>certificado"`
	Opcionales                            []CodigoDescripcion               `xml:"opcionales>opcional"`
}

// CertificadoDepositoLPGRespuesta es un certificado de depósito, como lo
// devuelve ARCA.
type CertificadoDepositoLPGRespuesta struct {
	TipoCertificadoDeposito  string `xml:"tipoCertificadoDeposito"`
	NroCertificadoDeposito   int64  `xml:"nroCertificadoDeposito"`
	PesoNeto                 int    `xml:"pesoNeto"`
	PesoNetoTotalCertificado int    `xml:"pesoNetoTotalCertificado"`
	CodLocalidadProcedencia  int    `xml:"codLocalidadProcedencia"`
	CodProvProcedencia       *int   `xml:"codProvProcedencia"`
	Campania                 int    `xml:"campania"`
	FechaCierre              string `xml:"fechaCierre" arca:"fecha"`
}

// AjusteUnificadoResultado es un ajuste que autorizó ARCA.
type AjusteUnificadoResultado struct {
	AjusteUnificado AjusteUnificadoLPG `xml:"ajusteUnificado"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// AjusteUnificadoLPG es un ajuste de una liquidación o de un contrato.
type AjusteUnificadoLPG struct {
	PtoEmision        int                              `xml:"ptoEmision"`
	NroOrden          int64                            `xml:"nroOrden"`
	NroContrato       int64                            `xml:"nroContrato"`
	COEAjustado       string                           `xml:"coeAjustado" arca:"id"`
	CodTipoOperacion  string                           `xml:"codTipoOperacion"`
	AjusteCredito     *AjusteCreditoDebitoResultadoLPG `xml:"ajusteCredito"`
	AjusteDebito      *AjusteCreditoDebitoResultadoLPG `xml:"ajusteDebito"`
	TotalesUnificados *TotalesUnificadosLPG            `xml:"totalesUnificados"`
	COE               string                           `xml:"coe" arca:"id"`
	Estado            string                           `xml:"estado"`
}

// AjusteCreditoDebitoResultadoLPG es la parte a crédito o a débito de un
// ajuste, con los importes que calculó ARCA.
type AjusteCreditoDebitoResultadoLPG struct {
	NroOpComercial          int64                   `xml:"nroOpComercial"`
	FechaLiquidacion        string                  `xml:"fechaLiquidacion" arca:"fecha"`
	PrecioOperacion         float64                 `xml:"precioOperacion" arca:"dec=3"`
	SubTotal                float64                 `xml:"subTotal" arca:"dec=2"`
	ImporteIVA              float64                 `xml:"importeIva" arca:"dec=2"`
	OperacionConIVA         float64                 `xml:"operacionConIva" arca:"dec=2"`
	TotalPesoNeto           int                     `xml:"totalPesoNeto"`
	Importes                []ImporteAjustadoLPG    `xml:"importes>importeReturn"`
	Deducciones             []DeduccionLiquidadaLPG `xml:"deducciones>deduccionReturn"`
	TotalDeduccion          float64                 `xml:"totalDeduccion" arca:"dec=2"`
	Retenciones             []RetencionLiquidadaLPG `xml:"retenciones>retencionReturn"`
	TotalRetencion          float64                 `xml:"totalRetencion" arca:"dec=2"`
	TotalRetencionAFIP      float64                 `xml:"totalRetencionAfip" arca:"dec=2"`
	TotalOtrasRetenciones   float64                 `xml:"totalOtrasRetenciones" arca:"dec=2"`
	TotalNetoAPagar         float64                 `xml:"totalNetoAPagar" arca:"dec=2"`
	TotalIVARG4310          float64                 `xml:"totalIvaRg4310_18" arca:"dec=2"`
	TotalPagoSegunCondicion float64                 `xml:"totalPagoSegunCondicion" arca:"dec=2"`
}

// TotalesUnificadosLPG son los totales de un ajuste.
type TotalesUnificadosLPG struct {
	SubTotalDebCred         float64 `xml:"subTotalDebCred" arca:"dec=2"`
	TotalBaseDeducciones    float64 `xml:"totalBaseDeducciones" arca:"dec=2"`
	SubTotalGeneral         float64 `xml:"subTotalGeneral" arca:"dec=2"`
	IVADeducciones          float64 `xml:"ivaDeducciones" arca:"dec=2"`
	IVA105                  float64 `xml:"iva105" arca:"dec=2"`
	IVA21                   float64 `xml:"iva21" arca:"dec=2"`
	RetencionesGanancias    float64 `xml:"retencionesGanancias" arca:"dec=2"`
	RetencionesIVA          float64 `xml:"retencionesIVA" arca:"dec=2"`
	ImporteOtrasRetenciones float64 `xml:"importeOtrasRetenciones" arca:"dec=2"`
	ImporteNeto             float64 `xml:"importeNeto" arca:"dec=2"`
	// IVARG4310 es el IVA según la RG 4310/18.
	IVARG4310      float64 `xml:"ivaRG4310_18" arca:"dec=2"`
	PagoSCondicion float64 `xml:"pagoSCondicion" arca:"dec=2"`
}

// ImporteAjustadoLPG es un importe ajustado, por alícuota de IVA.
type ImporteAjustadoLPG struct {
	Importe      float64 `xml:"importe" arca:"dec=2"`
	Concepto     string  `xml:"concepto"`
	Alicuota     float64 `xml:"alicuota" arca:"dec=4"`
	IVACalculado float64 `xml:"ivaCalculado" arca:"dec=2"`
}

// AjusteContratoResultado es un ajuste por contrato que autorizó ARCA.
type AjusteContratoResultado struct {
	AjusteContrato AjusteUnificadoLPG `xml:"ajusteContrato"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// AjusteConsultaResultado es un ajuste consultado.
type AjusteConsultaResultado struct {
	AjusteUnificado AjusteUnificadoLPG `xml:"ajusteUnificado"`
	// PDF es la constancia, en base64. Viene si se pidió y ARCA pudo generarla.
	PDF string `xml:"pdf" arca:"base64"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// LSGAutorizarResultado es una liquidación secundaria que autorizó ARCA.
type LSGAutorizarResultado struct {
	Autorizacion LiquidacionSecundariaAutorizadaLSG `xml:"autorizacion"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// LiquidacionSecundariaAutorizadaLSG son los datos de la autorización de una
// liquidación secundaria.
type LiquidacionSecundariaAutorizadaLSG struct {
	PtoEmision        int     `xml:"ptoEmision"`
	NroOrden          int64   `xml:"nroOrden"`
	FechaLiquidacion  string  `xml:"fechaLiquidacion" arca:"fecha"`
	SubTotal          float64 `xml:"subTotal" arca:"dec=2"`
	ImporteIVA        float64 `xml:"importeIva" arca:"dec=2"`
	OperacionConIVA   float64 `xml:"operacionConIva" arca:"dec=2"`
	COE               string  `xml:"coe" arca:"id"`
	TotalDeducciones  float64 `xml:"totalDeducciones" arca:"dec=2"`
	TotalPercepciones float64 `xml:"totalPercepciones" arca:"dec=2"`
}

// LSGConsultaResultado es una liquidación secundaria consultada.
type LSGConsultaResultado struct {
	// Liquidaciones tiene dos ítems si es un ajuste con crédito y débito.
	Liquidaciones []ItemLSGRespuesta `xml:"liquidaciones" arca:"req"`
	// PDF es la constancia, en base64. Viene si se pidió y ARCA pudo generarla.
	PDF string `xml:"pdf" arca:"base64"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// ItemLSGRespuesta es una liquidación secundaria o un ajuste, con su
// autorización.
type ItemLSGRespuesta struct {
	Liquidacion  *LiquidacionSecundariaConsultadaLSG `xml:"liquidacion"`
	Autorizacion *AutorizacionLSGRespuesta           `xml:"autorizacion"`
	Ajuste       *AjusteLSGRespuesta                 `xml:"ajuste"`
}

// LiquidacionSecundariaConsultadaLSG es una liquidación secundaria, como la
// devuelve ARCA.
type LiquidacionSecundariaConsultadaLSG struct {
	PtoEmision                 int                       `xml:"ptoEmision"`
	NroOrden                   int64                     `xml:"nroOrden"`
	CUITComprador              string                    `xml:"cuitComprador" arca:"cuit"`
	NroIngBrutoComprador       int64                     `xml:"nroIngBrutoComprador"`
	CUITVendedor               string                    `xml:"cuitVendedor" arca:"cuit"`
	NroActVendedor             int                       `xml:"nroActVendedor"`
	NroIngBrutoVendedor        int64                     `xml:"nroIngBrutoVendedor"`
	ActuaCorredor              SiNo                      `xml:"actuaCorredor"`
	LiquidaCorredor            SiNo                      `xml:"liquidaCorredor"`
	CUITCorredor               string                    `xml:"cuitCorredor" arca:"cuit"`
	NroIngBrutoCorredor        int64                     `xml:"nroIngBrutoCorredor"`
	CodGrano                   int                       `xml:"codGrano"`
	PesoNetoEnTn               float64                   `xml:"pesoNetoEnTn" arca:"dec=3"`
	Campania                   int                       `xml:"campania"`
	FechaPrecioOperacion       string                    `xml:"fechaPrecioOperacion" arca:"fecha"`
	CodPuerto                  int                       `xml:"codPuerto"`
	DescripcionPuertoLocalidad string                    `xml:"descripcionPuertoLocalidad"`
	OtraLocalidad              string                    `xml:"otraLocalidad"`
	PrecioReferenciaTn         float64                   `xml:"precioReferenciaTn" arca:"dec=3"`
	PrecioOperacionTn          float64                   `xml:"precioOperacionTn" arca:"dec=3"`
	AlicuotaIVAOperacion       float64                   `xml:"alicuotaIvaOperacion" arca:"dec=4"`
	Deduccion                  []DeduccionLSGRespuesta   `xml:"deduccion"`
	Percepcion                 []PercepcionLSGRespuesta  `xml:"percepcion"`
	TotalDeducciones           float64                   `xml:"totalDeducciones" arca:"dec=2"`
	TotalPercepciones          float64                   `xml:"todalPercepciones" arca:"dec=2,api=totalPercepciones"`
	CodProvinciaOperacion      *int                      `xml:"codProvinciaOperacion"`
	CodLocalidadOperacion      int                       `xml:"codLocalidadOperacion"`
	LocalidadEmision           string                    `xml:"localidadEmision"`
	NroContrato                int64                     `xml:"nroContrato"`
	FacturaPapel               *FacturaPapelLSGRespuesta `xml:"facturaPapel"`
	Estado                     string                    `xml:"estado"`
	DatosAdicionales           string                    `xml:"datosAdicionales"`
}

// AutorizacionLSGRespuesta es la autorización de una liquidación secundaria
// consultada.
type AutorizacionLSGRespuesta struct {
	PtoEmision       int     `xml:"ptoEmision"`
	NroOrden         int64   `xml:"nroOrden"`
	FechaLiquidacion string  `xml:"fechaLiquidacion" arca:"fecha"`
	PrecioOperacion  float64 `xml:"precioOperacion" arca:"dec=3"`
	Subtotal         float64 `xml:"subtotal" arca:"dec=3"`
	ImporteIVA       float64 `xml:"importeIva" arca:"dec=3"`
	OperacionConIVA  float64 `xml:"operacionConIva" arca:"dec=3"`
	COE              string  `xml:"coe" arca:"id"`
	COEAjustado      string  `xml:"coeAjustado" arca:"id"`
	DatosAdicionales string  `xml:"datosAdicionales"`
}

// AjusteLSGRespuesta es el ajuste de una liquidación secundaria consultada.
type AjusteLSGRespuesta struct {
	TipoAjuste        string                      `xml:"tipoAjuste"`
	Req               *ImportesAjusteLSGRespuesta `xml:"req"`
	COEAjustado       string                      `xml:"coeAjustado" arca:"id"`
	CodLocalidad      int                         `xml:"codLocalidad"`
	CodProvincia      *int                        `xml:"codProvincia"`
	TotalesUnificados *TotalesUnificadosLSG       `xml:"totalesUnificados"`
	Estado            string                      `xml:"estado"`
}

// DeduccionLSGRespuesta es una deducción de una liquidación secundaria, como la
// devuelve ARCA.
type DeduccionLSGRespuesta struct {
	DetalleAclaratoria string  `xml:"detalleAclaratoria"`
	BaseCalculo        float64 `xml:"baseCalculo" arca:"dec=2"`
	AlicuotaIVA        float64 `xml:"alicuotaIVA" arca:"dec=4"`
}

// PercepcionLSGRespuesta es una percepción de una liquidación secundaria, como
// la devuelve ARCA.
type PercepcionLSGRespuesta struct {
	DetalleAclaratoria string  `xml:"detalleAclaratoria"`
	BaseCalculo        float64 `xml:"baseCalculo" arca:"dec=2"`
	Alicuota           float64 `xml:"alicuota" arca:"dec=4"`
}

// FacturaPapelLSGRespuesta es la factura en papel de una liquidación
// secundaria, como la devuelve ARCA.
type FacturaPapelLSGRespuesta struct {
	NroCAI          int64  `xml:"nroCAI"`
	NroFacturaPapel int64  `xml:"nroFacturaPapel"`
	FechaFactura    string `xml:"fechaFactura" arca:"fecha"`
	TipoComprobante string `xml:"tipoComprobante"`
}

// ImportesAjusteLSGRespuesta son los importes ajustados de una liquidación
// secundaria, como los devuelve ARCA.
type ImportesAjusteLSGRespuesta struct {
	ConceptoIVA0     string                   `xml:"conceptoIva0"`
	ImporteAjustar0  float64                  `xml:"importeAjustar0" arca:"dec=2"`
	ConceptoIVA10    string                   `xml:"conceptoIva10"`
	ImporteAjustar10 float64                  `xml:"importeAjustar10" arca:"dec=2"`
	ConceptoIVA21    string                   `xml:"conceptoIva21"`
	ImporteAjustar21 float64                  `xml:"importeAjustar21" arca:"dec=2"`
	Percepcion       []PercepcionLSGRespuesta `xml:"percepcion"`
	DatosAdicionales string                   `xml:"datosAdicionales"`
}

// TotalesUnificadosLSG son los totales del ajuste de una liquidación
// secundaria.
type TotalesUnificadosLSG struct {
	SubtotalCredDeb       float64 `xml:"subtotalCredDeb" arca:"dec=2"`
	SubtotalGeneral       float64 `xml:"subtotalGeneral" arca:"dec=2"`
	IVA105                float64 `xml:"iva105" arca:"dec=2"`
	IVA21                 float64 `xml:"iva21" arca:"dec=2"`
	TotalBasePercepciones float64 `xml:"totalBasePercepciones" arca:"dec=2"`
	ImporteNeto           float64 `xml:"importeNeto" arca:"dec=2"`
	PagoSegunCondicion    float64 `xml:"pagoSegunCondicion" arca:"dec=2"`
}

// LSGAjusteResultado es un ajuste de una liquidación secundaria que autorizó
// ARCA.
type LSGAjusteResultado struct {
	// Eventos son avisos de ARCA.
	Eventos           []CodigoDescripcion              `xml:"eventos>evento"`
	PtoEmision        int                              `xml:"ptoEmision"`
	NroOrden          int64                            `xml:"nroOrden"`
	NroContrato       int64                            `xml:"nroContrato"`
	COEAjustado       string                           `xml:"coeAjustado" arca:"id"`
	COE               string                           `xml:"coe" arca:"id"`
	AjusteCredito     *AjusteCreditoDebitoResultadoLSG `xml:"ajusteCredito"`
	AjusteDebito      *AjusteCreditoDebitoResultadoLSG `xml:"ajusteDebito"`
	TotalesUnificados *TotalesUnificadosLSG            `xml:"totalesUnificados"`
	Estado            string                           `xml:"estado"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// AjusteCreditoDebitoResultadoLSG es la parte a crédito o a débito del ajuste
// de una liquidación secundaria.
type AjusteCreditoDebitoResultadoLSG struct {
	NroOpComercial          int64                    `xml:"nroOpComercial"`
	FechaLiquidacion        string                   `xml:"fechaLiquidacion" arca:"fecha"`
	PrecioOperacion         float64                  `xml:"precioOperacion" arca:"dec=3"`
	SubTotal                float64                  `xml:"subTotal" arca:"dec=2"`
	ImporteIVA              float64                  `xml:"importeIVA" arca:"dec=2"`
	TotalPesoNeto           int                      `xml:"totalPesoNeto"`
	Importe                 []ImporteAjustadoLPG     `xml:"importe"`
	Percepcion              []PercepcionLSGRespuesta `xml:"percepcion"`
	TotalPercepcion         float64                  `xml:"totalPercepcion" arca:"dec=2"`
	TotalNetoAPagar         float64                  `xml:"totalNetoAPagar" arca:"dec=2"`
	TotalPagoSegunCondicion float64                  `xml:"totalPagoSegunCondicion" arca:"dec=2"`
}

// CertificacionResultado es una certificación que autorizó ARCA.
type CertificacionResultado struct {
	Autorizacion CertificacionAutorizadaLPG `xml:"autorizacion"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// CertificacionAutorizadaLPG son los datos de la autorización de una
// certificación.
type CertificacionAutorizadaLPG struct {
	PtoEmision int    `xml:"ptoEmision"`
	NroOrden   int64  `xml:"nroOrden"`
	COE        string `xml:"coe" arca:"id"`
	// Estado es "AC" (activa), "PA" (pendiente de anulación) o "AN" (anulada).
	Estado             string              `xml:"estado"`
	FechaCertificacion string              `xml:"fechaCertificacion" arca:"fecha"`
	PesosResumen       *PesosResumenCG     `xml:"pesosResumen"`
	ServiciosResumen   *ServiciosResumenCG `xml:"serviciosResumen"`
	Planta             *PlantaCG           `xml:"planta"`
}

// PesosResumenCG son los pesos de una certificación, en kilogramos.
type PesosResumenCG struct {
	PesoBrutoCertificado float64 `xml:"pesoBrutoCertificado" arca:"dec=2"`
	PesoMermaVolatil     float64 `xml:"pesoMermaVolatil" arca:"dec=2"`
	PesoMermaSecado      float64 `xml:"pesoMermaSecado" arca:"dec=2"`
	PesoMermaZarandeo    float64 `xml:"pesoMermaZarandeo" arca:"dec=2"`
	PesoNetoCertificado  float64 `xml:"pesoNetoCertificado" arca:"dec=2"`
}

// ServiciosResumenCG son los importes de los servicios de una certificación.
type ServiciosResumenCG struct {
	ServicioSecado          float64 `xml:"servicioSecado" arca:"dec=2"`
	ServicioZarandeo        float64 `xml:"servicioZarandeo" arca:"dec=2"`
	ServicioOtros           float64 `xml:"servicioOtros" arca:"dec=2"`
	ServicioGastosGenerales float64 `xml:"servicioGastosGenerales" arca:"dec=2"`
	ImporteIVA              float64 `xml:"importeIVA" arca:"dec=2"`
	ServicioTotal           float64 `xml:"servicioTotal" arca:"dec=2"`
}

// PlantaCG es la planta de una certificación.
type PlantaCG struct {
	NroPlanta                int    `xml:"nroPlanta"`
	CUITTitularPlanta        string `xml:"cuitTitularPlanta" arca:"cuit"`
	RazonSocialTitularPlanta string `xml:"razonSocialTitularPlanta"`
}

// CertificacionConsultaResultado es una certificación consultada. Trae solo el
// bloque de su tipo de certificado.
type CertificacionConsultaResultado struct {
	Autorizacion           CertificacionAutorizadaLPG      `xml:"autorizacion"`
	Cabecera               *CabeceraCGRespuesta            `xml:"cabecera"`
	Primaria               *PrimariaCGRespuesta            `xml:"primaria"`
	RetiroTransferencia    *RetiroTransferenciaCGRespuesta `xml:"retiroTransferencia"`
	Preexistente           *PreexistenteCGRespuesta        `xml:"preexistente"`
	NroPlanta              int                             `xml:"nroPlanta"`
	CUITDepositario        string                          `xml:"cuitDepositario" arca:"cuit"`
	AlicuotaIVA            float64                         `xml:"alicuotaIVA" arca:"dec=4"`
	CUITRemitenteComercial string                          `xml:"cuitRemitenteComercial" arca:"cuit"`
	CodLocalidad           int                             `xml:"codLocalidad"`
	CodProvincia           *int                            `xml:"codProvincia"`
	KilosDisponible        float64                         `xml:"kilosDisponible" arca:"dec=2"`
	// PDF es la constancia, en base64. Viene si se pidió y ARCA pudo generarla.
	PDF string `xml:"pdf" arca:"base64"`
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// CabeceraCGRespuesta es la cabecera de una certificación, como la devuelve
// ARCA.
type CabeceraCGRespuesta struct {
	TipoCertificado        TipoCertificado `xml:"tipoCertificado"`
	PtoEmision             int             `xml:"ptoEmision"`
	NroOrden               int64           `xml:"nroOrden"`
	NroIngBrutoDepositario int64           `xml:"nroIngBrutoDepositario"`
	TitularGrano           string          `xml:"titularGrano"`
	CUITDepositante        string          `xml:"cuitDepositante" arca:"cuit"`
	NroIngBrutoDepositante int64           `xml:"nroIngBrutoDepositante"`
	CodGrano               int             `xml:"codGrano"`
	Campania               int             `xml:"campania"`
	// CUITCorredor es [SinCorredor] si no interviene ninguno.
	CUITCorredor     string `xml:"cuitCorredor" arca:"cuit"`
	DatosAdicionales string `xml:"datosAdicionales"`
}

// PrimariaCGRespuesta son los datos de una certificación primaria, como los
// devuelve ARCA.
type PrimariaCGRespuesta struct {
	NroActDepositario            int                                `xml:"nroActDepositario"`
	CTG                          []CTGPrimariaCGRespuesta           `xml:"ctg"`
	CartaPorteFerroviaria        []CartaPorteFerroviariaCGRespuesta `xml:"cartaPorteFerroviaria"`
	DescripcionTipoGrano         string                             `xml:"descripcionTipoGrano"`
	MontoAlmacenaje              float64                            `xml:"montoAlmacenaje" arca:"dec=2"`
	MontoAcarreo                 float64                            `xml:"montoAcarreo" arca:"dec=2"`
	MontoGastosGenerales         float64                            `xml:"montoGastosGenerales" arca:"dec=2"`
	MontoZarandeo                float64                            `xml:"montoZarandeo" arca:"dec=2"`
	PorcentajeSecadoDe           float64                            `xml:"porcentajeSecadoDe" arca:"dec=2"`
	PorcentajeSecadoA            float64                            `xml:"porcentajeSecadoA" arca:"dec=2"`
	MontoSecado                  float64                            `xml:"montoSecado" arca:"dec=2"`
	MontoPorCadaPuntoExceso      float64                            `xml:"montoPorCadaPuntoExceso" arca:"dec=2"`
	MontoOtros                   float64                            `xml:"montoOtros" arca:"dec=2"`
	Calidad                      *CalidadCGRespuesta                `xml:"calidad"`
	PesoNetoMermaVolatil         float64                            `xml:"pesoNetoMermaVolatil" arca:"dec=2"`
	ServiciosFormaDePago         string                             `xml:"serviciosFormaDePago"`
	ServiciosOtros               float64                            `xml:"serviciosOtros" arca:"dec=2"`
	ServiciosConceptosNoGravados float64                            `xml:"serviciosConceptosNoGravados" arca:"dec=2"`
	ServiciosPercepcionesIVA     float64                            `xml:"serviciosPercepcionesIVA" arca:"dec=2"`
	ServiciosOtrasPercepciones   float64                            `xml:"serviciosOtrasPercepciones" arca:"dec=2"`
}

// RetiroTransferenciaCGRespuesta son los datos de un certificado de retiro o de
// transferencia, como los devuelve ARCA.
type RetiroTransferenciaCGRespuesta struct {
	CertificadoDeposito      *CertificadoDepositoCGRespuesta `xml:"certificadoDeposito"`
	NroActDepositario        int                             `xml:"nroActDepositario"`
	CUITReceptor             string                          `xml:"cuitReceptor" arca:"cuit"`
	NroCartaPorteAUtilizar   string                          `xml:"nroCartaPorteAUtilizar"`
	NroCTG                   string                          `xml:"nroCTG" arca:"id"`
	DescripcionCausaJudicial string                          `xml:"descripcionCausaJudicial"`
}

// PreexistenteCGRespuesta son los datos de un certificado preexistente, como
// los devuelve ARCA.
type PreexistenteCGRespuesta struct {
	NroPlanta                                   int     `xml:"nroPlanta"`
	TipoCertificadoDepositoPreexistente         int     `xml:"tipoCertificadoDepositoPreexistente"`
	NroCertificadoDepositoPreexistente          int64   `xml:"nroCertificadoDepositoPreexistente"`
	CACCertificadoDepositoPreexistente          int64   `xml:"cacCertificadoDepositoPreexistente"`
	FechaEmisionCertificadoDepositoPreexistente string  `xml:"fechaEmisionCertificadoDepositoPreexistente" arca:"fecha"`
	PesoNeto                                    float64 `xml:"pesoNeto" arca:"dec=3"`
}

// CTGPrimariaCGRespuesta es una carta de porte certificada, como la devuelve
// ARCA.
type CTGPrimariaCGRespuesta struct {
	NroCTG                       string  `xml:"nroCTG" arca:"id"`
	NroCartaDePorte              string  `xml:"nroCartaDePorte"`
	PesoNetoConfirmadoDefinitivo float64 `xml:"pesoNetoConfirmadoDefinitivo" arca:"dec=2"`
	PorcentajeSecadoHumedad      float64 `xml:"porcentajeSecadoHumedad" arca:"dec=2"`
	ImporteSecado                float64 `xml:"importeSecado" arca:"dec=2"`
	PesoNetoMermaSecado          float64 `xml:"pesoNetoMermaSecado" arca:"dec=2"`
	TarifaSecado                 float64 `xml:"tarifaSecado" arca:"dec=2"`
	ImporteZarandeo              float64 `xml:"importeZarandeo" arca:"dec=2"`
	PesoNetoMermaZarandeo        float64 `xml:"pesoNetoMermaZarandeo" arca:"dec=2"`
	TarifaZarandeo               float64 `xml:"tarifaZarandeo" arca:"dec=2"`
}

// CartaPorteFerroviariaCGRespuesta es una carta de porte ferroviaria
// certificada, como la devuelve ARCA.
type CartaPorteFerroviariaCGRespuesta struct {
	NroCartaPorte                int     `xml:"nroCartaPorte"`
	PesoNetoConfirmadoDefinitivo float64 `xml:"pesoNetoConfirmadoDefinitivo" arca:"dec=2"`
	PorcentajeSecadoHumedad      float64 `xml:"porcentajeSecadoHumedad" arca:"dec=2"`
	ImporteSecado                float64 `xml:"importeSecado" arca:"dec=2"`
	PesoNetoMermaSecado          float64 `xml:"pesoNetoMermaSecado" arca:"dec=2"`
	TarifaSecado                 float64 `xml:"tarifaSecado" arca:"dec=2"`
	ImporteZarandeo              float64 `xml:"importeZarandeo" arca:"dec=2"`
	PesoNetoMermaZarandeo        float64 `xml:"pesoNetoMermaZarandeo" arca:"dec=2"`
	TarifaZarandeo               float64 `xml:"tarifaZarandeo" arca:"dec=2"`
}

// CalidadCGRespuesta es la calidad de una certificación primaria, como la
// devuelve ARCA.
type CalidadCGRespuesta struct {
	AnalisisMuestra        int64                       `xml:"analisisMuestra"`
	NroBoletin             int64                       `xml:"nroBoletin"`
	CodGrado               Grado                       `xml:"codGrado"`
	ValorGrado             float64                     `xml:"valorGrado" arca:"dec=8"`
	ValorContProteico      float64                     `xml:"valorContProteico" arca:"dec=2"`
	ValorFactor            float64                     `xml:"valorFactor" arca:"dec=8"`
	DetalleMuestraAnalisis []DetalleMuestraCGRespuesta `xml:"detalleMuestraAnalisis"`
}

// CertificadoDepositoCGRespuesta es el certificado de depósito del que se
// retiró o transfirió.
type CertificadoDepositoCGRespuesta struct {
	COECertificadoDeposito string `xml:"coeCertificadoDeposito" arca:"id"`
	PesoNeto               int    `xml:"pesoNeto"`
}

// DetalleMuestraCGRespuesta es un rubro del análisis de una muestra, como lo
// devuelve ARCA.
type DetalleMuestraCGRespuesta struct {
	DescripcionRubro string  `xml:"descripcionRubro"`
	TipoRubro        string  `xml:"tipoRubro"`
	Porcentaje       float64 `xml:"porcentaje" arca:"dec=2"`
	Valor            float64 `xml:"valor" arca:"dec=2"`
}

// AnulacionCertificacionResultado es el resultado de [LPG.CGSolicitarAnulacion]
// y [LPG.CGConfirmarAnulacion].
type AnulacionCertificacionResultado struct {
	// Eventos son avisos de ARCA.
	Eventos []CodigoDescripcion `xml:"eventos>evento"`
	// EstadoCertificado es "AC" (activa), "PA" (pendiente de anulación) o "AN"
	// (anulada).
	EstadoCertificado string `xml:"estadoCertificado"`
	// PDF es la constancia, en base64. Viene si se pidió y ARCA pudo generarla.
	PDF string `xml:"pdf" arca:"base64"`
	// Advertencias son los errores que informó ARCA sin rechazar la operación: 1021,
	// no se pudo generar el PDF.
	Advertencias []common.ServiceErrorDetail `xml:"-"`
}

// CTGCertificableLPG es una carta de porte confirmada que se puede certificar.
type CTGCertificableLPG struct {
	Campania               int    `xml:"campania"`
	NroPlanta              int    `xml:"nroPlanta"`
	NroCTG                 string `xml:"nroCtg" arca:"id"`
	TipoCTG                string `xml:"tipoCtg"`
	NroCartaPorte          string `xml:"nroCartaPorte"`
	KilosConfirmados       int    `xml:"kilosConfirmados"`
	FechaConfirmacionCTG   string `xml:"fechaConfirmacionCtg" arca:"fecha"`
	CodGrano               int    `xml:"codGrano"`
	CUITRemitenteComercial string `xml:"cuitRemitenteComercial" arca:"cuit"`
	CUITLiquida            string `xml:"cuitLiquida" arca:"cuit"`
	CUITCertifica          string `xml:"cuitCertifica" arca:"cuit"`
}

// CertificadoConSaldoLPG es un certificado de depósito con saldo disponible.
type CertificadoConSaldoLPG struct {
	COE              string          `xml:"coe" arca:"id"`
	TipoCertificado  TipoCertificado `xml:"tipoCertificado"`
	Campania         int             `xml:"campania"`
	CUITDepositante  string          `xml:"cuitDepositante" arca:"cuit"`
	CUITDepositario  string          `xml:"cuitDepositario" arca:"cuit"`
	NroPlanta        int             `xml:"nroPlanta"`
	KilosDisponibles int             `xml:"kilosDisponibles"`
	CodGrano         int             `xml:"codGrano"`
}

// GradoEntregadoLPG es un grado entregado, con su valor.
type GradoEntregadoLPG struct {
	CodigoDescripcion CodigoDescripcion `xml:"codigoDescripcion" arca:"req"`
	Valor             float64           `xml:"valor" arca:"dec=8,req"`
}
