package sire_test

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/sire"
)

// campos devuelve los del error de validación, en orden, y controla que cada
// mensaje empiece con el suyo. "" si no hay error.
func campos(t *testing.T, err error, contexto string) string {
	t.Helper()
	if err == nil {
		return ""
	}
	e, ok := errors.AsType[*common.ValidationError](err)
	if !ok || !strings.HasPrefix(e.Error(), "Validación de "+contexto+" fallida: ") {
		t.Fatalf("error %v", err)
	}
	var out []string
	for _, d := range e.Details {
		if !strings.HasPrefix(d.Message, d.Field) {
			t.Errorf("%s: mensaje %q", d.Field, d.Message)
		}
		out = append(out, d.Field)
	}
	return strings.Join(out, " ")
}

// validar llama a una operación sin ticket ni respuestas si se esperan errores:
// la validación es anterior a todo. Con datos válidos, ARCA responde ok.
func validar(t *testing.T, want, contexto, method, ok string, llamar func(context.Context, *sire.Client) error) error {
	t.Helper()
	c, tr := clienteCon(t, func(cfg *sire.Config) {
		if want != "" {
			cfg.TicketStorage = nil
		}
	}, respuesta(method, ok))
	err := llamar(t.Context(), c)
	pedidos := 0
	if want == "" {
		pedidos = 1
	}
	if got := campos(t, err, contexto); got != want || len(tr.Calls()) != pedidos {
		t.Errorf("campos %q, se esperaba %q (%v, %d pedidos)", got, want, err, len(tr.Calls()))
	}
	return err
}

const (
	coe  = "330100000001"
	cae  = "12345678901234"
	tres = "numeroCertificadoOriginal fechaRetencionCertificadoOriginal importeCertificadoOriginal"
)

func original(c *sire.Certificado) {
	c.NumeroCertificadoOriginal, c.FechaRetencionCertificadoOriginal, c.ImporteCertificadoOriginal = "12345", hora("2026-10-01T00:00:00-03:00"), new(100.0)
}

