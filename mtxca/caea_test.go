package mtxca_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/mtxca"
)

const caeaXML = "<CAEAResponse><fechaProceso>2026-10-27</fechaProceso><CAEA>" + caea + "</CAEA><periodo>202611</periodo><orden>1</orden>" +
	"<fechaDesde>2026-11-01</fechaDesde><fechaHasta>2026-11-15</fechaHasta><fechaTopeInforme>2026-11-23</fechaTopeInforme></CAEAResponse>"

func unCAEA() mtxca.CAEA {
	return mtxca.CAEA{
		FechaProceso: fecha("20261027"), CAEA: caea, Periodo: "202611", Orden: 1,
		FechaDesde: fecha("20261101"), FechaHasta: fecha("20261115"), FechaTopeInforme: fecha("20261123"),
	}
}

func TestSolicitarYConsultarCAEA(t *testing.T) {
	const solicitar, consultar, entreFechas = "solicitarCAEA", "consultarCAEA", "consultarCAEAEntreFechas"
	c, tr := cliente(t, respuestas{
		solicitar:   {resp(solicitar, caeaXML+evento), resp(solicitar, errores("1300:Fuera de plazo"))},
		consultar:   {resp(consultar, caeaXML+evento), resp(consultar, errores("1700:CAEA inexistente"))},
		entreFechas: {resp(entreFechas, "<arrayCAEAResponse>"+caeaXML+caeaXML+"</arrayCAEAResponse>"), resp(entreFechas, ""), resp(entreFechas, errores("1:x"))},
	})
	ctx := t.Context()
	want := unCAEA()
	want.Evento = &mtxca.CodigoDescripcion{Codigo: 2, Descripcion: "Aviso"}
	got, err := c.SolicitarCAEA(ctx, "202611", 1)
	if err != nil || !reflect.DeepEqual(got, &want) {
		t.Errorf("SolicitarCAEA: %+v, %v", got, err)
	}
	if got, err = c.ConsultarCAEA(ctx, caea); err != nil || !reflect.DeepEqual(got, &want) {
		t.Errorf("ConsultarCAEA: %+v, %v", got, err)
	}
	desde, hasta := fecha("20261101"), fecha("20261130")
	l, err := c.ConsultarCAEAEntreFechas(ctx, desde, hasta)
	if err != nil || !reflect.DeepEqual(l, []mtxca.CAEA{unCAEA(), unCAEA()}) {
		t.Errorf("ConsultarCAEAEntreFechas: %+v, %v", l, err)
	}
	for i, want := range []string{
		"</authRequest><solicitudCAEA><periodo>202611</periodo><orden>1</orden></solicitudCAEA></",
		"</authRequest><CAEA>" + caea + "</CAEA></",
		"</authRequest><fechaDesde>2026-11-01</fechaDesde><fechaHasta>2026-11-30</fechaHasta></",
	} {
		if r := cuerpo(tr.Calls()[i]); !strings.Contains(r, want) {
			t.Errorf("pedido %s\nse esperaba %s", r, want)
		}
	}
	if l, err = c.ConsultarCAEAEntreFechas(ctx, desde, hasta); err != nil || l != nil {
		t.Errorf("sin CAEA: %v, %v", l, err)
	}
	_, err1 := c.SolicitarCAEA(ctx, "202611", 2)
	_, err2 := c.ConsultarCAEA(ctx, caea)
	_, err3 := c.ConsultarCAEAEntreFechas(ctx, desde, hasta)
	for _, err := range []error{err1, err2, err3} {
		if !errors.Is(err, common.ErrService) || errors.Is(err, common.ErrRechazo) {
			t.Errorf("%v: se esperaba un ServiceError", err)
		}
	}
	n := len(tr.Calls())
	_, err1 = c.SolicitarCAEA(ctx, "202613", 3)
	_, err2 = c.ConsultarCAEA(ctx, "123")
	_, err3 = c.PuntosVentaCAEANoInformados(ctx, "123")
	_, err4 := c.InformarCAEANoUtilizado(ctx, "")
	_, err5 := c.InformarCAEANoUtilizadoPtoVta(ctx, "123", 0)
	for i, want := range []string{"periodo orden", "caea", "caea", "caea", "caea numeroPuntoVenta"} {
		if got := campos([]error{err1, err2, err3, err4, err5}[i]); got != want {
			t.Errorf("campos %q, se esperaba %q", got, want)
		}
	}
	if len(tr.Calls()) != n {
		t.Error("un dato inválido no gasta un pedido")
	}
}

func TestSolicitarCAEAIncierto(t *testing.T) {
	for nombre, r := range map[string]arcatest.Reply{"timeout": arcatest.HangReply(), "sin datos": resp("solicitarCAEA", "")} {
		synctest.Test(t, func(t *testing.T) {
			c, tr := cliente(t, respuestas{"solicitarCAEA": {r}})
			_, err := c.SolicitarCAEA(t.Context(), "202611", 1)
			s, _ := errors.AsType[*common.SoapError](err)
			e, _ := errors.AsType[*common.ResponseError](err)
			if (s == nil || !s.Uncertain) && (e == nil || !e.Uncertain) || len(tr.Calls()) != 1 {
				t.Errorf("%s: %v (%d pedidos)", nombre, err, len(tr.Calls()))
			}
		})
	}
	c, _ := cliente(t, nil, func(c *mtxca.Config) { c.TicketStorage = ticketRoto{} })
	if _, err := c.SolicitarCAEA(t.Context(), "202611", 1); !errors.Is(err, common.ErrAuth) {
		t.Errorf("sin ticket: %v", err)
	}
	if _, err := c.ConsultarCAEA(t.Context(), caea); !errors.Is(err, common.ErrAuth) {
		t.Errorf("sin ticket: %v", err)
	}
}

