package facturacion

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ramiidv/arca-sdks-go/common"
)

// cuitNoCategorizado es la CUIT genérica del receptor "No Categorizado"
// (validaciones 10067, 10178 y 10283).
const cuitNoCategorizado = 23000000000

// maxCotizacion: la cotización tiene hasta 4 enteros (MonCotiz Double 4+6).
const maxCotizacion = 10_000

// maxImporte: los importes tienen hasta 13 enteros (Double 13+2).
const maxImporte = 1e13

// maxOpcionalesCaucion es el máximo de opcionales con póliza o endoso de
// Seguros de Caución (validación 10280).
const maxOpcionalesCaucion = 6000

// Opcionales que controla el SDK (ver [Client.TiposOpcional]).
const (
	opcionalCBU           = "2101"
	opcionalAlias         = "2102"
	opcionalAnulacion     = "22"
	opcionalTransferencia = "27"

	opcionalNombreVendedor    = "91"
	opcionalDomicilioVendedor = "93"
	opcionalPoliza            = "2901"
	opcionalEndoso            = "2902"
)

var opcionalesFCE = []string{opcionalCBU, opcionalAlias, opcionalAnulacion, opcionalTransferencia}

var (
	facturasYNotasB  = []CbteTipo{FacturaB, NotaDebitoB, NotaCreditoB}
	facturasYNotasAB = []CbteTipo{FacturaA, NotaDebitoA, NotaCreditoA, FacturaB, NotaDebitoB, NotaCreditoB}

	// tiposConOpcionales son los que admiten Opcionales (validación 10068),
	// además de las FCE.
	tiposConOpcionales = slices.Concat(facturasYNotasAB, claseC, claseM,
		[]CbteTipo{ReciboA, ReciboB, CompraBienesUsados, LiquidacionA, LiquidacionB})

	// docTiposComprador son los que admiten Compradores y el receptor que los
	// lleva (validaciones 10136 y 10137).
	docTiposComprador = []common.DocTipo{common.DocTipoCUIT, common.DocTipoCUIL, common.DocTipoCDI}

	cbuRE            = regexp.MustCompile(`^\d{22}$`)
	aliasRE          = regexp.MustCompile(`^[A-Za-z0-9.-]{6,20}$`)
	catorceDigitosRE = regexp.MustCompile(`^\d{14}$`)
)

// invalido arma el error de un campo. value es el valor rechazado (nil si
// falta).
func invalido(field string, value any, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	return &common.ValidationError{
		Message: "Validación: " + msg,
		Field:   field,
		Details: []common.ValidationErrorDetail{{Field: field, Message: msg, Value: value}},
	}
}