func TestValidarCertificado(t *testing.T) {
	type C = sire.Certificado
	numero := func(tipo sire.TipoComprobante, n string) func(*C) {
		return func(c *C) { c.TipoComprobante, c.NumeroComprobante = tipo, n }
	}
	granos := func(tipo sire.TipoComprobante, coe, coeOriginal string) func(*C) {
		return func(c *C) { c.TipoComprobante, c.NumeroComprobante, c.COE, c.COEOriginal = tipo, "", coe, coeOriginal }
	}
	conCAE := func(tipo sire.TipoComprobante, cae string) func(*C) {
		return func(c *C) { c.TipoComprobante, c.CAE = tipo, cae }
	}
	condicion := func(regimen int, cond sire.Condicion) func(*C) {
		return func(c *C) { c.Regimen, c.Condicion = regimen, cond }
	}
	fechas := func(retencion, comprobante string) func(*C) {
		return func(c *C) { c.FechaRetencion, c.FechaComprobante = hora(retencion), fecha(comprobante) }
	}
	con := func(cambios ...func(*C)) func(*C) {
		return func(c *C) {
			for _, f := range cambios {
				f(c)
			}
		}
	}
	for _, x := range []struct {
		nombre string
		cambio func(*C)
		want   string
		msg    string // parte del mensaje
	}{
		{"vacío", func(c *C) { *c = C{} }, "regimen fechaRetencion tipoComprobante fechaComprobante cuitRetenido", ""},
		{"NaN, infinito y negativo", func(c *C) {
			c.ImporteRetencion, c.ImporteBaseCalculo, c.ImporteComprobante = math.NaN(), math.Inf(1), -1
		},
			"importeRetencion importeBaseCalculo importeComprobante", "no puede ser negativo para el tipoComprobante 1"},
		{"importes negativos", func(c *C) { c.ImporteRetencion, c.ImporteBaseCalculo = -0.01, -1 }, "importeRetencion importeBaseCalculo", ""},
		{"importes máximos", func(c *C) {
			c.ImporteRetencion, c.ImporteBaseCalculo, c.ImporteComprobante = 9999999999999.99, 9999999999999.99, 9999999999999.99
		}, "", ""},
		{"importes de 14 enteros", func(c *C) { c.ImporteRetencion, c.ImporteBaseCalculo, c.ImporteComprobante = 1e13, 1e13, 1e13 },
			"importeRetencion importeBaseCalculo importeComprobante", ""},
		{"importe 0", func(c *C) { c.ImporteRetencion, c.ImporteBaseCalculo, c.ImporteComprobante = 0, 0, 0 }, "", ""},
		{"CUIT del retenido", func(c *C) { c.CUITRetenido = "30500010913" }, "cuitRetenido", ""},
		{"régimen 1000", func(c *C) { c.Regimen = 1000 }, "regimen", ""},
		{"trazabilidad de 36", func(c *C) { c.CodigoTrazabilidad = strings.Repeat("ñ", 36) }, "", ""},
		{"trazabilidad de 37", func(c *C) { c.CodigoTrazabilidad = strings.Repeat("x", 37) }, "codigoTrazabilidad", ""},
		{"trazabilidad en blanco", func(c *C) { c.CodigoTrazabilidad = "   " }, "codigoTrazabilidad", ""},

		{"sin condición", condicion(831, 0), "condicion", "es obligatorio para el régimen 831"},
		{"condición 4", condicion(831, 4), "condicion", "menor o igual a 3"},
		{"condición negativa", condicion(999, -1), "condicion", ""},
		{"208 no inscripto", condicion(208, sire.NoInscripto), "condicion", "el régimen 208 admite las condiciones 1, 3 (tabla REGIMEN_CONDICION)"},
		{"867 inscripto", condicion(867, sire.Inscripto), "condicion", "condiciones 2, 3 "},
		{"867 no inscripto", condicion(867, sire.NoInscripto), "", ""},
		{"fuera de la tabla, sin condición", condicion(999, 0), "", ""},
		{"fuera de la tabla, con condición", condicion(999, sire.Inscripto), "", ""},

		{"imposibilidad sin motivo", func(c *C) { c.ImposibilidadRetencion = true }, "motivoNoRetencion", "es obligatorio cuando imposibilidadRetencion es true"},
		{"motivo de 31", func(c *C) { c.MotivoNoRetencion = strings.Repeat("x", 31) }, "motivoNoRetencion", ""},
		{"exclusión sin datos", func(c *C) { c.RegimenExclusion = true }, "porcentajeExclusion fechaPublicacion", "es obligatorio cuando regimenExclusion es true"},
		{"exclusión del 30%", func(c *C) {
			c.RegimenExclusion, c.PorcentajeExclusion, c.FechaPublicacion = true, 30, fecha("20260101")
		}, "porcentajeExclusion", "debe ser 50 o 100"},
		{"exclusión del 100%", func(c *C) {
			c.RegimenExclusion, c.PorcentajeExclusion, c.FechaPublicacion = true, 100, fecha("20260101")
		}, "", ""},

		{"retención de 2019", fechas("2019-11-30T10:00:00-03:00", "20191130"), "fechaRetencion", "debe ser a partir del 2019-12-01"},
		{"primera retención", fechas("2019-12-01T00:00:00-03:00", "20191201"), "", ""},
		{"30/11 en Argentina", fechas("2019-12-01T02:00:00Z", "20191130"), "fechaRetencion", ""},
		{"comprobante posterior", fechas("2026-10-30T23:00:00-03:00", "20261031"), "fechaComprobante", "debe ser menor o igual a fechaRetencion (2026-10-30)"},
		{"comprobante anterior", fechas("2026-10-30T08:00:00-03:00", "20261001"), "", ""},
		{"mismo día en Argentina", fechas("2026-10-31T01:00:00Z", "20261030"), "", ""},
		{"sin fecha de retención", func(c *C) { c.FechaRetencion = time.Time{} }, "fechaRetencion", "fecha/hora inválida"},

		{"tipo 0", numero(0, "1"), "tipoComprobante", "debe existir en la tabla TIPO_COMPROBANTE"},
		{"tipo 7", numero(7, "1"), "tipoComprobante", "debe existir en la tabla TIPO_COMPROBANTE"},
		{"tipo 7 y CAE de 15", con(numero(7, "1"), func(c *C) { c.CAE = cae + "1" }), "tipoComprobante cae", ""},
		{"sin número", numero(sire.Factura, ""), "numeroComprobante", "es obligatorio para el tipoComprobante 1"},
		{"número corto", numero(sire.LiquidacionServiciosPublicosA, "3-8497"), "numeroComprobante", "formato esperado: 99999-99999999"},
		{"orden de pago", numero(sire.OrdenDePago, "OP0123456789"), "", ""},
		{"orden de pago de 13", numero(sire.OrdenDePago, "OP01234567890"), "numeroComprobante", "admite hasta 12 caracteres para el tipoComprobante 6"},
		{"escritura", numero(sire.EscrituraPublica, "A/1234567890.123"), "", ""},
		{"escritura de 17", numero(sire.EscrituraPublica, "A/1234567890.1234"), "numeroComprobante", "admite hasta 16 caracteres"},
		{"número en blanco", numero(sire.OtroComprobante, " "), "numeroComprobante", ""},
		{"número con espacio", numero(sire.OtroComprobante, "A 1"), "numeroComprobante", "admite solo letras, dígitos y los separadores - / ."},
		{"número con eñe", numero(sire.Factura16Digitos, "Ñ1"), "numeroComprobante", ""},
		{"número con guion adelante", numero(sire.Factura16Digitos, "-A1"), "numeroComprobante", ""},

		{"nota de crédito", con(original, func(c *C) { c.TipoComprobante, c.MotivoEmisionNotaCredito = sire.NotaCredito, "Devolución" }), "", ""},
		{"nota de crédito sin datos", func(c *C) { c.TipoComprobante = sire.NotaCredito }, "motivoEmisionNotaCredito " + tres, "es obligatorio para el tipoComprobante 3"},
		{"nota de crédito de otro día", con(original, func(c *C) {
			c.TipoComprobante, c.MotivoEmisionNotaCredito, c.FechaComprobante = sire.NotaCredito, "Devolución", fecha("20261029")
		}), "fechaComprobante", "debe ser igual a fechaRetencion (2026-10-30) para el tipoComprobante 3"},
		{"motivo en una factura", func(c *C) { c.MotivoEmisionNotaCredito = "x" }, "motivoEmisionNotaCredito", "no corresponde para el tipoComprobante 1"},
		{"original en una factura", original, tres, "no corresponde"},

		{"negativa", con(original, func(c *C) { c.TipoComprobante, c.ImporteComprobante = sire.LiquidacionServiciosPublicosBNegativa, -1 }), "", ""},
		{"negativa de 14 enteros", con(original, func(c *C) {
			c.TipoComprobante, c.ImporteComprobante = sire.LiquidacionServiciosPublicosANegativa, -1e13
		}), "importeComprobante", ""},
		{"importe original negativo", con(original, func(c *C) {
			c.TipoComprobante, c.ImporteCertificadoOriginal = sire.LiquidacionServiciosPublicosANegativa, new(-1.0)
		}), "importeCertificadoOriginal", ""},
		{"número original de 26", con(original, func(c *C) {
			c.TipoComprobante, c.NumeroCertificadoOriginal = sire.LiquidacionServiciosPublicosANegativa, strings.Repeat("1", 26)
		}), "numeroCertificadoOriginal", ""},

		{"CAE que falta", conCAE(sire.CVLPAPecuario, ""), "cae", "es obligatorio para el tipoComprobante 27"},
		{"CAE corto", conCAE(sire.CVLPAPecuario, "123"), "cae", "debe tener 14 dígitos"},
		{"CAE de 15", conCAE(sire.CVLPAPecuario, cae+"1"), "cae", "como máximo 14"},
		{"CAE en una factura", conCAE(sire.Factura, cae), "cae", "no corresponde"},
		{"ajuste sin original", conCAE(sire.CVLPAPecuarioAjusteNegativo, cae), tres, ""},
		{"nota de débito de liquidación única, de otro día", con(original, conCAE(sire.NotaDebitoLiquidacionUnica, cae), func(c *C) { c.FechaComprobante = fecha("20261029") }), "", ""},

		{"primaria de granos", granos(sire.LiquidacionPrimariaGranos, coe, ""), "", ""},
		{"primaria con COE original", granos(sire.LiquidacionPrimariaGranos, coe, "330200000001"), "", ""},
		{"primaria con COE original inválido", granos(sire.LiquidacionPrimariaGranos, coe, "331000000001"), "coeOriginal", "formato esperado: 12 dígitos"},
		{"primaria sin COE", granos(sire.LiquidacionPrimariaGranos, "", ""), "coe", "es obligatorio"},
		{"primaria con COE de secundaria", granos(sire.LiquidacionPrimariaGranos, "331100000001", ""), "coe", "formato esperado para el tipoComprobante 45: 12 dígitos que empiezan con 3301 o 3302"},
		{"primaria con número", con(granos(sire.LiquidacionPrimariaGranos, coe, ""), func(c *C) { c.NumeroComprobante = "00003-00008497" }), "numeroComprobante", "no corresponde"},
		{"primaria de ajuste", con(original, granos(sire.LiquidacionPrimariaGranos, coe, "")), "", ""},
		{"primaria solo con el importe original", con(granos(sire.LiquidacionPrimariaGranos, coe, ""), func(c *C) { c.ImporteCertificadoOriginal = new(0.0) }),
			"numeroCertificadoOriginal fechaRetencionCertificadoOriginal", "para el tipoComprobante 45 de ajuste"},
		{"primaria solo con el número original", con(granos(sire.LiquidacionPrimariaGranos, coe, ""), func(c *C) { c.NumeroCertificadoOriginal = "1" }),
			"fechaRetencionCertificadoOriginal importeCertificadoOriginal", ""},
		{"primaria solo con la fecha original", con(granos(sire.LiquidacionPrimariaGranos, coe, ""), func(c *C) { c.FechaRetencionCertificadoOriginal = c.FechaRetencion }),
			"numeroCertificadoOriginal importeCertificadoOriginal", ""},
		{"ajuste de granos sin COE original", con(original, granos(sire.LiquidacionPrimariaGranosAjusteNegativo, coe, "")), "coeOriginal", "es obligatorio"},
		{"secundaria", granos(sire.LiquidacionSecundariaGranos, "331000000001", ""), "", ""},
		{"secundaria con 3302", granos(sire.LiquidacionSecundariaGranos, "330200000001", ""), "", ""},
		{"secundaria con 3303", granos(sire.LiquidacionSecundariaGranos, "330300000001", ""), "coe", "3301, 3302 o 331"},
		{"secundaria con COE original", granos(sire.LiquidacionSecundariaGranos, "331000000001", coe), "coeOriginal", "no corresponde"},
		{"COE en una factura", func(c *C) { c.COE, c.COEOriginal = coe, "abc" }, "coe coeOriginal", "no corresponde"},
		{"COE en blanco", func(c *C) { c.COE = strings.Repeat(" ", 12) }, "coe", "no puede estar vacío"},
	} {
		t.Run(x.nombre, func(t *testing.T) {
			cert := factura()
			x.cambio(&cert)
			err := validar(t, x.want, "certificado", "emitir", emitido, func(ctx context.Context, c *sire.Client) error {
				_, err := c.Emitir(ctx, cert)
				return err
			})
			if err != nil && !strings.Contains(err.Error(), x.msg) {
				t.Errorf("mensaje %q, se esperaba %q", err, x.msg)
			}
		})
	}
}

