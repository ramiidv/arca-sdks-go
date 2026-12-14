package agro

import "github.com/ramiidv/arca-sdks-go/common"

// LSGAutorizarParams son los datos de [LPG.LSGAutorizar].
type LSGAutorizarParams struct {
	LiqSecundariaBase LiquidacionSecundariaLSG `xml:"liqSecundariaBase"`
	FacturaPapel      *FacturaPapelLSG         `xml:"facturaPapel" arca:"opt"`
}

// LiquidacionSecundariaLSG es una liquidación secundaria.
type LiquidacionSecundariaLSG struct {
	PtoEmision           int          `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden             int64        `xml:"nroOrden" arca:"min=0"`
	NumeroContrato       int64        `xml:"numeroContrato" arca:"min=0,minEx,max=999999999999999,opt"`
	CUITComprador        string       `xml:"cuitComprador" arca:"cuit"`
	NroIngBrutoComprador int64        `xml:"nroIngBrutoComprador" arca:"min=0,max=999999999999999"`
	CodPuerto            int          `xml:"codPuerto" arca:"min=0,minEx,max=9999"`
	DesPuertoLocalidad   string       `xml:"desPuertoLocalidad" arca:"maxLen=240,noVacio,opt"`
	CodGrano             int          `xml:"codGrano" arca:"min=0,minEx,max=999"`
	CantidadTn           float64      `xml:"cantidadTn" arca:"dec=3,min=0,minEx,max=99999999.999"`
	CUITVendedor         string       `xml:"cuitVendedor" arca:"cuit"`
	NroActVendedor       int          `xml:"nroActVendedor" arca:"min=0,minEx,max=999999"`
	NroIngBrutoVendedor  int64        `xml:"nroIngBrutoVendedor" arca:"min=0,max=999999999999999"`
	ActuaCorredor        SiNo         `xml:"actuaCorredor" arca:"values=S|N,opt"`
	LiquidaCorredor      SiNo         `xml:"liquidaCorredor" arca:"values=S|N"`
	CUITCorredor         string       `xml:"cuitCorredor" arca:"cuit,opt"`
	NroIngBrutoCorredor  *int64       `xml:"nroIngBrutoCorredor" arca:"min=0,max=999999999999999,opt"`
	FechaPrecioOperacion common.Fecha `xml:"fechaPrecioOperacion" arca:"fecha"`
	PrecioRefTn          float64      `xml:"precioRefTn" arca:"dec=3,min=0,max=999999999.999"`
	PrecioOperacion      float64      `xml:"precioOperacion" arca:"dec=3,min=0,max=99999999999999999.999"`
	AlicIVAOperacion     *float64     `xml:"alicIvaOperacion" arca:"dec=4,min=0,max=100,opt"`
	// CampaniaPPal son los dos años de la campaña: 2526 es 2025/2026.
	CampaniaPPal     int             `xml:"campaniaPPal" arca:"min=203,max=9999"`
	CodLocalidad     int             `xml:"codLocalidad" arca:"min=0,minEx,max=999999"`
	CodProvincia     int             `xml:"codProvincia" arca:"min=0,max=99"`
	Deduccion        []DeduccionLSG  `xml:"deduccion" arca:"opt,minItems=0"`
	Percepcion       []PercepcionLSG `xml:"percepcion" arca:"opt,minItems=0"`
	Opcionales       []OpcionalLPG   `xml:"opcionales>opcional" arca:"opt"`
	DatosAdicionales string          `xml:"datosAdicionales" arca:"maxLen=400,opt"`
}

// FacturaPapelLSG es la factura en papel que respalda una liquidación
// secundaria.
type FacturaPapelLSG struct {
	NroCAI          int64        `xml:"nroCAI" arca:"min=0,minEx,max=99999999999999"`
	NroFacturaPapel int64        `xml:"nroFacturaPapel" arca:"min=0,minEx,max=999999999999"`
	FechaFactura    common.Fecha `xml:"fechaFactura" arca:"fecha"`
	// TipoComprobante es "1" (factura A), "34" o "39" (otros comprobantes A de la RG
	// 1415), "51" (factura M) o "63" (liquidación A).
	TipoComprobante string `xml:"tipoComprobante" arca:"values=1|34|51|63|39"`
}

// DeduccionLSG es una deducción de una liquidación secundaria.
type DeduccionLSG struct {
	DetalleAclaratoria string  `xml:"detalleAclaratoria" arca:"maxLen=50"`
	BaseCalculo        float64 `xml:"baseCalculo" arca:"dec=2,min=0,minEx,max=99999999.99"`
	AlicuotaIVA        float64 `xml:"alicuotaIVA" arca:"dec=4,min=0,max=100"`
}

// PercepcionLSG es una percepción de una liquidación secundaria.
type PercepcionLSG struct {
	DetalleAclaratoria string  `xml:"detalleAclaratoria" arca:"maxLen=50"`
	BaseCalculo        float64 `xml:"baseCalculo" arca:"dec=2,min=0,minEx,max=9999999999999.99"`
	Alicuota           float64 `xml:"alicuota" arca:"dec=4,min=0,max=100"`
}

// AjusteLSG son los importes que se ajustan en una liquidación secundaria, por
// alícuota de IVA: 0, 10,5 y 21.
type AjusteLSG struct {
	ConceptoIVA0     string          `xml:"conceptoIva0" arca:"maxLen=200,opt"`
	ImporteAjustar0  float64         `xml:"importeAjustar0" arca:"dec=2,min=0,minEx,max=9999999999999.99,opt"`
	ConceptoIVA10    string          `xml:"conceptoIva10" arca:"maxLen=200,opt"`
	ImporteAjustar10 float64         `xml:"importeAjustar10" arca:"dec=2,min=0,minEx,max=9999999999999.99,opt"`
	ConceptoIVA21    string          `xml:"conceptoIva21" arca:"maxLen=200,opt"`
	ImporteAjustar21 float64         `xml:"importeAjustar21" arca:"dec=2,min=0,minEx,max=9999999999999.99,opt"`
	Percepcion       []PercepcionLSG `xml:"percepcion" arca:"opt,minItems=0"`
	DatosAdicionales string          `xml:"datosAdicionales" arca:"maxLen=400,opt"`
}

// LSGAjustarXCOEParams son los datos de [LPG.LSGAjustarXCOE]: va AjusteCredito,
// AjusteDebito o los dos.
type LSGAjustarXCOEParams struct {
	// COE es el de la liquidación secundaria que se ajusta.
	COE           string     `xml:"coe" arca:"id"`
	PtoEmision    int        `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden      int64      `xml:"nroOrden" arca:"min=0"`
	CodLocalidad  int        `xml:"codLocalidad" arca:"min=0,minEx,max=999999"`
	CodProvincia  int        `xml:"codProvincia" arca:"min=0,max=99"`
	AjusteCredito *AjusteLSG `xml:"ajusteCredito" arca:"opt"`
	AjusteDebito  *AjusteLSG `xml:"ajusteDebito" arca:"opt"`
	Fusion        *FusionLPG `xml:"fusion" arca:"opt"`
}

