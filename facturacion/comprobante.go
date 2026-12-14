package facturacion

import (
	"github.com/ramiidv/arca-sdks-go/common"
)

// Item es un renglón del comprobante. Lleva un solo importe: Neto o Total.
//
// Sin IVA ni Exento, el importe va como no gravado. En los comprobantes clase C
// no se discrimina IVA y todo va al neto.
type Item struct {
	// Neto es el importe sin IVA: el IVA se calcula sobre él.
	Neto float64
	// Total es el precio final, con IVA incluido: el neto y el IVA se despejan.
	Total float64
	// IVA es la alícuota. El valor cero es sin IVA (no es [Iva0]).
	IVA IvaTipo
	// Exento indica un importe exento de IVA.
	Exento bool
}

// Servicio es el período de un comprobante de servicios.
type Servicio struct {
	Desde common.Fecha
	Hasta common.Fecha
}

// Comprobante son los datos de un comprobante a emitir con [Client.Facturar],
// [Client.NotaCredito], [Client.NotaDebito] o [Client.FacturarCAEA], que
// calculan los importes y el IVA. Son obligatorios PtoVta, CbteTipo (salvo en
// las notas) e Items; en el resto, el valor cero usa el valor por defecto.
type Comprobante struct {
	PtoVta   int
	CbteTipo CbteTipo
	// CbteNro es el número del comprobante. Con un número fijo, reintentar es
	// seguro: ARCA rechaza uno ya usado y nunca duplica un comprobante.
	//
	// Si es 0 se usa el último autorizado + 1, sin ningún bloqueo: quien llama
	// tiene que emitir de a uno por punto de venta y tipo.
	CbteNro int64
	Items   []Item
	// DescuentoGlobal es un monto final (IVA incluido). Se reparte entre las
	// alícuotas, lo exento y lo no gravado en proporción a su total. No afecta
	// los tributos.
	DescuentoGlobal float64
	// Concepto es, por defecto, [ConceptoServicios] si hay Servicio y
	// [ConceptoProductos] si no.
	Concepto Concepto
	// DocTipo es el tipo de documento del receptor. nil: consumidor final sin
	// identificar.
	DocTipo *common.DocTipo
	// DocNro es el número de documento del receptor. Obligatorio si hay DocTipo
	// (validación 10015).
	DocNro int64
	// CondicionIVA es la del receptor. Obligatoria si está identificado: no se
	// deduce del documento, porque una CUIT puede ser de un responsable
	// inscripto, un monotributista o un exento.
	CondicionIVA common.CondicionIva
	// Fecha del comprobante. Por defecto, hoy en Argentina.
	Fecha common.Fecha
	// Servicio es el período facturado. Obligatorio con los conceptos 2 y 3.
	Servicio *Servicio
	// VtoPago es el vencimiento del pago. Obligatorio con los conceptos 2 y 3
	// (validación 10049) y en las facturas FCE (10163). En las notas FCE con
	// concepto 1 va solo si son de anulación (10175).
	VtoPago common.Fecha
	// Moneda es el código de la moneda. Por defecto, [MonedaPesos].
	Moneda string
	// Cotizacion de la moneda. Obligatoria en moneda extranjera salvo con
	// CanMisMonExt "S" (ARCA usa la oficial). En pesos es 1.
	Cotizacion float64
	// CanMisMonExt indica si se cancela en la misma moneda extranjera: "S" o
	// "N" (opcional).
	CanMisMonExt string
	Tributos     []Tributo
	// Opcionales son los datos opcionales que admite el tipo (validación
	// 10068). Las facturas FCE llevan "2101" (CBU) y "27" ("SCA" o "ADC"); las
	// notas FCE, "22" (anulación, "S" o "N").
	Opcionales []Opcional
	// CbtesAsoc son los comprobantes asociados: los que admite
	// [CbteTipo.CbtesAsociables].
	CbtesAsoc []ComprobanteRef
	// PeriodoAsoc es el período al que se refiere una nota (no FCE), en lugar
	// de CbtesAsoc.
	PeriodoAsoc *PeriodoAsociado
	// Actividades del emisor asociadas al comprobante (ver
	// [Client.Actividades]).
	Actividades []int64
	// Compradores de un comprobante con varios receptores: al menos 2, con
	// porcentajes que suman 100, y el receptor entre los de mayor porcentaje.
	Compradores []Comprador
}

// docTipo es el del receptor, con el valor por defecto.
func (c *Comprobante) docTipo() common.DocTipo {
	if c.DocTipo == nil {
		return common.DocTipoConsumidorFinal
	}
	return *c.DocTipo
}

func (c *Comprobante) concepto() Concepto {
	switch {
	case c.Concepto != 0:
		return c.Concepto
	case c.Servicio != nil:
		return ConceptoServicios
	}
	return ConceptoProductos
}

