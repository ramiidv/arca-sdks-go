package mtxca_test

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/mtxca"
)

const (
	cuitEmisor = "20123456786"
	ns         = "http://impl.service.wsmtxca.afip.gov.ar/service/"
	cae        = "76443051234567"
	caea       = "36434058476543"
	evento     = "<evento><codigo>2</codigo><descripcion>Aviso</descripcion></evento>"
	opUltimo   = "consultarUltimoComprobanteAutorizado"
)

func fecha(s string) common.Fecha {
	f, err := common.ParseFecha(s)
	if err != nil {
		panic(err)
	}
	return f
}

// respuestas son las de cada operación, en orden.
type respuestas map[string][]arcatest.Reply

func resp(method, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Response(method+"Response", inner, ns))
}

// codigos arma una lista de ARCA; cada elemento es "código:descripción".
func codigos(lista string, items ...string) string {
	var b strings.Builder
	for _, i := range items {
		cod, desc, _ := strings.Cut(i, ":")
		fmt.Fprintf(&b, "<codigoDescripcion><codigo>%s</codigo><descripcion>%s</descripcion></codigoDescripcion>", cod, desc)
	}
	return "<" + lista + ">" + b.String() + "</" + lista + ">"
}

func errores(items ...string) string { return codigos("arrayErrores", items...) }

func ultimo(n int) arcatest.Reply {
	return resp(opUltimo, fmt.Sprintf("<numeroComprobante>%d</numeroComprobante>", n))
}

func cliente(t *testing.T, r respuestas, ajustes ...func(*mtxca.Config)) (*mtxca.Client, *arcatest.Transport) {
	t.Helper()
	m := map[string][]arcatest.Reply{}
	for op, l := range r {
		m[op+"Request"] = l
	}
	return conTransporte(t, arcatest.NewTransportByMethod(m), ajustes...)
}

