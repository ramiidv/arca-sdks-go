package mtxca

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Reglas del manual del desarrollador de WSMTXCA (v0.25.8) que ARCA aplica con un
// rechazo. Los números entre paréntesis de los mensajes son sus códigos de error.

// Grupos de tipos de comprobante, ordenados.
var (
	// tiposAM: A y M, sin FCE. El ítem lleva importeIVA y el precio va sin IVA.
	tiposAM = []CbteTipo{FacturaA, NotaDebitoA, NotaCreditoA, FacturaM, NotaDebitoM, NotaCreditoM}
	// tiposB: B, sin FCE. El ítem no lleva importeIVA y el precio va con IVA.
	tiposB     = []CbteTipo{FacturaB, NotaDebitoB, NotaCreditoB}
	tiposFCEA  = []CbteTipo{FCEFacturaA, FCENotaDebitoA, FCENotaCreditoA}
	tiposFCEB  = []CbteTipo{FCEFacturaB, FCENotaDebitoB, FCENotaCreditoB}
	tiposFCE   = slices.Concat(tiposFCEA, tiposFCEB)
	facturaFCE = []CbteTipo{FCEFacturaA, FCEFacturaB}
	debitoFCE  = []CbteTipo{FCENotaDebitoA, FCENotaDebitoB}
	creditoFCE = []CbteTipo{FCENotaCreditoA, FCENotaCreditoB}
	notaFCE    = slices.Concat(debitoFCE, creditoFCE)

	// conReceptorCUIT exigen un receptor con CUIT.
	conReceptorCUIT = slices.Concat(tiposAM, tiposFCE)
	// notaConAsociados exigen comprobantes asociados o período.
	notaConAsociados = []CbteTipo{NotaDebitoA, NotaCreditoA, NotaDebitoB, NotaCreditoB, NotaDebitoM, NotaCreditoM}
	// facturas son todas: no llevan período de comprobantes asociados (el manual
	// no nombra la B, pero ARCA también la rechaza) y son las únicas que admiten
	// cancelaEnMismaMonedaExtranjera "S".
	facturas = []CbteTipo{FacturaA, FacturaB, FacturaM, FCEFacturaA, FCEFacturaB}
	// conMotivoExcepcion admiten el dato adicional 5.
	conMotivoExcepcion = slices.Concat([]CbteTipo{FacturaA, NotaDebitoA, NotaCreditoA}, tiposFCEA)
	// asociablesFacturaFCE son los remitos que puede asociar una factura FCE.
	asociablesFacturaFCE = []CbteTipo{88, 91, 990, 995}
)

// Grupos de condiciones de IVA de un ítem.
var (
	condicionesSinIVA = []CondicionIVA{NoGravado, Exento, IVA0}
	// condicionesGravadas suman en importeGravado.
	condicionesGravadas = []CondicionIVA{IVA0, IVA10Coma5, IVA21, IVA27, IVA5, IVA2Coma5}
	// condicionesConSubtotal llevan una entrada en subtotalesIVA.
	condicionesConSubtotal = condicionesGravadas[1:]
)

const (
	// cuitNoCategorizado es el CUIT genérico del Sujeto No Categorizado.
	cuitNoCategorizado = "23000000000"
	// tributoNoCategorizado es la percepción de IVA a un no categorizado.
	tributoNoCategorizado = 13
	// tributoOtros es el único código que exige descripción fuera de las FCE.
	tributoOtros = 99
)

// codigos son los códigos de error de las reglas comunes a CAE y CAEA: cada
// método tiene su numeración. 0: en ese método ARCA solo lo observa y no se
// controla.
type codigos struct {
	unidades, codigoMtx, cantidad, precio, bonificacion, ivaItem, parMtx, ivaCero int

	concepto, documento, sinReceptor, receptorSinCUIT, condicionIVA int
	faltaVtoFCE, sobraVtoFCE                                        int
	faltanAsociados, asociadosYPeriodo                              int
	noCategorizado, percepcionNoCategorizado                        int

	datoSoloFCE, datoAnulacionSN, datoC1, datoTransferencia   int
	nota22, factura22, factura21, nota21, factura27, nota27   int
	motivoTipos, motivoC1, motivoValor, motivoResto           int
	periodoFCE, periodoFactura, asociadoFactura, asociadoCUIT int
	asociadoCUITEmisor, asociadoUnico, asociadoAnulacion      int
}

var codigosCAE = codigos{
	unidades: 500, codigoMtx: 503, cantidad: 507, precio: 509, bonificacion: 510, ivaItem: 514, parMtx: 520, ivaCero: 521,
	concepto: 121, documento: 108, sinReceptor: 128, receptorSinCUIT: 129, condicionIVA: 190,
	faltaVtoFCE: 148, sobraVtoFCE: 149, faltanAsociados: 160, asociadosYPeriodo: 161,
	noCategorizado: 342, percepcionNoCategorizado: 145,
	datoSoloFCE: 326, datoAnulacionSN: 327, nota22: 329, factura22: 330, factura21: 331, nota21: 332, datoC1: 333,
	datoTransferencia: 334, factura27: 335, nota27: 336, motivoTipos: 337, motivoC1: 338, motivoValor: 339, motivoResto: 340,
	periodoFCE: 159, periodoFactura: 162, asociadoFactura: 208, asociadoCUIT: 209, asociadoCUITEmisor: 210,
	asociadoUnico: 212, asociadoAnulacion: 214,
}