// Las tablas del manual (3.2.1, 3.2.2 y 5.3), tipo por tipo.
func TestTiposDeComprobante(t *testing.T) {
	en := func(lista ...int) map[sire.TipoComprobante]bool {
		m := map[sire.TipoComprobante]bool{}
		for _, n := range lista {
			m[sire.TipoComprobante(n)] = true
		}
		return m
	}
	existe := en(1, 2, 3, 4, 5, 6, 9, 11, 17, 18, 19, 20, 27, 28, 29, 30, 31, 32, 35, 36, 37, 38, 45, 46, 47, 48, 49, 50, 53, 54, 57, 58, 63, 64, 65, 66)
	negativo := en(19, 20, 28, 30, 32, 36, 38, 46, 48, 50, 54, 58)
	mismaFecha := en(3, 19, 20, 28, 30, 32, 36, 38, 45, 46, 48, 50, 54, 58, 65)
	llevaOriginal := en(3, 19, 20, 28, 30, 32, 36, 38, 46, 48, 50, 54, 58, 65, 66)
	llevaCAE := en(27, 28, 29, 30, 31, 32, 35, 36, 37, 38, 47, 48, 49, 50, 53, 54, 57, 58, 64, 65, 66)
	llevaCOE := en(45, 46, 63)
	alfanumerico := en(5, 6, 9, 11)
	for tipo := range sire.TipoComprobante(100) {
		if tipo.LlevaCAE() != llevaCAE[tipo] || tipo.LlevaCOE() != llevaCOE[tipo] || tipo.LlevaCertificadoOriginal() != llevaOriginal[tipo] {
			t.Errorf("tipo %d: CAE %t, COE %t, original %t", tipo, tipo.LlevaCAE(), tipo.LlevaCOE(), tipo.LlevaCertificadoOriginal())
		}
		// Un certificado válido, salvo el importe negativo, la fecha distinta y,
		// si el formato es 99999-99999999, el número.
		cert := factura()
		cert.TipoComprobante, cert.ImporteComprobante, cert.FechaComprobante, cert.NumeroComprobante = tipo, -1, fecha("20261029"), "A-1"
		if tipo == sire.NotaCredito {
			cert.MotivoEmisionNotaCredito = "x"
		}
		if tipo.LlevaCertificadoOriginal() {
			original(&cert)
		}
		if tipo.LlevaCAE() {
			cert.CAE = cae
		}
		if tipo.LlevaCOE() {
			cert.NumeroComprobante, cert.COE = "", coe
		}
		if tipo == sire.LiquidacionPrimariaGranosAjusteNegativo {
			cert.COEOriginal = coe
		}
		var want []string
		if !existe[tipo] {
			want = append(want, "tipoComprobante")
		} else {
			if mismaFecha[tipo] {
				want = append(want, "fechaComprobante")
			}
			if !llevaCOE[tipo] && !alfanumerico[tipo] {
				want = append(want, "numeroComprobante")
			}
			if !negativo[tipo] {
				want = append(want, "importeComprobante")
			}
		}
		c, _ := cliente(t, respuesta("emitir", emitido))
		_, err := c.Emitir(t.Context(), cert)
		if got := campos(t, err, "certificado"); got != strings.Join(want, " ") {
			t.Errorf("tipo %d: %q, se esperaba %q", tipo, got, want)
		}
	}
}

