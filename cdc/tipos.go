package cdc

import "github.com/ramiidv/arca-sdks-go/common"

// Modo es la modalidad de autorización de un comprobante.
type Modo string

// Modalidades de autorización.
const (
	// ModoCAE es la de los comprobantes autorizados de a uno.
	ModoCAE Modo = "CAE"
	// ModoCAI es la de los comprobantes impresos.
	ModoCAI Modo = "CAI"
	// ModoCAEA es la autorización anticipada.
	ModoCAEA Modo = "CAEA"
)

// Comprobante son los datos del comprobante a constatar, como figuran en él.
type Comprobante struct {
	CbteModo Modo `xml:"CbteModo" arca:"api=cbteModo,values=CAE|CAI|CAEA"`
	// CUITEmisor es la CUIT de quien lo emitió, con o sin guiones.
	CUITEmisor string `xml:"CuitEmisor" arca:"cuit,api=cuitEmisor"`
	PtoVta     int    `xml:"PtoVta" arca:"api=ptoVta,min=1,max=99998"`
	// CbteTipo es el tipo de comprobante (ver [Client.TiposComprobante]).
	CbteTipo int   `xml:"CbteTipo" arca:"api=cbteTipo,min=1,max=999"`
	CbteNro  int64 `xml:"CbteNro" arca:"api=cbteNro,min=1,max=99999999"`
	// CbteFch es la fecha del comprobante, desde el 01/01/2013.
	CbteFch common.Fecha `xml:"CbteFch" arca:"fecha8,api=cbteFch"`
	// ImpTotal es el importe total, o 0 si el comprobante no tiene. Se redondea
	// a 2 decimales.
	ImpTotal float64 `xml:"ImpTotal" arca:"dec=2,api=impTotal,min=0,max=9999999999999.99"`
	// CodAutorizacion es el CAE, CAI o CAEA: 14 dígitos.
	CodAutorizacion string `xml:"CodAutorizacion" arca:"api=codAutorizacion,pattern='^\\d{14}$',msg='debe tener 14 dígitos'"`
	// DocTipoReceptor y DocNroReceptor identifican al receptor, y van juntos.
	// Son obligatorios, con CUIT, en los comprobantes A y en las FCE MiPyME. En
	// los demás, ARCA los exige según el importe.
	DocTipoReceptor *common.DocTipo `xml:"DocTipoReceptor" arca:"opt,api=docTipoReceptor,min=0,max=99"`
	DocNroReceptor  string          `xml:"DocNroReceptor" arca:"opt,api=docNroReceptor,pattern='^\\d{1,20}$',msg='debe tener entre 1 y 20 dígitos'"`
	// Opcionales son datos adicionales (ver [Client.TiposOpcional]).
	Opcionales []Opcional `xml:"Opcionales>Opcional" arca:"opt,api=opcionales"`
}

// Opcional es un dato adicional de un comprobante.
type Opcional struct {
	ID    string `xml:"Id" arca:"req,api=id,minLen=1,maxLen=4"`
	Valor string `xml:"Valor" arca:"api=valor,minLen=1,maxLen=250"`
}

// Mensaje es una observación o un evento de ARCA.
type Mensaje struct {
	Code int    `xml:"Code" arca:"req,api=code"`
	Msg  string `xml:"Msg" arca:"api=msg"`
}

// Constatacion es el resultado de [Client.Constatar].
type Constatacion struct {
	// Resultado es "A" si ARCA constató el comprobante, o "R" si no.
	Resultado string `xml:"Resultado" arca:"req,api=resultado"`
	// Observaciones son los motivos por los que no se constató. También puede
	// traer avisos con resultado "A": por ejemplo, 200 si el emisor todavía no
	// informó un comprobante con CAEA.
	Observaciones []Mensaje `xml:"Observaciones>Obs" arca:"api=observaciones"`
	// FchProceso es la fecha y hora de la consulta (YYYYMMDDHHMMSS).
	FchProceso string    `xml:"FchProceso" arca:"req,api=fchProceso"`
	Eventos    []Mensaje `xml:"Events>Evt" arca:"api=eventos"`
	// Comprobante son los datos que devuelve ARCA. Es nil si el comprobante no
	// se constató y la respuesta los trae incompletos.
	Comprobante *ComprobanteConstatado `xml:"-"`
}

// Constatado dice si ARCA autorizó el comprobante con los datos consultados. Si
// no, el motivo está en Observaciones.
func (c *Constatacion) Constatado() bool { return c.Resultado == "A" }

// ComprobanteConstatado son los datos de un comprobante, como los devuelve ARCA.
type ComprobanteConstatado struct {
	CbteModo        Modo       `xml:"CbteModo" arca:"req,api=cbteModo"`
	CUITEmisor      string     `xml:"CuitEmisor" arca:"cuit,req,api=cuitEmisor"`
	PtoVta          int        `xml:"PtoVta" arca:"req,api=ptoVta"`
	CbteTipo        int        `xml:"CbteTipo" arca:"req,api=cbteTipo"`
	CbteNro         int64      `xml:"CbteNro" arca:"req,api=cbteNro"`
	CbteFch         string     `xml:"CbteFch" arca:"req,api=cbteFch"` // YYYYMMDD
	ImpTotal        float64    `xml:"ImpTotal" arca:"dec=2,req,api=impTotal"`
	CodAutorizacion string     `xml:"CodAutorizacion" arca:"req,api=codAutorizacion"`
	DocTipoReceptor string     `xml:"DocTipoReceptor" arca:"api=docTipoReceptor"`
	DocNroReceptor  string     `xml:"DocNroReceptor" arca:"api=docNroReceptor"`
	Opcionales      []Opcional `xml:"Opcionales>Opcional" arca:"api=opcionales"`
}

// Lista es una tabla de ARCA.
type Lista[T any] struct {
	Items []T
	// Eventos son los avisos que informó ARCA, por ejemplo un mantenimiento.
	Eventos []Mensaje
}

// Modalidad es una modalidad de autorización.
type Modalidad struct {
	Cod      Modo   `xml:"Cod" arca:"req,api=cod"`
	Desc     string `xml:"Desc" arca:"api=desc"`
	FchDesde string `xml:"FchDesde" arca:"api=fchDesde"`
	FchHasta string `xml:"FchHasta" arca:"api=fchHasta"`
}

// TipoComprobante es un tipo de comprobante.
type TipoComprobante struct {
	ID   int    `xml:"Id" arca:"req,api=id"`
	Desc string `xml:"Desc" arca:"api=desc"`
}

// Tipo es un tipo de documento o de dato opcional.
type Tipo struct {
	ID   string `xml:"Id" arca:"req,api=id"`
	Desc string `xml:"Desc" arca:"api=desc"`
}

type modalidadesResp struct {
	Items []Modalidad `xml:"ResultGet>FacModTipo" arca:"api=resultGet"`
}

type tiposComprobanteResp struct {
	Items []TipoComprobante `xml:"ResultGet>CbteTipo" arca:"api=resultGet"`
}

type tiposDocumentoResp struct {
	Items []Tipo `xml:"ResultGet>DocTipo" arca:"api=resultGet"`
}

type tiposOpcionalResp struct {
	Items []Tipo `xml:"ResultGet>OpcionalTipo" arca:"api=resultGet"`
}

// eventosResp son los eventos de la respuesta de una tabla.
type eventosResp struct {
	Eventos []Mensaje `xml:"Events>Evt" arca:"api=eventos"`
}
