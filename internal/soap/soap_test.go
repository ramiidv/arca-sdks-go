package soap

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const testDelay = time.Millisecond

var okEnvelope = soapEnvelope(`<ns2:dummyResponse xmlns:ns2="http://x/"><return><appserver>OK</appserver></return></ns2:dummyResponse>`)

func connReset() error { return &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET} }

func TestConsultaReintentaErroresDeRed(t *testing.T) {
	client, ft := mock(t, failWith(connReset()), ok(okEnvelope))
	if _, err := doCall(t, client, Options{Retries: intp(1)}); err != nil {
		t.Fatal(err)
	}
	if ft.count() != 2 {
		t.Errorf("requests = %d, quiero 2", ft.count())
	}
}

func TestConsultaReintenta503SinFault(t *testing.T) {
	client, ft := mock(t, xmlResponse("Service Unavailable", 503), ok(okEnvelope))
	if _, err := doCall(t, client, Options{Retries: intp(1)}); err != nil {
		t.Fatal(err)
	}
	if ft.count() != 2 {
		t.Errorf("requests = %d, quiero 2", ft.count())
	}
}

func TestFaultNoSeReintentaYTraeSusDatos(t *testing.T) {
	for _, status := range []int{500, 200} {
		client, ft := mock(t, xmlResponse(soapFault("ns1:coe.alreadyAuthenticated", "El CEE ya posee un TA valido"), status,
			"Date", "Thu, 29 Oct 2026 15:00:00 GMT"))
		se, _ := doCall(t, client, Options{Retries: intp(3)})
		if ft.count() != 1 || se == nil {
			t.Fatalf("HTTP %d: requests = %d, err = %v", status, ft.count(), se)
		}
		want := time.Date(2026, 10, 29, 15, 0, 0, 0, time.UTC)
		if se.StatusCode != status || !se.Fault || se.FaultCode != "ns1:coe.alreadyAuthenticated" ||
			se.FaultString != "El CEE ya posee un TA valido" || !se.ResponseDate.Equal(want) || se.Uncertain {
			t.Errorf("HTTP %d: %+v", status, se)
		}
		if se.Message != "SOAP Fault: El CEE ya posee un TA valido" {
			t.Errorf("mensaje = %q", se.Message)
		}
	}
}

func TestUn4xxNoSeReintentaYNoEsIncierto(t *testing.T) {
	client, ft := mock(t, xmlResponse("Bad request", 400))
	se, _ := doCall(t, client, Options{Retries: intp(3)})
	if ft.count() != 1 || se.Uncertain {
		t.Errorf("requests = %d, uncertain = %v", ft.count(), se.Uncertain)
	}
}

func TestEmisionNuncaReintenta(t *testing.T) {
	client, ft := mock(t, failWith(connReset()), ok(okEnvelope))
	se, _ := doCall(t, client, Options{Kind: Emision, Retries: intp(5)})
	if ft.count() != 1 || se == nil || !se.Uncertain {
		t.Errorf("requests = %d, err = %+v", ft.count(), se)
	}
}

func TestTimeoutEsIncierto(t *testing.T) {
	client, _ := mock(t, hang)
	se, _ := doCall(t, client, Options{Kind: Emision, Timeout: 10 * time.Millisecond})
	if se == nil || !se.Uncertain || se.Aborted || se.Message != "Timeout después de 10ms llamando a unknown" {
		t.Errorf("err = %+v", se)
	}
}

func TestUn5xxEnEmisionEsIncierto(t *testing.T) {
	client, _ := mock(t, xmlResponse("Internal error", 500))
	se, _ := doCall(t, client, Options{Kind: Emision})
	if !se.Uncertain {
		t.Error("un 5xx en emisión tiene que ser incierto")
	}
}

