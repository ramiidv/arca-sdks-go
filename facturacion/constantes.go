package facturacion

import (
	"maps"
	"slices"

	"github.com/ramiidv/arca-sdks-go/common"
)

const (
	serviceWSFE   = "wsfe"
	namespaceWSFE = "http://ar.gov.afip.dif.FEV1/"

	serviceWSFEX   = "wsfex"
	namespaceWSFEX = "http://ar.gov.afip.dif.fexv1/"
)

var endpointsWSFE = common.ServiceEndpoints{
	Testing:    "https://wswhomo.afip.gov.ar/wsfev1/service.asmx",
	Production: "https://servicios1.afip.gov.ar/wsfev1/service.asmx",
}

var endpointsWSFEX = common.ServiceEndpoints{
	Testing:    "https://wswhomo.afip.gov.ar/wsfexv1/service.asmx",
	Production: "https://servicios1.afip.gov.ar/wsfexv1/service.asmx",
}

// CbteTipo es el tipo de comprobante (tabla FEParamGetTiposCbte de ARCA).
type CbteTipo int

// Tipos de comprobante.
const (
	// Clase A: de responsable inscripto a responsable inscripto o monotributista (RG 5003).
	FacturaA          CbteTipo = 1
	NotaDebitoA       CbteTipo = 2
	NotaCreditoA      CbteTipo = 3
	ReciboA           CbteTipo = 4
	NotaVentaContadoA CbteTipo = 5
	CbteAAnexoIRG1415 CbteTipo = 34
	OtrosCbteARG1415  CbteTipo = 39
	CtaVtaLiqProdA    CbteTipo = 60
	LiquidacionA      CbteTipo = 63
	FCEFacturaA       CbteTipo = 201
	FCENotaDebitoA    CbteTipo = 202
	FCENotaCreditoA   CbteTipo = 203

	// Clase B: de responsable inscripto a los demás receptores.
	FacturaB          CbteTipo = 6
	NotaDebitoB       CbteTipo = 7
	NotaCreditoB      CbteTipo = 8
	ReciboB           CbteTipo = 9
	NotaVentaContadoB CbteTipo = 10
	CbteBAnexoIRG1415 CbteTipo = 35
	OtrosCbteBRG1415  CbteTipo = 40
	CtaVtaLiqProdB    CbteTipo = 61
	LiquidacionB      CbteTipo = 64
	FCEFacturaB       CbteTipo = 206
	FCENotaDebitoB    CbteTipo = 207
	FCENotaCreditoB   CbteTipo = 208

	// Clase C: de monotributista o exento a cualquier receptor.
	FacturaC        CbteTipo = 11
	NotaDebitoC     CbteTipo = 12
	NotaCreditoC    CbteTipo = 13
	ReciboC         CbteTipo = 15
	FCEFacturaC     CbteTipo = 211
	FCENotaDebitoC  CbteTipo = 212
	FCENotaCreditoC CbteTipo = 213

	// Clase E: exportación. Se emiten por WSFEX, no por WSFEv1.
	FacturaE     CbteTipo = 19
	NotaDebitoE  CbteTipo = 20
	NotaCreditoE CbteTipo = 21

	// Clase M: A con leyenda "operación sujeta a retención".
	FacturaM     CbteTipo = 51
	NotaDebitoM  CbteTipo = 52
	NotaCreditoM CbteTipo = 53
	ReciboM      CbteTipo = 54

	// CompraBienesUsados es la compra de bienes usados a un consumidor final.
	CompraBienesUsados CbteTipo = 49
)

// Concepto es lo que se factura.
type Concepto int

// Conceptos.
const (
	ConceptoProductos           Concepto = 1
	ConceptoServicios           Concepto = 2
	ConceptoProductosYServicios Concepto = 3
)

// TipoExpo es lo que se exporta.
type TipoExpo int

// Tipos de exportación.
const (
	ExpoBienes    TipoExpo = 1
	ExpoServicios TipoExpo = 2
	ExpoOtros     TipoExpo = 4
)

// Idioma es el de un comprobante de exportación.
type Idioma int

// Idiomas.
const (
	IdiomaEspanol   Idioma = 1
	IdiomaIngles    Idioma = 2
	IdiomaPortugues Idioma = 3
)

// Unidades de medida de WSFEX que van sin cantidad ni precio unitario, con el
// total explícito (validaciones 1775 y 1810).
const (
	// UnidadSinCantidad es un renglón sin unidad.
	UnidadSinCantidad = 0
	// UnidadSena es una seña o un anticipo: su total puede ser negativo.
	UnidadSena = 97
	// UnidadBonificacion es una bonificación: su total es negativo.
	UnidadBonificacion = 99
)

