package facturacion

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

const (
	cuitPropio   = 20123456786
	cuitReceptor = 30500010912
)

func fechaT(s string) common.Fecha {
	f, err := common.ParseFecha(s)
	if err != nil {
		panic(err)
	}
	return f
}

// base devuelve un comprobante válido del tipo indicado, a un CUIT.
func base(tipo CbteTipo) Comprobante {
	cuit := common.DocTipoCUIT
	c := Comprobante{
		PtoVta: 1, CbteTipo: tipo, Items: []Item{{Neto: 100, IVA: Iva21}}, DocTipo: &cuit, DocNro: cuitReceptor,
		CondicionIVA: common.CondicionIvaResponsableInscripto, Fecha: fechaT("20261213"),
	}
	anula := []Opcional{{ID: opcionalAnulacion, Valor: "S"}}
	switch tipo {
	case FCEFacturaA:
		c.VtoPago = fechaT("20261231")
		c.Opcionales = []Opcional{{ID: opcionalCBU, Valor: strings.Repeat("1", 22)}, {ID: opcionalTransferencia, Valor: "SCA"}}
	case FCENotaDebitoA:
		c.Opcionales = anula
		c.CbtesAsoc = []ComprobanteRef{{Tipo: FCENotaCreditoA, PtoVta: 1, Nro: 1, CUIT: "20123456786", Fecha: fechaT("20261201")}}
	case FCENotaCreditoA:
		c.Opcionales = anula
		c.CbtesAsoc = []ComprobanteRef{{Tipo: FCEFacturaA, PtoVta: 1, Nro: 1, CUIT: "20123456786", Fecha: fechaT("20261201")}}
	case CompraBienesUsados:
		c.Items = []Item{{Total: 100}}
		c.CondicionIVA = common.CondicionIvaConsumidorFinal
		c.Opcionales = []Opcional{{ID: opcionalNombreVendedor, Valor: "Ana"}, {ID: opcionalDomicilioVendedor, Valor: "Calle 1"}}
	case FacturaB:
		c.CondicionIVA = common.CondicionIvaExento
	case FacturaA, NotaCreditoA:
		if tipo == NotaCreditoA {
			c.PeriodoAsoc = &PeriodoAsociado{Desde: fechaT("20261201"), Hasta: fechaT("20261210")}
		}
	}
	return c
}

