package sire

import (
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/common"
)

// Certificado son los datos de un certificado de retención de IVA a emitir
// (formulario C2005). Los importes se redondean a 2 decimales y no pueden ser
// negativos, salvo ImporteComprobante. Los campos que no corresponden al tipo de
// comprobante se dejan en cero: si se informan, es un error.
type Certificado struct {
	// CodigoTrazabilidad identifica el certificado en tu sistema: un texto
	// libre de hasta 36 caracteres. Es opcional, pero conviene informarlo
	// siempre: sirve para reconocer el certificado si el resultado de la emisión
	// es incierto (ver [EsIncierto]).
	CodigoTrazabilidad string `xml:"-"`
	// Regimen es el código del régimen de retención de IVA. Que exista lo
	// controla ARCA.
	Regimen int `xml:"regimen" arca:"min=1,max=999"`
	// FechaRetencion va desde el 01/12/2019. Se envía con la hora de Argentina.
	FechaRetencion time.Time `xml:"fechaRetencion" arca:"fechaHora,millis"`
	// Condicion es la del sujeto retenido. Es obligatoria según el régimen (ver
	// [CondicionesDeRegimen]).
	Condicion Condicion `xml:"condicion" arca:"opt,min=1,max=3"`
	// ImposibilidadRetencion es true si la retención no se pudo efectuar.
	ImposibilidadRetencion bool `xml:"imposibilidadRetencion"`
	// MotivoNoRetencion es obligatorio con ImposibilidadRetencion: hasta 30
	// caracteres.
	MotivoNoRetencion string  `xml:"motivoNoRetencion" arca:"opt,noVacio,maxLen=30"`
	ImporteRetencion  float64 `xml:"importeRetencion" arca:"dec=2,min=0,max=9999999999999.99"`
	// ImporteBaseCalculo es el importe sobre el que se calcula la retención.
	ImporteBaseCalculo float64 `xml:"importeBaseCalculo" arca:"dec=2,min=0,max=9999999999999.99"`
	// RegimenExclusion es true si el sujeto retenido tiene un certificado de
	// exclusión. En ese caso son obligatorios PorcentajeExclusion y
	// FechaPublicacion.
	RegimenExclusion bool `xml:"regimenExclusion"`
	// PorcentajeExclusion es 50 o 100.
	PorcentajeExclusion float64 `xml:"porcentajeExclusion" arca:"opt,dec=2"`
	// FechaPublicacion es la del certificado de exclusión.
	FechaPublicacion common.Fecha    `xml:"fechaPublicacion" arca:"opt,fechaHora,millis"`
	TipoComprobante  TipoComprobante `xml:"tipoComprobante"`
	// FechaComprobante no puede ser posterior a FechaRetencion. En las notas de
	// crédito, en los ajustes negativos y en [LiquidacionPrimariaGranos] tiene
	// que ser el mismo día.
	FechaComprobante common.Fecha `xml:"fechaComprobante" arca:"fechaHora,millis"`
	// NumeroComprobante tiene el formato 99999-99999999. En [OrdenDePago] son
	// hasta 12 caracteres, y en [OtroComprobante], [EscrituraPublica] y
	// [Factura16Digitos], hasta 16: letras, dígitos, "-", "/" y ".". Va en todos
	// los tipos que no llevan COE.
	NumeroComprobante string `xml:"numeroComprobante" arca:"opt"`
	// COE es el de la liquidación de granos, de 12 dígitos (ver
	// [TipoComprobante.LlevaCOE]).
	COE string `xml:"coe" arca:"opt,noVacio,maxLen=12"`
	// COEOriginal es el de la liquidación que se ajusta: obligatorio en
	// [LiquidacionPrimariaGranosAjusteNegativo] y opcional en
	// [LiquidacionPrimariaGranos].
	COEOriginal string `xml:"coeOriginal" arca:"opt,noVacio,maxLen=12"`
	// CAE es el del comprobante, de 14 dígitos (ver [TipoComprobante.LlevaCAE]).
	CAE string `xml:"cae" arca:"opt,noVacio,maxLen=14"`
	// ImporteComprobante puede ser negativo solo en los ajustes negativos.
	ImporteComprobante float64 `xml:"importeComprobante" arca:"dec=2,min=-9999999999999.99,max=9999999999999.99"`
	// MotivoEmisionNotaCredito es obligatorio en [NotaCredito] y no va en los
	// demás tipos: hasta 30 caracteres.
	MotivoEmisionNotaCredito string `xml:"motivoEmisionNotaCredito" arca:"opt,noVacio,maxLen=30"`
	// CUITRetenido es la CUIT, CUIL o CDI del sujeto retenido, con o sin guiones.
	CUITRetenido string `xml:"cuitRetenido" arca:"cuit"`

	// NumeroCertificadoOriginal, FechaRetencionCertificadoOriginal e
	// ImporteCertificadoOriginal son los del certificado que se ajusta, y van
	// siempre juntos (ver [TipoComprobante.LlevaCertificadoOriginal]).
	NumeroCertificadoOriginal         string    `xml:"numeroCertificadoOriginal" arca:"opt,noVacio,maxLen=25"`
	FechaRetencionCertificadoOriginal time.Time `xml:"fechaRetencionCertificadoOriginal" arca:"opt,fechaHora,millis"`
	ImporteCertificadoOriginal        *float64  `xml:"importeCertificadoOriginal" arca:"opt,dec=2,min=0,max=9999999999999.99"`
}

