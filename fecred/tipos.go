package fecred

import "github.com/ramiidv/arca-sdks-go/common"

// Rol es el de la CUIT de la configuración en la operación.
type Rol string

// Roles.
const (
	RolEmisor   Rol = "Emisor"
	RolReceptor Rol = "Receptor"
)

// EstadoCtaCte es el estado de la cuenta corriente de una FCE. Si ARCA agrega un
// estado, las respuestas lo traen tal cual.
type EstadoCtaCte string

// Estados de una cuenta corriente.
const (
	CtaCteModificable     EstadoCtaCte = "Modificable"
	CtaCteAceptada        EstadoCtaCte = "Aceptada"
	CtaCteRechazada       EstadoCtaCte = "Rechazada"
	CtaCteCanceladaTotal  EstadoCtaCte = "CanceladaTotal"
	CtaCteInformadaAgDpto EstadoCtaCte = "InformadaAgDpto"
)

// EstadoComprobante es el estado de una factura o de una nota. Si ARCA agrega un
// estado, las respuestas lo traen tal cual.
type EstadoComprobante string

// Estados de un comprobante.
const (
	ComprobantePendienteRecepcion EstadoComprobante = "PendienteRecepcion"
	ComprobanteRecepcionado       EstadoComprobante = "Recepcionado"
	ComprobanteAceptado           EstadoComprobante = "Aceptado"
	ComprobanteRechazado          EstadoComprobante = "Rechazado"
	ComprobanteInformadaAgDpto    EstadoComprobante = "InformadaAgDpto"
)

// TipoFecha es la fecha por la que filtra un [FiltroFecha].
type TipoFecha string

// Fechas por las que se puede filtrar.
const (
	PorEmision           TipoFecha = "Emision"
	PorPuestaDisposicion TipoFecha = "PuestaDispo"
	PorVencimientoPago   TipoFecha = "VenPago"
	PorVencimientoAcep   TipoFecha = "VenAcep"
	PorAceptacion        TipoFecha = "Acep"
	// PorInformeAgente es la fecha en que se informó al Agente de Depósito
	// Colectivo.
	PorInformeAgente TipoFecha = "InfoAgDptoCltv"
)

// OpcionTransferencia es la forma de transferir una FCE.
type OpcionTransferencia string

// Opciones de transferencia.
const (
	// TransferenciaSCA es el Sistema de Circulación Abierta.
	TransferenciaSCA OpcionTransferencia = "SCA"
	// TransferenciaADC es el Agente de Depósito Colectivo.
	TransferenciaADC OpcionTransferencia = "ADC"
)

// TipoCancelacion dice si lo cancelado al aceptar una FCE es una parte o el
// total.
type TipoCancelacion string

// Tipos de cancelación.
const (
	CancelacionParcial TipoCancelacion = "PAR"
	CancelacionTotal   TipoCancelacion = "TOT"
)

// TipoAceptacion dice cómo se aceptó una FCE.
type TipoAceptacion string

// Tipos de aceptación.
const (
	// AceptacionTacita es la que se produce al vencer el plazo sin que el
	// comprador la acepte ni la rechace.
	AceptacionTacita TipoAceptacion = "Tacita"
	// AceptacionExpresa es la que registra el comprador.
	AceptacionExpresa TipoAceptacion = "Expresa"
)

// Resultado es el de una operación. El SDK devuelve los rechazos ("R") como un
// [*common.RechazoError].
type Resultado string

// Resultados de una operación aprobada.
const (
	ResultadoAprobado Resultado = "A"
	// ResultadoObservado es una operación aprobada con observaciones.
	ResultadoObservado Resultado = "O"
)

// CodigoDescripcion es un ítem de una tabla de ARCA, una forma de cancelación,
// un evento o una observación.
type CodigoDescripcion struct {
	Codigo      int    `xml:"codigo" arca:"req,min=0,max=32767"`
	Descripcion string `xml:"descripcion" arca:"req,minLen=1"`
}

