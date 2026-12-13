package arcatest_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

const url = "https://example.test/ws"

func pedido(method, inner string) string {
	return arcatest.Envelope(fmt.Sprintf(`<ser:%s xmlns:ser="http://x/">%s</ser:%s>`, method, inner, method))
}

// enviar hace un POST y devuelve el código HTTP y el body de la respuesta.
func enviar(ctx context.Context, tr *arcatest.Transport, action, body string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("SOAPAction", `"`+action+`"`)
	resp, err := tr.Client().Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data), err
}

func TestNewTransport(t *testing.T) {
	tr := arcatest.NewTransport(arcatest.XMLReply("<a/>"), arcatest.RefusedReply(), arcatest.FaultReply("c", "<s>"))
	if code, body, err := enviar(t.Context(), tr, "urn:dummy", pedido("dummy", "")); code != 200 || body != "<a/>" || err != nil {
		t.Errorf("%d %s %v", code, body, err)
	}
	c := tr.Calls()[0]
	if c.URL != url || c.SOAPAction != "urn:dummy" || c.Method != "dummy" || c.Body != pedido("dummy", "") {
		t.Errorf("pedido grabado: %+v", c)
	}
	if _, _, err := enviar(t.Context(), tr, "", ""); !errors.Is(err, syscall.ECONNREFUSED) {
		t.Errorf("%v", err)
	}
	if code, body, _ := enviar(t.Context(), tr, "", ""); code != 500 || body != arcatest.Fault("c", "<s>") || !strings.Contains(body, "&lt;s&gt;") {
		t.Errorf("%d %s", code, body)
	}
	if _, _, err := enviar(t.Context(), tr, "", ""); err == nil || !strings.Contains(err.Error(), "pedido inesperado (#4)") {
		t.Errorf("%v", err)
	}
	if n := len(tr.Calls()); n != 4 {
		t.Errorf("%d pedidos grabados", n)
	}
}

func TestNewTransportByMethod(t *testing.T) {
	tr := arcatest.NewTransportByMethod(map[string][]arcatest.Reply{
		"a": {arcatest.XMLReply("<uno/>"), arcatest.XMLReply("<dos/>")},
		"b": {arcatest.XMLReply("<b/>")},
	})
	var got []string
	for _, m := range []string{"a", "b", "a", "a", "b"} {
		_, body, err := enviar(t.Context(), tr, "", pedido(m, ""))
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, body)
	}
	if want := []string{"<uno/>", "<b/>", "<dos/>", "<dos/>", "<b/>"}; !reflect.DeepEqual(got, want) {
		t.Errorf("%v; se esperaba %v", got, want)
	}
	for _, body := range []string{pedido("otro", ""), "no es XML", "<a>", arcatest.Envelope("")} {
		if _, _, err := enviar(t.Context(), tr, "", body); err == nil || !strings.Contains(err.Error(), "operación inesperada") {
			t.Errorf("%s: %v", body, err)
		}
	}
}

func TestNewTransportFunc(t *testing.T) {
	tr := arcatest.NewTransportFunc(func(r *arcatest.Request) (*http.Response, error) {
		if r.Method == "a" {
			return arcatest.XMLReply("<eco>" + r.SOAPAction + "</eco>")(r)
		}
		return arcatest.StatusReply(503, "x", http.Header{"Content-Type": {"text/plain"}})(r)
	})
	if _, body, _ := enviar(t.Context(), tr, "urn:a", pedido("a", "")); body != "<eco>urn:a</eco>" {
		t.Error(body)
	}
	if code, _, _ := enviar(t.Context(), tr, "", pedido("b", "")); code != 503 {
		t.Error(code)
	}
}

func TestHangReply(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, _, err := enviar(ctx, arcatest.NewTransport(arcatest.HangReply()), "", ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("%v", err)
	}
}

