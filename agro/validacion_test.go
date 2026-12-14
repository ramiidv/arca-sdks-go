package agro_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/common"
)

// campos son los campos con error de err.
func campos(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	e, ok := errors.AsType[*common.ValidationError](err)
	if !ok {
		t.Fatalf("%T: %v", err, err)
	}
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field)
	}
	return strings.Join(out, " ")
}

func TestValidarAutomotor(t *testing.T) {
	for _, x := range []struct {
		cambio func(*agro.AutorizarCPEAutomotorParams)
		want   string
	}{
		{func(*agro.AutorizarCPEAutomotorParams) {}, ""},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Cabecera.CUITSolicitante = "20123456789" }, "cabecera.cuitSolicitante"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Destinatario.CUIT = "" }, "destinatario.cuit"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.DatosCarga.PesoBruto = 88001 }, "datosCarga.pesoBruto"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.DatosCarga.Cosecha = 526 }, "datosCarga.cosecha"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.Tarifa = new(9999999.99) }, ""},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.Tarifa = new(10000000.0) }, "transporte.tarifa"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.Dominio = nil }, "transporte.dominio"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.Dominio = []string{"AB1"} }, "transporte.dominio[0]"},
		{func(p *agro.AutorizarCPEAutomotorParams) {
			p.Transporte.Dominio = []string{"AB123CD", "AC456EF", "AD789GH", "AE012IJ"}
		}, "transporte.dominio"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.FechaHoraPartida = time.Time{} }, "transporte.fechaHoraPartida"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.CodigoTurno = "T-12_3/A 4" }, ""},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.CodigoTurno = "T#1" }, "transporte.codigoTurno"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Transporte.CodigoTurno = " T1" }, "transporte.codigoTurno"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Origen.Productor.NroRenspa = "01.234.5.67890/12" }, ""},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Origen.Productor.NroRenspa = "01.234.5" }, "origen.productor.nroRenspa"},
		{func(p *agro.AutorizarCPEAutomotorParams) { p.Origen = agro.OrigenCPEAutomotor{} }, "origen"},
		{func(p *agro.AutorizarCPEAutomotorParams) {
			p.Origen = agro.OrigenCPEAutomotor{Operador: &agro.OrigenOperadorCPE{CodProvincia: 1, CodLocalidad: 1, Planta: 1}}
		}, ""},
	} {
		p := autorizarAutomotor()
		x.cambio(&p)
		if got := campos(t, p.Validar()); got != x.want {
			t.Errorf("errores en %q, quería %q", got, x.want)
		}
	}
}