// LSGAjustarXContratoParams son los datos de [LPG.LSGAjustarXContrato]: va
// AjusteCredito, AjusteDebito o los dos.
type LSGAjustarXContratoParams struct {
	NroContrato   int64  `xml:"nroContrato" arca:"min=0,minEx,max=999999999999999"`
	PtoEmision    int    `xml:"ptoEmision" arca:"min=1,max=9999"`
	NroOrden      int64  `xml:"nroOrden" arca:"min=0"`
	CodLocalidad  int    `xml:"codLocalidad" arca:"min=0,minEx,max=999999"`
	CodProvincia  int    `xml:"codProvincia" arca:"min=0,max=99"`
	CUITComprador string `xml:"cuitComprador" arca:"cuit"`
	CUITVendedor  string `xml:"cuitVendedor" arca:"cuit"`
	// CUITCorredor es [SinCorredor] si no interviene ninguno.
	CUITCorredor  string     `xml:"cuitCorredor" arca:"cuit,values=0,opt"`
	CodGrano      int        `xml:"codGrano" arca:"min=0,minEx,max=999"`
	AjusteCredito *AjusteLSG `xml:"ajusteCredito" arca:"opt"`
	AjusteDebito  *AjusteLSG `xml:"ajusteDebito" arca:"opt"`
}
