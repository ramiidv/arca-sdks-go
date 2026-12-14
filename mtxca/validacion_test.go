package mtxca_test

import (
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/mtxca"
)

var codigoRegla = regexp.MustCompile(`\([\d-]+\)$`)

// problemas resume un error de validación: "campo (código); campo (código)".
func problemas(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var out []string
	for _, d := range como[*common.ValidationError](t, err).Details {
		out = append(out, strings.TrimSpace(d.Field+" "+codigoRegla.FindString(d.Message)))
	}
	return strings.Join(out, "; ")
}

type cambio = func(*mtxca.Comprobante)

func tipo(t mtxca.CbteTipo) cambio { return func(c *mtxca.Comprobante) { c.CodigoTipoComprobante = t } }

func asociar(asociados ...mtxca.ComprobanteAsociado) cambio {
	return func(c *mtxca.Comprobante) { c.ComprobantesAsociados = asociados }
}

func asociado(t mtxca.CbteTipo, cuit string) mtxca.ComprobanteAsociado {
	return mtxca.ComprobanteAsociado{CodigoTipoComprobante: t, NumeroPuntoVenta: 1, NumeroComprobante: 1, CUIT: cuit}
}

func datos(l ...mtxca.DatoAdicional) cambio {
	return func(c *mtxca.Comprobante) { c.DatosAdicionales = l }
}

func comprar(l ...mtxca.Comprador) cambio {
	return func(c *mtxca.Comprobante) { c.Compradores = l }
}

func periodo(c *mtxca.Comprobante) {
	c.PeriodoComprobantesAsociados = &mtxca.Periodo{FechaDesde: fecha("20261001"), FechaHasta: fecha("20261031")}
}

func servicios(c *mtxca.Comprobante) {
	c.CodigoConcepto, c.FechaServicioDesde, c.FechaServicioHasta = mtxca.ConceptoServicios, fecha("20261101"), fecha("20261130")
}

func vencimiento(c *mtxca.Comprobante) { c.FechaVencimientoPago = fecha("20261130") }

func noCategorizado(c *mtxca.Comprobante) {
	c.CodigoTipoDocumento, c.NumeroDocumento, c.CondicionIVAReceptor = common.DocTipoCUIT, "23-00000000-0", common.CondicionIvaNoCategorizado
}

func item(f func(*mtxca.Item)) cambio { return func(c *mtxca.Comprobante) { f(&c.Items[0]) } }

// fce es una FCE válida del tipo indicado, sin vencimiento de pago.
func fce(t mtxca.CbteTipo, cambios ...cambio) mtxca.Comprobante {
	base := datos(mtxca.DatoAdicional{T: mtxca.DatoCBU, C1: "0110599500000041817221"}, mtxca.DatoAdicional{T: mtxca.DatoTransferencia, C1: "SCA"})
	if t != mtxca.FCEFacturaA && t != mtxca.FCEFacturaB {
		factura := mtxca.FCEFacturaA
		if t > mtxca.FCEFacturaB {
			factura = mtxca.FCEFacturaB
		}
		base = func(c *mtxca.Comprobante) {
			datos(mtxca.DatoAdicional{T: mtxca.DatoAnulacion, C1: "N"})(c)
			asociar(asociado(factura, cuitEmisor))(c)
		}
	}
	return facturaA(append([]cambio{tipo(t), base}, cambios...)...)
}

func alicuota(cond mtxca.CondicionIVA, iva float64) cambio {
	return func(c *mtxca.Comprobante) {
		c.OtrosTributos, c.ImporteOtrosTributos, c.ImporteTotal = nil, 0, 100+iva
		i := &c.Items[0]
		i.CodigoCondicionIVA, i.ImporteIVA, i.ImporteItem = cond, new(iva), 100+iva
		c.SubtotalesIVA = []mtxca.SubtotalIVA{{Codigo: cond, Importe: iva}}
	}
}