// IDComprobante identifica una factura, una nota o un remito.
type IDComprobante struct {
	// CUITEmisor es la de quien lo emitió, con o sin guiones.
	CUITEmisor string `xml:"CUITEmisor" arca:"cuit,req,api=cuitEmisor"`
	CodTipoCmp int    `xml:"codTipoCmp" arca:"req,min=1,max=32767"`
	PtoVta     int    `xml:"ptoVta" arca:"req,min=1,max=99999"`
	NroCmp     int64  `xml:"nroCmp" arca:"req,min=1,max=99999999"`
}

// IDCtaCte identifica la cuenta corriente de una FCE, por su código o por la
// factura. En un pedido va uno solo de los dos.
type IDCtaCte struct {
	CodCtaCte string         `xml:"codCtaCte" arca:"id,opt"`
	IDFactura *IDComprobante `xml:"idFactura" arca:"opt"`
}

// FiltroFecha es un rango de fechas, con los dos extremos incluidos.
type FiltroFecha struct {
	Tipo  TipoFecha    `xml:"tipo" arca:"values=Emision|PuestaDispo|VenPago|VenAcep|Acep|InfoAgDptoCltv"`
	Desde common.Fecha `xml:"desde" arca:"fecha"`
	Hasta common.Fecha `xml:"hasta" arca:"fecha"`
}

// FiltroCtasCtes son los filtros de [Client.ConsultarCtasCtes]. Solo Rol es
// obligatorio.
type FiltroCtasCtes struct {
	Rol Rol `xml:"rolCUITRepresentada" arca:"api=rol,values=Emisor|Receptor"`
	// CUITContraparte es la de la otra parte, con o sin guiones.
	CUITContraparte string       `xml:"CUITContraparte" arca:"cuit,opt,api=cuitContraparte"`
	Fecha           *FiltroFecha `xml:"fecha" arca:"opt"`
	EstadoCtaCte    EstadoCtaCte `xml:"estadoCtaCte" arca:"opt,values=Modificable|Aceptada|Rechazada|CanceladaTotal|InformadaAgDpto"`
	// NroPagina es la página, desde 1.
	NroPagina           int                 `xml:"nroPagina" arca:"opt,min=1,max=32767"`
	OpcionTransferencia OpcionTransferencia `xml:"opcionTransferencia" arca:"opt,values=SCA|ADC"`
}

// FiltroComprobantes son los filtros de [Client.ConsultarComprobantes]. Solo Rol
// es obligatorio.
type FiltroComprobantes struct {
	Rol Rol `xml:"rolCUITRepresentada" arca:"api=rol,values=Emisor|Receptor"`
	// CUITContraparte es la de la otra parte, con o sin guiones.
	CUITContraparte string            `xml:"CUITContraparte" arca:"cuit,opt,api=cuitContraparte"`
	CodTipoCmp      int               `xml:"codTipoCmp" arca:"opt,min=1,max=32767"`
	EstadoCmp       EstadoComprobante `xml:"estadoCmp" arca:"opt,values=PendienteRecepcion|Recepcionado|Aceptado|Rechazado|InformadaAgDpto"`
	Fecha           *FiltroFecha      `xml:"fecha" arca:"opt"`
	CodCtaCte       string            `xml:"codCtaCte" arca:"id,opt"`
	EstadoCtaCte    EstadoCtaCte      `xml:"estadoCtaCte" arca:"opt,values=Modificable|Aceptada|Rechazada|CanceladaTotal|InformadaAgDpto"`
	// NroPagina es la página, desde 1.
	NroPagina int `xml:"nroPagina" arca:"opt,min=1,max=32767"`
}

// FiltroFacturasAgente son los filtros de [Client.ConsultarFacturasAgtDptoCltv],
// los dos opcionales.
type FiltroFacturasAgente struct {
	IDCtaCte *IDCtaCte    `xml:"idCtaCte" arca:"choice,opt"`
	Fecha    *FiltroFecha `xml:"filtroFecha" arca:"opt,api=fecha"`
}

