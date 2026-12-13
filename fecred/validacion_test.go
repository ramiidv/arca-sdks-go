package fecred_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/fecred"
)

// verificar controla que llamar falle sin hacer ningún pedido, tampoco el del
// ticket. want son "campo: parte del mensaje", uno por problema, separados por
// "; ", o "" si los datos son válidos.
func verificar(t *testing.T, nombre, want string, llamar func(*fecred.Client) error) {
	t.Helper()
	c, tr := clienteCon(t, func(cfg *fecred.Config) { cfg.TicketStorage = nil })
	err := llamar(c)
	if want == "" {
		if !errors.Is(err, common.ErrAuth) { // pasó la validación y pidió el ticket
			t.Errorf("%s: %v", nombre, err)
		}
		return
	}
	e, ok := errors.AsType[*common.ValidationError](err)
	if !ok || len(tr.Calls()) != 0 {
		t.Errorf("%s: %v (%d pedidos)", nombre, err, len(tr.Calls()))
		return
	}
	partes := strings.Split(want, "; ")
	if len(e.Details) != len(partes) {
		t.Errorf("%s: %+v, se esperaba %s", nombre, e.Details, want)
		return
	}
	for i, d := range e.Details {
		campo, msg, _ := strings.Cut(partes[i], ": ")
		if d.Field != campo || !strings.HasPrefix(d.Message, campo) || !strings.Contains(d.Message, msg) {
			t.Errorf("%s: %q: %q, se esperaba %s", nombre, d.Field, d.Message, partes[i])
		}
	}
}

