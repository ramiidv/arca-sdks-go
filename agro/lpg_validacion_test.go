package agro_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/agro"
)

func TestValidarLiquidacion(t *testing.T) {
	const l, procedencia = "liquidacion.", "liquidacion.codLocalidadProcedenciaSinCertificado"
	for _, x := range []struct {
		nombre string
		cambio func(*agro.LiquidacionLPG)
		want   string
	}{
		{"válida", func(*agro.LiquidacionLPG) {}, ""},
		{"1609", func(p *agro.LiquidacionLPG) { p.EsLiquidacionPropia = "" }, l + "esLiquidacionPropia"},
		{"1609 con 01", func(p *agro.LiquidacionLPG) { p.EsLiquidacionPropia, p.CodTipoOperacion = "", "01" }, l + "esLiquidacionPropia"},
		{"consignación", func(p *agro.LiquidacionLPG) { p.EsLiquidacionPropia, p.CodTipoOperacion = "", "2" }, ""},
		{"liquida el corredor", func(p *agro.LiquidacionLPG) {
			p.EsLiquidacionPropia, p.ActuaCorredor, p.LiquidaCorredor, p.CUITCorredor = "", "", agro.Si, cuit5
		}, ""},
		{"1617", func(p *agro.LiquidacionLPG) { p.ActuaCorredor = "" }, l + "actuaCorredor"},
		{"propia", func(p *agro.LiquidacionLPG) { p.ActuaCorredor, p.EsLiquidacionPropia = "", agro.Si }, ""},
		{"1631", func(p *agro.LiquidacionLPG) { p.CodGradoEnt, p.ValGradoEnt, p.FactorEnt = "", 0, 0 }, l + "codGradoEnt"},
		{"1634", func(p *agro.LiquidacionLPG) { p.CodGradoEnt = "" }, l + "valGradoEnt"},
		{"solo factor", func(p *agro.LiquidacionLPG) { p.CodGradoEnt, p.ValGradoEnt = "", 0 }, ""},
		{"solo grado", func(p *agro.LiquidacionLPG) { p.FactorEnt = 0 }, ""},
		{"1644 y 1646", func(p *agro.LiquidacionLPG) {
			p.PesoNetoSinCertificado, p.CodLocalidadProcedenciaSinCertificado, p.CodProvProcedenciaSinCertificado = 30000, 3, new(0)
		}, l + "pesoNetoSinCertificado " + procedencia + " " + l + "codProvProcedenciaSinCertificado"},
		{"1646 sin certificados", func(p *agro.LiquidacionLPG) { p.Certificados, p.PesoNetoSinCertificado = nil, 30000 }, procedencia},
		{"sin certificados, con la localidad", func(p *agro.LiquidacionLPG) {
			p.Certificados, p.PesoNetoSinCertificado, p.CodLocalidadProcedenciaSinCertificado = nil, 30000, 3
		}, ""},
		{"sin certificados, con la provincia", func(p *agro.LiquidacionLPG) {
			p.Certificados, p.PesoNetoSinCertificado, p.CodProvProcedenciaSinCertificado = nil, 30000, new(0)
		}, ""},
		{"sin certificados ni peso", func(p *agro.LiquidacionLPG) { p.Certificados = nil }, ""},
		{"códigos", func(p *agro.LiquidacionLPG) {
			p.CodGradoEnt, p.Certificados[0].TipoCertificadoDeposito = "G4", "5"
		}, l + "codGradoEnt " + l + "certificados[0].tipoCertificadoDeposito"},
		{"límites", func(p *agro.LiquidacionLPG) {
			p.CUITVendedor, p.LiquidaCorredor, p.CampaniaPPal = "30712345670", "X", 100
		}, l + "cuitVendedor " + l + "liquidaCorredor " + l + "campaniaPPal"},
	} {
		p := liquidacionLPG(t)
		x.cambio(&p.Liquidacion)
		if got := campos(t, p.Validar()); got != x.want {
			t.Errorf("%s: %q, want %q", x.nombre, got, x.want)
		}
		// El método controla lo mismo, sin enviar nada.
		if x.want != "" {
			c, tr := cliente(t)
			_, err := c.LPG.LiquidacionAutorizar(t.Context(), p)
			if got := campos(t, err); got != x.want || len(tr.Calls()) != 0 {
				t.Errorf("%s: %q (%d pedidos)", x.nombre, got, len(tr.Calls()))
			}
		}
	}
}