// Retencion es una retención aplicada al aceptar una FCE.
type Retencion struct {
	CodTipo int     `xml:"codTipo" arca:"req,min=0,max=32767"`
	Importe float64 `xml:"importe" arca:"dec=2,req,min=0,max=9999999999999.99"`
	// Porcentaje es mayor a 0 y menor a 100.
	Porcentaje float64 `xml:"porcentaje" arca:"dec=2,req,min=0,minEx,max=99.99"`
	// DescMotivo es opcional, de 3 a 250 caracteres.
	DescMotivo string `xml:"descMotivo" arca:"opt,minLen=3,maxLen=250"`
}

// AjusteOperacion es un ajuste aplicado al aceptar una FCE.
type AjusteOperacion struct {
	// Codigo es el de [Client.ConsultarTiposAjustesOperacion].
	Codigo int `xml:"codigo" arca:"req,min=0,max=32767"`
	// Importe puede ser negativo.
	Importe float64 `xml:"importe" arca:"dec=2,req,min=-9999999999999.99,max=9999999999999.99"`
}

// MotivoRechazo es el motivo por el que se rechaza una FCE o una nota.
type MotivoRechazo struct {
	// CodMotivo y DescMotivo son los de [Client.ConsultarTiposMotivosRechazo].
	CodMotivo  int    `xml:"codMotivo" arca:"req,min=0,max=32767"`
	DescMotivo string `xml:"descMotivo" arca:"req,minLen=3,maxLen=250"`
	// Justificacion tiene de 3 a 250 caracteres.
	Justificacion string `xml:"justificacion" arca:"req,minLen=3,maxLen=250"`
}

// CuentaEnAgente es una cuenta en un Agente de Depósito Colectivo.
type CuentaEnAgente struct {
	// CUITAgente es la del agente, con o sin guiones.
	CUITAgente        string `xml:"cuitAgente" arca:"cuit,req"`
	RazonSocialAgente string `xml:"razonSocialAgente" arca:"opt,minLen=1"`
	// IDCuenta tiene de 3 a 20 caracteres.
	IDCuenta string `xml:"idCuenta" arca:"req,minLen=3,maxLen=20"`
	// Denominacion es opcional, de 3 a 250 caracteres.
	Denominacion string `xml:"denominacion" arca:"opt,minLen=3,maxLen=250"`
}

// ConfirmacionNota acepta o rechaza, al aceptar una FCE, una de sus notas de
// débito o crédito.
type ConfirmacionNota struct {
	Acepta bool          `xml:"acepta" arca:"siNo"`
	IDNota IDComprobante `xml:"idNota"`
}