// Validar controla lo mismo que el método que hace la operación, que no llega a
// llamar a ARCA.
func TestValidar(t *testing.T) {
	ctx := context.Background()
	for nombre, x := range map[string]struct {
		validar error
		operar  func(*agro.CPE) error
	}{
		"autorizarCPEAutomotor": {agro.AutorizarCPEAutomotorParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.AutorizarCPEAutomotor(ctx, agro.AutorizarCPEAutomotorParams{})
			return err
		}},
		"autorizarCPEFerroviaria": {agro.AutorizarCPEFerroviariaParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.AutorizarCPEFerroviaria(ctx, agro.AutorizarCPEFerroviariaParams{})
			return err
		}},
		"editarCPEAutomotor": {agro.EditarCPEAutomotorParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.EditarCPEAutomotor(ctx, agro.EditarCPEAutomotorParams{})
			return err
		}},
		"editarCPEFerroviaria": {agro.EditarCPEFerroviariaParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.EditarCPEFerroviaria(ctx, agro.EditarCPEFerroviariaParams{})
			return err
		}},
		"confirmacionDefinitivaCPEAutomotor": {agro.ConfirmacionDefinitivaCPEAutomotorParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.ConfirmacionDefinitivaCPEAutomotor(ctx, agro.ConfirmacionDefinitivaCPEAutomotorParams{})
			return err
		}},
		"confirmacionDefinitivaCPEFerroviaria": {agro.ConfirmacionDefinitivaCPEFerroviariaParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.ConfirmacionDefinitivaCPEFerroviaria(ctx, agro.ConfirmacionDefinitivaCPEFerroviariaParams{})
			return err
		}},
		"autorizarCPEAutomotorDG": {agro.AutorizarCPEAutomotorDGParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.AutorizarCPEAutomotorDG(ctx, agro.AutorizarCPEAutomotorDGParams{})
			return err
		}},
		"autorizarCPEFerroviariaDG": {agro.AutorizarCPEFerroviariaDGParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.AutorizarCPEFerroviariaDG(ctx, agro.AutorizarCPEFerroviariaDGParams{})
			return err
		}},
		"autorizarCPEEmisionDestinoDG": {agro.AutorizarCPEEmisionDestinoDGParams{}.Validar(), func(c *agro.CPE) error {
			_, err := c.AutorizarCPEEmisionDestinoDG(ctx, agro.AutorizarCPEEmisionDestinoDGParams{})
			return err
		}},
	} {
		c, tr := cliente(t)
		err := x.operar(c.CPE)
		if x.validar == nil || err == nil || x.validar.Error() != err.Error() || !strings.Contains(err.Error(), nombre) || len(tr.Calls()) != 0 {
			t.Errorf("%s:\nValidar: %v\noperación: %v", nombre, x.validar, err)
		}
	}
	if got := campos(t, agro.EditarCPEConfirmadaParams{}.Validar()); got != "nroCTG" {
		t.Error(got)
	}
	// AnularCUIT vale en las ediciones, aunque no se consulte la CPE.
	if err := (agro.EditarCPEConfirmadaParams{NroCTG: nroCTG, Intervinientes: agro.IntervinientesConfirmadaCPE{CUITCorredorVentaPrimaria: agro.AnularCUIT}}).Validar(); err != nil {
		t.Error(err)
	}
	if got := campos(t, (agro.EditarCPEFerroviariaParams{NroCTG: nroCTG, PesoBruto: 1, CUITTransportista: agro.AnularCUIT, CUITDestinatario: "otra"}).Validar()); got != "cuitDestinatario" {
		t.Error(got)
	}
}