func TestValidarCG(t *testing.T) {
	preexistente := &agro.PreexistenteCG{
		NroPlanta: 1, TipoCertificadoDepositoPreexistente: 1, NroCertificadoDepositoPreexistente: 1,
		CACCertificadoDepositoPreexistente: 1, FechaEmisionCertificadoDepositoPreexistente: fecha(t, "2026-01-01"), PesoNeto: 1,
	}
	fusion := &agro.PreexistenteFusionCG{
		NroPlanta: 1, NroCertificadoDepositoPreexistente: 1, FechaEmisionCertificadoDepositoPreexistente: fecha(t, "2026-01-01"), PesoNeto: 1,
	}
	primaria := &agro.PrimariaCG{NroActDepositario: 1, DescripcionTipoGrano: "Soja"}
	retiro := certificacion().RetiroTransferencia
	for _, x := range []struct {
		tipo agro.TipoCertificado
		p    agro.CGAutorizarParams
		want string
	}{
		{"P", agro.CGAutorizarParams{Primaria: primaria}, ""},
		{"P", agro.CGAutorizarParams{}, "primaria"},
		{"P", agro.CGAutorizarParams{RetiroTransferencia: retiro}, "primaria retiroTransferencia"},
		{"R", agro.CGAutorizarParams{RetiroTransferencia: retiro}, ""},
		{"T", agro.CGAutorizarParams{RetiroTransferencia: retiro}, ""},
		{"T", agro.CGAutorizarParams{RetiroTransferencia: retiro, Primaria: primaria, Preexistente: preexistente, PreexistenteFusion: fusion}, "primaria preexistente preexistenteFusion"},
		{"E", agro.CGAutorizarParams{Preexistente: preexistente}, ""},
		{"E", agro.CGAutorizarParams{PreexistenteFusion: fusion}, ""},
		{"E", agro.CGAutorizarParams{Preexistente: preexistente, PreexistenteFusion: fusion}, "preexistenteFusion"},
		{"E", agro.CGAutorizarParams{}, "preexistente"},
		{"X", agro.CGAutorizarParams{}, "cabecera.tipoCertificado"},
	} {
		x.p.Cabecera = certificacion().Cabecera
		x.p.Cabecera.TipoCertificado = x.tipo
		if got := campos(t, x.p.Validar()); got != x.want {
			t.Errorf("%s: %q, want %q", x.tipo, got, x.want)
		}
	}
	p := certificacion()
	p.Cabecera.TipoCertificado, p.RetiroTransferencia = agro.CertificadoPreexistente, nil
	if err := p.Validar(); !strings.Contains(err.Error(), "se debe informar preexistente o preexistenteFusion (certificado tipo E)") {
		t.Error(err)
	}
}

func TestValidarCalidad(t *testing.T) {
	const grado, valor = "calidad.codGrado", "calidad.valorGrado"
	for _, x := range []struct {
		grado         agro.Grado
		valor, factor float64
		want          string
	}{
		{agro.GradoF1, 1.01, 0, ""},
		{agro.GradoG1, 0, 0, ""},
		{"", 0, 1, ""},
		{agro.GradoG1, 0, 1, ""},
		{agro.GradoG1, 1, 0, valor},
		{agro.GradoG2, 1, 0, valor},
		{agro.GradoG3, 1, 0, valor},
		{agro.GradoFG, 0, 0, valor},
		{agro.GradoF1, 0, 0, valor},
		{agro.GradoF2, 0, 1, valor},
		{agro.GradoF3, 0, 0, valor},
		{"", 0, 0, grado},
		{"", 1, 0, grado + " " + valor},
		{"", 1, 1, valor},
		{"X", 1, 0, grado},
	} {
		p := agro.CGInformarCalidadParams{COE: coe1, Calidad: agro.CalidadCG{
			AnalisisMuestra: 10, NroBoletin: 11, CodGrado: x.grado, ValorGrado: x.valor, ValorFactor: x.factor, ValorContProteico: 20,
		}}
		if got := campos(t, p.Validar()); got != x.want {
			t.Errorf("%+v: %q", x, got)
		}
	}
}

// Los ajustes llevan el crédito, el débito o los dos.
func TestValidarAjustes(t *testing.T) {
	for _, p := range []interface{ Validar() error }{
		&agro.AjusteUnificadoParams{}, &agro.AjusteContratoParams{}, &agro.LSGAjustarXCOEParams{}, &agro.LSGAjustarXContratoParams{},
	} {
		v := reflect.ValueOf(p).Elem()
		completar(t, v, "", "")
		for _, quitar := range []string{"", "AjusteCredito", "AjusteDebito"} {
			if quitar != "" {
				v.FieldByName(quitar).SetZero()
			}
			want := ""
			if quitar == "AjusteDebito" { // ya no está ninguno
				want = "ajusteCredito"
			}
			if got := campos(t, p.Validar()); got != want {
				t.Errorf("%T sin %s: %q", p, quitar, got)
			}
		}
		completar(t, v, "", "")
		v.FieldByName("AjusteDebito").SetZero()
		if err := p.Validar(); err != nil {
			t.Errorf("%T solo con crédito: %v", p, err)
		}
	}
}

func TestValidarLPG(t *testing.T) {
	var anticipo agro.AutorizarAnticipoParams
	var secundaria agro.LSGAutorizarParams
	if campos(t, anticipo.Validar()) == "" || campos(t, secundaria.Validar()) == "" {
		t.Error("aceptan datos vacíos")
	}
	completar(t, reflect.ValueOf(&anticipo).Elem(), "", "")
	completar(t, reflect.ValueOf(&secundaria).Elem(), "", "")
	if err := anticipo.Validar(); err != nil {
		t.Error(err)
	}
	if err := secundaria.Validar(); err != nil {
		t.Error(err)
	}
	secundaria.FacturaPapel.TipoComprobante = "2"
	if got := campos(t, secundaria.Validar()); got != "facturaPapel.tipoComprobante" {
		t.Error(got)
	}
}
