package soap

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

const testURL = "https://example.test/ws"

// reply arma la respuesta de un request en un transporte simulado.
type reply func(*http.Request) (*http.Response, error)

// sent es un request que llegó al transporte simulado.
type sent struct {
	header http.Header
	body   string
}

// fakeTransport responde cada request con la respuesta siguiente; si se
// acaban, falla el test.
type fakeTransport struct {
	t       *testing.T
	mu      sync.Mutex
	replies []reply
	calls   []sent
}

func (f *fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.mu.Lock()
	body, _ := io.ReadAll(r.Body)
	f.calls = append(f.calls, sent{header: r.Header.Clone(), body: string(body)})
	if len(f.replies) == 0 {
		f.mu.Unlock()
		f.t.Errorf("request de más: %s", body)
		return nil, errors.New("sin respuesta")
	}
	next := f.replies[0]
	f.replies = f.replies[1:]
	f.mu.Unlock()
	return next(r)
}

func (f *fakeTransport) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func mock(t *testing.T, replies ...reply) (*http.Client, *fakeTransport) {
	ft := &fakeTransport{t: t, replies: replies}
	return &http.Client{Transport: ft}, ft
}

func xmlResponse(body string, status int, headers ...string) reply {
	return func(r *http.Request) (*http.Response, error) {
		h := http.Header{"Content-Type": {"text/xml; charset=utf-8"}}
		for i := 0; i+1 < len(headers); i += 2 {
			h.Set(headers[i], headers[i+1])
		}
		text := "OK"
		if status != http.StatusOK {
			text = "Error"
		}
		cl := int64(-1)
		if v := h.Get("Content-Length"); v != "" {
			cl, _ = strconv.ParseInt(v, 10, 64)
		}
		return &http.Response{
			StatusCode:    status,
			Status:        strconv.Itoa(status) + " " + text,
			Header:        h,
			Body:          io.NopCloser(strings.NewReader(body)),
			ContentLength: cl,
			Request:       r,
		}, nil
	}
}

func ok(body string) reply { return xmlResponse(body, http.StatusOK) }

func failWith(err error) reply {
	return func(*http.Request) (*http.Response, error) { return nil, err }
}

// hang espera a que se cancele el request y devuelve el error del context.
func hang(r *http.Request) (*http.Response, error) {
	<-r.Context().Done()
	return nil, r.Context().Err()
}

func soapEnvelope(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>` +
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">` +
		`<soapenv:Body>` + body + `</soapenv:Body></soapenv:Envelope>`
}

var escapeText = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func soapFault(code, str string) string {
	return soapEnvelope(`<soapenv:Fault><faultcode>` + escapeText.Replace(code) + `</faultcode><faultstring>` +
		escapeText.Replace(str) + `</faultstring></soapenv:Fault>`)
}

func intp(n int) *int { return &n }

func soapErr(t *testing.T, err error) *common.SoapError {
	t.Helper()
	var se *common.SoapError
	if !errors.As(err, &se) {
		t.Fatalf("quiero *common.SoapError, obtuve %T: %v", err, err)
	}
	return se
}

func doCall(t *testing.T, client *http.Client, opts Options) (*common.SoapError, error) {
	t.Helper()
	opts.HTTPClient = client
	if opts.RetryDelay == nil {
		d := testDelay
		opts.RetryDelay = &d
	}
	_, err := Call(context.Background(), testURL, "<x/>", opts)
	if err == nil {
		return nil, nil
	}
	var se *common.SoapError
	errors.As(err, &se)
	return se, err
}