func conTransporte(t *testing.T, tr *arcatest.Transport, ajustes ...func(*mtxca.Config)) (*mtxca.Client, *arcatest.Transport) {
	t.Helper()
	cert, key := arcatest.TestCert()
	cfg := mtxca.Config{Config: arca.Config{
		CUIT: cuitEmisor, Cert: cert, Key: key, HTTPClient: tr.Client(), TicketStorage: arcatest.FakeTicketStorage{},
	}}
	for _, f := range ajustes {
		f(&cfg)
	}
	c, err := mtxca.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

func sinReintentos(c *mtxca.Config) { c.Retries = new(0) }

var entreEtiquetas = regexp.MustCompile(`>\s+<`)

// cuerpo devuelve el XML de un pedido sin los espacios entre etiquetas.
func cuerpo(r *arcatest.Request) string { return entreEtiquetas.ReplaceAllString(r.Body, "><") }

func metodos(tr *arcatest.Transport) string {
	var out []string
	for _, r := range tr.Calls() {
		out = append(out, strings.TrimSuffix(r.Method, "Request"))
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

func esperar(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("error = %T %v, se esperaba %v", err, err, want)
	}
}

func TestNew(t *testing.T) {
	cert, key := arcatest.TestCert()
	base := arca.Config{CUIT: cuitEmisor, Cert: cert, Key: key}
	for field, cfg := range map[string]mtxca.Config{
		"cuit":                               {Config: arca.Config{CUIT: "20123456780", Cert: cert, Key: key}},
		"wsmtxcaEndpoint":                    {Config: base, WSMTXCAEndpoint: "http://example.com"},
		"montoIdentificacionConsumidorFinal": {Config: base, MontoIdentificacionConsumidorFinal: -1},
	} {
		_, err := mtxca.New(cfg)
		if e := como[*common.ValidationError](t, err); e.Field != field {
			t.Errorf("campo %q, se esperaba %q (%v)", e.Field, field, err)
		}
	}
	if _, err := mtxca.New(mtxca.Config{Config: base, MontoIdentificacionConsumidorFinal: math.NaN()}); err == nil {
		t.Error("NaN tiene que ser inválido")
	}
}

func TestEndpoints(t *testing.T) {
	for want, ajuste := range map[string]func(*mtxca.Config){
		"https://fwshomo.afip.gov.ar/wsmtxca/services/MTXCAService":       func(*mtxca.Config) {},
		"https://serviciosjava.afip.gob.ar/wsmtxca/services/MTXCAService": func(c *mtxca.Config) { c.Production = true },
		"https://proxy.example.com/mtxca":                                 func(c *mtxca.Config) { c.WSMTXCAEndpoint = "https://proxy.example.com/mtxca" },
	} {
		c, tr := cliente(t, respuestas{opUltimo: {ultimo(1)}}, ajuste)
		if _, err := c.UltimoComprobante(t.Context(), 4000, mtxca.FacturaA); err != nil {
			t.Fatal(err)
		}
		if r := tr.Calls()[0]; r.URL != want || r.SOAPAction != ns+opUltimo {
			t.Errorf("pedido a %s (%s), se esperaba %s", r.URL, r.SOAPAction, want)
		}
	}
}

func TestStatus(t *testing.T) {
	const ok = "<appserver>OK</appserver><dbserver>OK</dbserver><authserver>OK</authserver>"
	c, tr := conTransporte(t, arcatest.NewTransport(resp("dummy", ok), resp("dummy", "<appserver>OK</appserver>")),
		sinReintentos)
	if s := c.Status(t.Context()); !s.OK() || s.Server.DBServer != "OK" {
		t.Errorf("Status = %+v", s)
	}
	r := tr.Calls()[0]
	if r.SOAPAction != ns+"dummy" || !strings.Contains(cuerpo(r), "Body></") || strings.Contains(r.Body, "authRequest") {
		t.Errorf("pedido %s %s", r.SOAPAction, r.Body)
	}
	if s := c.Status(t.Context()); s.OK() || s.Err == nil {
		t.Errorf("respuesta incompleta: %+v", s)
	}
	c, _ = conTransporte(t, arcatest.NewTransport(arcatest.StatusReply(503, "", nil)), sinReintentos)
	if s := c.Status(t.Context()); s.Err == nil {
		t.Errorf("con HTTP 503: %+v", s)
	}
}

func TestUltimoComprobante(t *testing.T) {
	c, tr := cliente(t, respuestas{opUltimo: {
		arcatest.StatusReply(http.StatusServiceUnavailable, "x", nil), ultimo(41),
		resp(opUltimo, errores("1502:Sin comprobantes")),
		resp(opUltimo, errores("1501:Punto de venta no habilitado")),
		resp(opUltimo, errores("1502:Sin comprobantes", "1501:Punto de venta no habilitado")),
		resp(opUltimo, ""), resp(opUltimo, ""), resp(opUltimo, ""), resp(opUltimo, ""),
	}}, func(c *mtxca.Config) { c.RetryDelay = new(time.Duration(0)) })
	for i, want := range []int64{41, 0} {
		if n, err := c.UltimoComprobante(t.Context(), 4000, mtxca.FacturaA); err != nil || n != want {
			t.Errorf("%d: %d, %v; se esperaba %d", i, n, err, want)
		}
	}
	want := `Request xmlns:ser="` + ns + `"><authRequest><token>TOKEN</token><sign>SIGN</sign><cuitRepresentada>20123456786</cuitRepresentada></authRequest>` +
		"<consultaUltimoComprobanteAutorizadoRequest><codigoTipoComprobante>1</codigoTipoComprobante><numeroPuntoVenta>4000</numeroPuntoVenta>" +
		"</consultaUltimoComprobanteAutorizadoRequest></"
	if got := cuerpo(tr.Calls()[0]); !strings.Contains(got, want) {
		t.Errorf("pedido\n%s\nse esperaba\n%s", got, want)
	}
	for _, want := range []int{1501, 1502} {
		_, err := c.UltimoComprobante(t.Context(), 4000, mtxca.FacturaA)
		if e := como[*common.ServiceError](t, err); e.Errors[0].Code != want {
			t.Errorf("errores %v, se esperaba %d", e.Errors, want)
		}
	}
	_, err := c.UltimoComprobante(t.Context(), 4000, mtxca.FacturaA)
	esperar(t, err, common.ErrResponse)
	n := len(tr.Calls())
	_, err = c.UltimoComprobante(t.Context(), 0, 0)
	if got := campos(err); got != "codigoTipoComprobante numeroPuntoVenta" || len(tr.Calls()) != n {
		t.Errorf("campos %q con %d pedidos", got, len(tr.Calls())-n)
	}
}

// campos son los de un error de validación.
func campos(err error) string {
	var out []string
	if e, ok := errors.AsType[*common.ValidationError](err); ok {
		for _, d := range e.Details {
			out = append(out, d.Field)
		}
	}
	return strings.Join(out, " ")
}

// Los textos que parecen números conservan los ceros y los decimales.
func TestConsultarComprobante(t *testing.T) {
	const op = "consultarComprobante"
	cabecera := "<codigoTipoComprobante>1</codigoTipoComprobante><numeroPuntoVenta>4000</numeroPuntoVenta><numeroComprobante>12345678</numeroComprobante>"
	totales := "<importeSubtotal>100.00</importeSubtotal><importeTotal>121.00</importeTotal><codigoMoneda>PES</codigoMoneda>"
	item := "<item><codigoMtx>0012</codigoMtx><codigo>1.50</codigo><descripcion>10.0</descripcion><codigoUnidadMedida>7</codigoUnidadMedida>" +
		"<precioUnitario>0.00</precioUnitario><codigoCondicionIVA>5</codigoCondicionIVA><importeIVA>21.00</importeIVA><importeItem>121.00</importeItem></item>"
	c, tr := cliente(t, respuestas{op: {
		resp(op, "<comprobante>"+cabecera+"<fechaEmision>2026-11-01-03:00</fechaEmision><codigoTipoAutorizacion>E</codigoTipoAutorizacion><codigoAutorizacion>"+cae+"</codigoAutorizacion>"+
			"<fechaVencimiento>2026-11-11</fechaVencimiento><codigoTipoDocumento>96</codigoTipoDocumento><numeroDocumento>00012345</numeroDocumento>"+
			"<condicionIVAReceptor>1</condicionIVAReceptor><importeGravado>100.00</importeGravado>"+totales+"<cotizacionMoneda>1</cotizacionMoneda>"+
			"<observaciones>1.50</observaciones><codigoConcepto>1</codigoConcepto><arrayItems>"+item+item+"</arrayItems>"+
			"<arraySubtotalesIVA><subtotalIVA><codigo>5</codigo><importe>42.00</importe></subtotalIVA></arraySubtotalesIVA>"+
			"<arrayDatosAdicionales><datoAdicional><t>2</t><c1>0012</c1><c2>2.10</c2></datoAdicional></arrayDatosAdicionales>"+
			"<arrayCompradores><comprador><codigoTipoDocumento>96</codigoTipoDocumento><numeroDocumento>00012345</numeroDocumento><porcentaje>100.00</porcentaje></comprador></arrayCompradores>"+
			"<arrayActividades><actividad><codigo>620100</codigo></actividad></arrayActividades></comprobante>"+
			codigos("arrayObservaciones", "504:GTIN")+evento),
		resp(op, errores("1602:No existe el comprobante")),
		resp(op, "<comprobante>"+cabecera+totales+"<codigoConcepto>1</codigoConcepto></comprobante>"),
	}}, sinReintentos)
	got, err := c.ConsultarComprobante(t.Context(), 4000, mtxca.FacturaA, 12345678)
	if err != nil {
		t.Fatal(err)
	}
	i := mtxca.Item{
		CodigoMtx: "0012", Codigo: "1.50", Descripcion: "10.0", CodigoUnidadMedida: 7, PrecioUnitario: new(0.0),
		CodigoCondicionIVA: mtxca.IVA21, ImporteIVA: new(21.0), ImporteItem: 121,
	}
	want := &mtxca.ComprobanteAutorizado{
		Comprobante: mtxca.Comprobante{
			CodigoTipoComprobante: 1, NumeroPuntoVenta: 4000, NumeroComprobante: 12345678, FechaEmision: fecha("20261101"),
			CodigoTipoAutorizacion: "E", CodigoAutorizacion: cae, FechaVencimiento: fecha("20261111"),
			CodigoTipoDocumento: common.DocTipoDNI, NumeroDocumento: "00012345", CondicionIVAReceptor: 1,
			ImporteGravado: 100, ImporteSubtotal: 100, ImporteTotal: 121, CodigoMoneda: "PES", CotizacionMoneda: 1,
			Observaciones: "1.50", CodigoConcepto: 1, Items: []mtxca.Item{i, i}, SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: 5, Importe: 42}},
			DatosAdicionales: []mtxca.DatoAdicional{{T: 2, C1: "0012", C2: "2.10"}},
			Compradores:      []mtxca.Comprador{{CodigoTipoDocumento: common.DocTipoDNI, NumeroDocumento: "00012345", Porcentaje: 100}},
			Actividades:      []mtxca.Actividad{{Codigo: 620100}},
		},
		Observaciones: []mtxca.CodigoDescripcion{{Codigo: 504, Descripcion: "GTIN"}},
		Evento:        &mtxca.CodigoDescripcion{Codigo: 2, Descripcion: "Aviso"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("comprobante %+v\nse esperaba %+v", got, want)
	}
	if r := cuerpo(tr.Calls()[0]); !strings.Contains(r, "<consultaComprobanteRequest>"+cabecera+"</consultaComprobanteRequest>") {
		t.Errorf("pedido %s", r)
	}
	_, err = c.ConsultarComprobante(t.Context(), 4000, mtxca.FacturaA, 99)
	esperar(t, err, common.ErrService)
	_, err = c.ConsultarComprobante(t.Context(), 4000, mtxca.FacturaA, 1) // sin arrayItems, que es obligatorio
	esperar(t, err, common.ErrResponse)
}

func TestTablas(t *testing.T) {
	uno := []mtxca.CodigoDescripcion{{Codigo: 1, Descripcion: "Uno"}}
	const pv = "<arrayPuntosVenta><puntoVenta><numeroPuntoVenta>4000</numeroPuntoVenta><bloqueado>N</bloqueado></puntoVenta>" +
		"<puntoVenta><numeroPuntoVenta>4001</numeroPuntoVenta><bloqueado>S</bloqueado><fechaBaja>2026-01-31</fechaBaja></puntoVenta></arrayPuntosVenta>"
	pvs := []mtxca.PuntoVenta{{NumeroPuntoVenta: 4000, Bloqueado: "N"}, {NumeroPuntoVenta: 4001, Bloqueado: "S", FechaBaja: fecha("20260131")}}
	type casos map[string]struct {
		inner    string
		consulta func(*mtxca.Client) (any, error)
		want     any
	}
	codDesc := func(f func(*mtxca.Client) ([]mtxca.CodigoDescripcion, error)) func(*mtxca.Client) (any, error) {
		return func(c *mtxca.Client) (any, error) { return f(c) }
	}
	ctx := t.Context()
	for op, x := range (casos{
		"consultarTiposComprobante": {codigos("arrayTiposComprobante", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.TiposComprobante(ctx) }), uno},
		"consultarTiposDocumento":   {codigos("arrayTiposDocumento", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.TiposDocumento(ctx) }), uno},
		"consultarAlicuotasIVA":     {codigos("arrayAlicuotasIVA", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.AlicuotasIVA(ctx) }), uno},
		"consultarCondicionesIVA":   {codigos("arrayCondicionesIVA", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.CondicionesIVA(ctx) }), uno},
		"consultarCondicionesIVAReceptor": {codigos("arrayCondicionesIVAReceptor", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) {
			return c.CondicionesIVAReceptor(ctx, mtxca.FacturaB)
		}), uno},
		"consultarUnidadesMedida":        {codigos("arrayUnidadesMedida", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.UnidadesMedida(ctx) }), uno},
		"consultarTiposTributo":          {codigos("arrayTiposTributo", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.TiposTributo(ctx) }), uno},
		"consultarTiposDatosAdicionales": {codigos("arrayTiposDatosAdicionales", "1:Uno"), codDesc(func(c *mtxca.Client) ([]mtxca.CodigoDescripcion, error) { return c.TiposDatosAdicionales(ctx) }), uno},
		"consultarMonedas": {codigos("arrayMonedas", "DOL:Dólar", "060:Euro"), func(c *mtxca.Client) (any, error) { return c.Monedas(ctx) },
			[]mtxca.Moneda{{Codigo: "DOL", Descripcion: "Dólar"}, {Codigo: "060", Descripcion: "Euro"}}},
		"consultarActividadesVigentes": {"<arrayActividades><actividad><codigo>620100</codigo><orden>1</orden><descripcion>Servicios</descripcion></actividad></arrayActividades>",
			func(c *mtxca.Client) (any, error) { return c.Actividades(ctx) }, []mtxca.ActividadVigente{{Codigo: 620100, Orden: 1, Descripcion: "Servicios"}}},
		"consultarPuntosVenta":             {pv, func(c *mtxca.Client) (any, error) { return c.PuntosVenta(ctx) }, pvs},
		"consultarPuntosVentaCAE":          {pv, func(c *mtxca.Client) (any, error) { return c.PuntosVentaCAE(ctx) }, pvs},
		"consultarPuntosVentaCAEA":         {pv, func(c *mtxca.Client) (any, error) { return c.PuntosVentaCAEA(ctx) }, pvs},
		"consultarPtosVtaCAEANoInformados": {pv, func(c *mtxca.Client) (any, error) { return c.PuntosVentaCAEANoInformados(ctx, caea) }, pvs},
	}) {
		t.Run(op, func(t *testing.T) {
			c, tr := cliente(t, respuestas{op: {resp(op, x.inner), resp(op, errores("600:Token inválido"))}})
			got, err := x.consulta(c)
			if err != nil || !reflect.DeepEqual(got, x.want) {
				t.Errorf("%+v, %v; se esperaba %+v", got, err, x.want)
			}
			r := tr.Calls()[0]
			if r.SOAPAction != ns+op || !strings.Contains(r.Body, "<cuitRepresentada>20123456786</cuitRepresentada>") {
				t.Errorf("pedido %s %s", r.SOAPAction, r.Body)
			}
			_, err = x.consulta(c)
			if e := como[*common.ServiceError](t, err); e.Errors[0].Code != 600 {
				t.Errorf("errores %v", e.Errors)
			}
		})
	}
	c, tr := cliente(t, respuestas{
		"consultarCondicionesIVAReceptor":  {resp("consultarCondicionesIVAReceptor", codigos("arrayCondicionesIVAReceptor"))},
		"consultarTiposDocumento":          {resp("consultarTiposDocumento", "")},
		"consultarPtosVtaCAEANoInformados": {resp("consultarPtosVtaCAEANoInformados", "<arrayPuntosVenta/>")},
	}, sinReintentos)
	if l, err := c.CondicionesIVAReceptor(ctx, mtxca.FacturaB); err != nil || len(l) != 0 {
		t.Errorf("lista vacía: %v, %v", l, err)
	}
	if r := cuerpo(tr.Calls()[0]); !strings.Contains(r, "<consultaCondicionesIVAReceptorRequest><codigoTipoComprobante>6</codigoTipoComprobante></consulta") {
		t.Errorf("pedido %s", r)
	}
	_, err := c.TiposDocumento(ctx) // falta la lista, que es obligatoria
	esperar(t, err, common.ErrResponse)
	if l, err := c.PuntosVentaCAEANoInformados(ctx, caea); err != nil || len(l) != 0 {
		t.Errorf("lista vacía: %v, %v", l, err)
	}
}

