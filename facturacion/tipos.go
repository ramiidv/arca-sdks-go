package facturacion

import "github.com/ramiidv/arca-sdks-go/common"

// Mensaje es un error, una observación o un evento de ARCA.
type Mensaje struct {
	Code int    `xml:"Code" arca:"req,api=code"`
	Msg  string `xml:"Msg" arca:"api=msg"`
}

// AlicuotaIva es el importe de IVA de una alícuota.
type AlicuotaIva struct {
	ID IvaTipo `xml:"Id" arca:"req,api=id"`
	// BaseImp es la base imponible.
	BaseImp float64 `xml:"BaseImp" arca:"dec=2,req,api=baseImp"`
	// Importe es el IVA.
	Importe float64 `xml:"Importe" arca:"dec=2,req,api=importe"`
}

// Tributo es un tributo distinto del IVA. Los importes y la alícuota no pueden
// ser negativos y se redondean a 2 decimales.
type Tributo struct {
	ID TributoTipo `xml:"Id" arca:"req,api=id"`
	// Desc es la descripción (opcional).
	Desc    string  `xml:"Desc" arca:"opt,api=desc"`
	BaseImp float64 `xml:"BaseImp" arca:"dec=2,req,api=baseImp"`
	Alic    float64 `xml:"Alic" arca:"dec=2,req,api=alic"`
	Importe float64 `xml:"Importe" arca:"dec=2,req,api=importe"`
}

// Opcional es un dato opcional de un comprobante (ver [Client.TiposOpcional]).
type Opcional struct {
	ID    string `xml:"Id" arca:"api=id"`
	Valor string `xml:"Valor" arca:"api=valor"`
}

// Comprador es uno de los receptores de un comprobante con varios.
type Comprador struct {
	// DocTipo es CUIT, CUIL o CDI.
	DocTipo common.DocTipo `xml:"DocTipo" arca:"req,api=docTipo"`
	DocNro  int64          `xml:"DocNro" arca:"min=0,req,api=docNro"`
	// Porcentaje de titularidad (más de 0, con 2 decimales).
	Porcentaje float64 `xml:"Porcentaje" arca:"dec=2,req,api=porcentaje"`
}

// PeriodoAsociado es el período al que se refiere una nota de crédito o de
// débito que no asocia comprobantes.
type PeriodoAsociado struct {
	Desde common.Fecha `xml:"FchDesde" arca:"fecha8,api=fchDesde"`
	Hasta common.Fecha `xml:"FchHasta" arca:"fecha8,api=fchHasta"`
}

// ComprobanteRef identifica otro comprobante: el original de una nota o uno
// asociado.
type ComprobanteRef struct {
	Tipo   CbteTipo `xml:"Tipo" arca:"api=tipo"`
	PtoVta int      `xml:"PtoVta" arca:"api=ptoVta"`
	Nro    int64    `xml:"Nro" arca:"min=0,api=nro"`
	// CUIT del emisor. Obligatoria en las notas FCE (validación 10151).
	CUIT string `xml:"Cuit" arca:"opt,api=cuit"`
	// Fecha del comprobante. Obligatoria en las notas FCE (validación 10158).
	Fecha common.Fecha `xml:"CbteFch" arca:"fecha8,opt,api=cbteFch"`
}

// Actividad es una actividad del emisor (ver [Client.Actividades]).
type Actividad struct {
	ID int64 `xml:"Id" arca:"min=0,req,api=id"`
}