// Aceptacion son los datos para aceptar una FCE. Son obligatorios IDCtaCte,
// SaldoAceptado, CodMoneda y CotizacionMonedaUlt. Los importes se redondean a 2
// decimales.
type Aceptacion struct {
	IDCtaCte         IDCtaCte           `xml:"idCtaCte" arca:"choice"`
	ConfirmarNotasDC []ConfirmacionNota `xml:"arrayConfirmarNotasDC>confirmarNota" arca:"opt,api=confirmarNotasDC"`
	// FormasCancelacion, TipoCancelacion e ImporteCancelado van juntos (ver
	// [Client.ConsultarTiposFormasCancelacion]).
	FormasCancelacion []CodigoDescripcion `xml:"arrayFormasCancelacion>codigoDescripcion" arca:"opt,api=formasCancelacion"`
	// Retenciones va junto con ImporteTotalRetPesos.
	Retenciones          []Retencion       `xml:"arrayRetenciones>retencion" arca:"opt,api=retenciones"`
	AjustesOperacion     []AjusteOperacion `xml:"arrayAjustesOperacion>ajuste" arca:"opt,api=ajustesOperacion"`
	TipoCancelacion      TipoCancelacion   `xml:"tipoCancelacion" arca:"opt,values=PAR|TOT"`
	ImporteCancelado     float64           `xml:"importeCancelado" arca:"dec=2,opt,min=0,max=9999999999999.99"`
	ImporteTotalRetPesos float64           `xml:"importeTotalRetPesos" arca:"dec=2,opt,min=0,max=9999999999999.99"`
	ImporteEmbargoPesos  float64           `xml:"importeEmbargoPesos" arca:"dec=2,opt,min=0,max=9999999999999.99"`
	// SaldoAceptado es obligatorio aunque sea 0: es un puntero para que no se
	// acepte un saldo 0 por olvido.
	SaldoAceptado *float64 `xml:"saldoAceptado" arca:"dec=2,min=0,max=9999999999999.99"`
	// CodMoneda y CotizacionMonedaUlt son los de la cuenta corriente (ver
	// [Client.ConsultarCtaCte]). En pesos ("PES"), la cotización es 1.
	CodMoneda           string  `xml:"codMoneda" arca:"minLen=1"`
	CotizacionMonedaUlt float64 `xml:"cotizacionMonedaUlt" arca:"dec=6,min=0,minEx"`
	// InformaCBU es true si se informa CBUComprador.
	InformaCBU *bool `xml:"informaCBU" arca:"siNo,opt"`
	// CBUComprador tiene 22 dígitos.
	CBUComprador string `xml:"CBUComprador" arca:"opt,api=cbuComprador,pattern='^\\d{22}$',msg='debe tener 22 dígitos'"`
}

// Avisos son los datos informativos que pueden acompañar a una respuesta.
type Avisos struct {
	// Evento es un aviso general de ARCA. Es nil si no hay.
	Evento        *CodigoDescripcion  `xml:"evento"`
	Observaciones []CodigoDescripcion `xml:"arrayObservaciones>codigoDescripcion" arca:"api=observaciones"`
}

// MontoObligado es la respuesta de [Client.ConsultarMontoObligadoRecepcion].
type MontoObligado struct {
	// Obligado es nil si ARCA no lo informa: el motivo está en Observaciones.
	Obligado *bool `xml:"obligado" arca:"siNo"`
	// MontoDesde es el monto desde el que la FCE es obligatoria, o nil si ARCA no
	// lo informa.
	MontoDesde    *float64            `xml:"montoDesde" arca:"dec=2"`
	Observaciones []CodigoDescripcion `xml:"arrayObservacion>codigoDescripcion" arca:"api=observaciones"`
}

// CambioEstado es un estado de una cuenta corriente o de un comprobante, y
// cuándo pasó a tenerlo.
type CambioEstado[E EstadoCtaCte | EstadoComprobante] struct {
	Estado E `xml:"estado" arca:"req"`
	// FechaHoraEstado es como la envía ARCA (2026-11-01T10:00:00-03:00).
	FechaHoraEstado string `xml:"fechaHoraEstado" arca:"req"`
}

// InfoCtaCte es el resumen de una cuenta corriente.
type InfoCtaCte struct {
	CodCtaCte        string                     `xml:"codCtaCte" arca:"id,req"`
	EstadoCtaCte     CambioEstado[EstadoCtaCte] `xml:"estadoCtaCte" arca:"req"`
	IDFacturaCredito IDComprobante              `xml:"idFacturaCredito" arca:"req"`
	ImporteTotalFC   float64                    `xml:"importeTotalFC" arca:"dec=2,req"`
	Saldo            float64                    `xml:"saldo" arca:"dec=2,req"`
	// SaldoAceptado es nil si ARCA no lo informa.
	SaldoAceptado       *float64            `xml:"saldoAceptado" arca:"dec=2"`
	CodMoneda           string              `xml:"codMoneda" arca:"req"`
	OpcionTransferencia OpcionTransferencia `xml:"opcionTransferencia" arca:"req"`
}