// Anulacion son los datos para anular un certificado.
type Anulacion struct {
	// NumeroCertificado es el CertificadoNro que devolvió [Client.Emitir].
	NumeroCertificado string          `xml:"numeroCertificado" arca:"noVacio,maxLen=25"`
	MotivoAnulacion   MotivoAnulacion `xml:"motivoAnulacion" arca:"min=1,max=4"`
	// CodigoTrazabilidad es un texto libre de hasta 36 caracteres. Es opcional.
	CodigoTrazabilidad string `xml:"-"`
}

// encabezado son los primeros campos de los dos pedidos. La versión y el
// impuesto son fijos.
type encabezado struct {
	Version            int    `xml:"version"`
	CodigoTrazabilidad string `xml:"codigoTrazabilidad" arca:"opt,noVacio,maxLen=36"`
	Impuesto           int    `xml:"impuesto"`
}

func newEncabezado(codigoTrazabilidad string) encabezado {
	return encabezado{Version: 100, CodigoTrazabilidad: codigoTrazabilidad, Impuesto: 216} // IVA
}

type certificadoReq struct {
	encabezado
	Certificado
}

type anulacionReq struct {
	encabezado
	Anulacion
}

// CertificadoEmitido es el certificado que emitió ARCA. Con los dos datos se
// imprime desde el micrositio de SIRE.
type CertificadoEmitido struct {
	CertificadoNro  string `xml:"certificadoNro" arca:"req"`
	CodigoSeguridad string `xml:"codigoSeguridad" arca:"req"`
}

type numeroReq struct {
	NumeroCertificado string `xml:"numeroCertificado" arca:"pattern='^\\d{25}$',msg='debe tener 25 dígitos'"`
}

// ConsultaComprobante son los datos para buscar los certificados de un
// comprobante.
type ConsultaComprobante struct {
	// Periodo es el período fiscal, AAAAMM.
	Periodo         string          `xml:"periodo" arca:"pattern='^20\\d\\d(0[1-9]|1[0-2])$',msg='formato AAAAMM (ej: 202611)'"`
	TipoComprobante TipoComprobante `xml:"tipoComprobante" arca:"min=1,max=99"`
	// NumeroComprobante es el que se informó al emitir, con el mismo formato. En
	// los tipos que llevan COE, el manual no dice qué número va.
	NumeroComprobante string `xml:"numeroComprobante" arca:"noVacio"`
}

// CertificadoConsultado es un certificado como lo devuelve ARCA. El manual no
// dice qué datos vienen siempre: los que faltan quedan en cero. Las fechas son
// textos, en el formato AAAA-MM-DDThh:mm:ss.SSS-03:00.
type CertificadoConsultado struct {
	NumeroCertificado string `xml:"numeroCertificado"`
	// Formulario es "2005".
	Formulario          string `xml:"formulario"`
	Version             int    `xml:"version"`
	CUITAgenteRetencion string `xml:"cuitAgenteRetencion"`
	CodigoTrazabilidad  string `xml:"codigoTrazabilidad"`
	// Estado es, por ejemplo, "EMITIDO".
	Estado                            string          `xml:"estado"`
	FechaConsulta                     string          `xml:"fechaConsulta"`
	Impuesto                          int             `xml:"impuesto"`
	Regimen                           int             `xml:"regimen"`
	FechaRetencion                    string          `xml:"fechaRetencion"`
	Condicion                         Condicion       `xml:"condicion"`
	ImposibilidadRetencion            bool            `xml:"imposibilidadRetencion"`
	MotivoNoRetencion                 string          `xml:"motivoNoRetencion"`
	ImporteRetencion                  float64         `xml:"importeRetencion" arca:"dec=2"`
	ImporteBaseCalculo                float64         `xml:"importeBaseCalculo" arca:"dec=2"`
	RegimenExclusion                  bool            `xml:"regimenExclusion"`
	PorcentajeExclusion               float64         `xml:"porcentajeExclusion" arca:"dec=2"`
	FechaPublicacion                  string          `xml:"fechaPublicacion"`
	TipoComprobante                   TipoComprobante `xml:"tipoComprobante"`
	FechaComprobante                  string          `xml:"fechaComprobante"`
	NumeroComprobante                 string          `xml:"numeroComprobante"`
	COE                               string          `xml:"coe"`
	COEOriginal                       string          `xml:"coeOriginal"`
	CAE                               string          `xml:"cae"`
	ImporteComprobante                float64         `xml:"importeComprobante" arca:"dec=2"`
	MotivoEmisionNotaCredito          string          `xml:"motivoEmisionNotaCredito"`
	CUITRetenido                      string          `xml:"cuitRetenido"`
	NumeroCertificadoOriginal         string          `xml:"numeroCertificadoOriginal"`
	FechaRetencionCertificadoOriginal string          `xml:"fechaRetencionCertificadoOriginal"`
	ImporteCertificadoOriginal        *float64        `xml:"importeCertificadoOriginal" arca:"dec=2"`
	// MotivoAnulacion es 0 si el certificado no tiene uno.
	MotivoAnulacion MotivoAnulacion `xml:"motivoAnulacion"`
}

// Estado es el de los servidores de ARCA, con los datos del ambiente que informa
// SIRE.
type Estado struct {
	arca.ServiceStatus
	// Ambiente es el que respondió, por ejemplo "homologacion - 207". Sirve para
	// controlar que sea el correcto.
	Ambiente string
	// Fecha es la de la respuesta (AAAA-MM-DDThh:mm:ss.SSS-03:00).
	Fecha string
	// VCore y V2005 son las versiones de la aplicación y del formulario.
	VCore string
	V2005 string
}