// TestValidaciones cubre lo que no alcanzan los casos de la referencia. Cada
// caso parte de un comprobante válido y cambia una cosa.
func TestValidaciones(t *testing.T) {
	ctx := contexto{cuit: cuitPropio, hoy: fechaT("20261213"), tope: common.MontoIdentificacionConsumidorFinal}
	dos := func(a, b Comprador) []Comprador { return []Comprador{a, b} }
	rec := Comprador{DocTipo: common.DocTipoCUIT, DocNro: cuitReceptor, Porcentaje: 60}
	otro := Comprador{DocTipo: common.DocTipoCUIT, DocNro: 20111111112, Porcentaje: 40}
	con := func(k Comprador, f func(*Comprador)) Comprador { f(&k); return k }
	doc := func(d common.DocTipo) *common.DocTipo { return &d }

	for _, tipo := range []CbteTipo{FacturaA, FacturaB, NotaCreditoA, CompraBienesUsados, FCEFacturaA, FCENotaDebitoA, FCENotaCreditoA} {
		c := base(tipo)
		if _, _, err := ctx.validarYTotalizar(&c); err != nil {
			t.Errorf("el caso base del tipo %d no es válido: %v", tipo, err)
		}
	}
	c := base(FacturaA)
	c.Compradores = dos(rec, otro)
	if err := ctx.validar(&c); err != nil {
		t.Errorf("compradores válidos: %v", err)
	}

	for _, c := range []struct {
		tipo         CbteTipo
		campo, texto string
		cambio       func(*Comprobante)
	}{
		{FacturaA, "cbteTipo", "es requerido", func(c *Comprobante) { c.CbteTipo = 0 }},
		{FacturaA, "tributos[0].importe", ">= 0", func(c *Comprobante) { c.Tributos = []Tributo{{ID: 1, Importe: maxImporte}} }},
		{FacturaA, "opcionales[0].id", "10169", func(c *Comprobante) { c.Opcionales = []Opcional{{ID: opcionalCBU}} }},
		// Un tributo en 0 no cuenta.
		{FacturaB, "tributos", "10067", func(c *Comprobante) {
			c.DocNro, c.CondicionIVA, c.Tributos = cuitNoCategorizado, common.CondicionIvaNoCategorizado, []Tributo{{ID: 1}}
		}},
		{FCENotaCreditoA, "opcionales[0].id", "10172", func(c *Comprobante) {
			c.Opcionales = append([]Opcional{{ID: opcionalTransferencia, Valor: "SCA"}}, c.Opcionales...)
		}},
		// 100 es un porcentaje válido: falla la suma.
		{FacturaA, "compradores", "suman 140", func(c *Comprobante) { c.Compradores = dos(con(rec, func(k *Comprador) { k.Porcentaje = 100 }), otro) }},
		{FacturaA, "items[0].neto", "debe ser un número", func(c *Comprobante) { c.Items[0].Neto = math.NaN() }},
		{FacturaA, "items[0].neto", "debe ser un número", func(c *Comprobante) { c.Items[0].Neto = math.Inf(1) }},
		{FacturaA, "items[0].total", "13 enteros", func(c *Comprobante) { c.Items[0] = Item{Total: maxImporte} }},
		{FacturaA, "descuentoGlobal", ">= 0", func(c *Comprobante) { c.DescuentoGlobal = math.NaN() }},
		{FacturaA, "descuentoGlobal", ">= 0", func(c *Comprobante) { c.DescuentoGlobal = maxImporte }},
		{FacturaA, "servicio.desde", "requerido", func(c *Comprobante) { c.Servicio = &Servicio{Hasta: fechaT("20261201")} }},
		{FacturaA, "servicio.hasta", "requerido", func(c *Comprobante) { c.Servicio = &Servicio{Desde: fechaT("20261201")} }},
		{FacturaB, "condicionIva", "10272", func(c *Comprobante) { c.DocTipo, c.DocNro = doc(common.DocTipoFondoComunInversionCNV), 12 }},
		{FacturaA, "tributos[0].id", "entero", func(c *Comprobante) { c.Tributos = []Tributo{{Importe: 1}} }},
		{NotaCreditoA, "cbtesAsoc[0].tipo", "requerido", func(c *Comprobante) { c.PeriodoAsoc, c.CbtesAsoc = nil, []ComprobanteRef{{}} }},
		{NotaCreditoA, "cbtesAsoc[0].ptoVta", "requerido", func(c *Comprobante) { c.PeriodoAsoc, c.CbtesAsoc = nil, []ComprobanteRef{{Tipo: 1}} }},
		{NotaCreditoA, "cbtesAsoc[0].nro", "requerido", func(c *Comprobante) { c.PeriodoAsoc, c.CbtesAsoc = nil, []ComprobanteRef{{Tipo: 1, PtoVta: 1}} }},
		{NotaCreditoA, "periodoAsoc.desde", "requerido", func(c *Comprobante) { c.PeriodoAsoc.Desde = common.Fecha{} }},
		{NotaCreditoA, "periodoAsoc.hasta", "requerido", func(c *Comprobante) { c.PeriodoAsoc.Hasta = common.Fecha{} }},
		{FCENotaDebitoA, "cbtesAsoc[0].tipo", "10183", func(c *Comprobante) { c.CbtesAsoc[0].Tipo = FCEFacturaA }},
		{CompraBienesUsados, "opcionales", "10078", func(c *Comprobante) { c.Opcionales = c.Opcionales[1:] }},
		{CompraBienesUsados, "opcionales", "10084", func(c *Comprobante) { c.Opcionales = c.Opcionales[:1] }},
		{FacturaA, "opcionales", "10280", func(c *Comprobante) {
			c.Opcionales = slices.Repeat([]Opcional{{ID: opcionalPoliza, Valor: "1"}, {ID: opcionalEndoso, Valor: "1"}}, 3001)
		}},
		{FacturaA, "opcionales[1].valor", "10274", func(c *Comprobante) {
			c.Opcionales = []Opcional{{ID: "5", Valor: ""}, {ID: opcionalPoliza, Valor: " x"}}
		}},
		{FCEFacturaA, "opcionales[0].valor", "10165", func(c *Comprobante) { c.Opcionales[0].Valor = "123" }},
		{FCEFacturaA, "opcionales", "10216", func(c *Comprobante) { c.Opcionales = c.Opcionales[:1] }},
		{FacturaB, "tributos", "10067", func(c *Comprobante) {
			c.DocNro, c.CondicionIVA = cuitNoCategorizado, common.CondicionIvaNoCategorizado
		}},
		{FacturaA, "compradores", "10145", func(c *Comprobante) { c.Compradores = []Comprador{rec} }},
		{FacturaA, "compradores[1].docNro", "10138", func(c *Comprobante) { c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.DocNro = 0 })) }},
		{FacturaA, "compradores[1].docNro", "10139", func(c *Comprobante) { c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.DocNro = 1e11 })) }},
		{FacturaA, "compradores[1].docNro", "10139", func(c *Comprobante) { c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.DocNro = 1e10 - 1 })) }},
		{FacturaA, "compradores[1].docNro", "10140", func(c *Comprobante) {
			c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.DocNro = cuitPropio }))
		}},
		{FacturaA, "compradores[1].docNro", "10141", func(c *Comprobante) { c.Compradores = dos(rec, rec) }},
		{FacturaA, "compradores[1].porcentaje", "10144", func(c *Comprobante) {
			c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.Porcentaje = 100.01 }))
		}},
		{FacturaA, "compradores[1].porcentaje", "2 decimales", func(c *Comprobante) {
			c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.Porcentaje = 40.001 }))
		}},
		{FacturaA, "compradores", "suman 90", func(c *Comprobante) { c.Compradores = dos(rec, con(otro, func(k *Comprador) { k.Porcentaje = 30 })) }},
		{FacturaA, "compradores", "10145", func(c *Comprobante) {
			c.Compradores = dos(con(rec, func(k *Comprador) { k.DocNro = 27111111110 }), otro)
		}},
		{FacturaA, "compradores", "10146", func(c *Comprobante) {
			c.Compradores = dos(con(rec, func(k *Comprador) { k.Porcentaje = 40 }), con(otro, func(k *Comprador) { k.Porcentaje = 60 }))
		}},
	} {
		cb := base(c.tipo)
		c.cambio(&cb)
		if e := campoYMensaje(ctx.validar(&cb)); e.Field != c.campo || !strings.Contains(e.Error, c.texto) {
			t.Errorf("tipo %d: %+v, se esperaba %s con %q", c.tipo, e, c.campo, c.texto)
		}
	}

	if _, _, err := CalcularTotales(nil, OpcionesTotales{DescuentoGlobal: -1}); campoYMensaje(err).Field != "descuentoGlobal" {
		t.Errorf("CalcularTotales con descuento negativo: %v", err)
	}
	for _, importe := range []float64{math.NaN(), maxImporte} {
		_, _, err := CalcularTotales([]Item{{Neto: 1}}, OpcionesTotales{Tributos: []Tributo{{ID: 1, Importe: importe}}})
		if campoYMensaje(err).Field != "tributos[0].importe" {
			t.Errorf("CalcularTotales con un tributo de %v: %v", importe, err)
		}
	}
	// Un descuento igual al total es válido y deja todo en 0.
	if imp, _, err := CalcularTotales([]Item{{Total: 121}}, OpcionesTotales{DescuentoGlobal: 121}); err != nil || imp.Total != 0 {
		t.Errorf("descuento por el total: %+v, %v", imp, err)
	}
}