// Los pedidos inválidos de las operaciones sin Validar.
func TestValidacionSinLlamar(t *testing.T) {
	ctx := context.Background()
	ferroviariaDG := agro.CartaPorteID{TipoCPE: agro.TipoCPEFerroviariaDG, NroOrden: 1}
	for nombre, x := range map[string]struct {
		operar func(*agro.CPE) error
		want   string
	}{
		"anular": {func(c *agro.CPE) error {
			_, err := c.AnularCPE(ctx, agro.AnularCPEParams{CartaPorte: cartaPorte, AnulacionMotivo: 4})
			return err
		}, "anulacionMotivo"},
		"rechazo": {func(c *agro.CPE) error {
			_, err := c.RechazoCPE(ctx, agro.RechazoCPEParams{CUITSolicitante: cuit1, CartaPorte: cartaPorte, RechazoMotivo: -1})
			return err
		}, "rechazoMotivo"},
		"cerrar contingencia": {func(c *agro.CPE) error {
			_, err := c.CerrarContingenciaCPE(ctx, agro.CerrarContingenciaCPEParams{CartaPorte: cartaPorte, Concepto: "C", MotivoDesactivacionCP: &agro.MotivoDesactivacionCPE{Concepto: "D"}})
			return err
		}, "motivoDesactivacionCP.concepto"},
		"sin CTG ni carta de porte": {func(c *agro.CPE) error {
			_, err := c.ConsultarCPEAutomotor(ctx, agro.ConsultarCPEParams{})
			return err
		}, "cartaPorte"},
		"DG sin CTG ni carta de porte": {func(c *agro.CPE) error {
			_, err := c.ConsultarCPEAutomotorDG(ctx, agro.ConsultarCPEDGParams{})
			return err
		}, "cartaPorte"},
		"ductos sin CTG ni carta de porte": {func(c *agro.CPE) error {
			_, err := c.ConsultarCPEDuctos(ctx, agro.ConsultarCPEDuctosParams{})
			return err
		}, "cartaPorte"},
		"operativo": {func(c *agro.CPE) error {
			_, err := c.ConsultaCPEFerroviariaPorNroOperativo(ctx, 0)
			return err
		}, "nroOperativo"},
		"plantas":     {func(c *agro.CPE) error { _, err := c.ConsultarPlantas(ctx, ""); return err }, "cuit"},
		"renspa":      {func(c *agro.CPE) error { _, err := c.ConsultarRenspa(ctx, "20123456789", 1); return err }, "cuit"},
		"ult. número": {func(c *agro.CPE) error { _, err := c.ConsultarUltNroOrden(ctx, 1, 0); return err }, "tipoCPE"},
		"emitida en destino, concepto": {func(c *agro.CPE) error {
			_, err := c.InformarContingenciaEmisionDestinoDG(ctx, agro.InformarContingenciaEmisionDestinoDGParams{
				CUITDestino: cuit1, CartaPorte: agro.CartaPorteID{TipoCPE: agro.TipoCPEEmisionDestinoDG, NroOrden: 1}, Contingencia: agro.ContingenciaCPE{Concepto: "G"},
			})
			return err
		}, "contingencia.concepto"},
		// Un tipo ausente o un concepto que no existe lo informa solo el esquema.
		"contingencia sin tipo": {func(c *agro.CPE) error {
			_, err := c.InformarContingencia(ctx, agro.InformarContingenciaParams{CartaPorte: agro.CartaPorteID{NroOrden: 1}, Contingencia: agro.ContingenciaCPE{Concepto: "G"}})
			return err
		}, "cartaPorte.tipoCPE"},
		"concepto inexistente": {func(c *agro.CPE) error {
			_, err := c.InformarContingencia(ctx, agro.InformarContingenciaParams{CartaPorte: ferroviariaDG, Contingencia: agro.ContingenciaCPE{Concepto: "H"}})
			return err
		}, "contingencia.concepto"},
	} {
		c, tr := cliente(t)
		if got := campos(t, x.operar(c.CPE)); got != x.want || len(tr.Calls()) != 0 {
			t.Errorf("%s: errores en %q, quería %q (%d pedidos)", nombre, got, x.want, len(tr.Calls()))
		}
	}
}

func TestConceptoDeContingencia(t *testing.T) {
	for tipo, admitidos := range map[agro.TipoCPE]string{
		agro.TipoCPEAutomotor:           "ABCDEF",
		agro.TipoCPEAutomotorFleteCorto: "ABCDEF",
		agro.TipoCPEAutomotorDG:         "ABCDEF",
		agro.TipoCPEFerroviaria:         "ABCDEFG",
		agro.TipoCPEFerroviariaDG:       "ABCDEFG",
		agro.TipoCPEDuctosDG:            "ACDEF",
	} {
		for _, concepto := range strings.Split("ABCDEFG", "") {
			c, _ := cliente(t, respCPE("InformarContingenciaResp", cabecera))
			_, err := c.CPE.InformarContingencia(t.Context(), agro.InformarContingenciaParams{
				CartaPorte: agro.CartaPorteID{TipoCPE: tipo, NroOrden: 1}, Contingencia: agro.ContingenciaCPE{Concepto: concepto},
			})
			if admite := strings.Contains(admitidos, concepto); admite != (err == nil) {
				t.Errorf("tipo %d, concepto %s: %v", tipo, concepto, err)
			}
		}
	}
}

