package common

import "time"

// Event es un evento que informan los SDK: logins, uso del caché de tickets,
// requests, reintentos y errores. Sirve para logging y métricas. Los tipos
// concretos son los *Event de este paquete; Type devuelve el mismo nombre que
// usa arca-sdks (por ejemplo "auth:login").
type Event interface {
	Type() string
	evento()
}

// EventHandler recibe los eventos. Se llama de forma sincrónica, desde la
// goroutine que hace el pedido: tiene que volver rápido y no bloquear. Un
// pánico dentro del handler se descarta para no cortar la operación.
type EventHandler func(Event)

// TicketSource indica de dónde salió un ticket del caché.
type TicketSource string

// Orígenes de un ticket del caché.
const (
	TicketSourceMemory  TicketSource = "memory"
	TicketSourceStorage TicketSource = "storage"
)

// StorageOp es la operación del TicketStorage que falló.
type StorageOp string

// Operaciones del TicketStorage.
const (
	StorageGet    StorageOp = "get"
	StorageSet    StorageOp = "set"
	StorageDelete StorageOp = "delete"
)

// LoginEvent indica que se pidió un ticket nuevo a WSAA.
type LoginEvent struct {
	Service string
	// Duration es lo que tardó el login; 0 si no se midió.
	Duration time.Duration
}

// CacheHitEvent indica que se usó un ticket del caché, sin llamar a WSAA.
type CacheHitEvent struct {
	Service string
	// Source es de dónde salió el ticket; vacío si no se informa.
	Source TicketSource
}

// ClockSkewEvent indica que WSAA rechazó el TRA por desfase de reloj y se ajustó la
// diferencia con el reloj de ARCA.
type ClockSkewEvent struct {
	Service        string
	Offset         time.Duration
	PreviousOffset time.Duration
}

// StorageErrorEvent indica que falló una operación del TicketStorage. El SDK sigue sin él.
type StorageErrorEvent struct {
	Service   string
	Operation StorageOp
	Err       error
}

// RequestStartEvent indica que empieza un request a un web service.
type RequestStartEvent struct {
	Method   string
	Endpoint string
}

// RequestEndEvent indica que terminó un request con éxito.
type RequestEndEvent struct {
	Method   string
	Endpoint string
	Duration time.Duration
}

// RequestRetryEvent indica que un request falló y se va a reintentar.
type RequestRetryEvent struct {
	Method   string
	Endpoint string
	Attempt  int
	Err      error
}

// RequestErrorEvent indica que un request falló y no se va a reintentar.
type RequestErrorEvent struct {
	Method   string
	Endpoint string
	Err      error
}

// Type devuelve "auth:login".
func (LoginEvent) Type() string { return "auth:login" }

// Type devuelve "auth:cache-hit".
func (CacheHitEvent) Type() string { return "auth:cache-hit" }

// Type devuelve "auth:clock-skew".
func (ClockSkewEvent) Type() string { return "auth:clock-skew" }

// Type devuelve "auth:storage-error".
func (StorageErrorEvent) Type() string { return "auth:storage-error" }

// Type devuelve "request:start".
func (RequestStartEvent) Type() string { return "request:start" }

// Type devuelve "request:end".
func (RequestEndEvent) Type() string { return "request:end" }

// Type devuelve "request:retry".
func (RequestRetryEvent) Type() string { return "request:retry" }

// Type devuelve "request:error".
func (RequestErrorEvent) Type() string { return "request:error" }

func (LoginEvent) evento()        {}
func (CacheHitEvent) evento()     {}
func (ClockSkewEvent) evento()    {}
func (StorageErrorEvent) evento() {}
func (RequestStartEvent) evento() {}
func (RequestEndEvent) evento()   {}
func (RequestRetryEvent) evento() {}
func (RequestErrorEvent) evento() {}

// Emit llama a h con e, si h no es nil, y descarta un pánico de h para que un
// handler con errores no corte la operación (como safeEmit en arca-sdks).
func Emit(h EventHandler, e Event) {
	if h == nil {
		return
	}
	defer func() { _ = recover() }()
	h(e)
}