// bonificar agrega una bonificación y sus efectos en los totales.
func bonificar(neto float64) cambio {
	return func(c *mtxca.Comprobante) {
		c.OtrosTributos, c.ImporteOtrosTributos = nil, 0
		c.Items = append(c.Items, mtxca.Item{
			Descripcion: "Bonificación", CodigoUnidadMedida: mtxca.UnidadBonificacion, CodigoCondicionIVA: mtxca.IVA21,
			ImporteIVA: new(-neto * 0.21), ImporteItem: -neto * 1.21,
		})
		c.ImporteGravado, c.ImporteSubtotal, c.ImporteTotal = 100-neto, 100-neto, max(0, (100-neto)*1.21)
		c.SubtotalesIVA[0].Importe = (100 - neto) * 0.21
	}
}

// Los códigos son los de las validaciones del manual. Los de la columna caea son
// los de informar el mismo comprobante con CAEA, donde ARCA controla menos.
func TestReglas(t *testing.T) {
	const otroCUIT = "30000000007"
	dato := func(t int, c1 string) mtxca.DatoAdicional { return mtxca.DatoAdicional{T: t, C1: c1} }
	uno := mtxca.Comprador{CodigoTipoDocumento: common.DocTipoCUIT, NumeroDocumento: "30-00000000-7", Porcentaje: 60}
	dos := mtxca.Comprador{CodigoTipoDocumento: common.DocTipoCUIL, NumeroDocumento: "20111111112", Porcentaje: 40}
	con := func(c mtxca.Comprador, f func(*mtxca.Comprador)) mtxca.Comprador { f(&c); return c }
	for nombre, x := range map[string]struct {
		cbte      mtxca.Comprobante
		cae, caea string
	}{
		"factura A":                  {facturaA(), "", ""},
		"factura B":                  {facturaB(), "", ""},
		"bonificación":               {facturaA(bonificar(10)), "", ""},
		"IVA 5%":                     {facturaA(alicuota(mtxca.IVA5, 5)), "", ""},
		"IVA 2,5%":                   {facturaA(alicuota(mtxca.IVA2Coma5, 2.5)), "", ""},
		"IVA mal calculado":          {facturaA(alicuota(mtxca.IVA5, 10)), "items[0].importeIVA (515); items[0].importeItem (519)", ""},
		"condición desconocida":      {facturaA(item(func(i *mtxca.Item) { i.CodigoCondicionIVA = 7 })), "importeGravado (110); items[0].codigoCondicionIVA; subtotalesIVA[0].codigo (403)", ""},
		"bonificación excesiva":      {facturaA(bonificar(120)), "importeTotal (115); importeTotal (116); items[1].importeIVA (516); subtotalesIVA (405)", ""},
		"total con margen":           {facturaA(func(c *mtxca.Comprobante) { c.ImporteTotal = 122.01 }), "", ""},
		"sin condición del receptor": {facturaA(func(c *mtxca.Comprobante) { c.CondicionIVAReceptor = 0 }), "condicionIVAReceptor (190)", "condicionIVAReceptor (390)"},
		"concepto desconocido":       {facturaA(func(c *mtxca.Comprobante) { c.CodigoConcepto = 4 }), "codigoConcepto (121)", "codigoConcepto (713)"},
		"vencimiento con productos":  {facturaA(vencimiento), "fechaVencimientoPago (122-124)", ""},

		"FCE sin vencimiento":          {fce(mtxca.FCEFacturaA), "fechaVencimientoPago (148)", "fechaVencimientoPago (764)"},
		"FCE B sin vencimiento":        {fce(mtxca.FCEFacturaB, servicios), "fechaVencimientoPago (148)", "fechaVencimientoPago (764)"},
		"FCE":                          {fce(mtxca.FCEFacturaA, vencimiento), "", ""},
		"nota FCE":                     {fce(mtxca.FCENotaDebitoA, servicios), "", ""},
		"nota FCE B con vencimiento":   {fce(mtxca.FCENotaCreditoB, vencimiento), "fechaVencimientoPago (149)", "fechaVencimientoPago (765)"},
		"FCE sin opción":               {fce(mtxca.FCEFacturaA, vencimiento, datos(dato(21, "CBU"))), "datosAdicionales (335)", "datosAdicionales (933)"},
		"FCE con anulación":            {fce(mtxca.FCEFacturaA, vencimiento, datos(dato(21, "CBU"), dato(27, "ADC"), dato(22, "N"))), "datosAdicionales[2].t (330)", "datosAdicionales[2].t (928)"},
		"nota FCE sin datos":           {fce(mtxca.FCENotaCreditoA, datos()), "datosAdicionales (329)", "datosAdicionales (927)"},
		"dato FCE en otro comprobante": {facturaA(datos(dato(22, "N"))), "datosAdicionales[0].t (326)", ""},
		"dato 5":                       {facturaA(datos(dato(5, "6"))), "", ""},
		"dato 5 de dos cifras":         {facturaA(datos(dato(5, "12"))), "datosAdicionales[0].c1 (339)", "datosAdicionales[0].c1 (937)"},
		"dato 5 inválido":              {facturaA(datos(dato(5, "7"))), "datosAdicionales[0].c1 (339)", "datosAdicionales[0].c1 (937)"},

		"nota FCE con otro emisor": {fce(mtxca.FCENotaCreditoA, asociar(asociado(201, otroCUIT))), "comprobantesAsociados[0].cuit (210)", "comprobantesAsociados[0].cuit (810)"},
		"nota FCE sin cuit":        {fce(mtxca.FCENotaCreditoA, asociar(asociado(201, ""))), "comprobantesAsociados[0].cuit (209)", "comprobantesAsociados[0].cuit (809)"},
		"nota FCE sin asociados":   {fce(mtxca.FCENotaCreditoA, asociar()), "comprobantesAsociados (212)", "comprobantesAsociados (812)"},
		"nota FCE con remito":      {fce(mtxca.FCENotaCreditoA, asociar(asociado(201, cuitEmisor), asociado(91, ""))), "", ""},
		"anulación de otra nota":   {fce(mtxca.FCENotaCreditoA, asociar(asociado(202, cuitEmisor)), datos(dato(22, "S"))), "", ""},
		"nota sin asociados":       {facturaA(tipo(mtxca.NotaCreditoM)), "comprobantesAsociados (160)", "comprobantesAsociados (778)"},
		"nota con asociado":        {facturaA(tipo(mtxca.NotaDebitoA), asociar(asociado(1, ""))), "", ""},
		"nota con período":         {facturaA(tipo(mtxca.NotaDebitoA), periodo), "", ""},
		"nota con los dos":         {facturaA(tipo(mtxca.NotaCreditoA), periodo, asociar(asociado(1, ""))), "periodoComprobantesAsociados (161)", "periodoComprobantesAsociados (779)"},
		"factura con período":      {facturaB(periodo), "periodoComprobantesAsociados (162)", "periodoComprobantesAsociados (780)"},
		"no categorizado":          {facturaB(noCategorizado), "", ""},
		"no categorizado sin tributo": {facturaB(noCategorizado, func(c *mtxca.Comprobante) { c.OtrosTributos, c.ImporteOtrosTributos, c.ImporteTotal = nil, 0, 221 }),
			"otrosTributos (145)", ""},
		"no categorizado con un tributo en 0": {facturaB(noCategorizado, func(c *mtxca.Comprobante) {
			c.OtrosTributos, c.ImporteOtrosTributos, c.ImporteTotal = []mtxca.OtroTributo{{Codigo: 13}}, 0, 221
		}), "otrosTributos (145)", ""},
		"no categorizado con otra condición": {facturaB(noCategorizado, func(c *mtxca.Comprobante) { c.CondicionIVAReceptor = 5 }), "numeroDocumento (342)", "numeroDocumento (889)"},

		"compradores":                       {facturaA(comprar(uno, dos)), "", "compradores (753)"},
		"compradores de servicios":          {facturaA(servicios, vencimiento, comprar(uno, dos)), "compradores (432)", "compradores (753)"},
		"un comprador":                      {facturaA(comprar(con(uno, func(c *mtxca.Comprador) { c.Porcentaje = 99.99 }))), "compradores (420); compradores (427)", "compradores (753)"},
		"comprador con DNI":                 {facturaA(comprar(uno, con(dos, func(c *mtxca.Comprador) { c.CodigoTipoDocumento = common.DocTipoDNI }))), "compradores[1].codigoTipoDocumento (422)", "compradores (753)"},
		"comprador emisor":                  {facturaA(comprar(uno, con(dos, func(c *mtxca.Comprador) { c.NumeroDocumento = cuitEmisor }))), "compradores[1].numeroDocumento (426)", "compradores (753)"},
		"receptor que no es el mayor":       {facturaA(comprar(con(uno, func(c *mtxca.Comprador) { c.Porcentaje = 40 }), con(dos, func(c *mtxca.Comprador) { c.Porcentaje = 60 }))), "compradores (429)", "compradores (753)"},
		"compradores sin el receptor":       {facturaA(comprar(con(uno, func(c *mtxca.Comprador) { c.NumeroDocumento = "20222222223" }), dos)), "compradores (428)", "compradores (753)"},
		"compradores en un comprobante FCE": {fce(mtxca.FCENotaDebitoA, comprar(uno, dos)), "compradores (433)", "compradores (753)"},
	} {
		t.Run(nombre, func(t *testing.T) {
			c, _ := cliente(t, nil)
			if got := problemas(t, c.Validar(x.cbte)); got != x.cae {
				t.Errorf("con CAE: %q, se esperaba %q", got, x.cae)
			}
			paraCAEA(&x.cbte)
			if got := problemas(t, c.ValidarCAEA(x.cbte)); got != x.caea {
				t.Errorf("con CAEA: %q, se esperaba %q", got, x.caea)
			}
		})
	}
}