// IvaTipo es el código de una alícuota de IVA.
type IvaTipo int

// Alícuotas de IVA.
const (
	Iva0       IvaTipo = 3
	Iva2Coma5  IvaTipo = 9
	Iva5       IvaTipo = 8
	Iva10Coma5 IvaTipo = 4
	Iva21      IvaTipo = 5
	Iva27      IvaTipo = 6
)

// Porcentaje devuelve la alícuota (21 para [Iva21]); ok es false si el código
// no es uno de los de este paquete.
func (t IvaTipo) Porcentaje() (porcentaje float64, ok bool) {
	bp, ok := ivaBasisPoints[t]
	return float64(bp) / 100, ok
}

// ivaBasisPoints son las alícuotas en puntos básicos (21 % = 2100).
var ivaBasisPoints = map[IvaTipo]int64{Iva0: 0, Iva2Coma5: 250, Iva5: 500, Iva10Coma5: 1050, Iva21: 2100, Iva27: 2700}

// Códigos de moneda más usados. La lista completa es la de
// [Client.Monedas].
const (
	MonedaPesos              = "PES"
	MonedaDolares            = "DOL"
	MonedaEuros              = "060"
	MonedaReales             = "012"
	MonedaPesosUruguayos     = "011"
	MonedaPesosChilenos      = "033"
	MonedaGuaranies          = "029"
	MonedaBolivianos         = "031"
	MonedaPesosColombianos   = "032"
	MonedaPesosMexicanos     = "010"
	MonedaLibrasEsterlinas   = "021"
	MonedaYenes              = "019"
	MonedaFrancosSuizos      = "009"
	MonedaDolaresCanadienses = "018"
	MonedaYuanes             = "064"
)

// TributoTipo es el tipo de un tributo distinto del IVA.
type TributoTipo int

// Tipos de tributo.
const (
	TributoImpuestosNacionales   TributoTipo = 1
	TributoImpuestosProvinciales TributoTipo = 2
	TributoImpuestosMunicipales  TributoTipo = 3
	TributoImpuestosInternos     TributoTipo = 4
	TributoIIBB                  TributoTipo = 5
	TributoPercepcionIVA         TributoTipo = 6
	TributoPercepcionIIBB        TributoTipo = 7
	TributoPercepcionMunicipal   TributoTipo = 8
	TributoOtrasPercepciones     TributoTipo = 9
	// TributoPercepcionIVANoCategorizado es obligatorio cuando el receptor es
	// 23000000000 (No Categorizado) con neto + IVA > 0 (validaciones 10067 y
	// 10283).
	TributoPercepcionIVANoCategorizado TributoTipo = 13
	TributoOtro                        TributoTipo = 99
)

// Códigos de error de WSFEv1.
const (
	// CodigoNumeroNoCorresponde es la validación 10016. ARCA la usa para dos
	// rechazos distintos: el número no es el próximo a autorizar (después de un
	// resultado incierto suele indicar que el intento original sí se autorizó)
	// y la fecha fuera de rango. [RequiereRecuperacion] los distingue.
	CodigoNumeroNoCorresponde = 10016
	// CodigoCAEANumeroNoCorresponde es la validación 703 al informar un
	// comprobante con CAEA: el número tiene que ser el siguiente al último
	// informado.
	CodigoCAEANumeroNoCorresponde = 703

	// sinResultados es el 602: lo devuelven las consultas sin resultado.
	sinResultados = 602
	// sinMovimientos es el 10102 de FECAEASinMovimientoConsultar.
	sinMovimientos = 10102
)

var (
	// erroresInternosWSFE no garantizan que el comprobante no se haya
	// procesado (manual, "Errores generales"): 500 interno de aplicación, 501
	// de base de datos, 502 transacción activa.
	erroresInternosWSFE = []int{500, 501, 502}
	// erroresAuthWSFE (manual, "Errores generales"): 600 token y firma no se
	// corresponden o usuario no autorizado, 601 CUIT representada no incluida
	// en el token.
	erroresAuthWSFE = []int{600, 601}

	// erroresInternosWSFEX (manual de WSFEX, "Errores de infraestructura"): 500
	// aplicación, 501 base de datos, 502 y 505 transacción activa.
	erroresInternosWSFEX = []int{500, 501, 502, 505}
	// erroresAuthWSFEX (manual de WSFEX, "Errores generales"): 1000 usuario no
	// autorizado, 1001 CUIT no incluida en las relaciones.
	erroresAuthWSFEX = []int{1000, 1001}
)

