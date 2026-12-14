package soap

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/endpoint"
	"github.com/ramiidv/arca-sdks-go/internal/js"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// ResponseTooLargeError es la causa de un [*common.SoapError] cuando la
// respuesta supera Options.MaxResponseBytes.
type ResponseTooLargeError struct{ MaxBytes int64 }

func (e *ResponseTooLargeError) Error() string {
	return fmt.Sprintf("La respuesta supera el tamaño máximo de %d bytes (maxResponseBytes)", e.MaxBytes)
}

// Call hace una llamada SOAP: arma el envelope con body, lo envía por POST y
// devuelve la respuesta parseada sin prefijos de namespace (ver
// [xmlutil.ParseOptions]).
//
// En consultas reintenta los errores transitorios (red, timeout, 5xx sin
// Fault, respuestas que no son SOAP) con espera exponencial; en emisiones
// nunca reintenta y marca como incierto todo error sin certeza de que el
// request no se procesó. Un SOAP Fault (con HTTP 200 o 500) es un
// [*common.SoapError] con FaultCode y FaultString. Todos los errores son
// [*common.SoapError], salvo los de validación del endpoint y las opciones.
//
// Seguridad: el endpoint tiene que ser https (http solo en loopback); las
// redirecciones no se siguen y dan error; una respuesta con <!DOCTYPE no se
// parsea; el body se corta en MaxResponseBytes.
func Call(ctx context.Context, endpointURL, body string, opts Options) (*xmlutil.Element, error) {
	return CallWith(ctx, endpointURL, body, opts, IsRetryable)
}

// IsRetryable dice si un error se puede reintentar en una consulta: red,
// timeout, respuesta cortada o ilegible, o un 5xx sin Fault. Un Fault, un
// 4xx, una redirección, una respuesta demasiado grande o una llamada
// cancelada no se reintentan.
func IsRetryable(err *common.SoapError) bool {
	if err.Aborted || err.Fault {
		return false
	}
	var tooLarge *ResponseTooLargeError
	if errors.As(err.Cause, &tooLarge) {
		return false
	}
	return err.StatusCode == 0 || err.StatusCode < 300 || err.StatusCode >= 500
}

// CallWith es [Call] con un criterio propio de reintento para las consultas
// (WSAA reintenta solo los errores que no llegaron a enviarse).
func CallWith(ctx context.Context, endpointURL, body string, opts Options, retryable func(*common.SoapError) bool) (*xmlutil.Element, error) {
	u, err := endpoint.Validate(endpointURL, "endpoint")
	if err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	c := &call{
		endpoint: endpointURL,
		url:      u,
		opts:     opts,
		method:   opts.methodName(),
		client:   noRedirects(opts.HTTPClient),
		envelope: `<?xml version="1.0" encoding="UTF-8"?>` +
			`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">` +
			`<soapenv:Body>` + body + `</soapenv:Body>` +
			`</soapenv:Envelope>`,
	}
	return c.run(ctx, retryable)
}

// noRedirects devuelve una copia del cliente que no sigue redirecciones: un
// 307 o 308 reenviaría el body (token y sign, o el CMS de WSAA) a otro host.
func noRedirects(c *http.Client) *http.Client {
	var out http.Client
	if c != nil {
		out = *c
	}
	out.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &out
}

type call struct {
	endpoint string
	url      *url.URL
	opts     Options
	method   string
	client   *http.Client
	envelope string
}

func (c *call) emit(e common.Event) { common.Emit(c.opts.Hooks, e) }

