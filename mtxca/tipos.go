package mtxca

import "github.com/ramiidv/arca-sdks-go/common"

// CodigoDescripcion es una observación, un evento o un valor de una tabla de
// ARCA.
type CodigoDescripcion struct {
	Codigo      int    `xml:"codigo" arca:"req"`
	Descripcion string `xml:"descripcion"`
}

// ComprobanteAutorizado es un comprobante que ARCA autorizó con CAE o al que le
// aceptó el informe con CAEA: CodigoAutorizacion es el CAE o el CAEA, según
// CodigoTipoAutorizacion sea "E" o "A".
type ComprobanteAutorizado struct {
	// Comprobante es el que se envió, completado con los datos que asignó ARCA,
	// o el que devolvió la consulta.
	Comprobante
	// Resultado es "A" (aprobado) u "O" (aprobado con observaciones). Está vacío
	// en un comprobante consultado.
	Resultado string
	// FechaProceso es cuándo se informó el comprobante. Solo viene al informar
	// con CAEA.
	FechaProceso common.Fecha
	// Observaciones son los avisos de ARCA sobre el comprobante. Las
	// observaciones comerciales que se enviaron están en
	// Comprobante.Observaciones.
	Observaciones []CodigoDescripcion
	// Evento es un aviso general de ARCA: no afecta el resultado.
	Evento *CodigoDescripcion
}

// CAEA es un código de autorización anticipado, para una quincena.
type CAEA struct {
	FechaProceso common.Fecha `xml:"fechaProceso" arca:"fecha,req"`
	CAEA         string       `xml:"CAEA" arca:"id,req"`
	// Periodo es AAAAMM.
	Periodo string `xml:"periodo" arca:"req"`
	// Orden es la quincena: 1 o 2.
	Orden int `xml:"orden" arca:"req"`
	// FechaDesde y FechaHasta son la vigencia.
	FechaDesde common.Fecha `xml:"fechaDesde" arca:"fecha,req"`
	FechaHasta common.Fecha `xml:"fechaHasta" arca:"fecha,req"`
	// FechaTopeInforme es el último día para informar los comprobantes.
	FechaTopeInforme common.Fecha        `xml:"fechaTopeInforme" arca:"fecha,req"`
	Observaciones    []CodigoDescripcion `xml:"arrayObservaciones>codigoDescripcion"`
	// Evento es un aviso general de ARCA. No viene en
	// [Client.ConsultarCAEAEntreFechas].
	Evento *CodigoDescripcion `xml:"-"`
}

// CAEANoUtilizado es la constancia de que se informó un CAEA sin movimientos.
type CAEANoUtilizado struct {
	// Resultado es "A" (aprobado) u "O" (aprobado con observaciones).
	Resultado    string       `xml:"resultado" arca:"req"`
	FechaProceso common.Fecha `xml:"fechaProceso" arca:"fecha,req"`
	CAEA         string       `xml:"CAEA" arca:"id,req"`
	// Evento es un aviso general de ARCA: no afecta el resultado.
	Evento *CodigoDescripcion `xml:"evento"`
}

// CAEANoUtilizadoPtoVta es la constancia de que se informó un CAEA sin
// movimientos en un punto de venta.
type CAEANoUtilizadoPtoVta struct {
	// Resultado es "A" (aprobado) u "O" (aprobado con observaciones).
	Resultado        string       `xml:"resultado" arca:"req"`
	FechaProceso     common.Fecha `xml:"fechaProceso" arca:"fecha,req"`
	CAEA             string       `xml:"CAEA" arca:"id,req"`
	NumeroPuntoVenta int          `xml:"numeroPuntoVenta" arca:"req"`
	// Evento es un aviso general de ARCA: no afecta el resultado.
	Evento *CodigoDescripcion `xml:"evento"`
}

// Moneda es una moneda de [Client.Monedas].
type Moneda struct {
	Codigo      string `xml:"codigo" arca:"req"`
	Descripcion string `xml:"descripcion"`
}

// Cotizacion es la cotización de una moneda.
type Cotizacion struct {
	CodigoMoneda string
	Fecha        common.Fecha
	// Valor es 0 si ARCA no tiene cotización para esa fecha.
	Valor float64
	// Evento es un aviso general de ARCA.
	Evento *CodigoDescripcion
}

// PuntoVenta es un punto de venta del emisor.
type PuntoVenta struct {
	NumeroPuntoVenta int `xml:"numeroPuntoVenta" arca:"req"`
	// Bloqueado es "S" o "N".
	Bloqueado string `xml:"bloqueado" arca:"req"`
	// FechaBaja es el valor cero si está vigente.
	FechaBaja common.Fecha `xml:"fechaBaja" arca:"fecha"`
}

// ActividadVigente es una actividad del emisor.
type ActividadVigente struct {
	Codigo      int64  `xml:"codigo" arca:"req"`
	Orden       int    `xml:"orden" arca:"req"`
	Descripcion string `xml:"descripcion"`
}

// Pedidos.

type ultimoReq struct {
	CodigoTipoComprobante CbteTipo `xml:"codigoTipoComprobante" arca:"min=1,max=32767"`
	NumeroPuntoVenta      int      `xml:"numeroPuntoVenta" arca:"min=1,max=99998"`
}

type consultarReq struct {
	CodigoTipoComprobante CbteTipo `xml:"codigoTipoComprobante" arca:"min=1,max=32767"`
	NumeroPuntoVenta      int      `xml:"numeroPuntoVenta" arca:"min=1,max=99998"`
	NumeroComprobante     int64    `xml:"numeroComprobante" arca:"min=1,max=99999999"`
}

type condicionesReceptorReq struct {
	CodigoTipoComprobante CbteTipo `xml:"codigoTipoComprobante" arca:"min=1,max=32767"`
}