func TestCondicionesDeRegimen(t *testing.T) {
	for cantidad, regimenes := range map[int][]int{
		2: {208, 209, 210, 211, 212, 214, 215, 216, 217, 218, 219, 225, 252, 253, 257, 258, 260, 261, 280, 703, 704, 705, 706, 707, 708, 867, 883},
		3: {686, 687, 688, 831},
		0: {0, 213, 999},
	} {
		for _, r := range regimenes {
			cond := sire.CondicionesDeRegimen(r)
			if len(cond) != cantidad || (cantidad > 0 && cond[cantidad-1] != sire.NoCategorizado) || (cantidad == 2 && (cond[0] == sire.NoInscripto) != (r == 867 || r == 883)) {
				t.Errorf("régimen %d: %v", r, cond)
			}
		}
	}
}

func TestValidarAnulacion(t *testing.T) {
	for want, a := range map[string]sire.Anulacion{
		"":                                     {NumeroCertificado: strings.Repeat("1", 25), MotivoAnulacion: sire.MotivoCUITErronea, CodigoTrazabilidad: strings.Repeat("x", 36)},
		"numeroCertificado motivoAnulacion":    {},
		"motivoAnulacion":                      {NumeroCertificado: "1", MotivoAnulacion: 5},
		"codigoTrazabilidad numeroCertificado": {NumeroCertificado: strings.Repeat("1", 26), MotivoAnulacion: 1, CodigoTrazabilidad: strings.Repeat("x", 37)},
		"codigoTrazabilidad numeroCertificado motivoAnulacion": {NumeroCertificado: " ", CodigoTrazabilidad: " "},
	} {
		_ = validar(t, want, "certificadoAnulacion", "anular", emitido, func(ctx context.Context, c *sire.Client) error {
			_, err := c.Anular(ctx, a)
			return err
		})
	}
}