// Detalle son los datos de un comprobante tal como van en FECAESolicitar
// (FECAEDetRequest). Para emitir sin armarlo a mano, ver [Client.Facturar].
type Detalle struct {
	Concepto  Concepto       `xml:"Concepto" arca:"api=concepto"`
	DocTipo   common.DocTipo `xml:"DocTipo" arca:"api=docTipo"`
	DocNro    int64          `xml:"DocNro" arca:"min=0,api=docNro"`
	CbteDesde int64          `xml:"CbteDesde" arca:"min=0,api=cbteDesde"`
	CbteHasta int64          `xml:"CbteHasta" arca:"min=0,api=cbteHasta"`
	CbteFch   common.Fecha   `xml:"CbteFch" arca:"fecha8,api=cbteFch"`
	ImpTotal  float64        `xml:"ImpTotal" arca:"dec=2,api=impTotal"`
	// ImpTotConc es el importe no gravado.
	ImpTotConc float64 `xml:"ImpTotConc" arca:"dec=2,api=impTotConc"`
	// ImpNeto es el neto gravado.
	ImpNeto float64 `xml:"ImpNeto" arca:"dec=2,api=impNeto"`
	// ImpOpEx es el importe exento.
	ImpOpEx float64 `xml:"ImpOpEx" arca:"dec=2,api=impOpEx"`
	// ImpTrib es la suma de los tributos.
	ImpTrib float64 `xml:"ImpTrib" arca:"dec=2,api=impTrib"`
	// ImpIVA es la suma del IVA.
	ImpIVA float64 `xml:"ImpIVA" arca:"dec=2,api=impIva"`
	// FchServDesde y FchServHasta van con los conceptos 2 y 3.
	FchServDesde common.Fecha `xml:"FchServDesde" arca:"fecha8,opt,api=fchServDesde"`
	FchServHasta common.Fecha `xml:"FchServHasta" arca:"fecha8,opt,api=fchServHasta"`
	// FchVtoPago va con los conceptos 2 y 3 y en las facturas FCE.
	FchVtoPago common.Fecha `xml:"FchVtoPago" arca:"fecha8,opt,api=fchVtoPago"`
	MonID      string       `xml:"MonId" arca:"api=monId"`
	// MonCotiz es 1 para pesos. Es obligatoria salvo en moneda extranjera con
	// CanMisMonExt "S" (validación 10038).
	MonCotiz float64 `xml:"MonCotiz" arca:"dec=6,opt,api=monCotiz"`
	// CanMisMonExt indica si se cancela en la misma moneda extranjera: "S" o
	// "N". En pesos no va, o va "N" (validación 10241).
	CanMisMonExt string `xml:"CanMisMonExt" arca:"opt,api=canMisMonExt"`
	// CondicionIVAReceptor es obligatoria según la RG 5616 (validación 10246),
	// también para un consumidor final.
	CondicionIVAReceptor common.CondicionIva `xml:"CondicionIVAReceptorId" arca:"opt,api=condicionIvaReceptorId"`
	CbtesAsoc            []ComprobanteRef    `xml:"CbtesAsoc>CbteAsoc" arca:"opt,api=cbtesAsoc"`
	Tributos             []Tributo           `xml:"Tributos>Tributo" arca:"opt,api=tributos"`
	IVA                  []AlicuotaIva       `xml:"Iva>AlicIva" arca:"opt,api=iva"`
	Opcionales           []Opcional          `xml:"Opcionales>Opcional" arca:"opt,api=opcionales"`
	Compradores          []Comprador         `xml:"Compradores>Comprador" arca:"opt,api=compradores"`
	// PeriodoAsoc va solo en notas, en lugar de CbtesAsoc.
	PeriodoAsoc *PeriodoAsociado `xml:"PeriodoAsoc" arca:"opt,api=periodoAsoc"`
	Actividades []Actividad      `xml:"Actividades>Actividad" arca:"opt,api=actividades"`
}

// SolicitudCAE es un pedido de CAE para uno o más comprobantes del mismo punto
// de venta y tipo.
type SolicitudCAE struct {
	PtoVta   int
	CbteTipo CbteTipo
	Detalles []Detalle
}