// Clases de comprobante de WSFEv1, sin FCE.
var (
	claseA = []CbteTipo{FacturaA, NotaDebitoA, NotaCreditoA, ReciboA, NotaVentaContadoA, CbteAAnexoIRG1415, OtrosCbteARG1415, CtaVtaLiqProdA, LiquidacionA}
	claseB = []CbteTipo{FacturaB, NotaDebitoB, NotaCreditoB, ReciboB, NotaVentaContadoB, CbteBAnexoIRG1415, OtrosCbteBRG1415, CtaVtaLiqProdB, LiquidacionB}
	claseC = []CbteTipo{FacturaC, NotaDebitoC, NotaCreditoC, ReciboC}
	claseM = []CbteTipo{FacturaM, NotaDebitoM, NotaCreditoM, ReciboM}

	fceA = []CbteTipo{FCEFacturaA, FCENotaDebitoA, FCENotaCreditoA}
	fceB = []CbteTipo{FCEFacturaB, FCENotaDebitoB, FCENotaCreditoB}
	fceC = []CbteTipo{FCEFacturaC, FCENotaDebitoC, FCENotaCreditoC}

	// Notas de WSFEv1, incluidas las FCE; las de clase E van por WSFEX.
	notasCredito = []CbteTipo{NotaCreditoA, NotaCreditoB, NotaCreditoC, NotaCreditoM, FCENotaCreditoA, FCENotaCreditoB, FCENotaCreditoC}
	notasDebito  = []CbteTipo{NotaDebitoA, NotaDebitoB, NotaDebitoC, NotaDebitoM, FCENotaDebitoA, FCENotaDebitoB, FCENotaDebitoC}
)

// EsClaseA dice si el comprobante es clase A o M (A con leyenda "operación
// sujeta a retención"), incluidas las FCE: el receptor se identifica con CUIT y
// es responsable inscripto o monotributista.
func (t CbteTipo) EsClaseA() bool {
	return slices.Contains(claseA, t) || slices.Contains(claseM, t) || slices.Contains(fceA, t)
}

// EsClaseB dice si el comprobante es clase B, incluidas las FCE.
func (t CbteTipo) EsClaseB() bool { return slices.Contains(claseB, t) || slices.Contains(fceB, t) }

// EsClaseC dice si el comprobante es clase C (no discrimina IVA), incluidas
// las FCE.
func (t CbteTipo) EsClaseC() bool { return slices.Contains(claseC, t) || slices.Contains(fceC, t) }

// EsClaseE dice si el comprobante es de exportación: se emite por WSFEX.
func (t CbteTipo) EsClaseE() bool { return t == FacturaE || t == NotaDebitoE || t == NotaCreditoE }

// EsFCE dice si el comprobante es de crédito electrónico MiPyME.
func (t CbteTipo) EsFCE() bool {
	return slices.Contains(fceA, t) || slices.Contains(fceB, t) || slices.Contains(fceC, t)
}

// EsNotaCredito dice si es una nota de crédito de WSFEv1 (no las de clase E).
func (t CbteTipo) EsNotaCredito() bool { return slices.Contains(notasCredito, t) }

// EsNotaDebito dice si es una nota de débito de WSFEv1 (no las de clase E).
func (t CbteTipo) EsNotaDebito() bool { return slices.Contains(notasDebito, t) }

func (t CbteTipo) esNota() bool { return t.EsNotaCredito() || t.EsNotaDebito() }

// esFacturaFCE: llevan FchVtoPago siempre (validación 10163).
func (t CbteTipo) esFacturaFCE() bool {
	return t == FCEFacturaA || t == FCEFacturaB || t == FCEFacturaC
}

// Comprobantes de otros regímenes (remitos) que la validación 10040 admite
// asociar: 88 (tabaco) y 991 a las facturas y notas A, B y M; 91 (remito R),
// 990, 991, 993/994 (harineros) y 995 (cárnico) a las facturas FCE. Las notas
// FCE que no son de anulación asocian además 88, 988, 996 y 997 (validación
// 10157).
var (
	remitosAsociables        = []CbteTipo{88, 991}
	remitosAsociablesFCE     = []CbteTipo{91, 990, 991, 993, 994, 995}
	remitosAsociablesNotaFCE = []CbteTipo{88, 91, 988, 990, 991, 993, 994, 995, 996, 997}
)

// esRemito dice si es uno de los remitos asociables (no es un comprobante de
// WSFEv1).
func (t CbteTipo) esRemito() bool {
	return slices.Contains(remitosAsociables, t) || slices.Contains(remitosAsociablesFCE, t) ||
		slices.Contains(remitosAsociablesNotaFCE, t)
}