func TestValidarAceptacion(t *testing.T) {
	type A = fecred.Aceptacion
	repetidas := []fecred.CodigoDescripcion{{Codigo: 1, Descripcion: "A"}, {Codigo: 2, Descripcion: "B"}, {Codigo: 1, Descripcion: "A"}}
	conCBU := func(a *A) { a.InformaCBU, a.CBUComprador = new(true), cbu }
	cancelada := func(a *A, tipo fecred.TipoCancelacion) {
		a.ImporteCancelado, a.TipoCancelacion, a.FormasCancelacion = 10, tipo, formas
	}
	retencion := func(porcentaje float64) func(*A) {
		return func(a *A) {
			a.ImporteTotalRetPesos, a.Retenciones = 1, []fecred.Retencion{{CodTipo: 1, Importe: 1, Porcentaje: porcentaje}}
		}
	}
	const uno, r12008 = "debe tener exactamente uno de codCtaCte, idFactura", "importeCancelado: (12008)"
	for nombre, x := range map[string]struct {
		cambio func(*A)
		want   string
	}{
		"válida":                    {func(*A) {}, ""},
		"vacía":                     {func(a *A) { *a = A{} }, "idCtaCte: " + uno + "; saldoAceptado: es requerido; codMoneda: al menos 1; cotizacionMonedaUlt: mayor a 0"},
		"código y factura":          {func(a *A) { a.IDCtaCte.IDFactura = &idFactura }, "idCtaCte: " + uno},
		"código con letras":         {func(a *A) { a.IDCtaCte.CodCtaCte = "12a" }, "idCtaCte.codCtaCte: positivo"},
		"código 0":                  {func(a *A) { a.IDCtaCte.CodCtaCte = "0" }, "idCtaCte.codCtaCte: positivo"},
		"saldo 0":                   {func(a *A) { a.SaldoAceptado = new(0.0) }, ""},
		"saldo negativo":            {func(a *A) { a.SaldoAceptado = new(-1.0) }, "saldoAceptado: debe ser mayor o igual a 0"},
		"saldo NaN":                 {func(a *A) { a.SaldoAceptado = new(math.NaN()) }, "saldoAceptado: finito"},
		"saldo fuera de rango":      {func(a *A) { a.SaldoAceptado = new(1e14) }, "saldoAceptado: menor o igual a 9999999999999.99"},
		"embargo negativo":          {func(a *A) { a.ImporteEmbargoPesos = -1 }, "importeEmbargoPesos: mayor o igual a 0"},
		"cotización en pesos":       {func(a *A) { a.CotizacionMonedaUlt = 2 }, "cotizacionMonedaUlt: con PES la cotización es 1 (2007, 12000)"},
		"cotización 0 en pesos":     {func(a *A) { a.CotizacionMonedaUlt = 0 }, "cotizacionMonedaUlt: mayor a 0; cotizacionMonedaUlt: (2007, 12000)"},
		"cotización en otra moneda": {func(a *A) { a.CodMoneda, a.CotizacionMonedaUlt = "DOL", 1000 }, ""},

		"CBU":                       {conCBU, ""},
		"CBU sin informar":          {func(a *A) { a.CBUComprador = cbu }, "cbuComprador: (12013)"},
		"CBU informado en false":    {func(a *A) { a.InformaCBU, a.CBUComprador = new(false), cbu }, "cbuComprador: (12013)"},
		"informaCBU sin CBU":        {func(a *A) { a.InformaCBU = new(true) }, "cbuComprador: (12013)"},
		"informaCBU false sin CBU":  {func(a *A) { a.InformaCBU = new(false) }, ""},
		"CBU corto":                 {func(a *A) { a.InformaCBU, a.CBUComprador = new(true), "123" }, "cbuComprador: 22 dígitos"},
		"CBU con letras":            {func(a *A) { a.InformaCBU, a.CBUComprador = new(true), cbu[:21]+"x" }, "cbuComprador: debe tener 22 dígitos"},
		"CBU con otro verificador":  {func(a *A) { a.InformaCBU, a.CBUComprador = new(true), cbu[:21]+"2" }, "cbuComprador: verificador del bloque 2"},
		"CBU sin saldo":             {func(a *A) { conCBU(a); a.SaldoAceptado = new(0.0) }, "cbuComprador: (2016)"},
		"CBU sin saldo aceptado":    {func(a *A) { conCBU(a); a.SaldoAceptado = nil }, "saldoAceptado: es requerido"},
		"CBU y cancelación total":   {func(a *A) { conCBU(a); cancelada(a, fecred.CancelacionTotal) }, "cbuComprador: (12012)"},
		"CBU y cancelación parcial": {func(a *A) { conCBU(a); cancelada(a, fecred.CancelacionParcial) }, ""},

		"retenciones":                       {retencion(99.99), ""},
		"retención del 0%":                  {retencion(0), "retenciones[0].porcentaje: mayor a 0"},
		"retención del 100%":                {retencion(100), "retenciones[0].porcentaje: menor o igual a 99.99"},
		"retenciones sin importe":           {func(a *A) { retencion(3)(a); a.ImporteTotalRetPesos = 0 }, "importeTotalRetPesos: (12007)"},
		"importe de retenciones, sin ellas": {func(a *A) { a.ImporteTotalRetPesos = 5 }, "importeTotalRetPesos: (12007)"},
		"retenciones vacías":                {func(a *A) { a.Retenciones = []fecred.Retencion{} }, "retenciones: al menos 1"},
		"retenciones repetidas": {func(a *A) {
			retencion(3)(a)
			a.Retenciones = append(a.Retenciones, a.Retenciones[0])
		}, "retenciones[1].codTipo: código repetido (2003)"},
		"ajustes repetidos": {func(a *A) {
			a.AjustesOperacion = []fecred.AjusteOperacion{{Codigo: 1, Importe: 1}, {Codigo: 1, Importe: -1}}
		}, "ajustesOperacion[1].codigo: código repetido (2013)"},
		"ajuste fuera de rango": {func(a *A) { a.AjustesOperacion = []fecred.AjusteOperacion{{Importe: -1e14}} }, "ajustesOperacion[0].importe: mayor o igual a -9999999999999.99"},

		"solo el importe cancelado": {func(a *A) { a.ImporteCancelado = 10 }, r12008},
		"solo las formas":           {func(a *A) { a.FormasCancelacion = formas }, r12008},
		"solo el tipo":              {func(a *A) { a.TipoCancelacion = fecred.CancelacionTotal }, r12008},
		"sin el importe":            {func(a *A) { cancelada(a, fecred.CancelacionTotal); a.ImporteCancelado = 0 }, r12008},
		"sin las formas":            {func(a *A) { cancelada(a, fecred.CancelacionTotal); a.FormasCancelacion = nil }, r12008},
		"sin el tipo":               {func(a *A) { cancelada(a, "") }, r12008},
		"tipo de cancelación":       {func(a *A) { cancelada(a, "OTRO") }, "tipoCancelacion: PAR, TOT"},
		"formas repetidas":          {func(a *A) { cancelada(a, fecred.CancelacionTotal); a.FormasCancelacion = repetidas }, "formasCancelacion[2].codigo: código repetido (4002)"},
		"todo junto, en el orden de los campos": {func(a *A) {
			a.SaldoAceptado, a.CotizacionMonedaUlt, a.InformaCBU = new(-1.0), 2, new(true)
			retencion(200)(a)
		}, "retenciones[0].porcentaje: menor; saldoAceptado: mayor; cotizacionMonedaUlt: (2007, 12000); cbuComprador: (12013)"},
	} {
		a := aceptacion()
		x.cambio(&a)
		verificar(t, nombre, x.want, func(c *fecred.Client) error { _, err := c.AceptarFECred(t.Context(), a); return err })
	}
}