// DetalleCAEA son los datos de un comprobante emitido con CAEA tal como van en
// FECAEARegInformativo (FECAEADetRequest).
type DetalleCAEA struct {
	Detalle
	CAEA string `xml:"CAEA" arca:"pattern=^\\d{14}$,api=caea"`
	// CbteFchHsGen es la fecha y hora en que se generó el comprobante, como
	// yyyymmddhhmmss en hora de Argentina (RG 5782, validación 1440).
	CbteFchHsGen string `xml:"CbteFchHsGen" arca:"pattern=^\\d{14}$,api=cbteFchHsGen"`
}

// SolicitudCAEA informa uno o más comprobantes emitidos con CAEA, del mismo
// punto de venta y tipo.
type SolicitudCAEA struct {
	PtoVta   int
	CbteTipo CbteTipo
	Detalles []DetalleCAEA
}

// CabeceraRespuesta es la cabecera de la respuesta a una emisión (FeCabResp).
type CabeceraRespuesta struct {
	CUIT       int64    `xml:"Cuit" arca:"int,req,api=cuit"`
	PtoVta     int      `xml:"PtoVta" arca:"req,api=ptoVta"`
	CbteTipo   CbteTipo `xml:"CbteTipo" arca:"req,api=cbteTipo"`
	FchProceso string   `xml:"FchProceso" arca:"api=fchProceso"`
	CantReg    int      `xml:"CantReg" arca:"req,api=cantReg"`
	// Resultado es "A" (aprobado), "R" (rechazado) o "P" (en un lote, algunos
	// aprobados y otros no).
	Resultado string `xml:"Resultado" arca:"req,api=resultado"`
	Reproceso string `xml:"Reproceso" arca:"api=reproceso"`
}

// DetalleRespuesta es el resultado de un comprobante.
type DetalleRespuesta struct {
	Concepto  Concepto       `xml:"Concepto" arca:"req,api=concepto"`
	DocTipo   common.DocTipo `xml:"DocTipo" arca:"req,api=docTipo"`
	DocNro    int64          `xml:"DocNro" arca:"req,api=docNro"`
	CbteDesde int64          `xml:"CbteDesde" arca:"req,api=cbteDesde"`
	CbteHasta int64          `xml:"CbteHasta" arca:"req,api=cbteHasta"`
	CbteFch   string         `xml:"CbteFch" arca:"api=cbteFch"`
	// Resultado es "A" (aprobado) o "R" (rechazado).
	Resultado     string    `xml:"Resultado" arca:"req,api=resultado"`
	Observaciones []Mensaje `xml:"Observaciones>Obs" arca:"api=observaciones"`
}

// DetalleRespuestaCAE es el resultado de un comprobante en
// [Client.SolicitarCAE].
type DetalleRespuestaCAE struct {
	DetalleRespuesta
	CAE string `xml:"CAE" arca:"api=cae"`
	// CAEFchVto es el vencimiento del CAE (YYYYMMDD).
	CAEFchVto string `xml:"CAEFchVto" arca:"api=caeFchVto"`
}

// DetalleRespuestaCAEA es el resultado de un comprobante en
// [Client.RegistrarCAEA].
type DetalleRespuestaCAEA struct {
	DetalleRespuesta
	CAEA string `xml:"CAEA" arca:"api=caea"`
}

// RespuestaCAE es la respuesta de FECAESolicitar.
type RespuestaCAE struct {
	// Cabecera nunca es nil en una respuesta de [Client.SolicitarCAE].
	Cabecera *CabeceraRespuesta    `xml:"FeCabResp" arca:"api=feCabResp"`
	Detalles []DetalleRespuestaCAE `xml:"FeDetResp>FECAEDetResponse" arca:"api=feDetResp"`
	// Eventos son avisos generales de ARCA: no afectan el resultado.
	Eventos []Mensaje `xml:"Events>Evt" arca:"api=events"`
}