func TestCotizacion(t *testing.T) {
	const op = "consultarCotizacionMoneda"
	c, tr := cliente(t, respuestas{op: {
		resp(op, "<cotizacionMoneda>1043.250000</cotizacionMoneda>"+evento), resp(op, ""), resp(op, errores("1600:Moneda inexistente")),
	}})
	got, err := c.Cotizacion(t.Context(), "DOL", fecha("20261030"))
	want := &mtxca.Cotizacion{CodigoMoneda: "DOL", Fecha: fecha("20261030"), Valor: 1043.25, Evento: &mtxca.CodigoDescripcion{Codigo: 2, Descripcion: "Aviso"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, %v", got, err)
	}
	if r := cuerpo(tr.Calls()[0]); !strings.Contains(r, "</authRequest><codigoMoneda>DOL</codigoMoneda><fechaCotizacion>2026-10-30</fechaCotizacion></") {
		t.Errorf("pedido %s", r)
	}
	if got, err = c.Cotizacion(t.Context(), "DOL", common.Fecha{}); err != nil || got.Valor != 0 || got.Fecha.IsZero() {
		t.Errorf("sin cotización: %+v, %v", got, err)
	}
	_, err = c.Cotizacion(t.Context(), "XXX", fecha("20261030"))
	esperar(t, err, common.ErrService)
}

func TestOnEvento(t *testing.T) {
	var got []string
	c, _ := cliente(t, respuestas{
		opUltimo:                  {resp(opUltimo, "<numeroComprobante>7</numeroComprobante>"+evento)},
		"consultarTiposDocumento": {resp("consultarTiposDocumento", "<arrayTiposDocumento/>"+evento)},
		"consultarPuntosVenta":    {resp("consultarPuntosVenta", "<arrayPuntosVenta/>"), resp("consultarPuntosVenta", "<arrayPuntosVenta/><evento><codigo>x</codigo></evento>")},
		mtxca.OperacionCAE:        {resp(mtxca.OperacionCAE, "<resultado>R</resultado>"+evento)},
	}, func(c *mtxca.Config) {
		c.OnEvento = func(e mtxca.CodigoDescripcion, metodo string) {
			got = append(got, fmt.Sprintf("%s %d %s", metodo, e.Codigo, e.Descripcion))
			panic("se ignora")
		}
	})
	if n, err := c.UltimoComprobante(t.Context(), 4000, mtxca.FacturaA); n != 7 || err != nil {
		t.Errorf("%d, %v", n, err)
	}
	_, err1 := c.TiposDocumento(t.Context())
	_, err2 := c.PuntosVenta(t.Context())
	_, err3 := c.PuntosVenta(t.Context())
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Error(err)
	}
	_, err := c.Autorizar(t.Context(), facturaA())
	esperar(t, err, common.ErrRechazo)
	if want := []string{opUltimo + " 2 Aviso", "consultarTiposDocumento 2 Aviso", mtxca.OperacionCAE + " 2 Aviso"}; !slices.Equal(got, want) {
		t.Errorf("eventos %q, se esperaba %q", got, want)
	}
}