// PaginaCtasCtes es una página de [Client.ConsultarCtasCtes].
type PaginaCtasCtes struct {
	CtasCtes  []InfoCtaCte `xml:"arrayInfosCtaCte>infoCtaCte" arca:"api=ctasCtes"`
	NroPagina int          `xml:"nroPagina"`
	// HayMas dice si hay más páginas.
	HayMas bool `xml:"hayMas" arca:"siNo"`
	Avisos
}

// PaginaComprobantes es una página de [Client.ConsultarComprobantes].
type PaginaComprobantes struct {
	Comprobantes []Comprobante `xml:"arrayComprobantes>comprobante" arca:"api=comprobantes"`
	NroPagina    int           `xml:"nroPagina"`
	// HayMas dice si hay más páginas.
	HayMas bool `xml:"hayMas" arca:"siNo"`
	Avisos
}

// DetalleCtaCte es la respuesta de [Client.ConsultarCtaCte].
type DetalleCtaCte struct {
	// CtaCte es nil si ARCA no la devuelve: el motivo está en Evento o en
	// Observaciones.
	CtaCte *CuentaCorriente `xml:"ctaCte"`
	Avisos
}

// CuentaCorriente es lo que registra ARCA de una FCE. Los importes opcionales
// son 0 si ARCA no los informa.
type CuentaCorriente struct {
	CodCtaCte            string                     `xml:"codCtaCte" arca:"id,req"`
	EstadoCtaCte         CambioEstado[EstadoCtaCte] `xml:"estadoCtaCte" arca:"req"`
	Factura              Comprobante                `xml:"factura" arca:"req"`
	NotasDCAsociadas     []Comprobante              `xml:"arrayNotasDCAsociadas>comprobante" arca:"api=notasDCAsociadas"`
	FormasCancelacion    []CodigoDescripcion        `xml:"arrayFormasCancelacion>codigoDescripcion" arca:"api=formasCancelacion"`
	Retenciones          []Retencion                `xml:"arrayRetenciones>retencion" arca:"api=retenciones"`
	AjustesOperacion     []AjusteOperacion          `xml:"arrayAjustesOperacion>ajuste" arca:"api=ajustesOperacion"`
	ImporteInicial       float64                    `xml:"importeInicial" arca:"dec=2,req"`
	ImporteTotalNotasDC  float64                    `xml:"importeTotalNotasDC" arca:"dec=2"`
	ImporteCancelado     float64                    `xml:"importeCancelado" arca:"dec=2"`
	ImporteTotalRetPesos float64                    `xml:"importeTotalRetPesos" arca:"dec=2"`
	ImporteEmbargoPesos  float64                    `xml:"importeEmbargoPesos" arca:"dec=2"`
	// SaldoAceptado es nil si ARCA no lo informa.
	SaldoAceptado       *float64 `xml:"saldoAceptado" arca:"dec=2"`
	Saldo               float64  `xml:"saldo" arca:"dec=2,req"`
	CodMoneda           string   `xml:"codMoneda" arca:"req"`
	CotizacionMonedaUlt float64  `xml:"cotizacionMonedaUlt" arca:"dec=6,req"`
}