// RespuestaCAEA es la respuesta de FECAEARegInformativo.
type RespuestaCAEA struct {
	// Cabecera nunca es nil en una respuesta de [Client.RegistrarCAEA].
	Cabecera *CabeceraRespuesta     `xml:"FeCabResp" arca:"api=feCabResp"`
	Detalles []DetalleRespuestaCAEA `xml:"FeDetResp>FECAEADetResponse" arca:"api=feDetResp"`
	// Eventos son avisos generales de ARCA: no afectan el resultado.
	Eventos []Mensaje `xml:"Events>Evt" arca:"api=events"`
}

// ComprobanteAsociado es un comprobante asociado a uno consultado, con los
// textos tal como los devolvió ARCA.
type ComprobanteAsociado struct {
	Tipo    CbteTipo `xml:"Tipo" arca:"req,api=tipo"`
	PtoVta  int      `xml:"PtoVta" arca:"req,api=ptoVta"`
	Nro     int64    `xml:"Nro" arca:"req,api=nro"`
	CUIT    string   `xml:"Cuit" arca:"api=cuit"`
	CbteFch string   `xml:"CbteFch" arca:"api=cbteFch"`
}

// PeriodoConsultado es el período asociado de un comprobante consultado
// (YYYYMMDD).
type PeriodoConsultado struct {
	FchDesde string `xml:"FchDesde" arca:"api=fchDesde"`
	FchHasta string `xml:"FchHasta" arca:"api=fchHasta"`
}

// ComprobanteConsultado son los datos de un comprobante que tiene ARCA
// (FECompConsultar). Las fechas son textos YYYYMMDD, vacíos si no vinieron.
type ComprobanteConsultado struct {
	Concepto             Concepto              `xml:"Concepto" arca:"req,api=concepto"`
	DocTipo              common.DocTipo        `xml:"DocTipo" arca:"req,api=docTipo"`
	DocNro               int64                 `xml:"DocNro" arca:"req,api=docNro"`
	CbteDesde            int64                 `xml:"CbteDesde" arca:"req,api=cbteDesde"`
	CbteHasta            int64                 `xml:"CbteHasta" arca:"req,api=cbteHasta"`
	CbteFch              string                `xml:"CbteFch" arca:"api=cbteFch"`
	ImpTotal             float64               `xml:"ImpTotal" arca:"double,req,api=impTotal"`
	ImpTotConc           float64               `xml:"ImpTotConc" arca:"double,req,api=impTotConc"`
	ImpNeto              float64               `xml:"ImpNeto" arca:"double,req,api=impNeto"`
	ImpOpEx              float64               `xml:"ImpOpEx" arca:"double,req,api=impOpEx"`
	ImpTrib              float64               `xml:"ImpTrib" arca:"double,req,api=impTrib"`
	ImpIVA               float64               `xml:"ImpIVA" arca:"double,req,api=impIva"`
	FchServDesde         string                `xml:"FchServDesde" arca:"api=fchServDesde"`
	FchServHasta         string                `xml:"FchServHasta" arca:"api=fchServHasta"`
	FchVtoPago           string                `xml:"FchVtoPago" arca:"api=fchVtoPago"`
	MonID                string                `xml:"MonId" arca:"api=monId"`
	MonCotiz             float64               `xml:"MonCotiz" arca:"double,api=monCotiz"`
	CanMisMonExt         string                `xml:"CanMisMonExt" arca:"api=canMisMonExt"`
	CondicionIVAReceptor common.CondicionIva   `xml:"CondicionIVAReceptorId" arca:"api=condicionIvaReceptorId"`
	CbtesAsoc            []ComprobanteAsociado `xml:"CbtesAsoc>CbteAsoc" arca:"api=cbtesAsoc"`
	Tributos             []Tributo             `xml:"Tributos>Tributo" arca:"api=tributos"`
	IVA                  []AlicuotaIva         `xml:"Iva>AlicIva" arca:"api=iva"`
	Opcionales           []Opcional            `xml:"Opcionales>Opcional" arca:"api=opcionales"`
	Compradores          []Comprador           `xml:"Compradores>Comprador" arca:"api=compradores"`
	PeriodoAsoc          *PeriodoConsultado    `xml:"PeriodoAsoc" arca:"api=periodoAsoc"`
	Actividades          []Actividad           `xml:"Actividades>Actividad" arca:"api=actividades"`
	// Resultado es "A" (aprobado) o "R" (rechazado).
	Resultado string `xml:"Resultado" arca:"api=resultado"`
	// CodAutorizacion es el CAE o el CAEA, según EmisionTipo.
	CodAutorizacion string `xml:"CodAutorizacion" arca:"api=codAutorizacion"`
	EmisionTipo     string `xml:"EmisionTipo" arca:"api=emisionTipo"`
	// FchVto es el vencimiento del CAE o del CAEA.
	FchVto        string    `xml:"FchVto" arca:"api=fchVto"`
	FchProceso    string    `xml:"FchProceso" arca:"api=fchProceso"`
	Observaciones []Mensaje `xml:"Observaciones>Obs" arca:"api=observaciones"`
	PtoVta        int       `xml:"PtoVta" arca:"req,api=ptoVta"`
	CbteTipo      CbteTipo  `xml:"CbteTipo" arca:"req,api=cbteTipo"`
	// Eventos son avisos generales de ARCA.
	Eventos []Mensaje `xml:"-"`
}