func TestURLQR(t *testing.T) {
	c, _ := cliente(t, nil)
	base := func() *mtxca.ComprobanteAutorizado {
		return &mtxca.ComprobanteAutorizado{Comprobante: mtxca.Comprobante{
			CodigoTipoComprobante: 1, NumeroPuntoVenta: 4000, NumeroComprobante: 25, FechaEmision: fecha("20261102"),
			CodigoTipoAutorizacion: "E", CodigoAutorizacion: cae, CodigoTipoDocumento: common.DocTipoCUIT, NumeroDocumento: "30-00000000-7",
			ImporteTotal: 122, CodigoMoneda: "PES",
		}}
	}
	for nombre, x := range map[string]struct {
		cambio func(*mtxca.ComprobanteAutorizado)
		want   common.QRInput
	}{
		"CAE en pesos": {func(*mtxca.ComprobanteAutorizado) {}, common.QRInput{Moneda: "PES", Ctz: 1, TipoDocRec: new(80), NroDocRec: "30000000007", TipoCodAut: "E", CodAut: cae}},
		"CAEA en dólares sin receptor": {func(a *mtxca.ComprobanteAutorizado) {
			a.CodigoTipoAutorizacion, a.CodigoAutorizacion, a.CodigoMoneda, a.CotizacionMoneda = "A", caea, "DOL", 1050.5
			a.CodigoTipoDocumento, a.NumeroDocumento = 0, ""
		}, common.QRInput{Moneda: "DOL", Ctz: 1050.5, TipoCodAut: "A", CodAut: caea}},
	} {
		a := base()
		x.cambio(a)
		in := x.want
		in.Fecha, in.CUIT, in.PtoVta, in.TipoCmp, in.NroCmp, in.Importe = fecha("20261102"), cuitEmisor, 4000, 1, 25, 122
		for _, opts := range []*common.QROptions{nil, {BaseURL: "https://qr.example.com/"}} {
			want, err := common.GenerarURLQR(in, opts)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := c.URLQR(a, opts); err != nil || got != want {
				t.Errorf("%s: %s, %v; se esperaba %s", nombre, got, err, want)
			}
		}
	}
	for campo, cambio := range map[string]func(*mtxca.ComprobanteAutorizado){
		"codigoTipoAutorizacion": func(a *mtxca.ComprobanteAutorizado) { a.CodigoTipoAutorizacion = "" },
		"fechaEmision":           func(a *mtxca.ComprobanteAutorizado) { a.FechaEmision = common.Fecha{} },
		"cotizacionMoneda":       func(a *mtxca.ComprobanteAutorizado) { a.CodigoMoneda = "DOL" },
	} {
		a := base()
		cambio(a)
		_, err := c.URLQR(a, nil)
		if e := como[*common.ValidationError](t, err); e.Field != campo || len(e.Details) != 1 {
			t.Errorf("campo %q, se esperaba %q", e.Field, campo)
		}
	}
}

func TestTransparenciaFiscal(t *testing.T) {
	c := mtxca.Comprobante{
		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: 5, Importe: 21.1}, {Codigo: 4, Importe: 0.2}},
		OtrosTributos: []mtxca.OtroTributo{{Codigo: 4, Importe: 3.3}, {Codigo: 1, Importe: 1}, {Codigo: 7, Importe: 50}},
	}
	for _, x := range []struct {
		codigos []int
		otros   float64
	}{{nil, 4.3}, {[]int{7}, 50}, {[]int{}, 0}} {
		want := common.TransparenciaFiscal{IVAContenido: 21.3, OtrosImpuestosNacionalesIndirectos: x.otros}
		if got := c.TransparenciaFiscal(x.codigos); got != want {
			t.Errorf("%v: %+v, se esperaba %+v", x.codigos, got, want)
		}
	}
}

func TestAlicuota(t *testing.T) {
	if a, ok := mtxca.IVA21.Alicuota(); a != 0.21 || !ok {
		t.Errorf("IVA21 = %v, %v", a, ok)
	}
	if _, ok := mtxca.CondicionIVA(7).Alicuota(); ok {
		t.Error("7 no es una condición conocida")
	}
}