// ARCA admite hasta 3 días de diferencia (error 2152).
func TestRangoPorDestino(t *testing.T) {
	for hasta, want := range map[string]string{
		"2026-11-03": "", "2026-11-06": "", "2026-11-07": "fechaPartidaHasta", "2026-11-02": "fechaPartidaHasta", "": "fechaPartidaHasta",
	} {
		p := agro.ConsultarCPEPorDestinoParams{Planta: 1, FechaPartidaDesde: fecha(t, "2026-11-03")}
		if hasta != "" {
			p.FechaPartidaHasta = fecha(t, hasta)
		}
		c, _ := cliente(t, respCPE("ConsultarCPEPorDestinoResp", ""))
		_, err := c.CPE.ConsultarCPEPorDestino(t.Context(), p)
		if got := campos(t, err); got != want {
			t.Errorf("hasta %s: errores en %q", hasta, got)
		}
	}
}

// Los datos que el manual de WSCPE (§3.2) pide "solo si".
func TestReglasDG(t *testing.T) {
	const titular, unidades, litros, fechaLote = "origen.cuitTitularPlanta", "datosCarga.cantidadUnidades", "datosCarga.kgLitroM3", "datosCarga.fechaLote"
	lote := time.Date(2026, 10, 30, 3, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		tipoEmbalaje, unidades, litros int
		lote                           string
		fechaLote                      time.Time
		titular                        string
		esUsuario                      bool
		want                           []string
	}{
		{tipoEmbalaje: 1},
		{tipoEmbalaje: 1, lote: "L-15", fechaLote: lote, titular: cuit2, esUsuario: true},
		{tipoEmbalaje: 2, unidades: 10, litros: 50, lote: "L-15"},
		{tipoEmbalaje: 1, unidades: 10, litros: 50, fechaLote: lote, titular: cuit2, want: []string{titular, unidades, litros, fechaLote}},
	} {
		reglas := []string{titular, unidades, litros, fechaLote}
		// Los demás datos faltan: interesan solo los errores de estas reglas.
		controlar := func(tipo string, err error, want []string) {
			var got []string
			for _, c := range strings.Fields(campos(t, err)) {
				if slices.Contains(reglas, c) {
					got = append(got, c)
				}
			}
			slices.Sort(got)
			want = slices.Sorted(slices.Values(want))
			if !slices.Equal(got, want) {
				t.Errorf("%s %+v: errores en %v", tipo, x, got)
			}
		}

		var a agro.AutorizarCPEAutomotorDGParams
		a.Origen.CUITTitularPlanta, a.Origen.EsUsuarioIndustria = x.titular, x.esUsuario
		a.DatosCarga.TipoEmbalaje, a.DatosCarga.CantidadUnidades, a.DatosCarga.KgLitroM3 = x.tipoEmbalaje, x.unidades, x.litros
		a.DatosCarga.Lote, a.DatosCarga.FechaLote = x.lote, x.fechaLote
		controlar("automotor", a.Validar(), x.want)

		var f agro.AutorizarCPEFerroviariaDGParams
		f.Origen.CUITTitularPlanta, f.Origen.EsUsuarioIndustria = x.titular, x.esUsuario
		f.DatosCarga.TipoEmbalaje, f.DatosCarga.CantidadUnidades, f.DatosCarga.KgLitroM3 = x.tipoEmbalaje, x.unidades, x.litros
		f.DatosCarga.Lote, f.DatosCarga.FechaLote = x.lote, x.fechaLote
		controlar("ferroviaria", f.Validar(), x.want)

		e := agro.AutorizarCPEEmisionDestinoDGParams{DatosCarga: a.DatosCarga}
		controlar("emitida en destino", e.Validar(), slices.DeleteFunc(slices.Clone(x.want), func(c string) bool { return c == titular }))
	}
}

// Los domicilios de derivados granarios son de tipo 1 o 3 (errores 2223 y 2224).
func TestTipoDeDomicilio(t *testing.T) {
	for tipo, valido := range map[int]bool{1: true, 2: false, 3: true, 4: false} {
		var p agro.AutorizarCPEAutomotorDGParams
		p.Destino.DomicilioDestino = agro.DomicilioPUC{Orden: 1, Tipo: tipo}
		if got := campos(t, p.Validar()); strings.Contains(got, "destino.domicilioDestino.tipo") == valido {
			t.Errorf("tipo %d: %s", tipo, got)
		}
	}
}