func TestValidarOperaciones(t *testing.T) {
	ctx := t.Context()
	motivo := func(cod int, desc, just string) fecred.MotivoRechazo {
		return fecred.MotivoRechazo{CodMotivo: cod, DescMotivo: desc, Justificacion: just}
	}
	for want, l := range map[string][]fecred.MotivoRechazo{
		"motivos: es requerido": nil,
		"motivos: al menos 1":   {},
		"motivos[0].codMotivo: mayor o igual a 0; motivos[0].descMotivo: al menos 3":        {motivo(-1, "ab", "abc")},
		"motivos[0].descMotivo: como máximo 250; motivos[0].justificacion: como máximo 250": {motivo(1, strings.Repeat("x", 251), strings.Repeat("x", 251))},
		"motivos[1].codMotivo: código repetido (3001)":                                      {motivo(1, "uno", "uno"), motivo(1, "dos", "dos")},
		"": {motivo(1, strings.Repeat("x", 250), "uno"), motivo(2, "dos", "dos")},
	} {
		verificar(t, "rechazarFECred", want, func(c *fecred.Client) error { _, err := c.RechazarFECred(ctx, porCodigo, l); return err })
		verificar(t, "rechazarNotaDC", want, func(c *fecred.Client) error { _, err := c.RechazarNotaDC(ctx, idFactura, l); return err })
	}
	cancelar := func(importe float64, f []fecred.CodigoDescripcion) func(*fecred.Client) error {
		return func(c *fecred.Client) error {
			_, err := c.InformarCancelacionTotalFECred(ctx, porCodigo, importe, f)
			return err
		}
	}
	verificar(t, "cancelación", "", cancelar(1, formas))
	verificar(t, "cancelación inválida", "formasCancelacion: es requerido; importeCancelacion: mayor o igual a 0", cancelar(-1, nil))
	verificar(t, "formas repetidas", "formasCancelacion[1].codigo: (4002)", cancelar(1, []fecred.CodigoDescripcion{formas[0], formas[0]}))
	verificar(t, "opción", "opcionTransferencia: SCA, ADC", func(c *fecred.Client) error {
		_, err := c.ModificarOpcionTransferencia(ctx, porCodigo, "XYZ")
		return err
	})
	verificar(t, "cuenta", "ctaAgente.cuitAgente: 11 dígitos; ctaAgente.idCuenta: al menos 3; ctaAgente.denominacion: al menos 3", func(c *fecred.Client) error {
		_, err := c.InformarFacturaAgtDptoCltv(ctx, porCodigo, fecred.CuentaEnAgente{IDCuenta: "12", Denominacion: "x"})
		return err
	})
	verificar(t, "monto", "cuitConsultada: verificador; fechaEmision: fecha inválida", func(c *fecred.Client) error {
		_, err := c.ConsultarMontoObligadoRecepcion(ctx, "20123456780", common.Fecha{})
		return err
	})
	for want, id := range map[string]fecred.IDComprobante{
		"": {CUITEmisor: "30-71234567-1", CodTipoCmp: 201, PtoVta: 99999, NroCmp: 99999999},
		"idComprobante.cuitEmisor: 11 dígitos; idComprobante.codTipoCmp: mayor o igual a 1; idComprobante.ptoVta: mayor o igual a 1; idComprobante.nroCmp: mayor o igual a 1": {},
		"idComprobante.ptoVta: menor o igual a 99999; idComprobante.nroCmp: menor o igual a 99999999":                                                                         {CUITEmisor: "30712345671", CodTipoCmp: 201, PtoVta: 100000, NroCmp: 100000000},
	} {
		verificar(t, "comprobante", want, func(c *fecred.Client) error { _, err := c.ObtenerRemitos(ctx, id); return err })
	}
}