// CAEA es un Código de Autorización Electrónico Anticipado. Las fechas son
// textos YYYYMMDD, vacíos si ARCA no los informó.
type CAEA struct {
	CAEA string `xml:"CAEA" arca:"req,api=caea"`
	// Periodo es el año y mes (AAAAMM).
	Periodo string `xml:"Periodo" arca:"req,api=periodo"`
	// Orden es la quincena: 1 o 2.
	Orden       int    `xml:"Orden" arca:"req,api=orden"`
	FchVigDesde string `xml:"FchVigDesde" arca:"api=fchVigDesde"`
	FchVigHasta string `xml:"FchVigHasta" arca:"api=fchVigHasta"`
	// FchTopeInf es el último día para informar los comprobantes.
	FchTopeInf    string    `xml:"FchTopeInf" arca:"api=fchTopeInf"`
	FchProceso    string    `xml:"FchProceso" arca:"api=fchProceso"`
	Observaciones []Mensaje `xml:"Observaciones>Obs" arca:"api=observaciones"`
	// Eventos son avisos generales de ARCA.
	Eventos []Mensaje `xml:"-"`
}

// SinMovimiento es un informe de un punto de venta sin movimientos con un
// CAEA.
type SinMovimiento struct {
	CAEA       string `xml:"CAEA" arca:"req,api=caea"`
	FchProceso string `xml:"FchProceso" arca:"api=fchProceso"`
	PtoVta     int    `xml:"PtoVta" arca:"req,api=ptoVta"`
}

// RespuestaSinMovimiento es la respuesta de [Client.InformarSinMovimientoCAEA].
type RespuestaSinMovimiento struct {
	CAEA       string `xml:"CAEA" arca:"api=caea"`
	FchProceso string `xml:"FchProceso" arca:"api=fchProceso"`
	PtoVta     int    `xml:"PtoVta" arca:"api=ptoVta"`
	// Resultado es siempre "A": un rechazo es un error.
	Resultado string `xml:"Resultado" arca:"api=resultado"`
	// Eventos son avisos generales de ARCA.
	Eventos []Mensaje `xml:"Events>Evt" arca:"api=events"`
}

// Parametro es un ítem de una tabla de ARCA. Las fechas de vigencia son textos
// YYYYMMDD (o "NULL").
type Parametro struct {
	ID       int    `xml:"Id" arca:"req,api=id"`
	Desc     string `xml:"Desc" arca:"api=desc"`
	FchDesde string `xml:"FchDesde" arca:"api=fchDesde"`
	FchHasta string `xml:"FchHasta" arca:"api=fchHasta"`
}