// En CAEA, 1122 (ivaCero), 749 (percepcionNoCategorizado) y 923 (datoSoloFCE)
// solo observan.
var codigosCAEA = codigos{
	unidades: 1100, codigoMtx: 1103, cantidad: 1107, precio: 1109, bonificacion: 1110, ivaItem: 1112, parMtx: 1121,
	concepto: 713, documento: 707, sinReceptor: 718, receptorSinCUIT: 733, condicionIVA: 390,
	faltaVtoFCE: 764, sobraVtoFCE: 765, faltanAsociados: 778, asociadosYPeriodo: 779,
	noCategorizado:  889,
	datoAnulacionSN: 925, nota22: 927, factura22: 928, factura21: 929, nota21: 930, datoC1: 931,
	datoTransferencia: 932, factura27: 933, nota27: 934, motivoTipos: 935, motivoC1: 936, motivoValor: 937, motivoResto: 938,
	periodoFCE: 777, periodoFactura: 780, asociadoFactura: 808, asociadoCUIT: 809, asociadoCUITEmisor: 810,
	asociadoUnico: 812, asociadoAnulacion: 814,
}

// reglas controla un comprobante y junta los problemas.
type reglas struct {
	c *Comprobante
	// cuit es la del emisor, con 11 dígitos.
	cuit string
	// tope es el total en pesos desde el que hay que identificar a un consumidor
	// final.
	tope float64
	errs []common.ValidationErrorDetail
}

// add suma un problema: el mensaje empieza con el campo, como los del formato.
func (r *reglas) add(campo string, valor any, formato string, args ...any) {
	r.errs = append(r.errs, common.ValidationErrorDetail{
		Field: campo, Message: campo + ": " + fmt.Sprintf(formato, args...), Value: valor,
	})
}

// lista escribe "1, 2 y 3", en orden, con la conjunción y.
func lista[T ~int](valores []T, y string) string {
	var b strings.Builder
	for i, v := range slices.Sorted(slices.Values(valores)) {
		switch {
		case i == 0:
		case i == len(valores)-1:
			b.WriteString(" " + y + " ")
		default:
			b.WriteString(", ")
		}
		b.WriteString(strconv.Itoa(int(v)))
	}
	return b.String()
}

func suma(valores []float64) float64 {
	total := 0.0
	for _, v := range valores {
		total += v
	}
	return total
}

