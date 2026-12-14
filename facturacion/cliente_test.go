package facturacion_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
)

const (
	cuitEmisor = "20123456786"
	ns         = "http://ar.gov.afip.dif.FEV1/"
	cae        = "76123456789012"
)

func fecha(s string) common.Fecha {
	f, err := common.ParseFecha(s)
	if err != nil {
		panic(err)
	}
	return f
}

type respuestas = map[string][]arcatest.Reply

// wsfe arma la respuesta de una operación de WSFEv1.
func wsfe(method, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Response(method+"Response", "<"+method+"Result>"+inner+"</"+method+"Result>", ns))
}

// errores arma una respuesta con un bloque Errors; cada error es "código:mensaje".
func errores(method string, errs ...string) arcatest.Reply {
	var b strings.Builder
	for _, e := range errs {
		code, msg, _ := strings.Cut(e, ":")
		fmt.Fprintf(&b, "<Err><Code>%s</Code><Msg>%s</Msg></Err>", code, msg)
	}
	return wsfe(method, "<Errors>"+b.String()+"</Errors>")
}

func ultimo(n int) arcatest.Reply {
	return wsfe("FECompUltimoAutorizado", fmt.Sprintf("<PtoVta>1</PtoVta><CbteTipo>6</CbteTipo><CbteNro>%d</CbteNro>", n))
}

func cabecera(tipo int) string {
	return fmt.Sprintf("<FeCabResp><Cuit>%s</Cuit><PtoVta>1</PtoVta><CbteTipo>%d</CbteTipo><FchProceso>20261213120000</FchProceso>"+
		"<CantReg>1</CantReg><Resultado>A</Resultado><Reproceso>N</Reproceso></FeCabResp>", cuitEmisor, tipo)
}

// detalleResp arma la respuesta a una emisión de un comprobante; extra es lo que
// sigue a Resultado.
func detalleResp(method string, tipo, nro int, resultado, extra string) arcatest.Reply {
	el := "FECAEDetResponse"
	if method == facturacion.OperacionCAEA {
		el = "FECAEADetResponse"
	}
	return wsfe(method, cabecera(tipo)+fmt.Sprintf("<FeDetResp><%s><Concepto>1</Concepto><DocTipo>99</DocTipo><DocNro>0</DocNro>"+
		"<CbteDesde>%d</CbteDesde><CbteHasta>%d</CbteHasta><CbteFch>20261213</CbteFch><Resultado>%s</Resultado>%s</%s></FeDetResp>",
		el, nro, nro, resultado, extra, el))
}

func aprobado(tipo, nro int) arcatest.Reply {
	return detalleResp(facturacion.OperacionCAE, tipo, nro, "A", "<CAE>"+cae+"</CAE><CAEFchVto>20261223</CAEFchVto>")
}

func observaciones(obs ...string) string {
	var b strings.Builder
	for _, o := range obs {
		code, msg, _ := strings.Cut(o, ":")
		fmt.Fprintf(&b, "<Obs><Code>%s</Code><Msg>%s</Msg></Obs>", code, msg)
	}
	return "<Observaciones>" + b.String() + "</Observaciones>"
}

func rechazado(method string, obs ...string) arcatest.Reply {
	return detalleResp(method, 6, 5, "R", observaciones(obs...))
}