// MonedaInfo es una moneda de la tabla de ARCA.
type MonedaInfo struct {
	ID       string `xml:"Id" arca:"req,api=id"`
	Desc     string `xml:"Desc" arca:"api=desc"`
	FchDesde string `xml:"FchDesde" arca:"api=fchDesde"`
	FchHasta string `xml:"FchHasta" arca:"api=fchHasta"`
}

// CondicionIvaInfo es una condición frente al IVA del receptor.
type CondicionIvaInfo struct {
	ID   common.CondicionIva `xml:"Id" arca:"req,api=id"`
	Desc string              `xml:"Desc" arca:"api=desc"`
	// CmpClase son las clases de comprobante para las que vale (ej: "A/M/C").
	CmpClase string `xml:"Cmp_Clase" arca:"api=cmpClase"`
}

// PuntoVenta es un punto de venta del emisor.
type PuntoVenta struct {
	Nro         int    `xml:"Nro" arca:"req,api=nro"`
	EmisionTipo string `xml:"EmisionTipo" arca:"api=emisionTipo"`
	// Bloqueado es "S" o "N".
	Bloqueado string `xml:"Bloqueado" arca:"api=bloqueado"`
	FchBaja   string `xml:"FchBaja" arca:"api=fchBaja"`
}

// Pais es un país de la tabla de ARCA.
type Pais struct {
	ID   int    `xml:"Id" arca:"req,api=id"`
	Desc string `xml:"Desc" arca:"api=desc"`
}

// ActividadInfo es una actividad del emisor.
type ActividadInfo struct {
	ID    int64  `xml:"Id" arca:"req,api=id"`
	Orden int    `xml:"Orden" arca:"req,api=orden"`
	Desc  string `xml:"Desc" arca:"api=desc"`
}

// Cotizacion es la cotización oficial de una moneda.
type Cotizacion struct {
	MonID    string  `xml:"MonId" arca:"api=monId"`
	MonCotiz float64 `xml:"MonCotiz" arca:"double,req,api=monCotiz"`
	// FchCotiz es la fecha de la cotización (YYYYMMDD).
	FchCotiz string `xml:"FchCotiz" arca:"api=fchCotiz"`
}

// Requests de WSFEv1, sin Auth (va siempre primero), en el orden del WSDL.

type cabeceraPedido struct {
	CantReg  int      `xml:"CantReg" arca:"min=1,api=cantReg"`
	PtoVta   int      `xml:"PtoVta" arca:"min=1,api=ptoVta"`
	CbteTipo CbteTipo `xml:"CbteTipo" arca:"min=1,api=cbteTipo"`
}

type feCAEReq struct {
	Cabecera cabeceraPedido `xml:"FeCabReq" arca:"api=feCabReq"`
	Detalles []Detalle      `xml:"FeDetReq>FECAEDetRequest" arca:"api=feDetReq"`
}

type feCAEARegInfReq struct {
	Cabecera cabeceraPedido `xml:"FeCabReq" arca:"api=feCabReq"`
	Detalles []DetalleCAEA  `xml:"FeDetReq>FECAEADetRequest" arca:"api=feDetReq"`
}

type ultimoReq struct {
	PtoVta   int      `xml:"PtoVta" arca:"min=1,api=ptoVta"`
	CbteTipo CbteTipo `xml:"CbteTipo" arca:"min=1,api=cbteTipo"`
}

type feCompConsReq struct {
	CbteTipo CbteTipo `xml:"CbteTipo" arca:"min=1,api=cbteTipo"`
	CbteNro  int64    `xml:"CbteNro" arca:"min=0,api=cbteNro"`
	PtoVta   int      `xml:"PtoVta" arca:"min=1,api=ptoVta"`
}

type consultarReq struct {
	Comprobante feCompConsReq `xml:"FeCompConsReq" arca:"api=feCompConsReq"`
}