// valorDe es el valor de un opcional, o 0 si no se informó.
func valorDe(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

// monto escribe un importe con 2 decimales. Sumar 0 evita el "-0.00".
func monto(v float64) string { return strconv.FormatFloat(redondear(v)+0, 'f', 2, 64) }

// numero escribe un número con los decimales que tenga.
func numero(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func decimal(v float64) float64 { return common.RoundHalfEven(v, 6) }

// dentroDelMargen es el margen de error del manual: 0,01 por cada elemento
// sumado, o un 0,01% de lo esperado.
func dentroDelMargen(actual, esperado float64, elementos int) bool {
	dif := math.Abs(actual - esperado)
	return dif <= 0.01*float64(max(1, elementos))+1e-9 || (esperado != 0 && dif/math.Abs(esperado) <= 0.0001)
}

var documentoRE = regexp.MustCompile(`^\d{1,18}$`)

// autorizacion controla los datos de la autorización: al pedir un CAE los
// completa ARCA; al informar con CAEA, va el CAEA.
func (r *reglas) autorizacion(caea bool) {
	c := r.c
	if caea {
		if c.CodigoTipoAutorizacion != "" && c.CodigoTipoAutorizacion != "A" {
			r.add("codigoTipoAutorizacion", c.CodigoTipoAutorizacion, `debe ser "A" al informar con CAEA`)
		}
		if c.CodigoAutorizacion == "" {
			r.add("codigoAutorizacion", nil, "es requerido: el CAEA del comprobante")
		}
		return
	}
	for _, f := range []struct {
		campo     string
		informado bool
	}{
		{"codigoTipoAutorizacion", c.CodigoTipoAutorizacion != ""}, {"codigoAutorizacion", c.CodigoAutorizacion != ""},
		{"fechaVencimiento", !c.FechaVencimiento.IsZero()}, {"fechaHoraGen", !c.FechaHoraGen.IsZero()},
	} {
		if f.informado {
			r.add(f.campo, nil, "no corresponde al autorizar con CAE")
		}
	}
}

// documentos controla el dígito verificador de las CUIT y CUIL.
func (r *reglas) documentos() {
	control := func(campo string, tipo common.DocTipo, nro string) {
		// Si no, falta o ya es un error de formato.
		if (tipo != common.DocTipoCUIT && tipo != common.DocTipoCUIL) || !documentoRE.MatchString(nro) {
			return
		}
		if _, err := common.ValidateCUIT(nro); err != nil {
			var detalles []common.ValidationErrorDetail
			_ = common.CollectErrors(err, &detalles) // ValidateCUIT solo devuelve errores de validación
			r.add(campo, nro, "%s", detalles[0].Message)
		}
	}
	control("numeroDocumento", r.c.CodigoTipoDocumento, r.c.NumeroDocumento)
	for i, k := range r.c.Compradores {
		control(fmt.Sprintf("compradores[%d].numeroDocumento", i), k.CodigoTipoDocumento, k.NumeroDocumento)
	}
}

// cae son las reglas de autorizarComprobante.
func (r *reglas) cae() {
	r.comunes(&codigosCAE)
	r.identificacion()
	r.fechas()
	r.moneda()
	r.tributos()
	r.compradores()
	iva := r.items()
	r.bonificaciones()
	r.totales(r.subtotales(iva), iva)
}

// caea son las reglas de informarComprobanteCAEA.
func (r *reglas) caea() {
	c := r.c
	for i := range c.Items {
		r.presencia(i, &codigosCAEA)
	}
	r.comunes(&codigosCAEA)
	if len(c.SubtotalesIVA) == 0 && slices.ContainsFunc(c.Items, func(it Item) bool {
		return slices.Contains(condicionesConSubtotal, it.CodigoCondicionIVA)
	}) {
		r.add("subtotalesIVA", nil, "es obligatorio si algún ítem tiene codigoCondicionIVA %s (715)", lista(condicionesConSubtotal, "o"))
	}
	if len(c.Compradores) > 0 {
		r.add("compradores", nil, "no se admiten en informarComprobanteCAEA (753)")
	}
	r.fechaHoraGen()
}

// fechaHoraGen es obligatoria en los comprobantes con CAEA.
func (r *reglas) fechaHoraGen() {
	if r.c.FechaHoraGen.IsZero() {
		r.add("fechaHoraGen", nil, "es obligatoria para comprobantes CAEA desde el 01/08/2026 (754)")
	}
}

// comunes son las reglas del comprobante que se aplican igual con CAE y CAEA.
func (r *reglas) comunes(cod *codigos) {
	c, tipo := r.c, r.c.CodigoTipoComprobante
	if c.CodigoConcepto < ConceptoProductos || c.CodigoConcepto > ConceptoProductosYServicios {
		r.add("codigoConcepto", c.CodigoConcepto, "debe ser 1, 2 o 3 (%d)", cod.concepto)
	}
	if (c.CodigoTipoDocumento == 0) != (c.NumeroDocumento == "") {
		r.add("numeroDocumento", nil, "codigoTipoDocumento y numeroDocumento se informan juntos (%d)", cod.documento)
	}
	if slices.Contains(conReceptorCUIT, tipo) {
		switch c.CodigoTipoDocumento {
		case common.DocTipoCUIT:
		case 0:
			r.add("codigoTipoDocumento", nil, "es obligatorio para el tipo de comprobante %d (%d)", tipo, cod.sinReceptor)
		default:
			r.add("codigoTipoDocumento", c.CodigoTipoDocumento, "debe ser 80 (CUIT) para el tipo de comprobante %d (%d)", tipo, cod.receptorSinCUIT)
		}
	}
	r.noCategorizado(cod)
	if c.CondicionIVAReceptor == 0 {
		r.add("condicionIVAReceptor", nil, "es obligatoria (RG 5616; ver CondicionesIVAReceptor) (%d)", cod.condicionIVA)
	}
	if slices.Contains(facturaFCE, tipo) && c.FechaVencimientoPago.IsZero() {
		r.add("fechaVencimientoPago", nil, "es obligatoria en Facturas de Crédito Electrónica MiPyME (%d)", cod.faltaVtoFCE)
	}
	if slices.Contains(notaFCE, tipo) && !c.FechaVencimientoPago.IsZero() {
		r.add("fechaVencimientoPago", c.FechaVencimientoPago, "no corresponde en notas de débito/crédito de FCE MiPyME (%d)", cod.sobraVtoFCE)
	}
	if slices.Contains(notaConAsociados, tipo) {
		asociados, periodo := len(c.ComprobantesAsociados) > 0, c.PeriodoComprobantesAsociados != nil
		switch {
		case !asociados && !periodo:
			r.add("comprobantesAsociados", nil,
				"una nota de débito/crédito requiere comprobantesAsociados o periodoComprobantesAsociados (%d)", cod.faltanAsociados)
		case asociados && periodo:
			r.add("periodoComprobantesAsociados", nil, "no corresponde si se informan comprobantesAsociados (%d)", cod.asociadosYPeriodo)
		}
	}
	r.asociados(cod)
	r.datosAdicionales(cod)
}

// noCategorizado: el Sujeto No Categorizado solo recibe comprobantes B con su
// condición de IVA. Con importe gravado ARCA exige algún tributo: rechaza si no
// hay ninguno, y solo observa si falta el 13.
func (r *reglas) noCategorizado(cod *codigos) {
	c := r.c
	if c.CodigoTipoDocumento != common.DocTipoCUIT || c.NumeroDocumento != cuitNoCategorizado {
		return
	}
	claseB := slices.Contains(tiposB, c.CodigoTipoComprobante)
	if !claseB || c.CondicionIVAReceptor != common.CondicionIvaNoCategorizado {
		r.add("numeroDocumento", c.NumeroDocumento, "el Sujeto No Categorizado (%s) solo va en comprobantes %s con condicionIVAReceptor %d (%d)",
			cuitNoCategorizado, lista(tiposB, "u"), common.CondicionIvaNoCategorizado, cod.noCategorizado)
	}
	if cod.percepcionNoCategorizado == 0 || !claseB {
		return
	}
	gravado := redondear(c.ImporteGravado) + r.totalIVA()
	if gravado > 0 && !slices.ContainsFunc(c.OtrosTributos, func(t OtroTributo) bool { return redondear(t.Importe) > 0 }) {
		r.add("otrosTributos", nil, "al Sujeto No Categorizado con importe gravado hay que informar el tributo %d "+
			"(o al menos otro tributo con importe > 0) en otrosTributos (%d)", tributoNoCategorizado, cod.percepcionNoCategorizado)
	}
}

func (r *reglas) totalIVA() float64 {
	total := 0.0
	for _, s := range r.c.SubtotalesIVA {
		total += redondear(s.Importe)
	}
	return total
}

// asociados controla el período de las facturas y las FCE, y los comprobantes
// asociados de las FCE: una factura solo asocia remitos; una nota lleva un solo
// comprobante FCE, con la CUIT del emisor, que es una factura o, en una anulación,
// lo que revierte.
func (r *reglas) asociados(cod *codigos) {
	c, tipo := r.c, r.c.CodigoTipoComprobante
	nota := slices.Contains(notaFCE, tipo)
	if c.PeriodoComprobantesAsociados != nil {
		switch {
		case nota:
			r.add("periodoComprobantesAsociados", nil, "no corresponde en notas FCE MiPyME (%d)", cod.periodoFCE)
		case slices.Contains(facturas, tipo):
			r.add("periodoComprobantesAsociados", nil, "no corresponde en la factura tipo %d (%d)", tipo, cod.periodoFactura)
		}
	}
	if slices.Contains(facturaFCE, tipo) {
		for i, a := range c.ComprobantesAsociados {
			if !slices.Contains(asociablesFacturaFCE, a.CodigoTipoComprobante) {
				r.add(fmt.Sprintf("comprobantesAsociados[%d].codigoTipoComprobante", i), a.CodigoTipoComprobante,
					"una factura FCE solo asocia los tipos %s (%d)", lista(asociablesFacturaFCE, "o"), cod.asociadoFactura)
			}
		}
	}
	if !nota {
		return
	}
	anulacion := slices.ContainsFunc(c.DatosAdicionales, func(d DatoAdicional) bool { return d.T == DatoAnulacion && d.C1 == "S" })
	admitidos, deAnulacion := facturaFCE, ""
	if anulacion {
		admitidos, deAnulacion = tiposFCE, " de anulación"
	}
	var encontrados []int
	for i, a := range c.ComprobantesAsociados {
		if slices.Contains(admitidos, a.CodigoTipoComprobante) {
			encontrados = append(encontrados, i)
		}
		campo := fmt.Sprintf("comprobantesAsociados[%d].cuit", i)
		switch {
		case !slices.Contains(tiposFCE, a.CodigoTipoComprobante):
		case a.CUIT == "":
			r.add(campo, nil, "es obligatorio en las notas FCE MiPyME (%d)", cod.asociadoCUIT)
		case sinGuiones(a.CUIT) != r.cuit:
			r.add(campo, a.CUIT, "tiene que ser el CUIT del emisor del comprobante (%d)", cod.asociadoCUITEmisor)
		}
	}
	if len(encontrados) != 1 {
		r.add("comprobantesAsociados", nil, "una nota FCE MiPyME%s lleva un solo comprobante asociado de los tipos %s (%d)",
			deAnulacion, lista(admitidos, "o"), cod.asociadoUnico)
		return
	}
	i := encontrados[0]
	revierte := creditoFCE
	if slices.Contains(creditoFCE, tipo) {
		revierte = slices.Concat(facturaFCE, debitoFCE)
	}
	if a := c.ComprobantesAsociados[i]; anulacion && !slices.Contains(revierte, a.CodigoTipoComprobante) {
		r.add(fmt.Sprintf("comprobantesAsociados[%d].codigoTipoComprobante", i), a.CodigoTipoComprobante,
			"en una anulación, el tipo %d revierte los tipos %s (%d)", tipo, lista(revierte, "o"), cod.asociadoAnulacion)
	}
}

// datosAdicionales controla los de las FCE (21, 22, 23 y 27) y el motivo de
// excepción (5).
func (r *reglas) datosAdicionales(cod *codigos) {
	c, tipo := r.c, r.c.CodigoTipoComprobante
	for i, d := range c.DatosAdicionales {
		p := fmt.Sprintf("datosAdicionales[%d]", i)
		switch d.T {
		case DatoCBU, DatoAnulacion, DatoReferencia:
			if cod.datoSoloFCE != 0 && !slices.Contains(tiposFCE, tipo) {
				r.add(p+".t", d.T, "el dato adicional %d solo corresponde a FCE MiPyME (%d)", d.T, cod.datoSoloFCE)
			}
			if d.C1 == "" {
				r.add(p+".c1", nil, "es obligatorio en el dato adicional %d (%d)", d.T, cod.datoC1)
			} else if d.T == DatoAnulacion && d.C1 != "S" && d.C1 != "N" {
				r.add(p+".c1", d.C1, "debe ser S o N en el dato adicional 22 (anulación) (%d)", cod.datoAnulacionSN)
			}
		case DatoTransferencia:
			if d.C1 != "ADC" && d.C1 != "SCA" {
				r.add(p+".c1", d.C1, "debe ser ADC o SCA en el dato adicional 27 (%d)", cod.datoTransferencia)
			}
		case DatoMotivoExcepcion:
			if !slices.Contains(conMotivoExcepcion, tipo) {
				r.add(p+".t", d.T, "el dato adicional 5 solo corresponde a los tipos %s (%d)", lista(conMotivoExcepcion, "y"), cod.motivoTipos)
				continue
			}
			if d.C1 == "" {
				r.add(p+".c1", nil, "es obligatorio en el dato adicional 5 (%d)", cod.motivoC1)
			} else if len(d.C1) != 1 || d.C1 < "1" || d.C1 > "6" {
				r.add(p+".c1", d.C1, "debe ser un número del 1 al 6 (%d)", cod.motivoValor)
			}
			if cmp.Or(d.C2, d.C3, d.C4, d.C5, d.C6) != "" {
				r.add(p, nil, "el dato adicional 5 solo lleva c1 (%d)", cod.motivoResto)
			}
		}
	}

	indice := func(t int) int {
		return slices.IndexFunc(c.DatosAdicionales, func(d DatoAdicional) bool { return d.T == t })
	}
	exigir := func(t, codigo int, nombre string) {
		if indice(t) < 0 {
			r.add("datosAdicionales", nil, "el tipo %d requiere el dato adicional %d (%s) (%d)", tipo, t, nombre, codigo)
		}
	}
	prohibir := func(t, codigo int, nombre string) {
		if i := indice(t); i >= 0 {
			r.add(fmt.Sprintf("datosAdicionales[%d].t", i), t, "el tipo %d no lleva el dato adicional %d (%s) (%d)", tipo, t, nombre, codigo)
		}
	}
	const anulacion, cbu, transferencia = "anulación", "CBU y alias del emisor", "opción de transferencia"
	switch {
	case slices.Contains(facturaFCE, tipo):
		prohibir(DatoAnulacion, cod.factura22, anulacion)
		exigir(DatoCBU, cod.factura21, cbu)
		exigir(DatoTransferencia, cod.factura27, transferencia)
	case slices.Contains(notaFCE, tipo):
		exigir(DatoAnulacion, cod.nota22, anulacion)
		prohibir(DatoCBU, cod.nota21, cbu)
		prohibir(DatoTransferencia, cod.nota27, transferencia)
	}
}

// identificacion: desde el tope hay que identificar al consumidor final. Con CAEA
// no se controla: el comprobante ya existe y hay que poder informarlo.
func (r *reglas) identificacion() {
	c := r.c
	if slices.Contains(conReceptorCUIT, c.CodigoTipoComprobante) ||
		(c.CodigoTipoDocumento != 0 && c.CodigoTipoDocumento != common.DocTipoConsumidorFinal) {
		return
	}
	cotizacion := c.CotizacionMoneda
	if c.CodigoMoneda == MonedaPesos {
		cotizacion = 1
	}
	if cotizacion != 0 && common.AlcanzaMontoIdentificacion(c.ImporteTotal, cotizacion, r.tope) {
		r.add("codigoTipoDocumento", common.DocTipoConsumidorFinal, "el total en pesos (%s) alcanza el tope de %s desde el que "+
			"hay que identificar al consumidor final con codigoTipoDocumento y numeroDocumento (RG 1415, texto según la RG 5700/2025)",
			numero(redondear(c.ImporteTotal*cotizacion)), numero(r.tope))
	}
}

// fechas: las del servicio y la del pago van con los conceptos 2 y 3; en las FCE,
// la del pago no depende del concepto (ver comunes).
func (r *reglas) fechas() {
	c := r.c
	servicios := c.CodigoConcepto == ConceptoServicios || c.CodigoConcepto == ConceptoProductosYServicios
	campos := []struct {
		campo string
		fecha common.Fecha
	}{
		{"fechaServicioDesde", c.FechaServicioDesde}, {"fechaServicioHasta", c.FechaServicioHasta},
		{"fechaVencimientoPago", c.FechaVencimientoPago},
	}
	if slices.Contains(tiposFCE, c.CodigoTipoComprobante) {
		campos = campos[:2]
	}
	for _, f := range campos {
		if servicios && f.fecha.IsZero() {
			r.add(f.campo, nil, "es obligatoria si codigoConcepto es 2 o 3 (122-124)")
		}
		if !servicios && !f.fecha.IsZero() {
			r.add(f.campo, f.fecha, "solo corresponde si codigoConcepto es 2 o 3 (122-124)")
		}
	}
	if !c.FechaServicioHasta.IsZero() && c.FechaServicioHasta.Before(c.FechaServicioDesde) {
		r.add("fechaServicioHasta", nil, "debe ser posterior o igual a fechaServicioDesde (133)")
	}
	if !c.FechaVencimientoPago.IsZero() && c.FechaVencimientoPago.Before(c.FechaEmision) {
		r.add("fechaVencimientoPago", nil, "debe ser posterior o igual a fechaEmision (125)")
	}
}

func (r *reglas) moneda() {
	c := r.c
	cancela := c.CancelaEnMismaMonedaExtranjera == "S"
	if c.CodigoMoneda == MonedaPesos {
		if c.CotizacionMoneda != 0 && c.CotizacionMoneda != 1 {
			r.add("cotizacionMoneda", c.CotizacionMoneda, "debe ser 1 si codigoMoneda es PES (120)")
		}
		if cancela {
			r.add("cancelaEnMismaMonedaExtranjera", "S", "no corresponde con codigoMoneda PES (169)")
		}
	}
	if cancela && !slices.Contains(facturas, c.CodigoTipoComprobante) {
		r.add("cancelaEnMismaMonedaExtranjera", "S", "solo corresponde en los tipos %s (118)", lista(facturas, "y"))
	}
	if c.CotizacionMoneda == 0 && !cancela {
		r.add("cotizacionMoneda", nil, `es obligatoria salvo cancelaEnMismaMonedaExtranjera = "S" (194)`)
	}
}

func (r *reglas) tributos() {
	fce := slices.Contains(tiposFCE, r.c.CodigoTipoComprobante)
	for i, t := range r.c.OtrosTributos {
		campo := fmt.Sprintf("otrosTributos[%d].descripcion", i)
		switch {
		case t.Descripcion != "":
		case fce:
			r.add(campo, nil, "es obligatoria en FCE MiPyME (302)")
		case t.Codigo == tributoOtros:
			r.add(campo, nil, "es obligatoria si codigo es 99 (301)")
		}
	}
}

func (r *reglas) compradores() {
	c := r.c
	if len(c.Compradores) == 0 {
		return
	}
	if c.CodigoConcepto != ConceptoProductos {
		r.add("compradores", nil, "solo corresponden si codigoConcepto es 1 (productos) (432)")
	}
	if slices.Contains(tiposFCE, c.CodigoTipoComprobante) {
		r.add("compradores", nil, "una FCE MiPyME no admite compradores (433)")
	}
	if len(c.Compradores) < 2 {
		r.add("compradores", nil, "si se informan, tiene que haber más de un comprador (420)")
	}
	// En centésimos, para que la suma sea exacta.
	centesimos := make([]int, len(c.Compradores))
	total, receptor := 0, -1
	for i, k := range c.Compradores {
		mismo := func(o Comprador) bool {
			return o.CodigoTipoDocumento == k.CodigoTipoDocumento && o.NumeroDocumento == k.NumeroDocumento
		}
		p := fmt.Sprintf("compradores[%d].", i)
		switch k.CodigoTipoDocumento {
		case common.DocTipoCUIT, common.DocTipoCUIL, common.DocTipoCDI:
		default:
			r.add(p+"codigoTipoDocumento", k.CodigoTipoDocumento, "debe ser 80, 86 u 87 (CUIT, CUIL o CDI) (422)")
		}
		if slices.ContainsFunc(c.Compradores[:i], mismo) {
			r.add(p+"numeroDocumento", k.NumeroDocumento, "comprador repetido (423)")
		}
		if k.NumeroDocumento == r.cuit {
			r.add(p+"numeroDocumento", k.NumeroDocumento, "el emisor del comprobante no puede ser comprador (426)")
		}
		centesimos[i] = int(math.Round(redondear(k.Porcentaje) * 100))
		total += centesimos[i]
		if receptor < 0 && mismo(Comprador{CodigoTipoDocumento: c.CodigoTipoDocumento, NumeroDocumento: c.NumeroDocumento}) {
			receptor = i
		}
	}
	if total != 100_00 {
		r.add("compradores", nil, "los porcentajes deben sumar 100 (suman %s) (427)", monto(float64(total)/100))
	}
	switch {
	case c.CodigoTipoDocumento == 0 || c.NumeroDocumento == "":
		r.add("codigoTipoDocumento", nil, "es obligatorio si se informan compradores (421)")
	case receptor < 0:
		r.add("compradores", nil, "el receptor del comprobante tiene que estar entre los compradores (428)")
	case centesimos[receptor] < slices.Max(centesimos):
		r.add("compradores", nil, "el receptor tiene que ser uno de los compradores de mayor porcentaje (429)")
	}
}

// presencia controla qué campos lleva el ítem i según su unidad de medida y el
// tipo de comprobante.
func (r *reglas) presencia(i int, cod *codigos) {
	it, tipo := &r.c.Items[i], r.c.CodigoTipoComprobante
	p := fmt.Sprintf("items[%d].", i)
	if it.CodigoUnidadMedida == UnidadSena || it.CodigoUnidadMedida == UnidadBonificacion {
		const motivo = "no corresponde con unidad de medida 97 o 99 (%d)"
		if it.Cantidad != 0 {
			r.add(p+"cantidad", it.Cantidad, motivo, cod.cantidad)
		}
		if it.PrecioUnitario != nil {
			r.add(p+"precioUnitario", *it.PrecioUnitario, motivo, cod.precio)
		}
		if it.ImporteBonificacion != 0 {
			r.add(p+"importeBonificacion", it.ImporteBonificacion, motivo, cod.bonificacion)
		}
		if (it.UnidadesMtx == 0) != (it.CodigoMtx == "") {
			r.add(p+"unidadesMtx", it.UnidadesMtx, "unidadesMtx y codigoMtx se informan juntos (%d)", cod.parMtx)
		}
	} else {
		const motivo = "es obligatorio salvo unidad de medida 97 o 99 (%d)"
		if it.UnidadesMtx == 0 {
			r.add(p+"unidadesMtx", nil, motivo, cod.unidades)
		}
		if it.CodigoMtx == "" {
			r.add(p+"codigoMtx", nil, motivo, cod.codigoMtx)
		}
		if it.Cantidad == 0 {
			r.add(p+"cantidad", nil, "es obligatoria salvo unidad de medida 97 o 99 (%d)", cod.cantidad)
		}
		if it.PrecioUnitario == nil {
			r.add(p+"precioUnitario", nil, motivo, cod.precio)
		}
	}
	if slices.Contains(tiposAM, tipo) && it.ImporteIVA == nil {
		r.add(p+"importeIVA", nil, "es obligatorio para el tipo de comprobante %d (%d)", tipo, cod.ivaItem)
	}
	if slices.Contains(tiposB, tipo) && it.ImporteIVA != nil {
		r.add(p+"importeIVA", *it.ImporteIVA, "no corresponde para el tipo de comprobante %d (%d)", tipo, cod.ivaItem)
	}
	if cod.ivaCero != 0 && slices.Contains(condicionesSinIVA, it.CodigoCondicionIVA) && redondear(valorDe(it.ImporteIVA)) != 0 {
		r.add(p+"importeIVA", *it.ImporteIVA, "debe ser 0 si codigoCondicionIVA es %s (%d)", lista(condicionesSinIVA, "o"), cod.ivaCero)
	}
}

// items controla los ítems y devuelve el IVA de cada uno.
func (r *reglas) items() []float64 {
	iva := make([]float64, len(r.c.Items))
	for i := range r.c.Items {
		r.presencia(i, &codigosCAE)
		iva[i] = r.item(i)
	}
	return iva
}

// item controla los importes del ítem i y devuelve su IVA: el informado o, en los
// comprobantes B, el contenido en el importe.
func (r *reglas) item(i int) float64 {
	it, tipo := &r.c.Items[i], r.c.CodigoTipoComprobante
	p := fmt.Sprintf("items[%d].", i)
	alicuota, ok := it.CodigoCondicionIVA.Alicuota()
	if !ok {
		r.add(p+"codigoCondicionIVA", it.CodigoCondicionIVA, "condición de IVA %d desconocida (consultá CondicionesIVA)", it.CodigoCondicionIVA)
		return 0
	}
	importe, importeIVA := redondear(it.ImporteItem), redondear(valorDe(it.ImporteIVA))
	conIVA, sinIVA := slices.Contains(tiposAM, tipo), slices.Contains(tiposB, tipo)
	contenido := importe - importe/(1+alicuota)

	// Signos (517, 518).
	u := it.CodigoUnidadMedida
	negativo := u == UnidadBonificacion || u == UnidadAnulacion
	switch {
	case negativo && importe >= 0:
		r.add(p+"importeItem", it.ImporteItem, "debe ser menor a 0 con unidad de medida %d (518)", u)
	case !negativo && u != UnidadSena && importe < 0:
		r.add(p+"importeItem", it.ImporteItem, "debe ser mayor o igual a 0 (518)")
	}
	switch {
	case !conIVA:
	case negativo && importeIVA > 0:
		r.add(p+"importeIVA", importeIVA, "debe ser menor o igual a 0 con unidad de medida %d (517)", u)
	case !negativo && u != UnidadSena && importeIVA < 0:
		r.add(p+"importeIVA", importeIVA, "debe ser mayor o igual a 0 (517)")
	}

	bruto := decimal(valorDe(it.PrecioUnitario)) * decimal(it.Cantidad)
	if decimal(it.ImporteBonificacion) > bruto+1e-9 {
		r.add(p+"importeBonificacion", it.ImporteBonificacion, "debe ser menor o igual a precioUnitario * cantidad (511)")
	}
	if u == UnidadBonificacion && !slices.ContainsFunc(r.c.Items, func(o Item) bool {
		return o.CodigoCondicionIVA == it.CodigoCondicionIVA && o.CodigoUnidadMedida != UnidadBonificacion
	}) {
		r.add(p+"codigoUnidadMedida", u, "una bonificación (99) requiere otro ítem con la misma condición de IVA (513)")
	}

	// Fórmulas (515, 519).
	base := bruto - decimal(it.ImporteBonificacion)
	if u == UnidadAnulacion {
		base = -base
	}
	controlar := func(campo string, actual, esperado float64, formula string, codigo int) {
		if !dentroDelMargen(actual, esperado, 1) {
			r.add(p+campo, actual, "debe ser %s = %s (%d)", formula, monto(esperado), codigo)
		}
	}
	sinCantidad := u == UnidadSena || u == UnidadBonificacion
	completo := it.Cantidad != 0 && it.PrecioUnitario != nil
	switch {
	case conIVA && sinCantidad:
		controlar("importeIVA", importeIVA, contenido, "importeItem - importeItem / (1 + alícuota)", 515)
	case conIVA && completo:
		controlar("importeIVA", importeIVA, base*alicuota, "(precioUnitario * cantidad - importeBonificacion) * alícuota", 515)
		controlar("importeItem", importe, base*(1+alicuota), "(precioUnitario * cantidad - importeBonificacion) * (1 + alícuota)", 519)
	case sinIVA && !sinCantidad && completo:
		controlar("importeItem", importe, base, "precioUnitario (con IVA) * cantidad - importeBonificacion", 519)
	}
	if sinIVA || slices.Contains(tiposFCEB, tipo) {
		return contenido
	}
	return importeIVA
}

// bonificaciones: el IVA de las bonificaciones de una condición no supera el del
// resto de sus ítems (516).
func (r *reglas) bonificaciones() {
	if !slices.Contains(tiposAM, r.c.CodigoTipoComprobante) {
		return
	}
	type grupo struct {
		condicion          CondicionIVA
		primera, elementos int
		bonificado, resto  float64
	}
	var grupos []grupo
	for i, it := range r.c.Items {
		if it.CodigoUnidadMedida == UnidadBonificacion &&
			!slices.ContainsFunc(grupos, func(g grupo) bool { return g.condicion == it.CodigoCondicionIVA }) {
			grupos = append(grupos, grupo{condicion: it.CodigoCondicionIVA, primera: i})
		}
	}
	for _, g := range grupos {
		for _, it := range r.c.Items {
			switch {
			case it.CodigoCondicionIVA != g.condicion:
				continue
			case it.CodigoUnidadMedida == UnidadBonificacion:
				g.bonificado += redondear(valorDe(it.ImporteIVA))
			default:
				g.resto += redondear(valorDe(it.ImporteIVA))
			}
			g.elementos++
		}
		g.bonificado = math.Abs(g.bonificado)
		if g.bonificado > g.resto && !dentroDelMargen(g.bonificado, g.resto, g.elementos) {
			r.add(fmt.Sprintf("items[%d].importeIVA", g.primera), valorDe(r.c.Items[g.primera].ImporteIVA),
				"el IVA de las bonificaciones con condición %d (%s) no puede superar el IVA de los ítems de esa condición = %s (516)",
				g.condicion, monto(g.bonificado), monto(g.resto))
		}
	}
}

// subtotales controla los subtotales de IVA contra los ítems y devuelve su suma.
func (r *reglas) subtotales(iva []float64) float64 {
	c := r.c
	// Las condiciones con IVA de los ítems, en el orden en que aparecen.
	var condiciones []CondicionIVA
	for _, it := range c.Items {
		if slices.Contains(condicionesConSubtotal, it.CodigoCondicionIVA) && !slices.Contains(condiciones, it.CodigoCondicionIVA) {
			condiciones = append(condiciones, it.CodigoCondicionIVA)
		}
	}
	var vistos []CondicionIVA
	for i, s := range c.SubtotalesIVA {
		p := fmt.Sprintf("subtotalesIVA[%d].", i)
		if !slices.Contains(condicionesConSubtotal, s.Codigo) {
			r.add(p+"codigo", s.Codigo, "debe ser %s (400)", lista(condicionesConSubtotal, "o"))
			continue
		}
		if slices.Contains(vistos, s.Codigo) {
			r.add(p+"codigo", s.Codigo, "subtotal de IVA %d repetido (402)", s.Codigo)
		}
		vistos = append(vistos, s.Codigo)
		if !slices.Contains(condiciones, s.Codigo) {
			r.add(p+"codigo", s.Codigo, "no hay ítems con condición de IVA %d (403)", s.Codigo)
			continue
		}
		var delCodigo []float64
		for k, it := range c.Items {
			if it.CodigoCondicionIVA == s.Codigo {
				delCodigo = append(delCodigo, iva[k])
			}
		}
		if esperado := suma(delCodigo); !dentroDelMargen(redondear(s.Importe), esperado, len(delCodigo)) {
			r.add(p+"importe", s.Importe, "debe ser la suma del IVA de los ítems con condición %d = %s (401)", s.Codigo, monto(esperado))
		}
	}
	for _, cond := range condiciones {
		if !slices.Contains(vistos, cond) {
			r.add("subtotalesIVA", nil, "falta el subtotal de IVA para la condición %d (403)", cond)
		}
	}
	total := r.totalIVA()
	if total < 0 {
		r.add("subtotalesIVA", nil, "la suma de los subtotales de IVA no puede ser negativa (405)")
	}
	return total
}

// totales controla los importes del comprobante. totalIVA es la suma de los
// subtotales e iva, el de cada ítem.
func (r *reglas) totales(totalIVA float64, iva []float64) {
	c := r.c
	var gravados, noGravados, exentos, todos, tributos []float64
	for i, it := range c.Items {
		importe := redondear(it.ImporteItem)
		todos = append(todos, importe)
		switch {
		case slices.Contains(condicionesGravadas, it.CodigoCondicionIVA):
			gravados = append(gravados, importe-iva[i])
		case it.CodigoCondicionIVA == NoGravado:
			noGravados = append(noGravados, importe)
		case it.CodigoCondicionIVA == Exento:
			exentos = append(exentos, importe)
		}
	}
	for _, t := range c.OtrosTributos {
		tributos = append(tributos, redondear(t.Importe))
	}
	controlar := func(campo string, valor, esperado float64, elementos int, formula string, codigo int) {
		if !dentroDelMargen(redondear(valor), esperado, elementos) {
			r.add(campo, valor, "debe ser %s = %s (%d)", formula, monto(esperado), codigo)
		}
	}
	tipo := c.CodigoTipoComprobante
	if slices.Contains(conReceptorCUIT, tipo) || slices.Contains(tiposB, tipo) {
		controlar("importeGravado", c.ImporteGravado, suma(gravados), len(gravados),
			"la suma de importeItem sin IVA de los ítems gravados", 110)
	}
	controlar("importeNoGravado", c.ImporteNoGravado, suma(noGravados), len(noGravados),
		"la suma de importeItem de los ítems no gravados", 111)
	controlar("importeExento", c.ImporteExento, suma(exentos), len(exentos), "la suma de importeItem de los ítems exentos", 112)
	controlar("importeSubtotal", c.ImporteSubtotal,
		redondear(c.ImporteGravado)+redondear(c.ImporteNoGravado)+redondear(c.ImporteExento), 1,
		"importeGravado + importeNoGravado + importeExento", 113)
	controlar("importeOtrosTributos", c.ImporteOtrosTributos, suma(tributos), len(tributos), "la suma de otrosTributos[].importe", 114)
	controlar("importeTotal", c.ImporteTotal, redondear(c.ImporteSubtotal)+redondear(c.ImporteOtrosTributos)+totalIVA, 1,
		"importeSubtotal + importeOtrosTributos + subtotales de IVA", 115)
	controlar("importeTotal", c.ImporteTotal, redondear(c.ImporteOtrosTributos)+suma(todos), len(todos),
		"importeOtrosTributos + suma de importeItem", 116)
}