// Comprobante es una factura o una nota. Las fechas son como las envía ARCA
// (YYYY-MM-DD). Los campos que ARCA no informa tienen el valor cero.
type Comprobante struct {
	CUITEmisor       string `xml:"cuitEmisor" arca:"cuit,req"`
	RazonSocialEmi   string `xml:"razonSocialEmi" arca:"req"`
	CodTipoCmp       int    `xml:"codTipoCmp" arca:"req"`
	PtoVta           int    `xml:"ptovta" arca:"req,api=ptoVta"`
	NroCmp           int64  `xml:"nroCmp" arca:"req"`
	CUITReceptor     string `xml:"cuitReceptor" arca:"cuit,req"`
	RazonSocialRecep string `xml:"razonSocialRecep" arca:"req"`
	// TipoCodAuto es "E" si CodAutorizacion es un CAE, o "A" si es un CAEA.
	TipoCodAuto            string                          `xml:"tipoCodAuto" arca:"req"`
	CodAutorizacion        string                          `xml:"codAutorizacion" arca:"id,req"`
	FechaEmision           string                          `xml:"fechaEmision" arca:"req"`
	FechaPuestaDispo       string                          `xml:"fechaPuestaDispo"`
	FechaVenPago           string                          `xml:"fechaVenPago"`
	FechaVenAcep           string                          `xml:"fechaVenAcep"`
	ImporteTotal           float64                         `xml:"importeTotal" arca:"dec=2,req"`
	CodMoneda              string                          `xml:"codMoneda" arca:"req"`
	CotizacionMoneda       float64                         `xml:"cotizacionMoneda" arca:"dec=6,req"`
	CBUEmisor              string                          `xml:"CBUEmisor" arca:"api=cbuEmisor"`
	AliasEmisor            string                          `xml:"AliasEmisor" arca:"api=aliasEmisor"`
	EsAnulacion            *bool                           `xml:"esAnulacion" arca:"siNo"`
	EsPostAceptacion       *bool                           `xml:"esPostAceptacion" arca:"siNo"`
	IDComprobanteAsociado  *IDComprobante                  `xml:"idComprobanteAsociado"`
	ReferenciasComerciales []string                        `xml:"referenciasComerciales>texto"`
	SubtotalesIVA          []SubtotalIVA                   `xml:"arraySubtotalesIVA>subtotalIVA" arca:"api=subtotalesIVA"`
	OtrosTributos          []OtroTributo                   `xml:"arrayOtrosTributos>otroTributo" arca:"api=otrosTributos"`
	Items                  []Item                          `xml:"arrayItems>item" arca:"api=items"`
	DatosGenerales         string                          `xml:"datosGenerales"`
	DatosComerciales       string                          `xml:"datosComerciales"`
	LeyendaComercial       string                          `xml:"leyendaComercial"`
	CodCtaCte              string                          `xml:"codCtaCte" arca:"id,req"`
	Estado                 CambioEstado[EstadoComprobante] `xml:"estado" arca:"req"`
	TipoAcep               TipoAceptacion                  `xml:"tipoAcep"`
	FechaHoraAcep          string                          `xml:"fechaHoraAcep"`
	MotivosRechazo         []MotivoRechazo                 `xml:"arrayMotivosRechazo>motivoRechazo" arca:"api=motivosRechazo"`
	OpcionTransferencia    OpcionTransferencia             `xml:"opcionTransferencia"`
	InfoTransferencia      *InfoTransferencia              `xml:"infoTransferencia" arca:"choice"`
}

// SubtotalIVA es el IVA de un comprobante para una alícuota.
type SubtotalIVA struct {
	Codigo        int     `xml:"codigo" arca:"req"`
	BaseImponible float64 `xml:"baseImponible" arca:"dec=2,req"`
	Importe       float64 `xml:"importe" arca:"dec=2,req"`
}

// OtroTributo es un tributo de un comprobante que no es IVA.
type OtroTributo struct {
	Codigo        int     `xml:"codigo" arca:"req"`
	Detalle       string  `xml:"detalle"`
	BaseImponible float64 `xml:"baseImponible" arca:"dec=2,req"`
	Importe       float64 `xml:"importe" arca:"dec=2,req"`
}

// Item es un renglón de un comprobante.
type Item struct {
	Orden               int     `xml:"orden" arca:"req"`
	UnidadesMtx         int     `xml:"unidadesMtx"`
	CodigoMtx           string  `xml:"codigoMtx"`
	Codigo              string  `xml:"codigo"`
	Descripcion         string  `xml:"descripcion" arca:"req"`
	CodNomMercosur      string  `xml:"codNomMercosur"`
	Cantidad            float64 `xml:"cantidad" arca:"dec=6"`
	CodigoUnidadMedida  int     `xml:"codigoUnidadMedida"`
	PrecioUnitario      float64 `xml:"precioUnitario" arca:"dec=2"`
	ImporteBonificacion float64 `xml:"importeBonificacion" arca:"dec=2"`
	CodigoCondicionIVA  int     `xml:"codigoCondicionIVA" arca:"req"`
	ImporteIVA          float64 `xml:"importeIVA" arca:"dec=2"`
	ImporteItem         float64 `xml:"importeItem" arca:"dec=2,req"`
}