type caeaReq struct {
	Periodo string `xml:"Periodo" arca:"pattern=^\\d{4}(0[1-9]|1[0-2])$,api=periodo"`
	Orden   int    `xml:"Orden" arca:"min=1,max=2,api=orden"`
}

type sinMovInformarReq struct {
	PtoVta int    `xml:"PtoVta" arca:"min=1,api=ptoVta"`
	CAEA   string `xml:"CAEA" arca:"minLen=1,api=caea"`
}

type sinMovConsultarReq struct {
	CAEA   string `xml:"CAEA" arca:"minLen=1,api=caea"`
	PtoVta int    `xml:"PtoVta" arca:"min=1,api=ptoVta"`
}

type cotizacionReq struct {
	MonID    string       `xml:"MonId" arca:"minLen=1,api=monId"`
	FchCotiz common.Fecha `xml:"FchCotiz" arca:"fecha8,opt,api=fchCotiz"`
}

type condicionIvaReq struct {
	ClaseCmp string `xml:"ClaseCmp" arca:"opt,api=claseCmp"`
}

// Respuestas de WSFEv1.

type ultimoResp struct {
	PtoVta   int      `xml:"PtoVta" arca:"req,api=ptoVta"`
	CbteTipo CbteTipo `xml:"CbteTipo" arca:"req,api=cbteTipo"`
	CbteNro  int64    `xml:"CbteNro" arca:"req,api=cbteNro"`
}

type consultarResp struct {
	Comprobante *ComprobanteConsultado `xml:"ResultGet" arca:"api=resultGet"`
	Eventos     []Mensaje              `xml:"Events>Evt" arca:"api=events"`
}

type regXReqResp struct {
	RegXReq int `xml:"RegXReq" arca:"req,api=regXReq"`
}

type caeaResp struct {
	CAEA    *CAEA     `xml:"ResultGet" arca:"api=resultGet"`
	Eventos []Mensaje `xml:"Events>Evt" arca:"api=events"`
}

type sinMovConsResp struct {
	Items []SinMovimiento `xml:"ResultGet>FECAEASinMov" arca:"api=resultGet"`
}

type cotizacionResp struct {
	Cotizacion *Cotizacion `xml:"ResultGet" arca:"api=resultGet"`
}

// Tablas de parámetros: solo cambia el nombre de cada ítem.

type tiposCbteResp struct {
	Items []Parametro `xml:"ResultGet>CbteTipo" arca:"api=resultGet"`
}

type tiposConceptoResp struct {
	Items []Parametro `xml:"ResultGet>ConceptoTipo" arca:"api=resultGet"`
}

type tiposDocResp struct {
	Items []Parametro `xml:"ResultGet>DocTipo" arca:"api=resultGet"`
}

type tiposIvaResp struct {
	Items []Parametro `xml:"ResultGet>IvaTipo" arca:"api=resultGet"`
}

type tiposTributoResp struct {
	Items []Parametro `xml:"ResultGet>TributoTipo" arca:"api=resultGet"`
}

type tiposOpcionalResp struct {
	Items []Parametro `xml:"ResultGet>OpcionalTipo" arca:"api=resultGet"`
}

type monedasResp struct {
	Items []MonedaInfo `xml:"ResultGet>Moneda" arca:"api=resultGet"`
}

type condicionesIvaResp struct {
	Items []CondicionIvaInfo `xml:"ResultGet>CondicionIvaReceptor" arca:"api=resultGet"`
}

type ptosVentaResp struct {
	Items []PuntoVenta `xml:"ResultGet>PtoVenta" arca:"api=resultGet"`
}

type paisesResp struct {
	Items []Pais `xml:"ResultGet>PaisTipo" arca:"api=resultGet"`
}

type actividadesResp struct {
	Items []ActividadInfo `xml:"ResultGet>ActividadesTipo" arca:"api=resultGet"`
}
