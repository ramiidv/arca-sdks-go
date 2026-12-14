package arcatest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
)

// Request es un pedido recibido por un [Transport].
type Request struct {
	URL    string
	Header http.Header
	// SOAPAction es el header SOAPAction sin comillas ("" si no se envió).
	SOAPAction string
	// Body es el XML enviado.
	Body string
	// Method es el nombre, sin prefijo, del primer elemento del Body: la
	// operación (ej: "FECAESolicitar"). Vacío si el XML no es un envelope SOAP.
	Method string

	ctx context.Context
}

// Context devuelve el context del pedido HTTP.
func (r *Request) Context() context.Context {
	if r.ctx == nil {
		return context.Background()
	}
	return r.ctx
}

// Reply responde un pedido. Puede ser una función propia o una de las que
// arman [XMLReply], [StatusReply], [FaultReply], [ErrorReply], [RefusedReply]
// y [HangReply]. Un [Transport] la puede llamar más de una vez: tiene que
// devolver una respuesta nueva en cada llamada.
type Reply func(*Request) (*http.Response, error)

// XMLReply responde con HTTP 200 y el XML indicado.
func XMLReply(body string) Reply { return StatusReply(http.StatusOK, body, nil) }

// StatusReply responde con el código HTTP, el body y los headers indicados
// (header puede ser nil). Content-Type es text/xml si no se indica otro.
func StatusReply(status int, body string, header http.Header) Reply {
	return func(*Request) (*http.Response, error) {
		h := header.Clone()
		if h == nil {
			h = http.Header{}
		}
		if h.Get("Content-Type") == "" {
			h.Set("Content-Type", "text/xml; charset=utf-8")
		}
		return &http.Response{
			StatusCode:    status,
			Status:        strings.TrimSpace(fmt.Sprintf("%d %s", status, http.StatusText(status))),
			Proto:         "HTTP/1.1",
			ProtoMajor:    1,
			ProtoMinor:    1,
			Header:        h,
			Body:          io.NopCloser(strings.NewReader(body)),
			ContentLength: int64(len(body)),
		}, nil
	}
}

// FaultReply responde con HTTP 500 y un SOAP Fault, como los web services de
// ARCA.
func FaultReply(faultCode, faultString string) Reply {
	return StatusReply(http.StatusInternalServerError, Fault(faultCode, faultString), nil)
}

// ErrorReply falla con err, como un error de red después de enviar el pedido
// (ej: [io.ErrUnexpectedEOF] o [syscall.ECONNRESET]): en una emisión, el
// resultado queda incierto.
func ErrorReply(err error) Reply {
	return func(*Request) (*http.Response, error) { return nil, err }
}

// RefusedReply falla como una conexión rechazada: es seguro que el pedido no
// se envió.
func RefusedReply() Reply {
	return ErrorReply(&net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)})
}

// HangReply no responde hasta que se cancela el context del pedido o vence el
// timeout.
func HangReply() Reply {
	return func(r *Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}
}

// Transport es un [http.RoundTripper] simulado: graba cada pedido y responde
// sin usar la red. Es seguro para uso concurrente.
type Transport struct {
	// next elige la respuesta de un pedido. Se llama con mu tomado.
	next func(r *Request, n int) (Reply, error)

	mu    sync.Mutex
	calls []*Request
}

// NewTransport responde con replies, en orden. Un pedido de más falla.
func NewTransport(replies ...Reply) *Transport {
	return &Transport{next: func(r *Request, n int) (Reply, error) {
		if n > len(replies) {
			return nil, fmt.Errorf("arcatest: pedido inesperado (#%d) a %s", n, r.URL)
		}
		return replies[n-1], nil
	}}
}

// NewTransportByMethod responde según la operación del pedido (ver
// Request.Method). Las respuestas de cada operación se usan en orden y la
// última se repite. Una operación sin respuestas falla.
func NewTransportByMethod(replies map[string][]Reply) *Transport {
	used := make(map[string]int, len(replies))
	return &Transport{next: func(r *Request, _ int) (Reply, error) {
		queue := replies[r.Method]
		if len(queue) == 0 {
			return nil, fmt.Errorf("arcatest: operación inesperada %q", r.Method)
		}
		i := min(used[r.Method], len(queue)-1)
		used[r.Method]++
		return queue[i], nil
	}}
}

// NewTransportFunc responde todos los pedidos con reply, para las respuestas
// que dependen del pedido.
func NewTransportFunc(reply Reply) *Transport {
	return &Transport{next: func(*Request, int) (Reply, error) { return reply, nil }}
}

// Client devuelve un cliente HTTP que usa el transporte.
func (t *Transport) Client() *http.Client { return &http.Client{Transport: t} }

// Calls devuelve los pedidos recibidos, en orden.
func (t *Transport) Calls() []*Request {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.calls)
}

// RoundTrip graba el pedido y devuelve la respuesta que corresponde.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body bytes.Buffer
	if req.Body != nil {
		_, err := body.ReadFrom(req.Body)
		if err = errors.Join(err, req.Body.Close()); err != nil {
			return nil, err
		}
	}
	r := &Request{
		URL:        req.URL.String(),
		Header:     req.Header.Clone(),
		SOAPAction: strings.Trim(req.Header.Get("SOAPAction"), `"`),
		Body:       body.String(),
		ctx:        req.Context(),
	}
	if m := methodElement(r.Body); m != nil {
		r.Method = m.Name
	}

	t.mu.Lock()
	t.calls = append(t.calls, r)
	reply, err := t.next(r, len(t.calls))
	t.mu.Unlock()
	if err != nil {
		return nil, err
	}
	resp, err := reply(r)
	if err != nil {
		return nil, err
	}
	resp.Request = req
	return resp, nil
}