// El tope del consumidor final usa el total exacto en pesos.
func TestTopeConsumidorFinal(t *testing.T) {
	anonima := func(total, cotizacion float64, moneda string) mtxca.Comprobante {
		return facturaB(func(c *mtxca.Comprobante) {
			c.CodigoTipoDocumento, c.NumeroDocumento = 0, ""
			c.ImporteTotal, c.CotizacionMoneda, c.CodigoMoneda = total, cotizacion, moneda
			if cotizacion == 0 {
				c.CancelaEnMismaMonedaExtranjera = "S"
			}
		})
	}
	con99 := anonima(221.01, 1, "PES")
	con99.CodigoTipoDocumento, con99.NumeroDocumento = common.DocTipoConsumidorFinal, "0"
	claseA := facturaA(func(c *mtxca.Comprobante) { c.CodigoTipoDocumento, c.NumeroDocumento = 0, "" })
	for nombre, x := range map[string]struct {
		cbte mtxca.Comprobante
		tope float64
		want bool
	}{
		"alcanza":                {anonima(221.01, 1, "PES"), 221.01, true},
		"no alcanza":             {anonima(221.01, 1, "PES"), 221.02, false},
		"tipo 99":                {con99, 221, true},
		"sin tope":               {con99, math.Inf(1), false},
		"identificado":           {facturaB(), 1, false},
		"por defecto":            {anonima(10_000_000, 1, "PES"), 0, true},
		"por defecto, justo":     {anonima(9_999_999.99, 1, "PES"), 0, false},
		"en dólares":             {anonima(10_000, 1000, "DOL"), 0, true},
		"en dólares, sin llegar": {anonima(9999.99, 1000.000999, "DOL"), 0, false},
		"sin cotización":         {anonima(221.01, 0, "DOL"), 1, false},
		"pesos con cotización":   {anonima(221.01, 2, "PES"), 300, false},
		"clase A":                {claseA, 1, false},
	} {
		c, _ := cliente(t, nil, func(c *mtxca.Config) { c.MontoIdentificacionConsumidorFinal = x.tope })
		got := false
		if err := c.Validar(x.cbte); err != nil {
			for _, d := range como[*common.ValidationError](t, err).Details {
				got = got || d.Field == "codigoTipoDocumento" && d.Value == common.DocTipoConsumidorFinal
			}
		}
		if got != x.want {
			t.Errorf("%s: %v, se esperaba %v", nombre, got, x.want)
		}
		paraCAEA(&x.cbte)
		if got := campos(c.ValidarCAEA(x.cbte)); nombre != "clase A" && strings.Contains(got, "codigoTipoDocumento") {
			t.Errorf("%s: con CAEA no se controla el tope (%s)", nombre, got)
		}
	}
}