func TestValidarFiltros(t *testing.T) {
	ctx := t.Context()
	// El rango de fechas se controla en las tres consultas que lo llevan.
	for want, f := range map[string]*fecred.FiltroFecha{
		"":                               octubre(fecred.PorEmision),
		"fecha.hasta: igual o posterior": {Tipo: fecred.PorEmision, Desde: fecha("20261031"), Hasta: fecha("20261001")},
		"fecha.hasta: fecha inválida":    {Tipo: fecred.PorEmision, Desde: fecha("20261031")},
		"fecha.tipo: valores; fecha.desde: fecha inválida": {Hasta: fecha("20261031")},
	} {
		verificar(t, opCtas, want, func(c *fecred.Client) error {
			_, err := c.ConsultarCtasCtes(ctx, fecred.FiltroCtasCtes{Rol: fecred.RolEmisor, Fecha: f})
			return err
		})
		verificar(t, opCmp, want, func(c *fecred.Client) error {
			_, err := c.ConsultarComprobantes(ctx, fecred.FiltroComprobantes{Rol: fecred.RolEmisor, Fecha: f})
			return err
		})
		verificar(t, "consultarFacturasAgtDptoCltv", want, func(c *fecred.Client) error {
			_, err := c.ConsultarFacturasAgtDptoCltv(ctx, fecred.FiltroFacturasAgente{Fecha: f})
			return err
		})
	}
	mismoDia := &fecred.FiltroFecha{Tipo: fecred.PorEmision, Desde: fecha("20261001"), Hasta: fecha("20261001")}
	for _, x := range []struct {
		f    fecred.FiltroCtasCtes
		want string
	}{
		{fecred.FiltroCtasCtes{Rol: fecred.RolEmisor, Fecha: mismoDia}, ""},
		{fecred.FiltroCtasCtes{}, "rol: Emisor, Receptor"},
		{fecred.FiltroCtasCtes{Rol: "Comprador", CUITContraparte: "123", EstadoCtaCte: "Otro", NroPagina: -1, OpcionTransferencia: "X"},
			"rol: Emisor, Receptor; cuitContraparte: 11 dígitos; estadoCtaCte: valores; nroPagina: mayor o igual a 1; opcionTransferencia: SCA, ADC"},
	} {
		verificar(t, opCtas, x.want, func(c *fecred.Client) error { _, err := c.ConsultarCtasCtes(ctx, x.f); return err })
	}
	verificar(t, opCmp, "cuitContraparte: 11 dígitos; codTipoCmp: mayor; estadoCmp: valores; codCtaCte: positivo; estadoCtaCte: valores; nroPagina: menor o igual a 32767",
		func(c *fecred.Client) error {
			_, err := c.ConsultarComprobantes(ctx, fecred.FiltroComprobantes{Rol: fecred.RolEmisor, CUITContraparte: "1", CodTipoCmp: -1, EstadoCmp: "X", CodCtaCte: "x", EstadoCtaCte: "X", NroPagina: 32768})
			return err
		})
	verificar(t, "factura vacía", "idCtaCte: exactamente uno", func(c *fecred.Client) error {
		_, err := c.ConsultarFacturasAgtDptoCltv(ctx, fecred.FiltroFacturasAgente{IDCtaCte: &fecred.IDCtaCte{}})
		return err
	})
	// Todas las constantes son valores válidos.
	for _, e := range []fecred.EstadoCtaCte{fecred.CtaCteModificable, fecred.CtaCteAceptada, fecred.CtaCteRechazada, fecred.CtaCteCanceladaTotal, fecred.CtaCteInformadaAgDpto} {
		verificar(t, string(e), "", func(c *fecred.Client) error {
			_, err := c.ConsultarCtasCtes(ctx, fecred.FiltroCtasCtes{Rol: fecred.RolReceptor, EstadoCtaCte: e})
			return err
		})
	}
	for _, e := range []fecred.EstadoComprobante{fecred.ComprobantePendienteRecepcion, fecred.ComprobanteRecepcionado, fecred.ComprobanteAceptado, fecred.ComprobanteRechazado, fecred.ComprobanteInformadaAgDpto} {
		verificar(t, string(e), "", func(c *fecred.Client) error {
			_, err := c.ConsultarComprobantes(ctx, fecred.FiltroComprobantes{Rol: fecred.RolReceptor, EstadoCmp: e, EstadoCtaCte: fecred.CtaCteCanceladaTotal})
			return err
		})
	}
	for _, f := range []fecred.TipoFecha{fecred.PorEmision, fecred.PorPuestaDisposicion, fecred.PorVencimientoPago, fecred.PorVencimientoAcep, fecred.PorAceptacion, fecred.PorInformeAgente} {
		verificar(t, string(f), "", func(c *fecred.Client) error {
			_, err := c.ConsultarFacturasAgtDptoCltv(ctx, fecred.FiltroFacturasAgente{Fecha: octubre(f)})
			return err
		})
	}
}