func (c *call) run(ctx context.Context, retryable func(*common.SoapError) bool) (*xmlutil.Element, error) {
	maxRetries := c.opts.retries()
	var last *common.SoapError
	for attempt := 0; ; attempt++ {
		if last != nil {
			c.emit(common.RequestRetryEvent{Method: c.method, Endpoint: c.endpoint, Attempt: attempt, Err: last})
			if err := sleep(ctx, backoff(c.opts.retryDelay(), attempt)); err != nil {
				return nil, AbortedBeforeSend(c.method, err)
			}
		}
		// Cancelado antes de enviar: es seguro que no se procesó.
		if err := ctx.Err(); err != nil {
			return nil, AbortedBeforeSend(c.method, context.Cause(ctx))
		}
		doc, err := c.attempt(ctx)
		if err == nil {
			return doc, nil
		}
		last = err
		if attempt < maxRetries && retryable(err) {
			continue
		}
		c.emit(common.RequestErrorEvent{Method: c.method, Endpoint: c.endpoint, Err: err})
		return nil, err
	}
}

// backoff es la espera antes del intento attempt (desde 1): base*2^(attempt-1),
// con un tope de [MaxDelay].
func backoff(base time.Duration, attempt int) time.Duration {
	d := base
	for i := 1; i < attempt; i++ {
		if d >= MaxDelay/2 {
			return MaxDelay
		}
		d *= 2
	}
	return min(d, MaxDelay)
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-t.C:
		return nil
	}
}

// AbortedBeforeSend es el error de una llamada cancelada antes de enviarse:
// no se procesó nada.
func AbortedBeforeSend(method string, cause error) *common.SoapError {
	return &common.SoapError{
		Message: "Llamada a " + method + " abortada antes de enviarse",
		Aborted: true,
		Cause:   cause,
	}
}