func TestValidarConsultas(t *testing.T) {
	for n, want := range map[string]string{numero: "", "": "numeroCertificado", "0000000000012345": "numeroCertificado", numero + "6": "numeroCertificado"} {
		_ = validar(t, want, porNumero, porNumero, "<certificado>"+certXML(numero)+"</certificado>", func(ctx context.Context, c *sire.Client) error {
			_, err := c.Consultar(ctx, n)
			return err
		})
	}
	for _, x := range []struct {
		periodo string
		tipo    sire.TipoComprobante
		numero  string
		want    string
	}{
		{"202612", sire.OtroComprobante, "A-1", ""},
		{"200001", sire.LiquidacionSecundariaGranos, "cualquier número", ""},
		{"202613", 0, " ", "periodo tipoComprobante numeroComprobante"},
		{"199912", 100, "", "periodo tipoComprobante numeroComprobante"},
		{"2026-10", 1, "00003-00008497", "periodo"},
		{"202610", 1, "A-1", "numeroComprobante"},
		{"202610", 5, "A 1", "numeroComprobante"},
		{"202610", 6, "1234567890123", "numeroComprobante"},
		{"202610", 8, "A-1", "tipoComprobante"},
		{"202610", 45, " ", "numeroComprobante"},
	} {
		_ = validar(t, x.want, porComprobante, porComprobante, "", func(ctx context.Context, c *sire.Client) error {
			_, err := c.ConsultarPorComprobante(ctx, sire.ConsultaComprobante{Periodo: x.periodo, TipoComprobante: x.tipo, NumeroComprobante: x.numero})
			return err
		})
	}
}