// InfoTransferencia son los datos de la transferencia de una FCE aceptada, según
// su [OpcionTransferencia].
type InfoTransferencia struct {
	InfoAgtDptoCltv *InfoAgente `xml:"infoAgtDptoCltv" arca:"opt"`
	InfoSCA         *InfoSCA    `xml:"infoSCA" arca:"opt"`
}

// InfoAgente son los datos de una factura informada a un Agente de Depósito
// Colectivo.
type InfoAgente struct {
	FechaInfo    string         `xml:"fechaInfo" arca:"req"`
	CtaAgente    CuentaEnAgente `xml:"ctaAgente" arca:"req"`
	Recibida     bool           `xml:"recibida" arca:"siNo,req"`
	FechaLectura string         `xml:"fechaLectura"`
	FechaRecep   string         `xml:"fechaRecep"`
	// Aceptada dice si el agente la aceptó. Es nil si ARCA no lo informa.
	Aceptada          *bool  `xml:"aceptada" arca:"siNo"`
	MotivoRechazo     string `xml:"motivoRechazo"`
	IDPagoAgtDptoCltv string `xml:"idPagoAgtDptoCltv"`
	CBUAgtDptoCltv    string `xml:"CBUAgtDptoCltv" arca:"api=cbuAgtDptoCltv"`
}

// InfoSCA son los datos de una factura en el Sistema de Circulación Abierta.
type InfoSCA struct {
	FechaAceptacionFactura string `xml:"fechaAceptacionFactura" arca:"req"`
	InformaCBUReceptor     bool   `xml:"informaCBUReceptor" arca:"siNo,req"`
	CBUReceptor            string `xml:"CBUReceptor" arca:"api=cbuReceptor"`
	// CBUValidada es nil si ARCA no lo informa.
	CBUValidada     *bool  `xml:"CBUValidada" arca:"siNo,api=cbuValidada"`
	FechaLecturaSCA string `xml:"fechaLecturaSCA"`
}

// HistorialComprobante es la respuesta de
// [Client.ConsultarHistorialEstadosComprobante].
type HistorialComprobante struct {
	IDComprobante IDComprobante                     `xml:"idComprobante" arca:"req"`
	Estados       []CambioEstado[EstadoComprobante] `xml:"arrayHistorialEstados>estadoHistorico" arca:"req,api=estados"`
}

// HistorialCtaCte es la respuesta de [Client.ConsultarHistorialEstadosCtaCte].
type HistorialCtaCte struct {
	IDCtaCte IDCtaCte                     `xml:"idCtaCte" arca:"choice,req"`
	Estados  []CambioEstado[EstadoCtaCte] `xml:"arrayHistorialEstados>estadoHistorico" arca:"req,api=estados"`
}

// Operacion es el resultado de una operación aprobada sobre una FCE.
type Operacion struct {
	Resultado Resultado `xml:"resultado" arca:"req,values=A|O|R"`
	IDCtaCte  IDCtaCte  `xml:"idCtaCte" arca:"choice,req"`
	Avisos
}

// OperacionNota es el resultado de [Client.RechazarNotaDC], aprobado.
type OperacionNota struct {
	IDComprobante IDComprobante `xml:"idComprobante" arca:"req"`
	Resultado     Resultado     `xml:"resultado" arca:"req,values=A|O|R"`
	Avisos
}

// CuentasEnAgente es la respuesta de [Client.ConsultarCuentasEnAgtDptoCltv].
type CuentasEnAgente struct {
	Cuentas       []CuentaEnAgente    `xml:"arrayCuentasEnAgente>cuentaEnAgente" arca:"api=cuentas"`
	Observaciones []CodigoDescripcion `xml:"arrayObservacion>codigoDescripcion" arca:"api=observaciones"`
}