func TestInformarCAEA(t *testing.T) {
	informado := func(op, tipo string) arcatest.Reply {
		return resp(op, "<resultado>O</resultado><fechaProceso>2026-11-02</fechaProceso><comprobanteCAEAResponse><CAEA>"+caea+"</CAEA><codigoTipoComprobante>"+tipo+
			"</codigoTipoComprobante><numeroPuntoVenta>4000</numeroPuntoVenta><numeroComprobante>1</numeroComprobante></comprobanteCAEAResponse>"+
			codigos("arrayObservaciones", "729:Vencimiento")+evento)
	}
	c, tr := cliente(t, respuestas{
		mtxca.OperacionCAEA:          {informado(mtxca.OperacionCAEA, "1")},
		mtxca.OperacionAjusteIVACAEA: {informado(mtxca.OperacionAjusteIVACAEA, "2")},
	})
	// ARCA solo observa los importes: informar no los controla, ni tampoco el
	// tope del consumidor final.
	uno := facturaA(paraCAEA, func(c *mtxca.Comprobante) { c.ImporteTotal = 1 })
	dos := facturaA(ajuste, paraCAEA, func(c *mtxca.Comprobante) { c.CondicionIVAReceptor = 0 })
	a, err1 := c.InformarComprobanteCAEA(t.Context(), uno)
	b, err2 := c.InformarAjusteIVACAEA(t.Context(), dos)
	if err := errors.Join(err1, err2); err != nil {
		t.Fatal(err)
	}
	for i, got := range []*mtxca.ComprobanteAutorizado{a, b} {
		cbte := []mtxca.Comprobante{uno, dos}[i]
		cbte.CodigoTipoAutorizacion = "A"
		want := &mtxca.ComprobanteAutorizado{
			Comprobante: cbte, Resultado: "O", FechaProceso: fecha("20261102"),
			Observaciones: []mtxca.CodigoDescripcion{{Codigo: 729, Descripcion: "Vencimiento"}},
			Evento:        &mtxca.CodigoDescripcion{Codigo: 2, Descripcion: "Aviso"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%+v\nse esperaba %+v", got, want)
		}
		r := tr.Calls()[i]
		for _, want := range []string{
			"</authRequest><comprobanteCAEARequest><codigoTipoComprobante>", "</fechaEmision><codigoAutorizacion>" + caea + "</codigoAutorizacion><codigoTipoDocumento>",
			"</codigoConcepto><fechaHoraGen>2026-11-01T10:30:05</fechaHoraGen><arrayOtrosTributos>", // hora de Argentina
		} {
			if !strings.Contains(cuerpo(r), want) {
				t.Errorf("falta %s en\n%s", want, cuerpo(r))
			}
		}
	}
	if got := metodos(tr); got != mtxca.OperacionCAEA+" "+mtxca.OperacionAjusteIVACAEA {
		t.Errorf("pedidos %s", got)
	}
	// Los dos exigen la fecha de generación; el comprobante común, además, las
	// reglas del manual.
	incompleto := facturaA(paraCAEA, func(c *mtxca.Comprobante) {
		c.FechaHoraGen, c.CondicionIVAReceptor, c.Items[0].Cantidad = time.Time{}, 0, 0
	})
	_, err1 = c.InformarComprobanteCAEA(t.Context(), incompleto)
	_, err2 = c.InformarAjusteIVACAEA(t.Context(), incompleto)
	if got := campos(err1); !strings.Contains(got, "fechaHoraGen") || !strings.Contains(got, "condicionIVAReceptor") || !strings.Contains(got, "items[0].cantidad") {
		t.Errorf("campos %q", got)
	}
	if got := campos(err2); got != "fechaHoraGen" {
		t.Errorf("campos del ajuste %q", got)
	}
	if n := len(tr.Calls()); n != 2 {
		t.Errorf("%d pedidos", n)
	}
}

func TestCAEANoUtilizado(t *testing.T) {
	const datos = "<resultado>A</resultado><fechaProceso>2026-11-16</fechaProceso><CAEA>" + caea + "</CAEA>"
	c, tr := cliente(t, respuestas{
		mtxca.OperacionNoUtilizado:       {resp(mtxca.OperacionNoUtilizado, datos+evento)},
		mtxca.OperacionNoUtilizadoPtoVta: {resp(mtxca.OperacionNoUtilizadoPtoVta, datos+"<numeroPuntoVenta>4000</numeroPuntoVenta>"+evento)},
	})
	aviso := &mtxca.CodigoDescripcion{Codigo: 2, Descripcion: "Aviso"}
	a, err := c.InformarCAEANoUtilizado(t.Context(), caea)
	if want := (&mtxca.CAEANoUtilizado{Resultado: "A", FechaProceso: fecha("20261116"), CAEA: caea, Evento: aviso}); err != nil || !reflect.DeepEqual(a, want) {
		t.Errorf("%+v, %v", a, err)
	}
	b, err := c.InformarCAEANoUtilizadoPtoVta(t.Context(), caea, 4000)
	if want := (&mtxca.CAEANoUtilizadoPtoVta{Resultado: "A", FechaProceso: fecha("20261116"), CAEA: caea, NumeroPuntoVenta: 4000, Evento: aviso}); err != nil || !reflect.DeepEqual(b, want) {
		t.Errorf("%+v, %v", b, err)
	}
	for i, want := range []string{"</authRequest><CAEA>" + caea + "</CAEA></", "</authRequest><CAEA>" + caea + "</CAEA><numeroPuntoVenta>4000</numeroPuntoVenta></"} {
		if r := cuerpo(tr.Calls()[i]); !strings.Contains(r, want) {
			t.Errorf("pedido %s\nse esperaba %s", r, want)
		}
	}
}