// TestBordesValidos son valores en el límite de una validación, del lado válido.
func TestBordesValidos(t *testing.T) {
	ctx := contexto{cuit: cuitPropio, hoy: fechaT("20261213"), tope: common.MontoIdentificacionConsumidorFinal}
	fci := func(nro int64) func(*Comprobante) {
		return func(c *Comprobante) {
			c.DocTipo, c.DocNro, c.CondicionIVA = new(common.DocTipoFondoComunInversionCNV), nro, common.CondicionIvaIVANoAlcanzado
		}
	}
	for nombre, c := range map[string]struct {
		tipo   CbteTipo
		cambio func(*Comprobante)
	}{
		"FCI 1":    {FacturaB, fci(1)},
		"FCI 9999": {FacturaB, fci(9999)},
		"6000 opcionales y 30 caracteres": {FacturaA, func(c *Comprobante) {
			c.Opcionales = slices.Repeat([]Opcional{{ID: opcionalPoliza, Valor: strings.Repeat("ñ", 30)}, {ID: opcionalEndoso, Valor: "1"}}, 3000)
		}},
		"FCE con los opcionales al revés": {FCEFacturaA, func(c *Comprobante) { slices.Reverse(c.Opcionales) }},
		"actividad 1":                     {FacturaA, func(c *Comprobante) { c.Actividades = []int64{1} }},
		"comprador con el documento mínimo": {FacturaA, func(c *Comprobante) {
			c.Compradores = []Comprador{
				{DocTipo: common.DocTipoCUIT, DocNro: cuitReceptor, Porcentaje: 60},
				{DocTipo: common.DocTipoCUIT, DocNro: 1e10, Porcentaje: 40},
			}
		}},
	} {
		cb := base(c.tipo)
		c.cambio(&cb)
		if err := ctx.validar(&cb); err != nil {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

func TestValidarSolicitud(t *testing.T) {
	for campo, err := range map[string]error{
		"ptoVta":   validarCabecera(0, FacturaA, 1),
		"cbteTipo": validarCabecera(1, 0, 1),
		"detalles": validarCabecera(1, FacturaA, 0),
	} {
		if got := campoYMensaje(err).Field; got != campo {
			t.Errorf("campo %q, se esperaba %q", got, campo)
		}
	}
	if got := campoYMensaje(validarCabecera(1, FacturaE, 1)); got.Field != "cbteTipo" || !strings.Contains(got.Error, "WSFEX") {
		t.Errorf("clase E: %+v", got)
	}
	ctx := contexto{tope: common.MontoIdentificacionConsumidorFinal}
	for campo, cambio := range map[string]func(*Detalle){
		"detalles[3].impNeto":   func(d *Detalle) { d.ImpNeto = math.NaN() },
		"detalles[3].cbteHasta": func(d *Detalle) { d.CbteHasta = 0 },
		"detalles[3].cbteFch":   func(d *Detalle) { d.CbteFch = common.Fecha{} },
	} {
		d := Detalle{CbteDesde: 1, CbteHasta: 1, CbteFch: fechaT("20261213"), MonID: "PES", MonCotiz: 1}
		cambio(&d)
		if got := campoYMensaje(ctx.validarDetalle(3, &d, FacturaB)).Field; got != campo {
			t.Errorf("campo %q, se esperaba %q", got, campo)
		}
	}
}
