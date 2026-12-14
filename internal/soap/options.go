package soap

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Kind es el tipo de operación. Define si se reintenta y si un error deja el
// resultado incierto.
type Kind string

const (
	// Consulta no cambia nada en ARCA: se reintenta ante errores transitorios.
	Consulta Kind = "consulta"
	// Emision cambia algo en ARCA (emite, anula, autoriza): nunca se
	// reintenta y un error sin certeza de que no se procesó es incierto.
	Emision Kind = "emision"
)

// Valores por defecto de [Options].
const (
	DefaultTimeout          = 30 * time.Second
	DefaultRetries          = 1
	DefaultRetryDelay       = time.Second
	DefaultMaxResponseBytes = 50 << 20 // alcanza para los PDF en base64 de WSLPG y WSCPE
)

// MaxDelay es el máximo de un timeout o de una espera entre reintentos:
// 2^31-1 ms (unos 24,8 días), el máximo de un timer de Node en TS.
const MaxDelay = (1<<31 - 1) * time.Millisecond

// Options son las opciones de una llamada SOAP. Los valores cero usan el valor
// por defecto.
type Options struct {
	// Timeout de cada intento (por defecto, [DefaultTimeout]).
	Timeout time.Duration
	// Retries es la cantidad de reintentos en consultas (nil: [DefaultRetries]).
	// En emisiones no se reintenta.
	Retries *int
	// RetryDelay es la espera base entre reintentos, que se duplica en cada
	// intento (nil: [DefaultRetryDelay]).
	RetryDelay *time.Duration
	// MaxResponseBytes es el tamaño máximo del body de la respuesta (por
	// defecto, [DefaultMaxResponseBytes]). Si se supera, se corta la lectura.
	MaxResponseBytes int64
	// SOAPAction es el valor del header SOAPAction (va entre comillas).
	SOAPAction string
	// MethodName es el nombre de la operación para los eventos y los
	// mensajes de error (por defecto, "unknown").
	MethodName string
	// Kind es el tipo de operación (por defecto, [Consulta]).
	Kind Kind
	// Hooks recibe los eventos request:*.
	Hooks common.EventHandler
	// HTTPClient es el cliente HTTP (por defecto, uno nuevo con el transporte
	// de la librería estándar). Se usa una copia que nunca sigue redirecciones.
	HTTPClient *http.Client
	// TextOnly deja los textos sin convertir a número en el detalle de un
	// SOAP Fault, como parseNumbers: false en TS.
	TextOnly bool
}

func (o Options) timeout() time.Duration {
	if o.Timeout == 0 {
		return DefaultTimeout
	}
	return o.Timeout
}

func (o Options) retries() int {
	if o.kind() == Emision {
		return 0
	}
	if o.Retries == nil {
		return DefaultRetries
	}
	return *o.Retries
}

func (o Options) retryDelay() time.Duration {
	if o.RetryDelay == nil {
		return DefaultRetryDelay
	}
	return *o.RetryDelay
}

func (o Options) maxResponseBytes() int64 {
	if o.MaxResponseBytes == 0 {
		return DefaultMaxResponseBytes
	}
	return o.MaxResponseBytes
}

func (o Options) methodName() string {
	if o.MethodName == "" {
		return "unknown"
	}
	return o.MethodName
}

func (o Options) kind() Kind {
	if o.Kind == "" {
		return Consulta
	}
	return o.Kind
}

// Validate controla las opciones de transporte, como validateTransportOptions
// en TS: Timeout entre 1ms y [MaxDelay], Retries entre 0 y 2^31-1, RetryDelay
// entre 0 y [MaxDelay] y MaxResponseBytes positivo. Los valores cero (sin
// configurar) son válidos.
func (o Options) Validate() error {
	if o.Timeout != 0 && (o.Timeout < time.Millisecond || o.Timeout > MaxDelay) {
		return invalidOption("timeout", o.Timeout, "una duración entre 1ms y "+MaxDelay.String())
	}
	if o.Retries != nil && (*o.Retries < 0 || *o.Retries > 1<<31-1) {
		return invalidOption("retries", *o.Retries, "un entero entre 0 y 2147483647")
	}
	if o.RetryDelay != nil && (*o.RetryDelay < 0 || *o.RetryDelay > MaxDelay) {
		return invalidOption("retryDelay", *o.RetryDelay, "una duración entre 0 y "+MaxDelay.String())
	}
	if o.MaxResponseBytes < 0 {
		return invalidOption("maxResponseBytes", o.MaxResponseBytes, "un número positivo")
	}
	if o.Kind != "" && o.Kind != Consulta && o.Kind != Emision {
		return invalidOption("kind", o.Kind, `"consulta" o "emision"`)
	}
	return nil
}

func invalidOption(field string, value any, rule string) *common.ValidationError {
	return &common.ValidationError{
		Message: fmt.Sprintf("%s inválido: %v. Tiene que ser %s.", field, value, rule),
		Field:   field,
		Details: []common.ValidationErrorDetail{{Field: field, Message: "debe ser " + rule, Value: value}},
	}
}