// FacturasAgente es la respuesta de [Client.ConsultarFacturasAgtDptoCltv].
type FacturasAgente struct {
	Facturas []FacturaInformada `xml:"arrayFacturasAgtDptoCltv>facturaInformada" arca:"api=facturas"`
	Avisos
}

// FacturaInformada es una factura informada a un Agente de Depósito Colectivo.
type FacturaInformada struct {
	IDFactura       IDComprobante `xml:"idFactura" arca:"req"`
	InfoAgtDptoCltv InfoAgente    `xml:"infoAgtDptoCltv" arca:"req"`
}

// TipoRetencion es el porcentaje de retención de una jurisdicción.
type TipoRetencion struct {
	CodigoJurisdiccion      int     `xml:"codigoJurisdiccion" arca:"req"`
	DescripcionJurisdiccion string  `xml:"descripcionJurisdiccion" arca:"req"`
	PorcentajeRetencion     float64 `xml:"porcentajeRetencion" arca:"dec=2,req"`
}

// Pedidos, sin authRequest.

type montoObligadoReq struct {
	CUITConsultada string       `xml:"cuitConsultada" arca:"cuit"`
	FechaEmision   common.Fecha `xml:"fechaEmision" arca:"fecha"`
}

type idComprobanteReq struct {
	IDComprobante IDComprobante `xml:"idComprobante"`
}

type idCtaCteReq struct {
	IDCtaCte IDCtaCte `xml:"idCtaCte" arca:"choice"`
}

type rechazarFECredReq struct {
	IDCtaCte IDCtaCte        `xml:"idCtaCte" arca:"choice"`
	Motivos  []MotivoRechazo `xml:"arrayMotivosRechazo>motivoRechazo" arca:"api=motivos"`
}

type rechazarNotaDCReq struct {
	IDComprobante IDComprobante   `xml:"idComprobante"`
	Motivos       []MotivoRechazo `xml:"arrayMotivosRechazo>motivoRechazo" arca:"api=motivos"`
}

type cancelacionTotalReq struct {
	IDCtaCte           IDCtaCte            `xml:"idCtaCte" arca:"choice"`
	FormasCancelacion  []CodigoDescripcion `xml:"arrayFormasCancelacion>codigoDescripcion" arca:"api=formasCancelacion"`
	ImporteCancelacion float64             `xml:"importeCancelacion" arca:"dec=2,min=0,max=9999999999999.99"`
}

type opcionTransferenciaReq struct {
	IDCtaCte            IDCtaCte            `xml:"idCtaCte" arca:"choice"`
	OpcionTransferencia OpcionTransferencia `xml:"opcionTransferencia" arca:"values=SCA|ADC"`
}

type informarFacturaReq struct {
	IDCtaCte  IDCtaCte       `xml:"idCtaCte" arca:"choice"`
	CtaAgente CuentaEnAgente `xml:"ctaAgente"`
}

// sinParametros es el pedido de las operaciones que solo llevan authRequest.
type sinParametros struct{}

// Respuestas de las operaciones que devuelven solo una lista.

type remitosResp struct {
	Remitos []IDComprobante `xml:"arrayIdsRemitos>idsComprobantes" arca:"api=remitos"`
}

type tiposRetencionesResp struct {
	Tipos []TipoRetencion `xml:"arrayTiposRetenciones>tipoRetencion" arca:"api=tipos"`
}

type codigosResp struct {
	Codigos []CodigoDescripcion `xml:"arrayCodigoDescripcion>codigoDescripcion" arca:"api=codigos"`
}

// observacionesResp son las observaciones de una respuesta con errores.
type observacionesResp struct {
	Observaciones []CodigoDescripcion `xml:"arrayObservaciones>codigoDescripcion" arca:"api=observaciones"`
}