func (c *Comprobante) moneda() string {
	if c.Moneda == "" {
		return MonedaPesos
	}
	return c.Moneda
}

// cotizacionDe es la cotización informada, o 1 en pesos. En moneda extranjera
// sin cotización (CanMisMonExt "S") es 0.
func cotizacionDe(moneda string, cotizacion float64) float64 {
	if cotizacion == 0 && moneda == MonedaPesos {
		return 1
	}
	return cotizacion
}

// Intento son los datos de un intento de emisión: alcanzan para saber después,
// con [Client.Recuperar], si ARCA lo autorizó. Se puede guardar como JSON antes
// de enviar el comprobante.
type Intento struct {
	PtoVta       int            `json:"ptoVta"`
	CbteTipo     CbteTipo       `json:"cbteTipo"`
	CbteNro      int64          `json:"cbteNro"`
	ImporteTotal float64        `json:"importeTotal"`
	DocTipo      common.DocTipo `json:"docTipo"`
	DocNro       int64          `json:"docNro"`
	Fecha        common.Fecha   `json:"fecha"`
}

// Intento devuelve los datos para recuperar el comprobante si el resultado de
// emitirlo es incierto.
func (d *Detalle) Intento(ptoVta int, cbteTipo CbteTipo) Intento {
	return Intento{
		PtoVta:       ptoVta,
		CbteTipo:     cbteTipo,
		CbteNro:      d.CbteDesde,
		ImporteTotal: d.ImpTotal,
		DocTipo:      d.DocTipo,
		DocNro:       d.DocNro,
		Fecha:        d.CbteFch,
	}
}

// coincide dice si el comprobante que tiene ARCA es el del intento: mismo
// documento, misma fecha e importe total con una tolerancia de 0,01. No mira el
// Resultado.
func (i Intento) coincide(c *ComprobanteConsultado) bool {
	dif := c.ImpTotal - i.ImporteTotal
	return dif <= 0.01+1e-9 && dif >= -0.01-1e-9 &&
		c.DocTipo == i.DocTipo && c.DocNro == i.DocNro && c.CbteFch == i.Fecha.String()
}

// Armado es un comprobante listo para enviar.
type Armado struct {
	Detalle  Detalle
	Importes Importes
	// Intento son los datos para recuperar el comprobante si el resultado es
	// incierto. Guardalo antes de enviar.
	Intento Intento
}

// armarDetalle arma el detalle de c, ya validado, con el número nro. hoy es la
// fecha si c no la trae.
func armarDetalle(c *Comprobante, nro int64, hoy common.Fecha, importes Importes, iva []AlicuotaIva) Detalle {
	d := Detalle{
		Concepto:             c.concepto(),
		DocTipo:              c.docTipo(),
		DocNro:               c.DocNro,
		CbteDesde:            nro,
		CbteHasta:            nro,
		CbteFch:              c.Fecha,
		ImpTotal:             importes.Total,
		ImpTotConc:           importes.NoGravado,
		ImpNeto:              importes.Neto,
		ImpOpEx:              importes.Exento,
		ImpTrib:              importes.Tributos,
		ImpIVA:               importes.IVA,
		FchVtoPago:           c.VtoPago,
		MonID:                c.moneda(),
		MonCotiz:             cotizacionDe(c.moneda(), c.Cotizacion),
		CanMisMonExt:         c.CanMisMonExt,
		CondicionIVAReceptor: c.CondicionIVA,
		IVA:                  iva,
		Opcionales:           c.Opcionales,
		PeriodoAsoc:          c.PeriodoAsoc,
	}
	if d.CbteFch.IsZero() {
		d.CbteFch = hoy
	}
	// La condición del receptor es obligatoria (RG 5616, validación 10246):
	// solo se completa para un consumidor final sin identificar.
	if d.CondicionIVAReceptor == 0 && d.DocTipo == common.DocTipoConsumidorFinal {
		d.CondicionIVAReceptor = common.CondicionIvaConsumidorFinal
	}
	if c.Servicio != nil {
		d.FchServDesde, d.FchServHasta = c.Servicio.Desde, c.Servicio.Hasta
	}
	for _, t := range c.Tributos {
		t.BaseImp, t.Importe = redondear(t.BaseImp), redondear(t.Importe)
		d.Tributos = append(d.Tributos, t)
	}
	for _, a := range c.CbtesAsoc {
		if a.CUIT != "" {
			a.CUIT = common.NormalizeCUIT(a.CUIT)
		}
		d.CbtesAsoc = append(d.CbtesAsoc, a)
	}
	for _, k := range c.Compradores {
		k.Porcentaje = redondear(k.Porcentaje)
		d.Compradores = append(d.Compradores, k)
	}
	for _, id := range c.Actividades {
		d.Actividades = append(d.Actividades, Actividad{ID: id})
	}
	return d
}