// numero escribe un número para un mensaje, sin ceros de más ni exponente.
func numero(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func lista[T ~int](valores []T) string {
	s := make([]string, len(valores))
	for i, v := range valores {
		s[i] = strconv.Itoa(int(v))
	}
	return strings.Join(s, ", ")
}

func esFinito(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// contexto son los datos del cliente que usan las validaciones.
type contexto struct {
	// cuit es la del emisor.
	cuit int64
	// hoy es la fecha según el reloj de ARCA.
	hoy common.Fecha
	// tope es el total en pesos desde el que hay que identificar al consumidor
	// final.
	tope float64
	// tributos son los de la transparencia fiscal (nil: los de por defecto).
	tributos []TributoTipo
}

// validarYTotalizar valida c y calcula sus importes, sin usar la red.
func (ctx contexto) validarYTotalizar(c *Comprobante) (Importes, []AlicuotaIva, error) {
	if err := ctx.validar(c); err != nil {
		return Importes{}, nil, err
	}
	imp, iva, err := CalcularTotales(c.Items, OpcionesTotales{
		ClaseC:                c.CbteTipo.EsClaseC(),
		DescuentoGlobal:       c.DescuentoGlobal,
		Tributos:              c.Tributos,
		TributosTransparencia: ctx.tributos,
	})
	if err != nil {
		return Importes{}, nil, err
	}
	return imp, iva, ctx.checkIdentificacion("docTipo", c.docTipo(), imp.Total, cotizacionDe(c.moneda(), c.Cotizacion))
}

// checkIdentificacion rechaza un comprobante a consumidor final sin identificar
// con un total en pesos igual o mayor al tope (RG 1415, texto según la RG
// 5700/2025). Sin cotización (CanMisMonExt "S") no lo controla: lo rechaza ARCA
// con 10015.
func (ctx contexto) checkIdentificacion(campo string, docTipo common.DocTipo, total, cotizacion float64) error {
	if docTipo != common.DocTipoConsumidorFinal || cotizacion == 0 ||
		!common.AlcanzaMontoIdentificacion(total, cotizacion, ctx.tope) {
		return nil
	}
	return invalido(campo, docTipo, "el total en pesos (%s) alcanza el tope de %s desde el que hay que "+
		"identificar al consumidor final con docTipo y docNro (RG 1415, texto según la RG 5700/2025; validación 10015)",
		numero(redondear(total*cotizacion)), numero(ctx.tope))
}

// validar aplica las validaciones del manual de WSFEv1 que se pueden controlar
// sin la red. Corta en el primer problema.
func (ctx contexto) validar(c *Comprobante) error {
	switch {
	case c.PtoVta < 1:
		return invalido("ptoVta", c.PtoVta, "ptoVta debe ser un entero >= 1")
	case c.CbteTipo == 0:
		return invalido("cbteTipo", nil, "cbteTipo es requerido")
	case c.CbteTipo.EsClaseE():
		return invalido("cbteTipo", c.CbteTipo,
			"los comprobantes de exportación (clase E, tipo %d) se emiten por WSFEX: usar FacturarExpo", c.CbteTipo)
	case c.CbteNro < 0:
		return invalido("cbteNro", c.CbteNro, "cbteNro debe ser un entero >= 1")
	case len(c.Items) == 0:
		return invalido("items", nil, "items no puede estar vacío")
	}
	for _, check := range []func(*Comprobante) error{
		func(c *Comprobante) error { return validarItems(c.Items, c.DescuentoGlobal) },
		checkConcepto,
		ctx.checkVtoPago,
		checkConceptoBienesUsados,
		func(c *Comprobante) error {
			return checkMoneda(monedaWSFE, "", "cotizacion", c.moneda(), c.Cotizacion, c.CanMisMonExt)
		},
		ctx.checkReceptor,
		checkTributos,
		checkCbtesAsoc,
		checkOpcionales,
		checkOpcionalesFCE,
		checkPercepcionNoCategorizado,
		ctx.checkCompradores,
		checkPeriodoAsoc,
		func(c *Comprobante) error { return checkActividades(c.Actividades) },
	} {
		if err := check(c); err != nil {
			return err
		}
	}
	return nil
}

// validarItems valida los items y el descuento. Que el descuento no supere el
// total se controla al calcular los importes.
func validarItems(items []Item, descuento float64) error {
	for i, it := range items {
		f := fmt.Sprintf("items[%d]", i)
		campo, importe := f+".neto", it.Neto
		if it.Total != 0 {
			campo, importe = f+".total", it.Total
		}
		_, conocido := it.IVA.Porcentaje()
		switch {
		case it.Neto != 0 && it.Total != 0:
			return invalido(f, nil, "%s no puede tener 'neto' y 'total' a la vez", f)
		case importe == 0:
			return invalido(campo, nil, "%s.neto o %s.total es requerido y debe ser distinto de 0", f, f)
		case !esFinito(importe):
			return invalido(campo, importe, "%s es requerido y debe ser un número", campo)
		case importe < 0:
			return invalido(campo, importe, "%s no puede ser negativo", campo)
		case importe >= maxImporte:
			return invalido(campo, importe, "%s tiene hasta 13 enteros", campo)
		case it.Exento && it.IVA != 0:
			return invalido(f, nil, "%s no puede tener 'iva' y 'exento' a la vez", f)
		case it.IVA != 0 && !conocido:
			return invalido(f+".iva", it.IVA, "Tipo de IVA desconocido: %d", it.IVA)
		}
	}
	if !esFinito(descuento) || descuento < 0 || descuento >= maxImporte {
		return invalido("descuentoGlobal", descuento, "descuentoGlobal debe ser un número >= 0")
	}
	return nil
}

// checkConcepto controla el concepto y el período de servicio (validaciones
// 10031 a 10035).
func checkConcepto(c *Comprobante) error {
	concepto := c.concepto()
	switch {
	case concepto < ConceptoProductos || concepto > ConceptoProductosYServicios:
		return invalido("concepto", concepto, "concepto debe ser 1 (productos), 2 (servicios) o 3 (productos y servicios)")
	case concepto == ConceptoProductos && c.Servicio != nil:
		return invalido("servicio", nil, "servicio (FchServDesde/FchServHasta) solo se informa con concepto 2 o 3")
	case concepto != ConceptoProductos && c.Servicio == nil:
		return invalido("servicio", nil, "servicio (desde, hasta) es requerido para concepto %d", concepto)
	case c.Servicio != nil && c.Servicio.Desde.IsZero():
		return invalido("servicio.desde", nil, "servicio.desde es requerido")
	case c.Servicio != nil && c.Servicio.Hasta.IsZero():
		return invalido("servicio.hasta", nil, "servicio.hasta es requerido")
	case c.Servicio != nil && c.Servicio.Hasta.Before(c.Servicio.Desde):
		return invalido("servicio.hasta", c.Servicio.Hasta, "servicio.hasta no puede ser anterior a servicio.desde (validación 10032)")
	}
	return nil
}

func checkConceptoBienesUsados(c *Comprobante) error {
	if c.CbteTipo == CompraBienesUsados && c.concepto() != ConceptoProductos {
		return invalido("concepto", c.concepto(), "el tipo 49 (Compra de Bienes Usados) solo admite concepto 1 (validación 10085)")
	}
	return nil
}

// checkVtoPago controla el vencimiento del pago (FchVtoPago):
//   - 10049: obligatorio con concepto 2 o 3.
//   - 10163: obligatorio en las facturas FCE, con cualquier concepto.
//   - 10175: en las notas FCE, solo si son de anulación. Con concepto 2 o 3
//     choca con 10049 (el manual no resuelve el caso): ahí no se valida.
//   - 10031 y 10033: fuera de servicios y FCE, exige FchServDesde/Hasta.
//   - 10036: no puede ser anterior a la fecha del comprobante.
//   - 10164: en FCE, ni a la de presentación.
func (ctx contexto) checkVtoPago(c *Comprobante) error {
	vto, t, productos := c.VtoPago, c.CbteTipo, c.concepto() == ConceptoProductos
	if vto.IsZero() {
		switch {
		case !productos:
			return invalido("vtoPago", nil, "vtoPago es requerido para concepto %d (validación 10049)", c.concepto())
		case t.esFacturaFCE():
			return invalido("vtoPago", nil,
				"vtoPago es requerido en las facturas FCE MiPyME (201, 206, 211), también con concepto 1 (validación 10163)")
		}
		return nil
	}
	switch {
	case productos && t.EsFCE() && !t.esFacturaFCE() && !c.esAnulacion():
		return invalido("vtoPago", vto,
			`en notas de crédito/débito FCE, vtoPago solo se informa si son de anulación (opcional 22 = "S", validación 10175)`)
	case productos && !t.EsFCE():
		return invalido("vtoPago", vto,
			"con concepto 1 (productos), vtoPago solo se informa en facturas FCE MiPyME (validaciones 10031 y 10033)")
	case !c.Fecha.IsZero() && vto.Before(c.Fecha):
		return invalido("vtoPago", vto, "vtoPago no puede ser anterior a la fecha del comprobante (validación 10036)")
	case t.EsFCE() && vto.Before(ctx.hoy):
		return invalido("vtoPago", vto,
			"en FCE MiPyME vtoPago no puede ser anterior a la fecha de presentación (hoy) (validación 10164)")
	}
	return nil
}

// esAnulacion dice si una nota FCE es de anulación (opcional 22 = "S").
func (c *Comprobante) esAnulacion() bool {
	return slices.Contains(c.Opcionales, Opcional{ID: opcionalAnulacion, Valor: "S"})
}

// validacionesMoneda son los códigos de las validaciones de moneda de cada
// servicio.
type validacionesMoneda struct {
	formato                                            string
	cotizacionPES, requerida, valores, soloExtranjeras int
}

var (
	monedaWSFE  = validacionesMoneda{"MonCotiz Double 4+6", 10039, 10038, 10239, 10241}
	monedaWSFEX = validacionesMoneda{"validación 1600", 1601, 1602, 1603, 1605}
)

// checkMoneda controla la moneda, la cotización (0: no se informó) y
// CanMisMonExt. cotiz es el nombre del campo de la cotización y prefijo, el de
// los dos campos.
func checkMoneda(v validacionesMoneda, prefijo, cotiz, moneda string, cotizacion float64, canMisMonExt string) error {
	fCotiz, fCan := prefijo+cotiz, prefijo+"canMisMonExt"
	switch {
	case !esFinito(cotizacion) || cotizacion < 0:
		return invalido(fCotiz, cotizacion, "%s debe ser un número mayor a 0", cotiz)
	case cotizacion >= maxCotizacion:
		return invalido(fCotiz, cotizacion, "%s tiene hasta 4 enteros (%s)", cotiz, v.formato)
	case canMisMonExt != "" && canMisMonExt != "S" && canMisMonExt != "N":
		return invalido(fCan, canMisMonExt, `canMisMonExt debe ser "S" o "N" (validación %d)`, v.valores)
	case moneda == MonedaPesos && cotizacion != 0 && cotizacion != 1:
		return invalido(fCotiz, cotizacion, "con moneda PES %s debe ser 1 (validación %d)", cotiz, v.cotizacionPES)
	case moneda == MonedaPesos && canMisMonExt == "S":
		return invalido(fCan, canMisMonExt, `canMisMonExt "S" solo aplica a moneda extranjera (validación %d)`, v.soloExtranjeras)
	case moneda != MonedaPesos && cotizacion == 0 && canMisMonExt != "S":
		return invalido(fCotiz, nil,
			`%s es requerido para moneda extranjera (salvo canMisMonExt "S", validación %d)`, cotiz, v.requerida)
	}
	return nil
}

// checkReceptor controla el documento y la condición frente al IVA del
// receptor.
func (ctx contexto) checkReceptor(c *Comprobante) error {
	doc, t := c.docTipo(), c.CbteTipo
	if c.DocNro < 0 {
		return invalido("docNro", c.DocNro, "docNro debe ser un entero >= 0")
	}
	switch {
	case doc == common.DocTipoConsumidorFinal && c.DocNro != 0:
		return invalido("docNro", c.DocNro, "con docTipo 99 (consumidor final sin identificar) docNro debe ser 0 (validación 10015)")
	case doc == common.DocTipoConsumidorFinal && t == CompraBienesUsados:
		return invalido("docTipo", nil,
			"el tipo 49 (Compra de Bienes Usados) requiere un vendedor identificado, no docTipo 99 (validación 10015)")
	case doc == common.DocTipoFondoComunInversionCNV && (c.DocNro < 1 || c.DocNro > 9999):
		return invalido("docNro", c.DocNro, "con docTipo 31 (FCI CNV) docNro es un número de 1 a 4 dígitos (validación 10271)")
	case doc == common.DocTipoFondoComunInversionCNV && c.CondicionIVA != common.CondicionIvaIVANoAlcanzado:
		return invalido("condicionIva", c.CondicionIVA,
			"con docTipo 31 (FCI CNV) condicionIva debe ser 15 (IVA No Alcanzado) (validación 10272)")
	case doc != common.DocTipoConsumidorFinal && c.DocNro == 0:
		return invalido("docNro", nil, "docNro es requerido cuando el receptor está identificado (docTipo %d) (validación 10015)", doc)
	}
	if doc == common.DocTipoCUIT || doc == common.DocTipoCUIL {
		if err := checkCUIT("docNro", strconv.FormatInt(c.DocNro, 10)); err != nil {
			return err
		}
	}
	admitidos := t.receptoresAdmitidos()
	switch {
	case c.DocNro == ctx.cuit:
		return invalido("docNro", c.DocNro, "el receptor no puede ser el emisor del comprobante (validación 10069)")
	// CondicionIVAReceptorId es obligatorio según la RG 5616 (validación 10246).
	case doc != common.DocTipoConsumidorFinal && c.CondicionIVA == 0:
		return invalido("condicionIva", nil, "condicionIva es requerido cuando el receptor está identificado (docTipo %d). "+
			"Usar las constantes common.CondicionIva*; se puede obtener del padrón con el paquete padron.", doc)
	case t.EsClaseA() && doc != common.DocTipoCUIT:
		return invalido("docTipo", doc,
			"un comprobante clase A o M requiere un receptor con CUIT (docTipo 80), no %d (validación 10013)", doc)
	case c.CondicionIVA != 0 && admitidos != nil && !slices.Contains(admitidos, c.CondicionIVA):
		return invalido("condicionIva", c.CondicionIVA,
			"la condición frente al IVA %d no es válida para el tipo de comprobante %d (admite %s; validación 10243)",
			c.CondicionIVA, t, lista(admitidos))
	case t.EsFCE() && doc != common.DocTipoCUIT:
		return invalido("docTipo", doc,
			"los comprobantes FCE MiPyME requieren un receptor con CUIT (docTipo 80), no %d (validaciones 10176/10177)", doc)
	case t.EsFCE() && c.DocNro == cuitNoCategorizado:
		return invalido("docNro", nil, "los comprobantes FCE MiPyME no admiten el receptor No Categorizado 23000000000 (validación 10178)")
	}
	return nil
}

func checkCUIT(field, cuit string) error {
	if common.IsValidCUIT(cuit) {
		return nil
	}
	return invalido(field, cuit, "%s no es un CUIT válido (dígito verificador)", field)
}

func checkTributos(c *Comprobante) error {
	for i, t := range c.Tributos {
		f := fmt.Sprintf("tributos[%d].", i)
		if t.ID <= 0 {
			return invalido(f+"id", t.ID, "tributo.id es requerido y debe ser un entero")
		}
		for _, v := range []struct {
			nombre string
			valor  float64
		}{{"importe", t.Importe}, {"baseImp", t.BaseImp}, {"alic", t.Alic}} {
			if !esFinito(v.valor) || v.valor < 0 || v.valor >= maxImporte {
				return invalido(f+v.nombre, v.valor, "tributo.%s debe ser un número >= 0", v.nombre)
			}
		}
	}
	return nil
}

// checkCbtesAsoc controla los comprobantes asociados:
//   - 10197: las notas llevan asociados o PeriodoAsoc; 10153: en FCE, asociados.
//   - 10040: solo los tipos de cbtesAsociables llevan asociados, y de los tipos
//     que indica la tabla.
//   - 10151 y 10158: en las notas FCE, cada asociado lleva CUIT y fecha.
//   - 10156 y 10157: una nota FCE que no es de anulación asocia una sola factura
//     FCE y, además, remitos.
//   - 10183: en las de anulación, una ND asocia una NC, y una NC asocia una
//     factura o una ND.
func checkCbtesAsoc(c *Comprobante) error {
	for i, a := range c.CbtesAsoc {
		f := fmt.Sprintf("cbtesAsoc[%d].", i)
		switch {
		case a.Tipo <= 0:
			return invalido(f+"tipo", nil, "cbtesAsoc.tipo es requerido")
		case a.PtoVta <= 0:
			return invalido(f+"ptoVta", nil, "cbtesAsoc.ptoVta es requerido")
		case a.Nro <= 0:
			return invalido(f+"nro", nil, "cbtesAsoc.nro es requerido")
		}
		if a.CUIT != "" {
			if err := checkCUIT(f+"cuit", a.CUIT); err != nil {
				return err
			}
		}
	}
	nota := c.CbteTipo.esNota()
	notaFCE := nota && c.CbteTipo.EsFCE()
	if len(c.CbtesAsoc) == 0 {
		switch {
		case notaFCE:
			return invalido("cbtesAsoc", nil, "las notas de crédito/débito FCE requieren cbtesAsoc (validación 10153)")
		case nota && c.PeriodoAsoc == nil:
			return invalido("cbtesAsoc", nil, "las notas de crédito/débito requieren cbtesAsoc o periodoAsoc (validación 10197)")
		}
		return nil
	}
	permitidos := cbtesAsociables[c.CbteTipo]
	if permitidos == nil {
		return invalido("cbtesAsoc", nil, "el tipo de comprobante %d no admite comprobantes asociados (validación 10040)", c.CbteTipo)
	}
	for i, a := range c.CbtesAsoc {
		if !slices.Contains(permitidos, a.Tipo) {
			return invalido(fmt.Sprintf("cbtesAsoc[%d].tipo", i), a.Tipo,
				"al tipo %d solo se le asocian los tipos %s (validación 10040)", c.CbteTipo, lista(permitidos))
		}
		if notaFCE {
			if err := checkAsociadoNotaFCE(c, a, fmt.Sprintf("cbtesAsoc[%d].", i)); err != nil {
				return err
			}
		}
	}
	if notaFCE && !c.esAnulacion() {
		facturas := 0
		for _, a := range c.CbtesAsoc {
			if a.Tipo.esFacturaFCE() {
				facturas++
			}
		}
		if facturas != 1 {
			return invalido("cbtesAsoc", nil,
				"una nota de crédito/débito FCE que no es de anulación asocia una sola factura FCE (validación 10156)")
		}
	}
	return nil
}

func checkAsociadoNotaFCE(c *Comprobante, a ComprobanteRef, f string) error {
	switch {
	case a.CUIT == "":
		return invalido(f+"cuit", nil, "en notas de crédito/débito FCE el comprobante asociado lleva cuit (validación 10151)")
	case a.Fecha.IsZero():
		return invalido(f+"fecha", nil, "en notas de crédito/débito FCE el comprobante asociado lleva fecha (validación 10158)")
	case !c.esAnulacion() && !a.Tipo.esFacturaFCE() && !a.Tipo.esRemito():
		return invalido(f+"tipo", a.Tipo, `una nota de crédito/débito FCE que no es de anulación (opcional 22 = "N") asocia la factura FCE `+
			"y remitos (validaciones 10156/10157)")
	// Una ND anula una NC; una NC anula una factura o una ND.
	case c.esAnulacion() && (a.Tipo.esRemito() || c.CbteTipo.EsNotaDebito() != a.Tipo.EsNotaCredito()):
		return invalido(f+"tipo", a.Tipo, "en una anulación FCE, una nota de débito asocia una nota de crédito, y una nota de crédito asocia una "+
			"factura o una nota de débito (validación 10183)")
	}
	return nil
}

// checkOpcionales controla los opcionales en general:
//   - 10068: solo algunos tipos los admiten.
//   - Tipo 49: obligatorios, con el nombre (91) y el domicilio (93) del vendedor
//     (10076, 10078 y 10084).
//   - Seguros de Caución: póliza (2901) y endoso (2902) solo en facturas y notas
//     A y B (10273 y 10275), de 1 a 30 caracteres (10274 y 10276), en igual
//     cantidad (10281) y con hasta 6000 opcionales (10280).
func checkOpcionales(c *Comprobante) error {
	contar := func(id string) (n int) {
		for _, o := range c.Opcionales {
			if o.ID == id {
				n++
			}
		}
		return n
	}
	if len(c.Opcionales) > 0 && !slices.Contains(tiposConOpcionales, c.CbteTipo) && !c.CbteTipo.EsFCE() {
		return invalido("opcionales", nil, "el tipo de comprobante %d no admite opcionales (validación 10068)", c.CbteTipo)
	}
	if c.CbteTipo == CompraBienesUsados {
		if contar(opcionalNombreVendedor) == 0 {
			return invalido("opcionales", nil, "el tipo 49 (Bienes Usados) requiere el opcional 91 (nombre y apellido) (validación 10078)")
		}
		if contar(opcionalDomicilioVendedor) == 0 {
			return invalido("opcionales", nil, "el tipo 49 (Bienes Usados) requiere el opcional 93 (domicilio) (validación 10084)")
		}
	}
	polizas, endosos := contar(opcionalPoliza), contar(opcionalEndoso)
	if polizas+endosos == 0 {
		return nil
	}
	if !slices.Contains(facturasYNotasAB, c.CbteTipo) {
		return invalido("opcionales", nil,
			"los opcionales 2901 (póliza) y 2902 (endoso) son solo para comprobantes 1, 2, 3, 6, 7 y 8 (validaciones 10273/10275)")
	}
	for i, o := range c.Opcionales {
		if o.ID != opcionalPoliza && o.ID != opcionalEndoso {
			continue
		}
		primero, _ := utf8.DecodeRuneInString(o.Valor)
		if n := utf8.RuneCountInString(o.Valor); n == 0 || n > 30 || unicode.IsSpace(primero) {
			return invalido(fmt.Sprintf("opcionales[%d].valor", i), o.Valor,
				"el opcional %s lleva de 1 a 30 caracteres (validaciones 10274/10276)", o.ID)
		}
	}
	if polizas != endosos {
		return invalido("opcionales", nil, "los opcionales 2901 (%d) y 2902 (%d) van en igual cantidad (validación 10281)", polizas, endosos)
	}
	if len(c.Opcionales) > maxOpcionalesCaucion {
		return invalido("opcionales", nil, "con póliza/endoso se admiten hasta %d opcionales (validación 10280)", maxOpcionalesCaucion)
	}
	return nil
}

// checkOpcionalesFCE controla los opcionales de los comprobantes FCE MiPyME:
//   - 10169: los demás comprobantes no llevan 2101, 2102, 22 ni 27.
//   - 10165: el 2101 (CBU) son 22 dígitos; 10166: el 2102 (alias), de 6 a 20
//     caracteres.
//   - Facturas: llevan el 2101 (10168) y el 27 (10216), con "SCA" (transferencia
//     al sistema de circulación abierta) o "ADC" (agente de depósito colectivo)
//     (10214 y 10215), y no llevan el 22 (10171).
//   - Notas: llevan el 22 (10173), con "S" o "N" (10167), y no llevan 2101, 2102
//     ni 27 (10172).
func checkOpcionalesFCE(c *Comprobante) error {
	indice := func(ids ...string) int {
		return slices.IndexFunc(c.Opcionales, func(o Opcional) bool { return slices.Contains(ids, o.ID) })
	}
	campo := func(i int, nombre string) string { return fmt.Sprintf("opcionales[%d].%s", i, nombre) }
	prohibir := func(msg string, ids ...string) error {
		if i := indice(ids...); i >= 0 {
			return invalido(campo(i, "id"), c.Opcionales[i].ID, "%s", msg)
		}
		return nil
	}
	exigirValor := func(id, msg string, valores ...string) error {
		if i := indice(id); !slices.Contains(valores, c.Opcionales[i].Valor) {
			return invalido(campo(i, "valor"), c.Opcionales[i].Valor, "%s", msg)
		}
		return nil
	}

	if !c.CbteTipo.EsFCE() {
		if i := indice(opcionalesFCE...); i >= 0 {
			return invalido(campo(i, "id"), c.Opcionales[i].ID,
				"el opcional %s es solo para FCE MiPyME (201 a 213); no se informa en otros comprobantes (validación 10169)", c.Opcionales[i].ID)
		}
		return nil
	}
	if i := indice(opcionalCBU); i >= 0 && !cbuRE.MatchString(c.Opcionales[i].Valor) {
		return invalido(campo(i, "valor"), c.Opcionales[i].Valor, "el opcional 2101 (CBU) debe tener 22 dígitos (validación 10165)")
	}
	if i := indice(opcionalAlias); i >= 0 && !aliasRE.MatchString(c.Opcionales[i].Valor) {
		return invalido(campo(i, "valor"), c.Opcionales[i].Valor,
			"el opcional 2102 (alias) debe tener de 6 a 20 caracteres: letras, números, punto o guion (validación 10166)")
	}
	if c.CbteTipo.esNota() {
		if err := prohibir("las notas de crédito/débito FCE MiPyME no llevan CBU (2101), alias (2102) ni transferencia (27) (validación 10172)",
			opcionalCBU, opcionalAlias, opcionalTransferencia); err != nil {
			return err
		}
		if indice(opcionalAnulacion) < 0 {
			return invalido("opcionales", nil,
				`las notas de crédito/débito FCE MiPyME requieren el opcional 22 (anulación "S" o "N", validación 10173)`)
		}
		return exigirValor(opcionalAnulacion, `el opcional 22 de FCE MiPyME debe ser "S" o "N" (validación 10167)`, "S", "N")
	}
	if err := prohibir("las facturas FCE MiPyME no llevan el opcional 22 (anulación) (validación 10171)", opcionalAnulacion); err != nil {
		return err
	}
	if indice(opcionalCBU) < 0 {
		return invalido("opcionales", nil,
			"las facturas FCE MiPyME (201, 206, 211) requieren el opcional 2101 con el CBU del emisor (validación 10168)")
	}
	if indice(opcionalTransferencia) < 0 {
		return invalido("opcionales", nil,
			`las facturas FCE MiPyME (201, 206, 211) requieren el opcional 27 con "SCA" o "ADC" (validación 10216)`)
	}
	return exigirValor(opcionalTransferencia,
		`el opcional 27 de FCE MiPyME debe ser "SCA" o "ADC" (validaciones 10214/10215)`, "SCA", "ADC")
}

// checkPercepcionNoCategorizado es la validación 10067: una factura o nota B al
// receptor No Categorizado con importes gravados y sin tributos requiere el
// tributo 13. Con otros tributos, que falte el 13 es la 10283, que solo observa.
func checkPercepcionNoCategorizado(c *Comprobante) error {
	if !slices.Contains(facturasYNotasB, c.CbteTipo) || c.docTipo() != common.DocTipoCUIT || c.DocNro != cuitNoCategorizado {
		return nil
	}
	gravado := slices.ContainsFunc(c.Items, func(i Item) bool { return i.IVA != 0 })
	conTributos := slices.ContainsFunc(c.Tributos, func(t Tributo) bool { return redondear(t.Importe) > 0 })
	if gravado && !conTributos {
		return invalido("tributos", nil, "al receptor No Categorizado (23000000000) con importes gravados hay que informar el tributo 13 "+
			"(Percepción de IVA No Categorizado) con importe > 0 (validación 10067)")
	}
	return nil
}

// checkCompradores controla los comprobantes con varios receptores
// (validaciones 10134 a 10147, 10150 y 10194): solo clases A, B, C o M (no FCE)
// con concepto 1.
func (ctx contexto) checkCompradores(c *Comprobante) error {
	if len(c.Compradores) == 0 {
		return nil
	}
	t, doc := c.CbteTipo, c.docTipo()
	switch {
	case t.EsFCE():
		return invalido("compradores", nil, "los comprobantes FCE MiPyME no admiten compradores (validación 10194)")
	case !t.EsClaseA() && !t.EsClaseB() && !t.EsClaseC():
		return invalido("compradores", t, "compradores solo se informa en comprobantes A, B, C o M (validación 10134)")
	case c.concepto() != ConceptoProductos:
		return invalido("compradores", c.concepto(), "compradores solo se informa con concepto 1 (productos) (validación 10150)")
	case !slices.Contains(docTiposComprador, doc):
		return invalido("compradores", doc, "compradores solo se informa con receptor docTipo 80, 86 u 87 (validación 10136)")
	case len(c.Compradores) < 2:
		return invalido("compradores", len(c.Compradores), "compradores tiene que tener al menos 2 (validación 10145)")
	}
	var suma, mayor, receptor int64 // en centésimos de porcentaje; receptor 0: no está
	for i, k := range c.Compradores {
		f := fmt.Sprintf("compradores[%d].", i)
		centesimos := math.Round(k.Porcentaje * 100)
		mismo := func(o Comprador) bool { return o.DocTipo == k.DocTipo && o.DocNro == k.DocNro }
		switch {
		case !slices.Contains(docTiposComprador, k.DocTipo):
			return invalido(f+"docTipo", k.DocTipo, "docTipo de un comprador debe ser 80, 86 u 87 (validación 10137)")
		case k.DocNro <= 0:
			return invalido(f+"docNro", k.DocNro, "docNro de un comprador es requerido (validación 10138)")
		case k.DocNro < 1e10 || k.DocNro >= 1e11:
			return invalido(f+"docNro", k.DocNro, "docNro de un comprador es un número de 11 dígitos (validación 10139)")
		case k.DocNro == ctx.cuit:
			return invalido(f+"docNro", k.DocNro, "un comprador no puede ser el emisor del comprobante (validación 10140)")
		case !esFinito(k.Porcentaje) || k.Porcentaje <= 0 || k.Porcentaje > 100:
			return invalido(f+"porcentaje", k.Porcentaje, "porcentaje debe ser mayor a 0 y hasta 100 (validaciones 10143/10144)")
		case math.Abs(k.Porcentaje*100-centesimos) > 1e-6:
			return invalido(f+"porcentaje", k.Porcentaje, "porcentaje tiene hasta 2 decimales (validación 10143)")
		case slices.ContainsFunc(c.Compradores[:i], mismo):
			return invalido(f+"docNro", k.DocNro, "los compradores no pueden repetirse (validación 10141)")
		}
		p := int64(centesimos)
		suma += p
		mayor = max(mayor, p)
		if k.DocTipo == doc && k.DocNro == c.DocNro {
			receptor = p
		}
	}
	switch {
	case suma != 10_000:
		return invalido("compradores", nil, "los porcentajes de los compradores deben sumar 100 (suman %s, validación 10147)", numero(pesos(suma)))
	case receptor == 0:
		return invalido("compradores", nil, "uno de los compradores tiene que ser el receptor del comprobante (validación 10145)")
	case receptor != mayor:
		return invalido("compradores", nil, "el comprador de mayor porcentaje tiene que ser el receptor del comprobante (validación 10146)")
	}
	return nil
}

func checkPeriodoAsoc(c *Comprobante) error {
	p := c.PeriodoAsoc
	switch {
	case p == nil:
		return nil
	case !c.CbteTipo.esNota():
		return invalido("periodoAsoc", nil, "periodoAsoc solo se informa en notas de crédito o débito (validación 10198)")
	case c.CbteTipo.EsFCE():
		return invalido("periodoAsoc", nil, "los comprobantes FCE MiPyME no admiten periodoAsoc (validación 10196)")
	case p.Desde.IsZero():
		return invalido("periodoAsoc.desde", nil, "periodoAsoc.desde es requerido")
	case p.Hasta.IsZero():
		return invalido("periodoAsoc.hasta", nil, "periodoAsoc.hasta es requerido")
	case p.Hasta.Before(p.Desde):
		return invalido("periodoAsoc.hasta", p.Hasta, "periodoAsoc.hasta debe ser igual o posterior a periodoAsoc.desde (validación 10207)")
	}
	return nil
}

func checkActividades(actividades []int64) error {
	for i, a := range actividades {
		if a < 1 {
			f := fmt.Sprintf("actividades[%d]", i)
			return invalido(f, a, "%s debe ser un entero >= 1", f)
		}
	}
	return nil
}

// validarCabecera y validarDetalle son las validaciones de una solicitud armada
// a mano.
func validarCabecera(ptoVta int, cbteTipo CbteTipo, detalles int) error {
	switch {
	case ptoVta < 1:
		return invalido("ptoVta", ptoVta, "ptoVta debe ser >= 1")
	case cbteTipo == 0:
		return invalido("cbteTipo", nil, "cbteTipo es requerido")
	case cbteTipo.EsClaseE():
		return invalido("cbteTipo", cbteTipo, "los comprobantes clase E se emiten por WSFEX (AutorizarExpo)")
	case detalles == 0:
		return invalido("detalles", nil, "detalles no puede estar vacío")
	}
	return nil
}

func (ctx contexto) validarDetalle(i int, d *Detalle, cbteTipo CbteTipo) error {
	f := fmt.Sprintf("detalles[%d].", i)
	for _, v := range []struct {
		nombre string
		valor  float64
	}{
		{"impTotal", d.ImpTotal}, {"impTotConc", d.ImpTotConc}, {"impNeto", d.ImpNeto},
		{"impOpEx", d.ImpOpEx}, {"impTrib", d.ImpTrib}, {"impIva", d.ImpIVA},
	} {
		if !esFinito(v.valor) {
			return invalido(f+v.nombre, v.valor, "%s debe ser un número finito", v.nombre)
		}
	}
	switch {
	case d.CbteDesde == 0:
		return invalido(f+"cbteDesde", nil, "cbteDesde es requerido")
	case d.CbteHasta == 0:
		return invalido(f+"cbteHasta", nil, "cbteHasta es requerido")
	case d.CbteFch.IsZero():
		return invalido(f+"cbteFch", nil, "cbteFch es requerido")
	case d.MonID == "":
		return invalido(f+"monId", nil, "monId es requerido")
	case d.MonCotiz == 0 && d.CanMisMonExt != "S":
		return invalido(f+"monCotiz", nil, `monCotiz es requerido (salvo moneda extranjera con canMisMonExt "S")`)
	}
	if err := checkMoneda(monedaWSFE, f, "monCotiz", d.MonID, d.MonCotiz, d.CanMisMonExt); err != nil {
		return err
	}
	if err := ctx.checkIdentificacion(f+"docTipo", d.DocTipo, d.ImpTotal, cotizacionDe(d.MonID, d.MonCotiz)); err != nil {
		return err
	}
	if d.CondicionIVAReceptor == 0 {
		return invalido(f+"condicionIvaReceptorId", nil,
			"condicionIvaReceptorId es requerido, también para consumidor final (RG 5616, validación 10246)")
	}
	return checkSumas(f, d, cbteTipo)
}

// cuadra aplica el margen de error del manual de WSFEv1: un error relativo de
// hasta 0,01 % o absoluto de hasta 0,01 por cada elemento sumado.
func cuadra(informado, calculado float64, elementos int) bool {
	dif := math.Abs(informado - calculado)
	return dif <= 0.01*float64(max(1, elementos))+1e-9 || (calculado != 0 && dif/math.Abs(calculado) <= 0.0001)
}

// checkSumas controla los totales: 10048 (ImpTotal), 10023 (ImpIVA contra el
// detalle de IVA) y 10029 (ImpTrib contra los tributos).
func checkSumas(f string, d *Detalle, cbteTipo CbteTipo) error {
	suma := d.ImpTotConc + d.ImpNeto + d.ImpOpEx + d.ImpTrib + d.ImpIVA
	if !cuadra(d.ImpTotal, suma, 1) {
		return invalido(f+"impTotal", d.ImpTotal,
			"impTotal (%s) debe ser igual a impTotConc + impNeto + impOpEx + impTrib + impIva (%s) (validación 10048)",
			numero(d.ImpTotal), numero(redondear(suma)))
	}
	if !cbteTipo.EsClaseC() {
		suma = 0
		for _, a := range d.IVA {
			suma += a.Importe
		}
		if !cuadra(d.ImpIVA, suma, len(d.IVA)) {
			return invalido(f+"impIva", d.ImpIVA, "impIva (%s) debe ser igual a la suma de iva[].importe (%s) (validación 10023)",
				numero(d.ImpIVA), numero(redondear(suma)))
		}
	}
	suma = 0
	for _, t := range d.Tributos {
		suma += t.Importe
	}
	if !cuadra(d.ImpTrib, suma, len(d.Tributos)) {
		return invalido(f+"impTrib", d.ImpTrib, "impTrib (%s) debe ser igual a la suma de tributos[].importe (%s) (validación 10029)",
			numero(d.ImpTrib), numero(redondear(suma)))
	}
	return nil
}

// validarFechaHora controla un CbteFchHsGen (yyyymmddhhmmss).
func validarFechaHora(field, v string) error {
	if !catorceDigitosRE.MatchString(v) {
		return invalido(field, v, "%s debe tener formato yyyymmddhhmmss", field)
	}
	if _, err := common.ParseFecha(v[:8]); err != nil {
		return invalido(field, v, "%s: la fecha no existe", field)
	}
	if _, err := time.Parse("150405", v[8:]); err != nil {
		return invalido(field, v, "%s: la hora no es válida", field)
	}
	return nil
}