func TestErroresSinEnvio(t *testing.T) {
	for _, err := range []error{
		&net.DNSError{Err: "no such host", Name: "example.test", IsNotFound: true},
		&net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED},
		syscall.EHOSTUNREACH,
	} {
		client, _ := mock(t, failWith(err))
		se, _ := doCall(t, client, Options{Kind: Emision})
		if se == nil || se.Uncertain {
			t.Errorf("%v: tendría que ser seguro que no se envió: %+v", err, se)
		}
		if !strings.HasPrefix(se.Message, "Error de red llamando a unknown: ") {
			t.Errorf("mensaje = %q", se.Message)
		}
	}
}

func TestCanceladoAntesDeEnviar(t *testing.T) {
	client, ft := mock(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Call(ctx, testURL, "<x/>", Options{Kind: Emision, HTTPClient: client})
	se := soapErr(t, err)
	if ft.count() != 0 || !se.Aborted || se.Uncertain || !errors.Is(err, context.Canceled) {
		t.Errorf("requests = %d, err = %+v", ft.count(), se)
	}
}

func TestCanceladoDuranteElRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client, _ := mock(t, func(r *http.Request) (*http.Response, error) {
		cancel()
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	_, err := Call(ctx, testURL, "<x/>", Options{Kind: Emision, HTTPClient: client})
	se := soapErr(t, err)
	if !se.Aborted || !se.Uncertain || se.Message != "Llamada a unknown abortada" {
		t.Errorf("err = %+v", se)
	}
}

func TestHooksQueEntranEnPanicoNoRompenLaLlamada(t *testing.T) {
	client, _ := mock(t, ok(okEnvelope))
	_, err := doCall(t, client, Options{Kind: Emision, Hooks: func(common.Event) { panic("logger roto") }})
	if err != nil {
		t.Fatal(err)
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("conexión cortada") }
func (brokenBody) Close() error             { return nil }

func TestRespuestaCortadaSeReintentaEnConsultas(t *testing.T) {
	cortada := func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: http.Header{}, Body: brokenBody{}, Request: r}, nil
	}
	client, ft := mock(t, cortada, ok(okEnvelope))
	if _, err := doCall(t, client, Options{Retries: intp(1)}); err != nil {
		t.Fatal(err)
	}
	if ft.count() != 2 {
		t.Errorf("requests = %d", ft.count())
	}
	// En emisión es incierta y lleva el status.
	client, _ = mock(t, cortada)
	se, _ := doCall(t, client, Options{Kind: Emision})
	if !se.Uncertain || se.StatusCode != http.StatusOK || se.Cause == nil {
		t.Errorf("err = %+v", se)
	}
}

func TestFaultEnConsultaNoEsIncierto(t *testing.T) {
	client, _ := mock(t, xmlResponse(soapFault("soap:Server", "x"), 500))
	if se, _ := doCall(t, client, Options{}); se.Uncertain {
		t.Error("consulta: no incierto")
	}
	client, _ = mock(t, xmlResponse(soapFault("soap:Server", "x"), 500))
	if se, _ := doCall(t, client, Options{Kind: Emision}); !se.Uncertain {
		t.Error("emisión: incierto")
	}
}

func TestRespuestasNoSOAP(t *testing.T) {
	html := "<html><body><h1>Sitio en mantenimiento</h1></body></html>"
	client, ft := mock(t, ok(html), ok(okEnvelope))
	if _, err := doCall(t, client, Options{Retries: intp(1)}); err != nil || ft.count() != 2 {
		t.Fatalf("un 200 con HTML se reintenta en consultas: %v, %d", err, ft.count())
	}

	client, _ = mock(t, ok("Service temporarily unavailable"))
	se, _ := doCall(t, client, Options{Kind: Emision})
	if !se.Uncertain || se.Fault {
		t.Errorf("emisión: %+v", se)
	}

	client, _ = mock(t, ok("BL6660112751023 2026-11-03 18:13:03 500"))
	se, _ = doCall(t, client, Options{Kind: Emision})
	if !strings.Contains(se.Message, "sin SOAP Envelope (respuesta: BL6660112751023 2026-11-03 18:13:03 500)") ||
		se.ResponseBody != "BL6660112751023 2026-11-03 18:13:03 500" {
		t.Errorf("extracto: %+v", se)
	}

	client, _ = mock(t, ok(""))
	se, _ = doCall(t, client, Options{Retries: intp(0)})
	if !strings.Contains(se.Message, "sin SOAP Envelope (body vacío)") || se.ResponseBody != "" {
		t.Errorf("body vacío: %+v", se)
	}
}

func TestExtractoDeUnErrorHTTP(t *testing.T) {
	html := "<html>\n  <body>\n    <h1>Bad   Gateway</h1>\n" + strings.Repeat("x", 1000) + "</body></html>"
	client, _ := mock(t, xmlResponse(html, 502))
	se, _ := doCall(t, client, Options{Retries: intp(0)})
	if !strings.HasPrefix(se.ResponseBody, "<html> <body> <h1>Bad Gateway</h1>") || len([]rune(se.ResponseBody)) != 500 ||
		!strings.HasSuffix(se.ResponseBody, "…") {
		t.Errorf("responseBody = %q", se.ResponseBody)
	}
	if !strings.HasPrefix(se.Message, "HTTP 502: Error (respuesta: <html> <body> <h1>Bad Gateway</h1>") {
		t.Errorf("mensaje = %q", se.Message)
	}

	client, _ = mock(t, xmlResponse("<soap:Envelope><soap:Body><roto", 500))
	se, _ = doCall(t, client, Options{Retries: intp(0)})
	if se.StatusCode != http.StatusInternalServerError || !se.Uncertain || se.ResponseBody != "<soap:Envelope><soap:Body><roto" || se.Fault {
		t.Errorf("XML ilegible: %+v", se)
	}
}

func TestDetalleDelFault(t *testing.T) {
	xml11 := soapEnvelope(`<soapenv:Fault><faultcode>soapenv:Server</faultcode><faultstring>Error</faultstring>` +
		`<detail><ns1:exceptionName xmlns:ns1="http://x">ValidacionException</ns1:exceptionName></detail></soapenv:Fault>`)
	client, _ := mock(t, xmlResponse(xml11, 500))
	se, _ := doCall(t, client, Options{Retries: intp(0)})
	if !reflect.DeepEqual(se.FaultDetail, map[string]any{"exceptionName": "ValidacionException"}) {
		t.Errorf("SOAP 1.1 detail = %#v", se.FaultDetail)
	}

	client, _ = mock(t, xmlResponse(soap12Fault("env:Sender"), 500))
	se, _ = doCall(t, client, Options{Retries: intp(0)})
	if se.FaultCode != "env:Sender" || se.FaultString != "Request inválido" || se.Uncertain ||
		!reflect.DeepEqual(se.FaultDetail, map[string]any{"error": map[string]any{"codigo": 12.0}}) {
		t.Errorf("SOAP 1.2: %+v", se)
	}
	// Con TextOnly el detalle queda como texto.
	client, _ = mock(t, xmlResponse(soap12Fault("env:Sender"), 500))
	se, _ = doCall(t, client, Options{Retries: intp(0), TextOnly: true})
	if !reflect.DeepEqual(se.FaultDetail, map[string]any{"error": map[string]any{"codigo": "12"}}) {
		t.Errorf("TextOnly: %#v", se.FaultDetail)
	}
}

func soap12Fault(code string) string {
	return `<?xml version="1.0"?><env:Envelope xmlns:env="http://www.w3.org/2003/05/soap-envelope"><env:Body>` +
		`<env:Fault><env:Code><env:Value>` + code + `</env:Value></env:Code>` +
		`<env:Reason><env:Text xml:lang="es">Request inválido</env:Text></env:Reason>` +
		`<env:Detail><error><codigo>12</codigo></error></env:Detail></env:Fault></env:Body></env:Envelope>`
}

func TestFaultClientEnEmisionNoEsIncierto(t *testing.T) {
	for _, code := range []string{"soap:Client", "soapenv:Client", "S:Client", "Client.Authentication"} {
		client, _ := mock(t, xmlResponse(soapFault(code, "rechazado"), 500))
		se, _ := doCall(t, client, Options{Kind: Emision})
		if se.FaultCode != code || se.Uncertain {
			t.Errorf("%s: %+v", code, se)
		}
	}
	for code, uncertain := range map[string]bool{"env:Sender": false, "env:Receiver": true} {
		client, _ := mock(t, xmlResponse(soap12Fault(code), 500))
		if se, _ := doCall(t, client, Options{Kind: Emision}); se.Uncertain != uncertain {
			t.Errorf("%s: uncertain = %v", code, se.Uncertain)
		}
	}
	for _, code := range []string{"soapenv:Server", "ns1:ClientX"} {
		client, _ := mock(t, xmlResponse(soapFault(code, "x"), 500))
		if se, _ := doCall(t, client, Options{Kind: Emision}); !se.Uncertain {
			t.Errorf("%s: tiene que ser incierto", code)
		}
	}
}

func TestEventosYBackoff(t *testing.T) {
	client, ft := mock(t, failWith(connReset()), failWith(connReset()), ok(okEnvelope))
	var mu sync.Mutex
	var events []common.Event
	d := 20 * time.Millisecond
	start := time.Now()
	_, err := Call(context.Background(), testURL, "<x/>", Options{
		HTTPClient: client, Retries: intp(2), RetryDelay: &d, MethodName: "m",
		Hooks: func(e common.Event) { mu.Lock(); events = append(events, e); mu.Unlock() },
	})
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 55*time.Millisecond || ft.count() != 3 {
		t.Errorf("tardó %v con %d requests", time.Since(start), ft.count())
	}
	var retries []common.RequestRetryEvent
	var types []string
	for _, e := range events {
		types = append(types, e.Type())
		if r, ok := e.(common.RequestRetryEvent); ok {
			retries = append(retries, r)
		}
	}
	if len(retries) != 2 || retries[0].Attempt != 1 || retries[1].Attempt != 2 || retries[0].Method != "m" ||
		retries[0].Endpoint != testURL || soapErr(t, retries[0].Err) == nil {
		t.Errorf("retries = %+v", retries)
	}
	want := []string{"request:start", "request:retry", "request:start", "request:retry", "request:start", "request:end"}
	if !reflect.DeepEqual(types, want) {
		t.Errorf("eventos = %v", types)
	}
}

func TestBackoffConTope(t *testing.T) {
	base := time.Duration(1<<30) * time.Millisecond
	got := []time.Duration{backoff(base, 1), backoff(base, 2), backoff(base, 3)}
	want := []time.Duration{base, MaxDelay, MaxDelay}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("backoff = %v, quiero %v", got, want)
	}
	if backoff(time.Second, 4) != 8*time.Second || backoff(0, 5) != 0 {
		t.Error("backoff exponencial")
	}
}

