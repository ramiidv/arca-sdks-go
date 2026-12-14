package mtxca

import "github.com/ramiidv/arca-sdks-go/common"

const (
	serviceWSMTXCA   = "wsmtxca"
	namespaceWSMTXCA = "http://impl.service.wsmtxca.afip.gov.ar/service/"
)

var endpointsWSMTXCA = common.ServiceEndpoints{
	Testing:    "https://fwshomo.afip.gov.ar/wsmtxca/services/MTXCAService",
	Production: "https://serviciosjava.afip.gob.ar/wsmtxca/services/MTXCAService",
}

// CbteTipo es el tipo de comprobante. WSMTXCA admite solo los de esta lista.
type CbteTipo int

// Tipos de comprobante.
const (
	// Clase A.
	FacturaA     CbteTipo = 1
	NotaDebitoA  CbteTipo = 2
	NotaCreditoA CbteTipo = 3

	// Clase B.
	FacturaB     CbteTipo = 6
	NotaDebitoB  CbteTipo = 7
	NotaCreditoB CbteTipo = 8

	// Clase M: A con leyenda "operación sujeta a retención".
	FacturaM     CbteTipo = 51
	NotaDebitoM  CbteTipo = 52
	NotaCreditoM CbteTipo = 53

	// Factura de Crédito Electrónica MiPyME (FCE) A y B.
	FCEFacturaA     CbteTipo = 201
	FCENotaDebitoA  CbteTipo = 202
	FCENotaCreditoA CbteTipo = 203
	FCEFacturaB     CbteTipo = 206
	FCENotaDebitoB  CbteTipo = 207
	FCENotaCreditoB CbteTipo = 208
)

// Concepto es lo que se factura.
type Concepto int

// Conceptos.
const (
	ConceptoProductos           Concepto = 1
	ConceptoServicios           Concepto = 2
	ConceptoProductosYServicios Concepto = 3
)

// CondicionIVA es la condición de IVA de un ítem. La lista vigente la devuelve
// [Client.CondicionesIVA].
type CondicionIVA int

// Condiciones de IVA de un ítem.
const (
	NoGravado  CondicionIVA = 1
	Exento     CondicionIVA = 2
	IVA0       CondicionIVA = 3
	IVA10Coma5 CondicionIVA = 4
	IVA21      CondicionIVA = 5
	IVA27      CondicionIVA = 6
	IVA5       CondicionIVA = 8
	IVA2Coma5  CondicionIVA = 9
)

var alicuotas = map[CondicionIVA]float64{
	NoGravado: 0, Exento: 0, IVA0: 0, IVA10Coma5: 0.105, IVA21: 0.21, IVA27: 0.27, IVA5: 0.05, IVA2Coma5: 0.025,
}

// Alicuota devuelve la alícuota (0.21 para [IVA21]); ok es false si el código no
// es una de las condiciones conocidas.
func (c CondicionIVA) Alicuota() (alicuota float64, ok bool) {
	alicuota, ok = alicuotas[c]
	return alicuota, ok
}

// Unidades de medida con reglas propias. La lista completa la devuelve
// [Client.UnidadesMedida].
const (
	// UnidadAnulacion es una anulación o devolución: ImporteItem es negativo e
	// ImporteIVA, negativo o 0.
	UnidadAnulacion = 95
	// UnidadSena es una seña o un anticipo: va sin cantidad ni precio unitario y
	// su importe puede ser negativo.
	UnidadSena = 97
	// UnidadBonificacion es una bonificación: va sin cantidad ni precio unitario
	// e ImporteItem es negativo.
	UnidadBonificacion = 99
)

// Monedas frecuentes. La lista completa la devuelve [Client.Monedas].
const (
	MonedaPesos   = "PES"
	MonedaDolares = "DOL"
	MonedaEuros   = "060"
)

// Datos adicionales con reglas propias. La lista completa la devuelve
// [Client.TiposDatosAdicionales].
const (
	// DatoMotivoExcepcion es el motivo de excepción de un comprobante A, del 1
	// al 6.
	DatoMotivoExcepcion = 5
	// DatoCBU es el CBU y el alias del emisor de una factura FCE.
	DatoCBU = 21
	// DatoAnulacion dice si una nota FCE es de anulación: "S" o "N".
	DatoAnulacion = 22
	// DatoReferencia es la referencia comercial de una FCE.
	DatoReferencia = 23
	// DatoTransferencia es la opción de transferencia de una factura FCE: "SCA"
	// o "ADC".
	DatoTransferencia = 27
)