// Los datos con un formato inválido no llegan a ARCA ni a las reglas, y no
// cambian el comprobante del que llama.
func TestFormato(t *testing.T) {
	c, tr := cliente(t, nil)
	for want, cbte := range map[string]mtxca.Comprobante{
		"importeOtrosTributos importeTotal": facturaA(func(c *mtxca.Comprobante) { c.ImporteTotal, c.ImporteOtrosTributos = math.NaN(), -1 }),
		"codigoMoneda":                      facturaA(func(c *mtxca.Comprobante) { c.CodigoMoneda, c.ImporteTotal = "PESOS", 500 }),
		"items":                             facturaA(func(c *mtxca.Comprobante) { c.Items = nil }),
		"numeroDocumento compradores[0].numeroDocumento": facturaA(comprar(mtxca.Comprador{CodigoTipoDocumento: 80, NumeroDocumento: "20-12345678-0", Porcentaje: 60}),
			func(c *mtxca.Comprobante) { c.NumeroDocumento = "30000000008" }),
	} {
		_, err1 := c.Autorizar(t.Context(), cbte)
		_, err2 := c.AutorizarSinReglas(t.Context(), cbte)
		_, err3 := c.AutorizarAjusteIVA(t.Context(), cbte)
		for _, err := range []error{err1, err2, err3} {
			if got := campos(err); got != want {
				t.Errorf("campos %q, se esperaba %q", got, want)
			}
		}
		if len(cbte.Compradores) > 0 && cbte.Compradores[0].NumeroDocumento != "20-12345678-0" {
			t.Error("se modificó el comprobante recibido")
		}
	}
	// Los datos propios del CAEA no van al autorizar con CAE, y al revés.
	_, err := c.AutorizarSinReglas(t.Context(), facturaA(paraCAEA, func(c *mtxca.Comprobante) {
		c.CodigoTipoAutorizacion, c.FechaVencimiento = "A", fecha("20261130")
	}))
	if got := campos(err); got != "codigoTipoAutorizacion codigoAutorizacion fechaVencimiento fechaHoraGen" {
		t.Errorf("CAE con datos de CAEA: %q", got)
	}
	sinCAEA := facturaA(func(c *mtxca.Comprobante) { c.CodigoTipoAutorizacion, c.FechaHoraGen = "E", time.Now() })
	_, err = c.InformarAjusteIVACAEA(t.Context(), sinCAEA)
	if got := campos(err); got != "codigoTipoAutorizacion codigoAutorizacion" {
		t.Errorf("CAEA sin datos: %q", got)
	}
	if n := len(tr.Calls()); n != 0 {
		t.Errorf("%d pedidos", n)
	}
	// Validar sirve antes de conocer el número.
	if err := c.Validar(facturaA(sinNumero)); err != nil {
		t.Error(err)
	}
	if err := c.ValidarCAEA(facturaA(paraCAEA, sinNumero)); campos(err) != "numeroComprobante" {
		t.Errorf("CAEA sin número: %v", err)
	}
}