func TestRequestParams(t *testing.T) {
	got, err := arcatest.RequestParams(pedido("consultar", `<cuit>20123456786</cuit><n>007</n><i a="1"><x>1</x><x>2</x></i>`))
	want := map[string]any{"cuit": "20123456786", "n": "007", "i": map[string]any{"@_a": "1", "x": []any{"1", "2"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v, %v; se esperaba %v", got, err, want)
	}
	if got, err := arcatest.RequestParams(pedido("dummy", "")); err != nil || len(got) != 0 {
		t.Errorf("%v, %v", got, err)
	}
	for _, xml := range []string{"<a/>", arcatest.Envelope(""), "<", arcatest.EnvelopeWithHeader("<h/>", "")} {
		if _, err := arcatest.RequestParams(xml); err == nil {
			t.Errorf("%s: se esperaba un error", xml)
		}
	}
}

func TestChildOrder(t *testing.T) {
	for _, tag := range []string{"x:a", "a"} {
		got, err := arcatest.ChildOrder(`<r><x:a xmlns:x="u"><x:b/><x:c/><x:b/></x:a></r>`, tag)
		if err != nil || !reflect.DeepEqual(got, []string{"b", "c", "b"}) {
			t.Errorf("%v, %v", got, err)
		}
	}
	for _, xml := range []string{"<a><b/></a>", "<"} {
		if _, err := arcatest.ChildOrder(xml, "zz"); err == nil {
			t.Errorf("%s: se esperaba un error", xml)
		}
	}
}

// cliente arma un cliente de WSAA sobre el transporte simulado.
func cliente(t *testing.T, tr *arcatest.Transport, s wsaa.TicketStorage) *wsaa.Client {
	t.Helper()
	cert, key := arcatest.TestCert()
	c, err := wsaa.New(wsaa.Config{Cert: cert, Key: key, HTTPClient: tr.Client(), TicketStorage: s})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLoginDePuntaAPunta(t *testing.T) {
	vence := time.Now().Add(12 * time.Hour).UTC().Truncate(time.Millisecond)
	tr := arcatest.NewTransportByMethod(map[string][]arcatest.Reply{
		"loginCms": {
			arcatest.FaultReply("ns1:coe.notAuthorized", "no autorizado"),
			arcatest.XMLReply(arcatest.LoginResponse("a&b<c>", vence)),
		},
	})
	c := cliente(t, tr, nil)
	if _, err := c.AccessTicket(t.Context(), "wsfe"); !errors.Is(err, common.ErrAuth) {
		t.Errorf("%v", err)
	}
	c.ResetLoginCooldown()
	got, err := c.AccessTicket(t.Context(), "wsfe")
	want := wsaa.Ticket{Token: "a&b<c>", Sign: "sign-a&b<c>", Service: "wsfe", ExpirationTime: vence, GenerationTime: vence.Add(-12 * time.Hour)}
	if err != nil || got != want {
		t.Errorf("%v, %v", got, err)
	}
	if params, err := arcatest.RequestParams(tr.Calls()[0].Body); err != nil || params["in0"] == "" {
		t.Errorf("%v, %v", params, err)
	}
}

func TestFakeTicketStorage(t *testing.T) {
	tr := arcatest.NewTransport()
	got, err := cliente(t, tr, arcatest.FakeTicketStorage{}).AccessTicket(t.Context(), "wsfe")
	if err != nil || got.Token != "TOKEN" || got.Sign != "SIGN" {
		t.Errorf("%v, %v", got, err)
	}
	got, err = cliente(t, tr, arcatest.FakeTicketStorage{Ticket: wsaa.Ticket{Token: "OTRO"}}).AccessTicket(t.Context(), "wsfe")
	if err != nil || got.Token != "OTRO" || got.Sign != "SIGN" {
		t.Errorf("%v, %v", got, err)
	}
	if n := len(tr.Calls()); n != 0 {
		t.Errorf("%d pedidos a WSAA", n)
	}
}

func ExampleNewTransportByMethod() {
	transport := arcatest.NewTransportByMethod(map[string][]arcatest.Reply{
		"loginCms": {arcatest.XMLReply(arcatest.LoginResponse("TOKEN", time.Now().Add(12*time.Hour)))},
	})
	cert, key := arcatest.TestCert()
	client, err := wsaa.New(wsaa.Config{Cert: cert, Key: key, HTTPClient: transport.Client()})
	if err != nil {
		fmt.Println(err)
		return
	}
	ticket, err := client.AccessTicket(context.Background(), "wsfe")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(ticket.Token, transport.Calls()[0].Method)
	// Output: TOKEN loginCms
}