func TestCancelarDuranteElBackoff(t *testing.T) {
	client, ft := mock(t, failWith(connReset()), ok(okEnvelope))
	ctx, cancel := context.WithCancel(context.Background())
	d := 5 * time.Second
	_, err := Call(ctx, testURL, "<x/>", Options{
		HTTPClient: client, Retries: intp(1), RetryDelay: &d,
		Hooks: func(e common.Event) {
			if e.Type() == "request:retry" {
				go func() { time.Sleep(5 * time.Millisecond); cancel() }()
			}
		},
	})
	se := soapErr(t, err)
	if !se.Aborted || se.Uncertain || ft.count() != 1 || !strings.Contains(se.Message, "abortada antes de enviarse") {
		t.Errorf("err = %+v, requests = %d", se, ft.count())
	}
}

func TestReferenciasNumericas(t *testing.T) {
	client, _ := mock(t, ok(soapEnvelope(`<mResponse xmlns="http://x/"><return><msg>Descripci&#xF3;n inv&#225;lida</msg></return></mResponse>`)))
	r, err := ArcaCall(context.Background(), testURL, "http://x/", "m", nil, ArcaOptions{Options: Options{HTTPClient: client}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Value(true), map[string]any{"msg": "Descripción inválida"}) {
		t.Errorf("result = %#v", r.Value(true))
	}
}

func TestRespuestaDentroDelLimiteUTF8(t *testing.T) {
	text := soapEnvelope("<r>año ñandú</r>")
	client, _ := mock(t, ok(text))
	doc, err := call2(t, client, Options{MaxResponseBytes: 10_000})
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.First("Envelope").First("Body").First("r").Text(); got != "año ñandú" {
		t.Errorf("texto = %q", got)
	}
}

func call2(t *testing.T, client *http.Client, opts Options) (*xmlutil.Element, error) {
	t.Helper()
	opts.HTTPClient = client
	return Call(context.Background(), testURL, "<x/>", opts)
}

func TestMaxResponseBytes(t *testing.T) {
	big := soapEnvelope("<r>" + strings.Repeat("x", 500) + "</r>")
	// Sin Content-Length: se corta al leer y no se reintenta.
	client, ft := mock(t, ok(big), ok(okEnvelope))
	se, _ := doCall(t, client, Options{MaxResponseBytes: 200, Retries: intp(2)})
	var tooLarge *ResponseTooLargeError
	if !errors.As(se, &tooLarge) || se.Uncertain || ft.count() != 1 || !strings.Contains(se.Message, "200 bytes") {
		t.Errorf("sin content-length: %+v (%d requests)", se, ft.count())
	}
	// Con Content-Length: se rechaza sin leer; en emisión es incierto.
	client, _ = mock(t, xmlResponse(big, 200, "Content-Length", "700"))
	se, _ = doCall(t, client, Options{Kind: Emision, MaxResponseBytes: 100})
	if !errors.As(se, &tooLarge) || !se.Uncertain {
		t.Errorf("con content-length: %+v", se)
	}
}

func TestValidaLasOpciones(t *testing.T) {
	neg := -time.Millisecond
	tooLong := MaxDelay + time.Millisecond
	cases := map[string]Options{
		"timeout":          {Timeout: -1},
		"retries":          {Retries: intp(-1)},
		"retryDelay":       {RetryDelay: &neg},
		"maxResponseBytes": {MaxResponseBytes: -1},
		"kind":             {Kind: "otra"},
	}
	cases2 := map[string]Options{"timeout": {Timeout: tooLong}, "retryDelay": {RetryDelay: &tooLong}}
	for _, m := range []map[string]Options{cases, cases2} {
		for field, o := range m {
			client, ft := mock(t)
			o.HTTPClient = client
			_, err := Call(context.Background(), testURL, "<x/>", o)
			var ve *common.ValidationError
			if !errors.As(err, &ve) || ve.Field != field || ft.count() != 0 {
				t.Errorf("%s: %v", field, err)
			}
		}
	}
	// Los extremos válidos.
	zero := time.Duration(0)
	client, ft := mock(t, ok(okEnvelope))
	if _, err := Call(context.Background(), testURL, "<x/>", Options{HTTPClient: client, Timeout: MaxDelay, Retries: intp(0), RetryDelay: &zero}); err != nil || ft.count() != 1 {
		t.Errorf("extremos válidos: %v", err)
	}
}

func TestDoctype(t *testing.T) {
	withDoctype := func(decl string) string {
		return `<?xml version="1.0"?>` + decl + `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><r>&x;</r></soapenv:Body></soapenv:Envelope>`
	}
	client, _ := mock(t, ok(withDoctype(`<!DOCTYPE r [<!ENTITY x "EXPANDIDA">]>`)))
	se, _ := doCall(t, client, Options{Retries: intp(0)})
	if !strings.Contains(se.Message, "sin SOAP Envelope, con declaración <!DOCTYPE") {
		t.Errorf("mensaje = %q", se.Message)
	}
	client, _ = mock(t, ok(withDoctype(`<!doctype r [<!ENTITY x "EXPANDIDA">]>`)))
	se, _ = doCall(t, client, Options{Kind: Emision})
	if !strings.Contains(se.Message, "DOCTYPE") || !se.Uncertain {
		t.Errorf("minúsculas: %+v", se)
	}
	page := "<!DOCTYPE html><html><body>Mantenimiento</body></html>"
	client, _ = mock(t, ok(page))
	se, _ = doCall(t, client, Options{Retries: intp(0)})
	if !strings.Contains(se.Message, "sin SOAP Envelope") || !strings.Contains(se.ResponseBody, "Mantenimiento") {
		t.Errorf("HTML 200: %+v", se)
	}
	client, _ = mock(t, xmlResponse(page, 503))
	se, _ = doCall(t, client, Options{Retries: intp(0)})
	if !strings.HasPrefix(se.Message, "HTTP 503") || !strings.Contains(se.ResponseBody, "Mantenimiento") {
		t.Errorf("HTML 503: %+v", se)
	}
}

func TestCausaDelErrorDeParseo(t *testing.T) {
	client, _ := mock(t, ok(`<a b="1>`))
	se, _ := doCall(t, client, Options{Retries: intp(0)})
	if !strings.Contains(se.Message, "sin SOAP Envelope") || !xmlutil.IsSyntaxError(se.Cause) {
		t.Errorf("ilegible: %+v", se)
	}
	client, _ = mock(t, ok(`<html>mantenimiento</html>`))
	se, _ = doCall(t, client, Options{Retries: intp(0)})
	if se.Cause != nil {
		t.Errorf("legible sin Envelope: causa %v", se.Cause)
	}
}

func TestFaultEscapado(t *testing.T) {
	client, _ := mock(t, xmlResponse(soapFault("ns1:a<b", `Tipo <x> & "y"`), 500))
	se, _ := doCall(t, client, Options{})
	if se.FaultCode != "ns1:a<b" || se.FaultString != `Tipo <x> & "y"` {
		t.Errorf("%+v", se)
	}
}

func TestEndpointInvalidoNoEnviaNada(t *testing.T) {
	client, ft := mock(t)
	_, err := Call(context.Background(), "http://example.test/ws", "<x/>", Options{HTTPClient: client})
	var ve *common.ValidationError
	if !errors.As(err, &ve) || ft.count() != 0 {
		t.Errorf("err = %v", err)
	}
}

// TestRedirecciones: con 301, 302, 307 y 308 se hace un solo request y el
// error dice el host de destino sin la query, con el cliente por defecto y
// con uno inyectado.
func TestRedirecciones(t *testing.T) {
	for _, status := range []int{301, 302, 307, 308} {
		var hits int
		var mu sync.Mutex
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			hits++
			mu.Unlock()
			if r.URL.Path == "/robar" {
				t.Errorf("HTTP %d: se siguió la redirección", status)
			}
			w.Header().Set("Location", "http://evil.test:8080/robar?token=SECRETO")
			w.WriteHeader(status)
		}))
		injected := &http.Client{Transport: srv.Client().Transport}
		for _, client := range []*http.Client{nil, injected} {
			hits = 0
			d := testDelay
			_, err := Call(context.Background(), srv.URL+"/ws", "<x/>", Options{Kind: Emision, Retries: intp(3), RetryDelay: &d, HTTPClient: client})
			se := soapErr(t, err)
			if se.StatusCode != status || se.Uncertain || !strings.Contains(se.Message, "redirección") ||
				!strings.Contains(se.Message, "http://evil.test:8080") || strings.Contains(se.Message, "SECRETO") {
				t.Errorf("HTTP %d: %+v", status, se)
			}
			if hits != 1 {
				t.Errorf("HTTP %d: %d requests", status, hits)
			}
		}
		if injected.CheckRedirect != nil {
			t.Error("no se tiene que modificar el cliente inyectado")
		}
		srv.Close()
	}

	// En consultas tampoco se reintenta; una ruta relativa da el mismo host.
	client, ft := mock(t, xmlResponse("", 302, "Location", "/otro"), ok(okEnvelope))
	se, _ := doCall(t, client, Options{Retries: intp(2)})
	if !strings.Contains(se.Message, "https://example.test") || ft.count() != 1 {
		t.Errorf("consulta: %+v (%d requests)", se, ft.count())
	}
}

