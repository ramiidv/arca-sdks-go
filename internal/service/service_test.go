package service_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/service"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const ns = "http://example.afip.gob.ar/ws/"

var endpoints = common.ServiceEndpoints{Production: "https://prod.example/ws", Testing: "https://homo.example/ws"}

func TestEndpoint(t *testing.T) {
	for _, c := range []struct {
		production bool
		override   string
		want       string
	}{
		{false, "", endpoints.Testing},
		{true, "", endpoints.Production},
		{true, "https://proxy.test/ws", "https://proxy.test/ws"},
	} {
		cl, err := service.New(arca.Config{Production: c.production}, endpoints, c.override, "endpoint", ns)
		if err != nil || cl.Endpoint != c.want {
			t.Errorf("%+v: %v, %v", c, cl, err)
		}
	}
	_, err := service.New(arca.Config{}, endpoints, "http://proxy.test/ws", "demoEndpoint", ns)
	var ve *common.ValidationError
	if !errors.As(err, &ve) || ve.Field != "demoEndpoint" {
		t.Errorf("http fuera de loopback: %v", err)
	}
}

func TestCall(t *testing.T) {
	var eventos []string
	sinReintentos := 0
	tr := arcatest.NewTransport(
		arcatest.XMLReply(arcatest.Response("consultarResponse", "<return><ok>1</ok></return>", ns)),
		arcatest.StatusReply(503, "", nil),
	)
	cl, err := service.New(arca.Config{
		HTTPClient: tr.Client(), Retries: &sinReintentos,
		Hooks: func(e common.Event) { eventos = append(eventos, e.Type()) },
	}, endpoints, "", "", ns)
	if err != nil {
		t.Fatal(err)
	}
	params := []*xmlutil.Element{xmlutil.NewElement("token", "TOKEN")}
	opts := soap.ArcaOptions{SOAPActionFromMethod: true}
	res, err := cl.Call(t.Context(), "consultar", params, opts)
	if err != nil || res.First("ok") == nil {
		t.Fatalf("%v, %v", res, err)
	}
	c := tr.Calls()[0]
	p, err := arcatest.RequestParams(c.Body)
	if c.URL != endpoints.Testing || c.Method != "consultar" || err != nil || p["token"] != "TOKEN" ||
		!strings.Contains(c.SOAPAction, ns+"consultar") {
		t.Errorf("pedido %+v, params %v, %v", c, p, err)
	}
	if !strings.Contains(strings.Join(eventos, " "), "request:end") {
		t.Errorf("eventos %v", eventos)
	}
	// Retries: 0 de la configuración.
	if _, err := cl.Call(t.Context(), "consultar", params, opts); !errors.Is(err, common.ErrSoap) || len(tr.Calls()) != 2 {
		t.Errorf("%v con %d pedidos", err, len(tr.Calls()))
	}
}

// Las opciones de transporte salen de la configuración y las de la llamada, de
// quien llama: si se agrega una a soap.Options y no se pasa, este test falla.
func TestOptions(t *testing.T) {
	retries, delay := 3, time.Second
	cl, err := service.New(arca.Config{
		Timeout: 1, Retries: &retries, RetryDelay: &delay, MaxResponseBytes: 2, HTTPClient: &http.Client{}, Hooks: func(common.Event) {},
	}, endpoints, "", "", ns)
	if err != nil {
		t.Fatal(err)
	}
	o := reflect.ValueOf(cl.Options(soap.Options{SOAPAction: "a", MethodName: "m", Kind: soap.Emision, TextOnly: true}))
	for i := range o.NumField() {
		if o.Field(i).IsZero() {
			t.Errorf("no llega %s", o.Type().Field(i).Name)
		}
	}
}

func TestParseServerStatus(t *testing.T) {
	parse := func(xml string) (arca.ServerStatus, error) {
		doc, err := xmlutil.Parse("<r>"+xml+"</r>", xmlutil.ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return service.ParseServerStatus(doc.First("r"), "FEDummy")
	}
	want := arca.ServerStatus{AppServer: "OK", DBServer: "NO", AuthServer: "OK"}
	for _, xml := range []string{
		"<appserver>OK</appserver><dbserver>NO</dbserver><authserver>OK</authserver>",
		"<AuthServer>OK</AuthServer><AppServer>OK</AppServer><DbServer>NO</DbServer>",
	} {
		if s, err := parse(xml); err != nil || s != want {
			t.Errorf("%s: %+v, %v", xml, s, err)
		}
	}
	for xml, falta := range map[string]string{
		"<appserver>OK</appserver><dbserver>OK</dbserver>":                                  "authserver",
		"<appserver>OK</appserver><dbserver><x>1</x></dbserver><authserver>OK</authserver>": "dbserver",
		"<appserver/><dbserver>OK</dbserver><authserver>OK</authserver>":                    "appserver",
		"": "appserver",
	} {
		_, err := parse(xml)
		if !errors.Is(err, common.ErrResponse) || err.Error() != "Respuesta inválida de FEDummy: falta "+falta {
			t.Errorf("%s: %v", xml, err)
		}
	}
}

func TestStatusOf(t *testing.T) {
	ok := arca.ServerStatus{AppServer: "OK", DBServer: "ok", AuthServer: "OK"}
	caido := arca.ServerStatus{AppServer: "OK", DBServer: "DOWN", AuthServer: "OK"}
	errRed := errors.New("sin red")
	// b no responde hasta que termina c: las consultas van en paralelo.
	listo := make(chan struct{})
	r := service.StatusOf(t.Context(),
		service.Check{Name: "a", Dummy: func(context.Context) (arca.ServerStatus, error) { return ok, nil }},
		service.Check{Name: "b", Dummy: func(context.Context) (arca.ServerStatus, error) { <-listo; return caido, nil }},
		service.Check{Name: "c", Dummy: func(context.Context) (arca.ServerStatus, error) {
			close(listo)
			return arca.ServerStatus{}, errRed
		}},
	)
	if len(r) != 3 || !r[0].OK() || r[0].Server != ok {
		t.Fatalf("a: %+v", r)
	}
	if r[1].OK() || r[1].Server != caido || !errors.Is(r[1].Err, common.ErrResponse) ||
		r[1].Err.Error() != "b: servidores no disponibles (appserver=OK, dbserver=DOWN, authserver=OK)" {
		t.Errorf("b: %+v", r[1])
	}
	if r[2].OK() || !errors.Is(r[2].Err, errRed) || r[2].Server != (arca.ServerStatus{}) {
		t.Errorf("c: %+v", r[2])
	}
}