func cliente(t *testing.T, r respuestas, ajustes ...func(*facturacion.Config)) (*facturacion.Client, *arcatest.Transport) {
	t.Helper()
	tr := arcatest.NewTransportByMethod(r)
	cert, key := arcatest.TestCert()
	cfg := facturacion.Config{Config: arca.Config{
		CUIT: cuitEmisor, Cert: cert, Key: key, HTTPClient: tr.Client(), TicketStorage: arcatest.FakeTicketStorage{},
	}}
	for _, f := range ajustes {
		f(&cfg)
	}
	c, err := facturacion.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

// facturaB es una factura B a consumidor final por 121 pesos.
func facturaB(nro int64) facturacion.Comprobante {
	return facturacion.Comprobante{
		PtoVta: 1, CbteTipo: facturacion.FacturaB, CbteNro: nro, Fecha: fecha("20261213"),
		Items: []facturacion.Item{{Total: 121, IVA: facturacion.Iva21}},
	}
}

var entreEtiquetas = regexp.MustCompile(`>\s+<`)

// cuerpo devuelve el XML de un pedido sin los espacios entre etiquetas.
func cuerpo(r *arcatest.Request) string { return entreEtiquetas.ReplaceAllString(r.Body, "><") }

func metodos(tr *arcatest.Transport) string {
	var out []string
	for _, r := range tr.Calls() {
		out = append(out, r.Method)
	}
	return strings.Join(out, " ")
}

// como busca un error de tipo E en err.
func como[E error](t *testing.T, err error) E {
	t.Helper()
	e, ok := errors.AsType[E](err)
	if !ok {
		t.Fatalf("error = %T %v, se esperaba %T", err, err, e)
	}
	return e
}

func TestNew(t *testing.T) {
	cert, key := arcatest.TestCert()
	base := arca.Config{CUIT: cuitEmisor, Cert: cert, Key: key}
	for field, cfg := range map[string]facturacion.Config{
		"cuit":                               {Config: arca.Config{CUIT: "20123456780", Cert: cert, Key: key}},
		"wsfeEndpoint":                       {Config: base, WSFEEndpoint: "http://example.com"},
		"wsfexEndpoint":                      {Config: base, WSFEXEndpoint: "http://example.com"},
		"montoIdentificacionConsumidorFinal": {Config: base, MontoIdentificacionConsumidorFinal: -1},
	} {
		_, err := facturacion.New(cfg)
		if e := como[*common.ValidationError](t, err); e.Field != field {
			t.Errorf("campo %q, se esperaba %q (%v)", e.Field, field, err)
		}
	}
	if _, err := facturacion.New(facturacion.Config{Config: base, MontoIdentificacionConsumidorFinal: math.NaN()}); err == nil {
		t.Error("NaN tiene que ser inválido")
	}
	c, err := facturacion.New(facturacion.Config{Config: base})
	if err != nil || c.CUIT() != cuitEmisor || c.Production() {
		t.Errorf("New = %v, %v", c, err)
	}
}

func TestEndpoints(t *testing.T) {
	r := respuestas{"FECompUltimoAutorizado": {ultimo(1)}}
	for want, ajuste := range map[string]func(*facturacion.Config){
		"https://wswhomo.afip.gov.ar/wsfev1/service.asmx":    func(*facturacion.Config) {},
		"https://servicios1.afip.gov.ar/wsfev1/service.asmx": func(c *facturacion.Config) { c.Production = true },
		"https://proxy.example.com/wsfe":                     func(c *facturacion.Config) { c.WSFEEndpoint = "https://proxy.example.com/wsfe" },
	} {
		c, tr := cliente(t, r, ajuste)
		if _, err := c.UltimoComprobante(t.Context(), 1, facturacion.FacturaB); err != nil {
			t.Fatal(err)
		}
		call := tr.Calls()[0]
		if call.URL != want || call.SOAPAction != ns+"FECompUltimoAutorizado" || !strings.Contains(cuerpo(call), `<FECompUltimoAutorizado xmlns="`+ns+`">`) {
			t.Errorf("pedido a %s (%s), se esperaba %s", call.URL, call.SOAPAction, want)
		}
	}
}

func TestStatus(t *testing.T) {
	const ok = "<AppServer>OK</AppServer><DbServer>OK</DbServer><AuthServer>OK</AuthServer>"
	c, tr := cliente(t, respuestas{"FEDummy": {wsfe("FEDummy", ok)}, "FEXDummy": {wsfex("FEXDummy", ok)}})
	if s := c.Status(t.Context()); !s.WSFE.OK() || s.WSFE.Err != nil || !s.WSFEX.OK() {
		t.Errorf("Status = %+v", s)
	}
	for _, r := range tr.Calls() {
		if strings.Contains(cuerpo(r), "Auth>") {
			t.Errorf("%s no lleva Auth", r.Method)
		}
	}
	c, _ = cliente(t, respuestas{"FEDummy": {arcatest.StatusReply(503, "", nil)}, "FEXDummy": {wsfex("FEXDummy", ok)}}, func(c *facturacion.Config) { c.Retries = new(0) })
	if s := c.Status(t.Context()); s.WSFE.OK() || s.WSFE.Err == nil || !s.WSFEX.OK() {
		t.Errorf("Status con un servicio caído = %+v", s)
	}
}

const tablaParam = "<ResultGet><%[1]s><Id>1</Id><Desc>uno</Desc><FchDesde>20100917</FchDesde><FchHasta>NULL</FchHasta></%[1]s>" +
	"<%[1]s><Id>02</Id><Desc>dos</Desc><FchDesde>20100917</FchDesde><FchHasta>NULL</FchHasta></%[1]s></ResultGet>"

func TestParametros(t *testing.T) {
	type tabla = func(*facturacion.Client, context.Context) ([]facturacion.Parametro, error)
	for method, c := range map[string]struct {
		item string
		f    tabla
	}{
		"FEParamGetTiposCbte":     {"CbteTipo", (*facturacion.Client).TiposComprobante},
		"FEParamGetTiposConcepto": {"ConceptoTipo", (*facturacion.Client).TiposConcepto},
		"FEParamGetTiposDoc":      {"DocTipo", (*facturacion.Client).TiposDocumento},
		"FEParamGetTiposIva":      {"IvaTipo", (*facturacion.Client).TiposIva},
		"FEParamGetTiposTributos": {"TributoTipo", (*facturacion.Client).TiposTributo},
		"FEParamGetTiposOpcional": {"OpcionalTipo", (*facturacion.Client).TiposOpcional},
	} {
		cl, tr := cliente(t, respuestas{method: {wsfe(method, fmt.Sprintf(tablaParam, c.item))}})
		got, err := c.f(cl, t.Context())
		if err != nil || len(got) != 2 || got[0].Desc != "uno" || fmt.Sprint(got[1].ID) == "" || got[0].FchDesde != "20100917" {
			t.Errorf("%s = %+v, %v", method, got, err)
		}
		// El segundo pedido sale del caché, y quien llama recibe una copia.
		got[0].Desc = "cambiado"
		if got, err = c.f(cl, t.Context()); err != nil || got[0].Desc != "uno" || len(tr.Calls()) != 1 {
			t.Errorf("%s del caché = %+v, %v (%d pedidos)", method, got, err, len(tr.Calls()))
		}
	}

	cl, tr := cliente(t, respuestas{
		"FEParamGetTiposMonedas": {wsfe("FEParamGetTiposMonedas",
			"<ResultGet><Moneda><Id>010</Id><Desc>Pesos</Desc><FchDesde>1</FchDesde><FchHasta>NULL</FchHasta></Moneda></ResultGet>")},
		"FEParamGetTiposPaises": {wsfe("FEParamGetTiposPaises", "<ResultGet><PaisTipo><Id>200</Id><Desc>ARGENTINA</Desc></PaisTipo></ResultGet>")},
		"FEParamGetActividades": {wsfe("FEParamGetActividades",
			"<ResultGet><ActividadesTipo><Id>620100</Id><Orden>1</Orden><Desc>Software</Desc></ActividadesTipo></ResultGet>")},
		"FEParamGetCondicionIvaReceptor": {wsfe("FEParamGetCondicionIvaReceptor",
			"<ResultGet><CondicionIvaReceptor><Id>1</Id><Desc>IVA Responsable Inscripto</Desc><Cmp_Clase>A/M/C</Cmp_Clase></CondicionIvaReceptor></ResultGet>")},
		"FECompTotXRequest": {wsfe("FECompTotXRequest", "<RegXReq>250</RegXReq>"), wsfe("FECompTotXRequest", "")},
	})
	if m, err := cl.Monedas(t.Context()); err != nil || len(m) != 1 || m[0].ID != "010" {
		t.Errorf("Monedas = %+v, %v", m, err)
	}
	if p, err := cl.Paises(t.Context()); err != nil || !reflect.DeepEqual(p, []facturacion.Pais{{ID: 200, Desc: "ARGENTINA"}}) {
		t.Errorf("Paises = %+v, %v", p, err)
	}
	if a, err := cl.Actividades(t.Context()); err != nil || !reflect.DeepEqual(a, []facturacion.ActividadInfo{{ID: 620100, Orden: 1, Desc: "Software"}}) {
		t.Errorf("Actividades = %+v, %v", a, err)
	}
	antes := len(tr.Calls())
	for _, clase := range []string{"A", "", "A"} {
		if ci, err := cl.CondicionesIva(t.Context(), clase); err != nil || len(ci) != 1 {
			t.Errorf("CondicionesIva(%q) = %+v, %v", clase, ci, err)
		}
	}
	calls := tr.Calls()[antes:]
	if len(calls) != 2 || !strings.Contains(cuerpo(calls[0]), "<ClaseCmp>A</ClaseCmp>") || strings.Contains(cuerpo(calls[1]), "ClaseCmp") {
		t.Errorf("CondicionesIva: %d pedidos, se esperaban 2 (uno por clase)", len(calls))
	}
	if n, err := cl.CantMaxRegistros(t.Context()); err != nil || n != 250 {
		t.Errorf("CantMaxRegistros = %d, %v", n, err)
	}
	if _, err := cl.CantMaxRegistros(t.Context()); !errors.Is(err, common.ErrResponse) {
		t.Errorf("sin RegXReq: %v", err)
	}
}

func TestPuntosVenta(t *testing.T) {
	const m = "FEParamGetPtosVenta"
	c, tr := cliente(t, respuestas{m: {
		wsfe(m, "<ResultGet><PtoVenta><Nro>3</Nro><EmisionTipo>CAE</EmisionTipo><Bloqueado>N</Bloqueado><FchBaja>NULL</FchBaja></PtoVenta></ResultGet>"),
		errores(m, "602:Sin Resultados"),
		errores(m, "602:Sin Resultados", "500:otro"),
		errores(m, "600:ValidacionDeToken"),
	}})
	if p, err := c.PuntosVenta(t.Context()); err != nil || len(p) != 1 || p[0].Nro != 3 {
		t.Errorf("PuntosVenta = %+v, %v", p, err)
	}
	if p, err := c.PuntosVenta(t.Context()); err != nil || p != nil {
		t.Errorf("sin puntos de venta = %+v, %v", p, err)
	}
	_, err := c.PuntosVenta(t.Context())
	if e := como[*facturacion.WSFEError](t, err); !e.TieneCodigo(500) || e.TieneCodigo(1) {
		t.Errorf("errores: %v", e)
	}
	_, err = c.PuntosVenta(t.Context())
	if e := como[*common.AuthError](t, err); e.FaultCode != "600" {
		t.Errorf("AuthError: %+v", e)
	}
	if n := len(tr.Calls()); n != 4 {
		t.Errorf("%d pedidos: los puntos de venta no se guardan", n)
	}
}

func TestCotizacion(t *testing.T) {
	const m = "FEParamGetCotizacion"
	c, tr := cliente(t, respuestas{m: {
		wsfe(m, "<ResultGet><MonId>DOL</MonId><MonCotiz>1432.5</MonCotiz><FchCotiz>20261211</FchCotiz></ResultGet>"),
		wsfe(m, "<ResultGet><MonCotiz>1</MonCotiz></ResultGet>"),
		wsfe(m, ""),
	}})
	q, err := c.Cotizacion(t.Context(), "DOL", fecha("2026-12-11"))
	if err != nil || *q != (facturacion.Cotizacion{MonID: "DOL", MonCotiz: 1432.5, FchCotiz: "20261211"}) {
		t.Errorf("Cotizacion = %+v, %v", q, err)
	}
	if !strings.Contains(cuerpo(tr.Calls()[0]), "<MonId>DOL</MonId><FchCotiz>20261211</FchCotiz>") {
		t.Errorf("pedido: %s", cuerpo(tr.Calls()[0]))
	}
	if q, err = c.Cotizacion(t.Context(), "060", common.Fecha{}); err != nil || q.MonID != "060" {
		t.Errorf("sin MonId en la respuesta = %+v, %v", q, err)
	}
	if strings.Contains(cuerpo(tr.Calls()[1]), "FchCotiz") {
		t.Error("sin fecha no se envía FchCotiz")
	}
	if _, err = c.Cotizacion(t.Context(), "DOL", common.Fecha{}); !errors.Is(err, common.ErrResponse) {
		t.Errorf("sin ResultGet: %v", err)
	}
	if _, err = c.Cotizacion(t.Context(), "", common.Fecha{}); !errors.Is(err, common.ErrValidation) || len(tr.Calls()) != 3 {
		t.Errorf("sin moneda: %v", err)
	}
}

func TestCacheDeParametros(t *testing.T) {
	const m = "FEParamGetTiposIva"
	ok := wsfe(m, fmt.Sprintf(tablaParam, "IvaTipo"))
	// lenta tarda un segundo y respeta el contexto del pedido.
	lenta := func(r *arcatest.Request) (*http.Response, error) {
		select {
		case <-time.After(time.Second):
			return ok(r)
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	}
	pedir := func(ctx context.Context, c *facturacion.Client) <-chan error {
		ch := make(chan error, 1)
		go func() {
			_, err := c.TiposIva(ctx)
			ch <- err
		}()
		synctest.Wait()
		return ch
	}

	t.Run("comparte el pedido y vence", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, tr := cliente(t, respuestas{m: {lenta}})
			ctx, cancel := context.WithCancel(t.Context())
			a, b := pedir(ctx, c), pedir(t.Context(), c)
			cancel()
			// Que cancele quien inició el pedido no afecta al otro.
			if err := <-a; !como[*common.SoapError](t, err).Aborted || !errors.Is(err, context.Canceled) {
				t.Errorf("cancelado: %v", err)
			}
			if err := <-b; err != nil || len(tr.Calls()) != 1 {
				t.Errorf("compartido: %v (%d pedidos)", err, len(tr.Calls()))
			}
			if _, err := c.TiposIva(ctx); !errors.Is(err, context.Canceled) {
				t.Errorf("con el contexto ya cancelado: %v", err)
			}
			time.Sleep(23 * time.Hour)
			if err := <-pedir(t.Context(), c); err != nil || len(tr.Calls()) != 1 {
				t.Errorf("antes de vencer: %v (%d pedidos)", err, len(tr.Calls()))
			}
			time.Sleep(time.Hour)
			if err := <-pedir(t.Context(), c); err != nil || len(tr.Calls()) != 2 {
				t.Errorf("vencido: %v (%d pedidos)", err, len(tr.Calls()))
			}
			c.ClearParamCache()
			if err := <-pedir(t.Context(), c); err != nil || len(tr.Calls()) != 3 {
				t.Errorf("después de ClearParamCache: %v (%d pedidos)", err, len(tr.Calls()))
			}
		})
	})
	t.Run("no guarda errores", func(t *testing.T) {
		c, tr := cliente(t, respuestas{m: {errores(m, "602:Sin Resultados"), ok}})
		if _, err := c.TiposIva(t.Context()); !errors.Is(err, facturacion.ErrWSFE) {
			t.Errorf("primer pedido: %v", err)
		}
		if _, err := c.TiposIva(t.Context()); err != nil || len(tr.Calls()) != 2 {
			t.Errorf("segundo pedido: %v", err)
		}
	})
	t.Run("desactivado", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, tr := cliente(t, respuestas{m: {ok, ok, lenta}}, func(c *facturacion.Config) { c.ParamCacheTTL = -1 })
			for range 2 {
				if _, err := c.TiposIva(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			if len(tr.Calls()) != 2 {
				t.Errorf("%d pedidos, se esperaban 2", len(tr.Calls()))
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
			defer cancel()
			if _, err := c.TiposIva(ctx); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("el contexto corta su propio pedido: %v", err)
			}
		})
	})
}