func TestHeadersYEnvelope(t *testing.T) {
	client, ft := mock(t, ok(okEnvelope))
	if _, err := doCall(t, client, Options{SOAPAction: "urn:accion"}); err != nil {
		t.Fatal(err)
	}
	c := ft.calls[0]
	if c.header.Get("Content-Type") != "text/xml; charset=utf-8" || c.header.Get("SOAPAction") != `"urn:accion"` {
		t.Errorf("headers = %v", c.header)
	}
	want := `<?xml version="1.0" encoding="UTF-8"?><soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><x/></soapenv:Body></soapenv:Envelope>`
	if c.body != want {
		t.Errorf("body = %q", c.body)
	}
}

func TestUsaElClienteInyectado(t *testing.T) {
	var used bool
	client := &http.Client{Transport: reqFunc(func(r *http.Request) (*http.Response, error) {
		used = true
		return ok(okEnvelope)(r)
	})}
	if _, err := doCall(t, client, Options{}); err != nil || !used {
		t.Errorf("err = %v, usado = %v", err, used)
	}
}

type reqFunc func(*http.Request) (*http.Response, error)

func (f reqFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

var _ io.Reader = brokenBody{}

// Con la conexión ya abierta, un error de ruta no garantiza que el pedido no
// haya llegado.
func TestErrorDeRutaConLaConexionAbiertaEsIncierto(t *testing.T) {
	for _, op := range []string{"read", "write"} {
		client, _ := mock(t, failWith(&net.OpError{Op: op, Net: "tcp", Err: syscall.EHOSTUNREACH}))
		se, _ := doCall(t, client, Options{Kind: Emision})
		if se == nil || !se.Uncertain {
			t.Errorf("%s: %+v", op, se)
		}
	}
	// Un proxy inalcanzable: el pedido no salió.
	client, _ := mock(t, failWith(&net.OpError{Op: "proxyconnect", Net: "tcp",
		Err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.EHOSTUNREACH}}))
	if se, _ := doCall(t, client, Options{Kind: Emision}); se == nil || se.Uncertain {
		t.Errorf("proxyconnect: %+v", se)
	}
}

