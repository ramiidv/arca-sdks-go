package mtxca

import (
	"math"
	"strings"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Comprobante es una factura o una nota de débito o de crédito con el detalle de
// sus ítems. Sirve para autorizarlo con CAE, para informarlo con CAEA y para
// leer uno que ya tiene ARCA.
//
// En los campos opcionales, el valor cero significa "no informado". Los importes
// se redondean al enviarlos, mitad al par: a 2 decimales, o a 6 en las
// cantidades, los precios, las bonificaciones y la cotización.
type Comprobante struct {
	CodigoTipoComprobante CbteTipo `xml:"codigoTipoComprobante" arca:"req,min=1,max=32767"`
	NumeroPuntoVenta      int      `xml:"numeroPuntoVenta" arca:"req,min=1,max=99998"`
	// NumeroComprobante es opcional al autorizar con CAE: si no viene se usa el
	// siguiente al último autorizado.
	NumeroComprobante int64 `xml:"numeroComprobante" arca:"req,min=1,max=99999999"`
	// FechaEmision es opcional: si no viene, ARCA usa la fecha de proceso.
	FechaEmision common.Fecha `xml:"fechaEmision" arca:"fecha,opt"`

	// CodigoTipoAutorizacion es "E" (CAE) o "A" (CAEA). Lo informa ARCA; al
	// informar un comprobante con CAEA es opcional.
	CodigoTipoAutorizacion string `xml:"codigoTipoAutorizacion" arca:"opt"`
	// CodigoAutorizacion es el CAE o el CAEA. Va solo al informar un comprobante
	// con CAEA.
	CodigoAutorizacion string `xml:"codigoAutorizacion" arca:"opt,pattern=^\\d{14}$"`
	// FechaVencimiento es la del CAE o el CAEA. Es opcional al informar un
	// comprobante con CAEA, y no va al autorizar con CAE.
	FechaVencimiento common.Fecha `xml:"fechaVencimiento" arca:"fecha,opt"`

	// CodigoTipoDocumento y NumeroDocumento identifican al receptor y van juntos.
	// Son obligatorios, con CUIT, en los comprobantes A, M y FCE; en los B, desde
	// el tope de identificación del consumidor final (ver [Config]).
	CodigoTipoDocumento common.DocTipo `xml:"codigoTipoDocumento" arca:"opt,min=1,max=32767"`
	// NumeroDocumento puede llevar guiones.
	NumeroDocumento string `xml:"numeroDocumento" arca:"opt,pattern='^\\d{1,18}$'"`
	// CondicionIVAReceptor es la condición frente al IVA del receptor,
	// obligatoria (RG 5616). Las que admite cada tipo de comprobante las devuelve
	// [Client.CondicionesIVAReceptor].
	CondicionIVAReceptor common.CondicionIva `xml:"condicionIVAReceptor" arca:"opt,min=1,max=32767"`

	ImporteGravado   float64 `xml:"importeGravado" arca:"dec=2,opt,min=-9999999999999.99,max=9999999999999.99"`
	ImporteNoGravado float64 `xml:"importeNoGravado" arca:"dec=2,opt,min=-9999999999999.99,max=9999999999999.99"`
	ImporteExento    float64 `xml:"importeExento" arca:"dec=2,opt,min=-9999999999999.99,max=9999999999999.99"`
	// ImporteSubtotal es la suma de los tres anteriores.
	ImporteSubtotal float64 `xml:"importeSubtotal" arca:"dec=2,req,min=-9999999999999.99,max=9999999999999.99"`
	// ImporteOtrosTributos es la suma de OtrosTributos.
	ImporteOtrosTributos float64 `xml:"importeOtrosTributos" arca:"dec=2,opt,min=0,max=9999999999999.99"`
	// ImporteTotal es el subtotal más los otros tributos y el IVA.
	ImporteTotal float64 `xml:"importeTotal" arca:"dec=2,req,min=0,max=9999999999999.99"`

	CodigoMoneda string `xml:"codigoMoneda" arca:"req,noVacio,maxLen=3"`
	// CotizacionMoneda es 1 en pesos. Es obligatoria, salvo con
	// CancelaEnMismaMonedaExtranjera "S".
	CotizacionMoneda float64 `xml:"cotizacionMoneda" arca:"dec=6,opt,min=0,minEx,max=9999.999999"`
	// CancelaEnMismaMonedaExtranjera es "S" o "N" (opcional). "S" va solo en
	// facturas en moneda extranjera.
	CancelaEnMismaMonedaExtranjera string   `xml:"cancelaEnMismaMonedaExtranjera" arca:"opt,values=S|N"`
	Observaciones                  string   `xml:"observaciones" arca:"opt,noVacio,maxLen=2000"`
	CodigoConcepto                 Concepto `xml:"codigoConcepto" arca:"req,min=1,max=32767"`
	// FechaServicioDesde y FechaServicioHasta son el período facturado.
	// Obligatorias con los conceptos 2 y 3.
	FechaServicioDesde common.Fecha `xml:"fechaServicioDesde" arca:"fecha,opt"`
	FechaServicioHasta common.Fecha `xml:"fechaServicioHasta" arca:"fecha,opt"`
	// FechaVencimientoPago es obligatoria con los conceptos 2 y 3 y en las
	// facturas FCE, con cualquier concepto. No va en las notas FCE.
	FechaVencimientoPago common.Fecha `xml:"fechaVencimientoPago" arca:"fecha,opt"`
	// FechaHoraGen es cuándo se generó el comprobante. Es obligatoria al informar
	// con CAEA, y no va al autorizar con CAE.
	FechaHoraGen time.Time `xml:"fechaHoraGen" arca:"fechaHora,sinZona,opt"`

	// ComprobantesAsociados son los que ajusta una nota, o los remitos de una
	// factura FCE.
	ComprobantesAsociados []ComprobanteAsociado `xml:"arrayComprobantesAsociados>comprobanteAsociado" arca:"opt,minItems=0,api=comprobantesAsociados"`
	// PeriodoComprobantesAsociados es el período que ajusta una nota (no FCE), en
	// lugar de ComprobantesAsociados.
	PeriodoComprobantesAsociados *Periodo      `xml:"periodoComprobantesAsociados" arca:"opt"`
	OtrosTributos                []OtroTributo `xml:"arrayOtrosTributos>otroTributo" arca:"opt,minItems=0,api=otrosTributos"`
	Items                        []Item        `xml:"arrayItems>item" arca:"req,api=items"`
	// SubtotalesIVA lleva una entrada por cada alícuota mayor a 0 de los ítems.
	SubtotalesIVA []SubtotalIVA `xml:"arraySubtotalesIVA>subtotalIVA" arca:"opt,minItems=0,api=subtotalesIVA"`
	// DatosAdicionales: las facturas FCE llevan [DatoCBU] y [DatoTransferencia];
	// las notas FCE, [DatoAnulacion].
	DatosAdicionales []DatoAdicional `xml:"arrayDatosAdicionales>datoAdicional" arca:"opt,minItems=0,api=datosAdicionales"`
	// Compradores de un comprobante con varios receptores: al menos 2, con
	// porcentajes que suman 100, y el receptor entre los de mayor porcentaje. Van
	// solo con CAE, con el concepto 1 y sin FCE.
	Compradores []Comprador `xml:"arrayCompradores>comprador" arca:"opt,minItems=0,api=compradores"`
	// Actividades del emisor asociadas al comprobante (ver [Client.Actividades]).
	Actividades []Actividad `xml:"arrayActividades>actividad" arca:"opt,minItems=0,api=actividades"`
}

// Item es un renglón del comprobante.
type Item struct {
	// UnidadesMtx y CodigoMtx (el código de barras, GTIN) son obligatorios, salvo
	// en las señas y las bonificaciones, donde van los dos o ninguno.
	UnidadesMtx int    `xml:"unidadesMtx" arca:"opt,min=1,max=999999"`
	CodigoMtx   string `xml:"codigoMtx" arca:"opt,noVacio,maxLen=13"`
	// Codigo es el código interno del producto (opcional).
	Codigo      string `xml:"codigo" arca:"opt,noVacio,maxLen=50"`
	Descripcion string `xml:"descripcion" arca:"req,noVacio,maxLen=4000"`
	// Cantidad y PrecioUnitario son obligatorios, salvo en las señas y las
	// bonificaciones, que van sin ellos y sin ImporteBonificacion.
	Cantidad           float64 `xml:"cantidad" arca:"dec=6,opt,min=0,max=999999999999.999999"`
	CodigoUnidadMedida int     `xml:"codigoUnidadMedida" arca:"req,min=1,max=32767"`
	// PrecioUnitario va sin IVA en los comprobantes A y M, y con IVA en los B. Es
	// un puntero porque 0 es un precio válido: new(121.0).
	PrecioUnitario      *float64     `xml:"precioUnitario" arca:"dec=6,opt,min=0,max=999999999999.999999"`
	ImporteBonificacion float64      `xml:"importeBonificacion" arca:"dec=6,opt,min=0,max=999999999999.999999"`
	CodigoCondicionIVA  CondicionIVA `xml:"codigoCondicionIVA" arca:"req,min=1,max=32767"`
	// ImporteIVA es obligatorio en los comprobantes A y M, aunque sea 0, y no va
	// en los B.
	ImporteIVA *float64 `xml:"importeIVA" arca:"dec=2,opt,min=-9999999999999.99,max=9999999999999.99"`
	// ImporteItem es el total del renglón con IVA. Es negativo en las anulaciones
	// y las bonificaciones.
	ImporteItem float64 `xml:"importeItem" arca:"dec=2,req,min=-9999999999999.99,max=9999999999999.99"`
}

// SubtotalIVA es la suma del IVA de los ítems de una alícuota.
type SubtotalIVA struct {
	Codigo  CondicionIVA `xml:"codigo" arca:"req,min=1,max=32767"`
	Importe float64      `xml:"importe" arca:"dec=2,req,min=-9999999999999.99,max=9999999999999.99"`
}

// OtroTributo es un tributo distinto del IVA.
type OtroTributo struct {
	// Codigo es uno de los de [Client.TiposTributo].
	Codigo int `xml:"codigo" arca:"req,min=1,max=32767"`
	// Descripcion es obligatoria con el código 99 y en las FCE.
	Descripcion   string  `xml:"descripcion" arca:"opt,noVacio,maxLen=25"`
	BaseImponible float64 `xml:"baseImponible" arca:"dec=2,req,min=0,max=9999999999999.99"`
	Importe       float64 `xml:"importe" arca:"dec=2,req,min=0,max=9999999999999.99"`
}

// ComprobanteAsociado identifica un comprobante asociado.
type ComprobanteAsociado struct {
	CodigoTipoComprobante CbteTipo `xml:"codigoTipoComprobante" arca:"req,min=1,max=32767"`
	NumeroPuntoVenta      int      `xml:"numeroPuntoVenta" arca:"req,min=1,max=99998"`
	NumeroComprobante     int64    `xml:"numeroComprobante" arca:"req,min=1,max=99999999"`
	// CUIT es la del emisor. Obligatoria en las notas FCE.
	CUIT         string       `xml:"cuit" arca:"cuit,opt"`
	FechaEmision common.Fecha `xml:"fechaEmision" arca:"fecha,opt"`
}

// Periodo es un rango de fechas, con las dos incluidas.
type Periodo struct {
	FechaDesde common.Fecha `xml:"fechaDesde" arca:"fecha,req"`
	FechaHasta common.Fecha `xml:"fechaHasta" arca:"fecha,req"`
}

// DatoAdicional es un dato adicional del comprobante. T es el tipo (ver
// [Client.TiposDatosAdicionales]) y C1 a C6, sus valores.
type DatoAdicional struct {
	T  int    `xml:"t" arca:"req,min=1,max=32767"`
	C1 string `xml:"c1" arca:"opt,noVacio,maxLen=50"`
	C2 string `xml:"c2" arca:"opt,noVacio,maxLen=50"`
	C3 string `xml:"c3" arca:"opt,noVacio,maxLen=50"`
	C4 string `xml:"c4" arca:"opt,noVacio,maxLen=50"`
	C5 string `xml:"c5" arca:"opt,noVacio,maxLen=50"`
	C6 string `xml:"c6" arca:"opt,noVacio,maxLen=50"`
}

// Comprador es uno de los receptores de un comprobante con varios.
type Comprador struct {
	// CodigoTipoDocumento es CUIT, CUIL o CDI.
	CodigoTipoDocumento common.DocTipo `xml:"codigoTipoDocumento" arca:"req,min=1,max=32767"`
	// NumeroDocumento puede llevar guiones.
	NumeroDocumento string `xml:"numeroDocumento" arca:"req,pattern='^\\d{1,18}$'"`
	// Porcentaje de titularidad, mayor a 0 y menor a 100.
	Porcentaje float64 `xml:"porcentaje" arca:"dec=2,req,min=0,minEx,max=99.99"`
}

// Actividad es una actividad del emisor.
type Actividad struct {
	Codigo int64 `xml:"codigo" arca:"req,min=1,max=999999"`
}

// Intento son los datos de un intento de emisión: alcanzan para saber después,
// con [Client.Recuperar], si ARCA lo autorizó. Se puede guardar como JSON antes
// de enviar el comprobante.
type Intento struct {
	CodigoTipoComprobante CbteTipo       `json:"codigoTipoComprobante"`
	NumeroPuntoVenta      int            `json:"numeroPuntoVenta"`
	NumeroComprobante     int64          `json:"numeroComprobante"`
	ImporteTotal          float64        `json:"importeTotal"`
	CodigoTipoDocumento   common.DocTipo `json:"codigoTipoDocumento,omitzero"`
	NumeroDocumento       string         `json:"numeroDocumento,omitzero"`
	// FechaEmision es el valor cero si el comprobante se envió sin fecha.
	FechaEmision common.Fecha `json:"fechaEmision,omitzero"`
}

// Intento devuelve los datos para recuperar el comprobante si el resultado de
// emitirlo es incierto. c tiene que llevar NumeroComprobante.
func (c *Comprobante) Intento() Intento {
	return Intento{
		CodigoTipoComprobante: c.CodigoTipoComprobante,
		NumeroPuntoVenta:      c.NumeroPuntoVenta,
		NumeroComprobante:     c.NumeroComprobante,
		ImporteTotal:          redondear(c.ImporteTotal),
		CodigoTipoDocumento:   c.CodigoTipoDocumento,
		NumeroDocumento:       sinGuiones(c.NumeroDocumento),
		FechaEmision:          c.FechaEmision,
	}
}

// coincide dice si el comprobante que tiene ARCA es el del intento: mismo
// documento, importe total con una tolerancia de 0,01 y, si el intento la tiene,
// misma fecha.
func (i Intento) coincide(c *Comprobante) bool {
	tipo, nro := documento(i.CodigoTipoDocumento, i.NumeroDocumento)
	tipoARCA, nroARCA := documento(c.CodigoTipoDocumento, c.NumeroDocumento)
	return math.Abs(c.ImporteTotal-i.ImporteTotal) <= 0.01+1e-9 &&
		tipo == tipoARCA && nro == nroARCA &&
		(i.FechaEmision.IsZero() || i.FechaEmision == c.FechaEmision)
}

// documento lleva el documento del receptor a una forma comparable. Un
// consumidor final sin identificar es lo mismo sin documento que con el tipo 99.
func documento(tipo common.DocTipo, nro string) (common.DocTipo, string) {
	if tipo == 0 {
		tipo = common.DocTipoConsumidorFinal
	}
	return tipo, strings.TrimLeft(sinGuiones(nro), "0")
}

func sinGuiones(s string) string { return strings.ReplaceAll(s, "-", "") }

// redondear lleva un importe a 2 decimales, mitad al par: el criterio de
// WSMTXCA.
func redondear(v float64) float64 { return common.RoundHalfEven(v, 2) }

// TransparenciaFiscal calcula los importes del "Régimen de Transparencia Fiscal
// al Consumidor (Ley 27.743)" que la RG 5614/2024 pide mostrar en el
// comprobante impreso: la suma del IVA y la de los tributos con los códigos
// indicados (nil: los nacionales y los internos; una lista vacía, ninguno).
// WSMTXCA no los recibe.
func (c *Comprobante) TransparenciaFiscal(codigos []int) common.TransparenciaFiscal {
	ivas := make([]float64, len(c.SubtotalesIVA))
	for i, s := range c.SubtotalesIVA {
		ivas[i] = s.Importe
	}
	tributos := make([]common.TributoImporte, len(c.OtrosTributos))
	for i, t := range c.OtrosTributos {
		tributos[i] = common.TributoImporte{Codigo: new(t.Codigo), Importe: t.Importe}
	}
	return common.SumarTransparenciaFiscal(ivas, tributos, codigos)
}