// cbtesAsociables son los tipos que se pueden asociar (CbtesAsoc) a cada tipo,
// según la validación 10040 del manual de WSFEv1 (v4.8). Un tipo que no está
// no admite comprobantes asociados.
var cbtesAsociables = func() map[CbteTipo][]CbteTipo {
	m := map[CbteTipo][]CbteTipo{}
	set := func(asociables []CbteTipo, tipos ...CbteTipo) {
		for _, t := range tipos {
			m[t] = asociables
		}
	}
	set(remitosAsociables, FacturaA, FacturaB, FacturaM)
	set(slices.Concat(claseA, remitosAsociables), NotaDebitoA, NotaCreditoA)
	set(slices.Concat(claseB, remitosAsociables), NotaDebitoB, NotaCreditoB)
	set(claseC, NotaDebitoC, NotaCreditoC)
	set(slices.Concat(claseM, remitosAsociables), NotaDebitoM, NotaCreditoM)
	set(remitosAsociablesFCE, FCEFacturaA, FCEFacturaB, FCEFacturaC)
	set(slices.Concat(fceA, remitosAsociablesNotaFCE), FCENotaDebitoA, FCENotaCreditoA)
	set(slices.Concat(fceB, remitosAsociablesNotaFCE), FCENotaDebitoB, FCENotaCreditoB)
	set(slices.Concat(fceC, remitosAsociablesNotaFCE), FCENotaDebitoC, FCENotaCreditoC)
	return m
}()

// CbtesAsociables devuelve los tipos que se pueden asociar al comprobante,
// según la validación 10040 del manual de WSFEv1. nil si no admite ninguno.
func (t CbteTipo) CbtesAsociables() []CbteTipo { return slices.Clone(cbtesAsociables[t]) }

// notaPorOriginal arma el mapa de comprobante original a la nota (de notas,
// todas de crédito o todas de débito) que lo puede asociar. Quedan afuera los
// remitos y, en FCE, las notas del mismo tipo: una NC FCE no asocia otra NC
// FCE ni una ND FCE otra ND FCE (validaciones 10157 y 10183).
func notaPorOriginal(notas []CbteTipo, extra map[CbteTipo]CbteTipo) map[CbteTipo]CbteTipo {
	m := maps.Clone(extra)
	for _, nota := range notas {
		for _, original := range cbtesAsociables[nota] {
			if original.esRemito() || (nota.EsFCE() && slices.Contains(notas, original)) {
				continue
			}
			if _, ok := m[original]; !ok {
				m[original] = nota
			}
		}
	}
	return m
}

var (
	notaCreditoDe = notaPorOriginal(notasCredito, map[CbteTipo]CbteTipo{FacturaE: NotaCreditoE})
	notaDebitoDe  = notaPorOriginal(notasDebito, map[CbteTipo]CbteTipo{FacturaE: NotaDebitoE})
)

// NotaCredito devuelve la nota de crédito que corresponde al comprobante
// ([NotaCreditoA] para [FacturaA]); ok es false si no admite una. La de la
// Factura E se emite por WSFEX.
func (t CbteTipo) NotaCredito() (nota CbteTipo, ok bool) {
	nota, ok = notaCreditoDe[t]
	return nota, ok
}

// NotaDebito devuelve la nota de débito que corresponde al comprobante; ok es
// false si no admite una. La de la Factura E se emite por WSFEX.
func (t CbteTipo) NotaDebito() (nota CbteTipo, ok bool) {
	nota, ok = notaDebitoDe[t]
	return nota, ok
}

// Receptores que admite cada clase de comprobante (manual de WSFEv1, tabla
// "Condición frente al IVA del receptor", validación 10243).
var (
	receptoresClaseA = []common.CondicionIva{
		common.CondicionIvaResponsableInscripto,
		common.CondicionIvaMonotributista,
		common.CondicionIvaMonotributoSocial,
		common.CondicionIvaMonotributoIndependientePromovido,
	}
	receptoresClaseB = []common.CondicionIva{
		common.CondicionIvaExento,
		common.CondicionIvaConsumidorFinal,
		common.CondicionIvaNoCategorizado,
		common.CondicionIvaProveedorExterior,
		common.CondicionIvaClienteExterior,
		common.CondicionIvaIVALiberado,
		common.CondicionIvaIVANoAlcanzado,
	}
	receptoresBienesUsados = []common.CondicionIva{common.CondicionIvaConsumidorFinal}
)

// receptoresAdmitidos devuelve las condiciones frente al IVA del receptor que
// admite el tipo, o nil si admite todas (clase C).
func (t CbteTipo) receptoresAdmitidos() []common.CondicionIva {
	switch {
	case t.EsClaseA():
		return receptoresClaseA
	case t.EsClaseB():
		return receptoresClaseB
	case t == CompraBienesUsados:
		return receptoresBienesUsados
	}
	return nil
}