type cotizacionReq struct {
	CodigoMoneda    string       `xml:"codigoMoneda" arca:"noVacio,maxLen=3"`
	FechaCotizacion common.Fecha `xml:"fechaCotizacion" arca:"fecha"`
}

type solicitudCAEA struct {
	Periodo string `xml:"periodo" arca:"pattern=^[1-9]\\d{3}(0[1-9]|1[0-2])$,msg='debe tener formato AAAAMM (mes 01 a 12)'"`
	Orden   int    `xml:"orden" arca:"min=1,max=2"`
}

type entreFechasReq struct {
	FechaDesde common.Fecha `xml:"fechaDesde" arca:"fecha"`
	FechaHasta common.Fecha `xml:"fechaHasta" arca:"fecha"`
}

type conCAEA struct {
	CAEA string `xml:"CAEA" arca:"pattern=^\\d{14}$,api=caea"`
}

type conCAEAPtoVta struct {
	CAEA             string `xml:"CAEA" arca:"pattern=^\\d{14}$,api=caea"`
	NumeroPuntoVenta int    `xml:"numeroPuntoVenta" arca:"min=1,max=99998"`
}

// Respuestas.

// resultadoResp es la parte común de las respuestas de una emisión. resultado es
// obligatorio en el XSD, pero si falta y hay errores el pedido fue rechazado.
type resultadoResp struct {
	Resultado     string              `xml:"resultado"`
	Observaciones []CodigoDescripcion `xml:"arrayObservaciones>codigoDescripcion"`
	Errores       []CodigoDescripcion `xml:"arrayErrores>codigoDescripcion"`
	Evento        *CodigoDescripcion  `xml:"evento"`
}

type autorizarResp struct {
	Comprobante comprobanteCAE `xml:"comprobanteResponse" arca:"req"`
}

type comprobanteCAE struct {
	CodigoTipoComprobante CbteTipo     `xml:"codigoTipoComprobante" arca:"req"`
	NumeroPuntoVenta      int          `xml:"numeroPuntoVenta" arca:"req"`
	NumeroComprobante     int64        `xml:"numeroComprobante" arca:"req"`
	FechaEmision          common.Fecha `xml:"fechaEmision" arca:"fecha,req"`
	CAE                   string       `xml:"CAE" arca:"id,req"`
	FechaVencimientoCAE   common.Fecha `xml:"fechaVencimientoCAE" arca:"fecha,req"`
}

type informarResp struct {
	FechaProceso common.Fecha    `xml:"fechaProceso" arca:"fecha,req"`
	Comprobante  comprobanteCAEA `xml:"comprobanteCAEAResponse" arca:"req"`
}

type comprobanteCAEA struct {
	CAEA                  string   `xml:"CAEA" arca:"id,req"`
	CodigoTipoComprobante CbteTipo `xml:"codigoTipoComprobante" arca:"req"`
	NumeroPuntoVenta      int      `xml:"numeroPuntoVenta" arca:"req"`
	NumeroComprobante     int64    `xml:"numeroComprobante" arca:"req"`
}

type caeaResp struct {
	CAEA   CAEA               `xml:"CAEAResponse" arca:"req"`
	Evento *CodigoDescripcion `xml:"evento"`
}

type entreFechasResp struct {
	Items []CAEA `xml:"arrayCAEAResponse>CAEAResponse"`
}

type ultimoResp struct {
	NumeroComprobante int64 `xml:"numeroComprobante" arca:"req"`
}

type consultarResp struct {
	Comprobante   Comprobante         `xml:"comprobante" arca:"req"`
	Observaciones []CodigoDescripcion `xml:"arrayObservaciones>codigoDescripcion"`
	Evento        *CodigoDescripcion  `xml:"evento"`
}

type cotizacionResp struct {
	Valor  float64            `xml:"cotizacionMoneda" arca:"dec=6"`
	Evento *CodigoDescripcion `xml:"evento"`
}

type tiposComprobanteResp struct {
	Items []CodigoDescripcion `xml:"arrayTiposComprobante>codigoDescripcion" arca:"req"`
}

type tiposDocumentoResp struct {
	Items []CodigoDescripcion `xml:"arrayTiposDocumento>codigoDescripcion" arca:"req"`
}

type alicuotasIVAResp struct {
	Items []CodigoDescripcion `xml:"arrayAlicuotasIVA>codigoDescripcion" arca:"req"`
}

type condicionesIVAResp struct {
	Items []CodigoDescripcion `xml:"arrayCondicionesIVA>codigoDescripcion" arca:"req"`
}

type unidadesMedidaResp struct {
	Items []CodigoDescripcion `xml:"arrayUnidadesMedida>codigoDescripcion" arca:"req"`
}

type tiposTributoResp struct {
	Items []CodigoDescripcion `xml:"arrayTiposTributo>codigoDescripcion" arca:"req"`
}

type tiposDatosAdicionalesResp struct {
	Items []CodigoDescripcion `xml:"arrayTiposDatosAdicionales>codigoDescripcion" arca:"req"`
}

type condicionesReceptorResp struct {
	Items []CodigoDescripcion `xml:"arrayCondicionesIVAReceptor>codigoDescripcion"`
}

type monedasResp struct {
	Items []Moneda `xml:"arrayMonedas>codigoDescripcion" arca:"req"`
}

type puntosVentaResp struct {
	Items []PuntoVenta `xml:"arrayPuntosVenta>puntoVenta" arca:"req"`
}

type noInformadosResp struct {
	Items []PuntoVenta `xml:"arrayPuntosVenta>puntoVenta"`
}

type actividadesResp struct {
	Items []ActividadVigente `xml:"arrayActividades>actividad"`
}