// attempt hace un intento. Un pánico de un HTTPClient propio se informa como un
// error: los SDK llaman también desde otras goroutines, donde terminaría el
// proceso, y en una emisión se perdería que el resultado es incierto. El valor
// del pánico no se informa, porque puede traer el pedido.
func (c *call) attempt(ctx context.Context) (doc *xmlutil.Element, soapErr *common.SoapError) {
	defer func() {
		if recover() != nil {
			doc, soapErr = nil, &common.SoapError{
				Message:   "Pánico en el HTTPClient llamando a " + c.method,
				Uncertain: true,
			}
		}
	}()
	reqCtx, cancel := context.WithTimeout(ctx, c.opts.timeout())
	defer cancel()
	timedOut := func() bool { return reqCtx.Err() != nil && ctx.Err() == nil }

	start := time.Now()
	c.emit(common.RequestStartEvent{Method: c.method, Endpoint: c.endpoint})

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, c.endpoint, strings.NewReader(c.envelope))
	if err != nil {
		return nil, c.fetchError(ctx, err, false)
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", `"`+c.opts.SOAPAction+`"`)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, c.fetchError(ctx, err, timedOut())
	}
	defer func() { _ = resp.Body.Close() }()

	date := responseDate(resp.Header.Get("Date"))

	// Redirección: no se sigue y el servidor no procesó el request.
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		target := ""
		if t := redirectTarget(resp.Header.Get("Location"), c.url); t != "" {
			target = " hacia " + t
		}
		return nil, &common.SoapError{
			Message: fmt.Sprintf("%s: el servidor respondió con una redirección (HTTP %d%s), que no se sigue. Verificá el endpoint configurado.",
				c.method, resp.StatusCode, target),
			StatusCode:   resp.StatusCode,
			ResponseDate: date,
		}
	}

	text, err := readBody(resp, c.opts.maxResponseBytes())
	if err != nil {
		var tooLarge *ResponseTooLargeError
		if errors.As(err, &tooLarge) {
			// El servidor respondió, pero no se puede leer: en emisiones no se sabe qué contestó.
			return nil, &common.SoapError{
				Message:      err.Error() + " llamando a " + c.method,
				StatusCode:   resp.StatusCode,
				ResponseDate: date,
				Uncertain:    c.opts.kind() == Emision,
				Cause:        err,
			}
		}
		// La respuesta empezó a llegar: el servidor procesó (o está procesando) el request.
		base := c.fetchError(ctx, err, timedOut())
		return nil, &common.SoapError{
			Message:      base.Message,
			StatusCode:   resp.StatusCode,
			ResponseDate: date,
			Uncertain:    true,
			Aborted:      base.Aborted,
			Cause:        err,
		}
	}

	// SOAP no admite DTDs: con <!DOCTYPE no se parsea.
	hasDoctype := xmlutil.HasDoctype(text)
	var parseErr error
	if !hasDoctype {
		doc, parseErr = xmlutil.Parse(text, xmlutil.ParseOptions{StripPrefixes: true})
	}

	// Un Fault se informa igual con HTTP 500 o 200.
	if doc != nil {
		if body := soapBody(doc); body != nil {
			if f := faultFromBody(body, c.opts.TextOnly); f != nil {
				return nil, &common.SoapError{
					Message:      "SOAP Fault: " + f.str,
					StatusCode:   resp.StatusCode,
					Fault:        true,
					FaultCode:    f.code,
					FaultString:  f.str,
					FaultDetail:  f.detail,
					ResponseDate: date,
					Uncertain:    faultUncertain(c.opts.kind(), f.code),
				}
			}
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		excerpt := bodyExcerpt(text)
		msg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, statusText(resp))
		if excerpt != "" {
			msg += " (respuesta: " + excerpt + ")"
		}
		return nil, &common.SoapError{
			Message:      msg,
			StatusCode:   resp.StatusCode,
			ResponseDate: date,
			// 4xx: el servidor rechazó el request sin procesarlo.
			Uncertain:    resp.StatusCode >= 500,
			ResponseBody: excerpt,
		}
	}

	if doc == nil || soapBody(doc) == nil {
		// 2xx sin Envelope SOAP: una página de mantenimiento de un proxy, o el
		// texto "BL<id> <fecha> 500" con que WSCPE responde un request que no
		// cumple el XSD. Es un error de transporte, reintentable en consultas.
		doctype := ""
		if hasDoctype {
			doctype = ", con declaración <!DOCTYPE, que no se procesa"
		}
		detail := "body vacío"
		excerpt := bodyExcerpt(text)
		if excerpt != "" {
			detail = "respuesta: " + excerpt
		}
		return nil, &common.SoapError{
			Message:      fmt.Sprintf("Respuesta inválida de %s: HTTP %d sin SOAP Envelope%s (%s)", c.method, resp.StatusCode, doctype, detail),
			StatusCode:   resp.StatusCode,
			ResponseDate: date,
			Uncertain:    true,
			ResponseBody: excerpt,
			Cause:        parseErr,
		}
	}

	c.emit(common.RequestEndEvent{Method: c.method, Endpoint: c.endpoint, Duration: time.Since(start)})
	return doc, nil
}

// fetchError clasifica un error sin respuesta: timeout, cancelación desde el
// context del caller o error de red. Las fallas de DNS, conexión y
// verificación del certificado son seguras: el request no llegó a enviarse.
func (c *call) fetchError(ctx context.Context, err error, timedOut bool) *common.SoapError {
	if timedOut {
		return &common.SoapError{
			Message:   fmt.Sprintf("Timeout después de %dms llamando a %s", c.opts.timeout().Milliseconds(), c.method),
			Uncertain: true,
			Cause:     err,
		}
	}
	if ctx.Err() != nil {
		return &common.SoapError{
			Message:   "Llamada a " + c.method + " abortada",
			Uncertain: true,
			Aborted:   true,
			Cause:     err,
		}
	}
	detail := err.Error()
	var ue *url.Error
	if errors.As(err, &ue) {
		detail = ue.Err.Error()
	}
	return &common.SoapError{
		Message:   "Error de red llamando a " + c.method + ": " + detail,
		Uncertain: !notSent(err),
		Cause:     err,
	}
}