// Un proxy puede devolver el pedido en su página de error.
func TestElExtractoTapaLasCredenciales(t *testing.T) {
	for _, body := range []string{
		`<html>Bad gateway: <ar:Auth><ar:Token>SECRETO</ar:Token><ar:Sign>SECRETO</ar:Sign><ar:Cuit>1</ar:Cuit></ar:Auth></html>`,
		`<pre>&lt;Auth&gt;&lt;token&gt;SECRETO&lt;/token&gt;&lt;sign&gt;SECRETO&lt;/sign&gt;</pre>`,
		`<loginCms><in0 xsi:type="string">SECRETO</in0></loginCms>`,
		`<x><loginCmsReturn>&lt;token&gt;SECRETO&lt;/token&gt;SECRETO</loginCmsReturn></x>`,
		`<Auth><Token>SECRETO`,
		"<TOKEN >\nSECRETO\n</TOKEN >",
	} {
		for _, status := range []int{502, 200} {
			client, _ := mock(t, xmlResponse(body, status))
			se, _ := doCall(t, client, Options{Kind: Emision})
			if se == nil || !strings.Contains(se.ResponseBody, "[REDACTED]") {
				t.Fatalf("%s: %+v", body, se)
			}
			if strings.Contains(se.Error()+se.ResponseBody, "SECRETO") {
				t.Errorf("HTTP %d: el error muestra las credenciales: %s", status, se.Error())
			}
		}
	}
	if got := bodyExcerpt("<signature>a</signature><tokens>b</tokens>"); got != "<signature>a</signature><tokens>b</tokens>" {
		t.Errorf("tapó de más: %s", got)
	}
}

func TestHTTPClientConPanico(t *testing.T) {
	client, _ := mock(t, func(*http.Request) (*http.Response, error) { panic("SECRETO") })
	se, _ := doCall(t, client, Options{Kind: Emision})
	if se == nil || !se.Uncertain || strings.Contains(se.Error(), "SECRETO") {
		t.Errorf("err = %+v", se)
	}
}