// notSent dice si el error garantiza que el request no llegó al servidor:
// falla de DNS, de conexión o de verificación del certificado.
func notSent(err error) bool {
	var dnsErr *net.DNSError
	var opErr *net.OpError
	var certErr *tls.CertificateVerificationError
	var hostErr x509.HostnameError
	var authErr x509.UnknownAuthorityError
	var invalidErr x509.CertificateInvalidError
	switch {
	case errors.As(err, &dnsErr), errors.As(err, &certErr), errors.As(err, &hostErr),
		errors.As(err, &authErr), errors.As(err, &invalidErr):
		return true
	case errors.As(err, &opErr) && opErr.Op == "dial":
		return true
	case opErr != nil && (opErr.Op == "read" || opErr.Op == "write"):
		// La conexión ya estaba abierta: un error de ruta en este punto no dice
		// nada sobre si el pedido llegó.
		return false
	}
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ENETUNREACH) || errors.Is(err, syscall.EHOSTUNREACH)
}

// readBody lee el body como UTF-8 (igual que response.text(): sin BOM y con
// U+FFFD en lugar de los bytes inválidos), cortando si supera maxBytes.
func readBody(resp *http.Response, maxBytes int64) (string, error) {
	if resp.ContentLength > maxBytes {
		return "", &ResponseTooLargeError{MaxBytes: maxBytes}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxBytes {
		return "", &ResponseTooLargeError{MaxBytes: maxBytes}
	}
	s := strings.TrimPrefix(string(data), "\ufeff")
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, string(utf8.RuneError))
	}
	return s, nil
}

func responseDate(h string) time.Time {
	if h == "" {
		return time.Time{}
	}
	t, err := http.ParseTime(h)
	if err != nil {
		return time.Time{}
	}
	return t
}

// redirectTarget es el origen (protocolo y host, sin ruta ni query) al que
// apunta el header Location de una redirección.
func redirectTarget(location string, base *url.URL) string {
	if location == "" {
		return ""
	}
	u, err := base.Parse(location)
	if err != nil {
		return ""
	}
	return endpoint.Origin(u)
}

func statusText(resp *http.Response) string {
	return strings.TrimPrefix(resp.Status, strconv.Itoa(resp.StatusCode)+" ")
}

// excerptMax es el largo máximo del extracto del body en SoapError.ResponseBody.
const excerptMax = 500

// secretREs encuentran el contenido de los elementos con credenciales: el CMS
// del login (in0), el ticket de la respuesta y el token y el sign de cada
// pedido. También con el XML escapado, como lo muestra una página de error, y
// sin la etiqueta de cierre si el body está cortado. loginCmsReturn va antes
// porque adentro tiene un token y un sign.
var secretREs = []*regexp.Regexp{secretRE("loginCmsReturn"), secretRE("in0"), secretRE("token"), secretRE("sign")}

func secretRE(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?is)((?:<|&lt;)(?:[\w.-]+:)?` + name + `(?:\s.*?)?(?:>|&gt;)).*?` +
		`((?:<|&lt;)/(?:[\w.-]+:)?` + name + `\s*(?:>|&gt;)|$)`)
}

// bodyExcerpt es un extracto del body para diagnosticar: los espacios
// colapsados y hasta 500 caracteres (UTF-16, como en TS). Un proxy puede
// devolver el pedido en su página de error: las credenciales se tapan, porque
// el extracto va al mensaje del error y suele terminar en un log.
func bodyExcerpt(text string) string {
	for _, re := range secretREs {
		text = re.ReplaceAllString(text, "${1}[REDACTED]${2}")
	}
	var b strings.Builder
	space := false
	for _, r := range text {
		if js.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	s := b.String()
	if js.Len16(s) <= excerptMax {
		return s
	}
	return prefixUTF16(s, excerptMax-1) + "…"
}

// prefixUTF16 es s.slice(0, n) de JavaScript sin partir un carácter.
func prefixUTF16(s string, n int) string {
	count := 0
	for i, r := range s {
		w := js.Len16(string(r))
		if count+w > n {
			return s[:i]
		}
		count += w
	}
	return s
}
