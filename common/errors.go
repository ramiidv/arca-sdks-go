package common

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// kind es el tipo de los errores centinela: su texto es el código estable.
type kind string

func (k kind) Error() string { return string(k) }

// Errores centinela para [errors.Is]. Todos los errores de los SDK cumplen
// errors.Is(err, ErrArca); además, cada uno cumple el de su tipo y los de los
// tipos de los que es un caso particular (un [*TicketVigenteError] cumple
// [ErrTicketVigente] y [ErrAuth]; un [*RechazoError], [ErrRechazo] y [ErrService]).
var (
	ErrArca          error = kind("ARCA_ERROR")
	ErrAuth          error = kind("ARCA_AUTH_ERROR")
	ErrTicketVigente error = kind("ARCA_TICKET_VIGENTE")
	ErrSoap          error = kind("ARCA_SOAP_ERROR")
	ErrService       error = kind("ARCA_SERVICE_ERROR")
	ErrRechazo       error = kind("ARCA_RECHAZO")
	ErrValidation    error = kind("ARCA_VALIDATION_ERROR")
	ErrResponse      error = kind("ARCA_RESPONSE_ERROR")
)

// Coder lo implementan todos los errores de los SDK: Code devuelve un código
// estable (por ejemplo "ARCA_AUTH_ERROR") que se puede guardar o comparar.
type Coder interface {
	Code() string
}

// esDe dice si target es alguno de los centinelas de kinds. Es la
// implementación de los métodos Is: ahí target se compara por identidad.
func esDe(target error, kinds ...error) bool {
	for _, k := range kinds {
		if target == k { //nolint:errorlint // comparación por identidad dentro de un método Is
			return true
		}
	}
	return target == ErrArca //nolint:errorlint // ídem
}

// AuthError es un error de autenticación con WSAA: falló el login, el
// certificado es inválido o la respuesta de WSAA es inesperada.
type AuthError struct {
	Message string
	// FaultCode es el faultcode del SOAP Fault de WSAA (por ejemplo
	// "ns1:coe.notAuthorized"), si lo hubo.
	FaultCode string
	// StatusCode es el código HTTP de la respuesta de WSAA; 0 si no hubo respuesta.
	StatusCode int
	// Retryable es true si el error es transitorio (WSAA no disponible, red,
	// timeout) y se puede volver a intentar más tarde sin cambiar nada. Si es
	// false, hay que corregir algo (certificado, relación con el servicio,
	// configuración) antes de volver a pedir un ticket.
	Retryable bool
	Cause     error
}

// AuthErrorOptions son los datos opcionales de [NewAuthError].
type AuthErrorOptions struct {
	Cause error
	// FaultCode y StatusCode: si no se indican y Cause es o envuelve un
	// *SoapError, se toman de ahí.
	FaultCode  string
	StatusCode int
	Retryable  bool
}

// NewAuthError arma un [*AuthError]. Si Cause es o envuelve un [*SoapError],
// completa FaultCode y StatusCode con los suyos cuando no se indican.
func NewAuthError(message string, opts AuthErrorOptions) *AuthError {
	e := &AuthError{
		Message:    message,
		FaultCode:  opts.FaultCode,
		StatusCode: opts.StatusCode,
		Retryable:  opts.Retryable,
		Cause:      opts.Cause,
	}
	var soap *SoapError
	if errors.As(opts.Cause, &soap) {
		if e.FaultCode == "" {
			e.FaultCode = soap.FaultCode
		}
		if e.StatusCode == 0 {
			e.StatusCode = soap.StatusCode
		}
	}
	return e
}

// Error devuelve el mensaje.
func (e *AuthError) Error() string { return e.Message }

// Unwrap devuelve la causa.
func (e *AuthError) Unwrap() error { return e.Cause }

// Code devuelve el código estable del error.
func (e *AuthError) Code() string { return "ARCA_AUTH_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *AuthError) Is(target error) bool { return esDe(target, ErrAuth) }

// TicketVigenteError indica que WSAA rechazó el login porque ya existe un
// ticket de acceso vigente para el certificado y el servicio, y ese ticket no
// está en memoria ni en el TicketStorage.
//
// Pasa cuando el proceso se reinicia sin TicketStorage, cuando el storage se
// borró, o cuando un login anterior llegó a ARCA pero la respuesta se perdió.
// WSAA rechaza los pedidos repetidos durante un lapso de retención (según el
// manual del desarrollador, 2 minutos en producción y 10 en homologación); el
// cliente no vuelve a llamar a WSAA hasta RetryAfter. Es un [*AuthError] con
// Retryable en true: errors.As con un **AuthError también lo encuentra.
type TicketVigenteError struct {
	AuthError
	Service string
	// RetryAfter es cuánto falta para que el cliente vuelva a intentar el
	// login; 0 si no se conoce.
	RetryAfter time.Duration
}

// NewTicketVigenteError arma un [*TicketVigenteError] para service.
// retryAfter es 0 si no se conoce.
func NewTicketVigenteError(service string, retryAfter time.Duration, cause error) *TicketVigenteError {
	wait := ""
	if retryAfter > 0 {
		wait = fmt.Sprintf(" El próximo login se intenta en %ds.", int64(math.Ceil(retryAfter.Seconds())))
	}
	msg := fmt.Sprintf("WSAA indica que ya existe un Ticket de Acceso vigente para el servicio \"%s\", "+
		"pero no está disponible en memoria ni en el ticketStorage. WSAA rechaza los pedidos "+
		"repetidos durante un lapso de retención (minutos).%s "+
		"Para evitarlo, configurá un ticketStorage persistente.", service, wait)
	return &TicketVigenteError{
		AuthError:  *NewAuthError(msg, AuthErrorOptions{Cause: cause, Retryable: true}),
		Service:    service,
		RetryAfter: retryAfter,
	}
}

// Code devuelve el código estable del error.
func (e *TicketVigenteError) Code() string { return "ARCA_TICKET_VIGENTE" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *TicketVigenteError) Is(target error) bool {
	return esDe(target, ErrTicketVigente, ErrAuth)
}

// As permite que errors.As con un **AuthError encuentre el AuthError de e.
func (e *TicketVigenteError) As(target any) bool {
	if p, ok := target.(**AuthError); ok {
		*p = &e.AuthError
		return true
	}
	return false
}

// SoapError es un error de SOAP o HTTP: el request falló, venció el tiempo o
// la respuesta fue un SOAP Fault.
type SoapError struct {
	Message string
	// StatusCode es el código HTTP de la respuesta; 0 si no hubo respuesta.
	StatusCode int
	// Fault es true si la respuesta fue un SOAP Fault; FaultCode y FaultString
	// son los del Fault (pueden venir vacíos).
	Fault       bool
	FaultCode   string
	FaultString string
	// ResponseDate es el header Date de la respuesta (el reloj del servidor);
	// cero si no hubo respuesta.
	ResponseDate time.Time
	// Uncertain es true si el servidor pudo haber procesado el request
	// (timeout, conexión cortada después de enviar, HTTP 5xx, respuesta
	// ilegible) y false si hay certeza de que no llegó a procesarse (falla de
	// DNS, conexión rechazada, HTTP 4xx, cancelado antes de enviar).
	Uncertain bool
	// Aborted es true si el request se canceló desde el context del caller
	// (no por timeout).
	Aborted bool
	// ResponseBody es un extracto del body de una respuesta HTTP no-2xx sin
	// SOAP Fault (hasta 500 caracteres, espacios colapsados), para diagnosticar.
	ResponseBody string
	// FaultDetail es el contenido del <detail> (SOAP 1.1) o <Detail> (SOAP 1.2)
	// del Fault, si vino.
	FaultDetail any
	Cause       error
}

// Error devuelve el mensaje.
func (e *SoapError) Error() string { return e.Message }

// Unwrap devuelve la causa.
func (e *SoapError) Unwrap() error { return e.Cause }

// Code devuelve el código estable del error.
func (e *SoapError) Code() string { return "ARCA_SOAP_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *SoapError) Is(target error) bool { return esDe(target, ErrSoap) }

// ServiceErrorDetail es un error de negocio tal cual lo devuelve un web
// service de ARCA. Code es el código numérico (0 si el servicio devolvió un
// código no numérico; en ese caso RawCode tiene el original, por ejemplo "ERR-01").
type ServiceErrorDetail struct {
	Code    int
	Msg     string
	RawCode string
}

// ServiceError es un error de negocio de un web service de ARCA (por ejemplo,
// CUIT inválido o comprobante rechazado), con los errores tal cual los devolvió.
type ServiceError struct {
	Message string
	Errors  []ServiceErrorDetail
	Cause   error
}

// Error devuelve el mensaje.
func (e *ServiceError) Error() string { return e.Message }

// Unwrap devuelve la causa.
func (e *ServiceError) Unwrap() error { return e.Cause }

// Code devuelve el código estable del error.
func (e *ServiceError) Code() string { return "ARCA_SERVICE_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ServiceError) Is(target error) bool { return esDe(target, ErrService) }

// RechazoError indica que ARCA procesó una emisión y la rechazó (resultado
// "R" o equivalente): no se emitió nada. Los SDK lo devuelven como error en
// lugar de devolver el rechazo, así que el resultado de una emisión siempre es
// una operación aprobada.
//
// Errors son los motivos del rechazo, Observaciones las observaciones que
// vinieron con la respuesta y Operacion el método de ARCA. Es un
// [*ServiceError]: errors.As con un **ServiceError también lo encuentra.
type RechazoError struct {
	ServiceError
	Observaciones []ServiceErrorDetail
	Operacion     string
}

// Code devuelve el código estable del error.
func (e *RechazoError) Code() string { return "ARCA_RECHAZO" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *RechazoError) Is(target error) bool {
	return esDe(target, ErrRechazo, ErrService)
}

// As permite que errors.As con un **ServiceError encuentre el ServiceError de e.
func (e *RechazoError) As(target any) bool {
	if p, ok := target.(**ServiceError); ok {
		*p = &e.ServiceError
		return true
	}
	return false
}

// ValidationErrorDetail es un problema de validación de un campo.
type ValidationErrorDetail struct {
	Field   string
	Message string
	Value   any
}

// ValidationError indica que los datos de entrada no cumplen el formato
// esperado. Field es el campo principal (puede estar vacío) y Details, todos
// los problemas encontrados.
type ValidationError struct {
	Message string
	Field   string
	Details []ValidationErrorDetail
	Cause   error
}

// Error devuelve el mensaje.
func (e *ValidationError) Error() string { return e.Message }

// Unwrap devuelve la causa.
func (e *ValidationError) Unwrap() error { return e.Cause }

// Code devuelve el código estable del error.
func (e *ValidationError) Code() string { return "ARCA_VALIDATION_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ValidationError) Is(target error) bool { return esDe(target, ErrValidation) }

// ResponseError indica una respuesta de ARCA con una forma inesperada (falta
// un elemento obligatorio, un valor no es numérico, etc.). En una emisión,
// Uncertain en true indica que ARCA respondió pero no se puede confirmar el
// resultado: consultá el estado antes de reintentar.
type ResponseError struct {
	Message   string
	Uncertain bool
	Cause     error
}

// Error devuelve el mensaje.
func (e *ResponseError) Error() string { return e.Message }

// Unwrap devuelve la causa.
func (e *ResponseError) Unwrap() error { return e.Cause }

// Code devuelve el código estable del error.
func (e *ResponseError) Code() string { return "ARCA_RESPONSE_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ResponseError) Is(target error) bool { return esDe(target, ErrResponse) }

// CollectErrors suma a errs los detalles de err si es un [*ValidationError]
// (en cualquier lugar de su cadena) y devuelve nil. Cualquier otro error lo
// devuelve tal cual. Sirve para validar varios campos y reportar todos los
// problemas juntos.
func CollectErrors(err error, errs *[]ValidationErrorDetail) error {
	return CollectErrorsWithPrefix(err, errs, "")
}

// CollectErrorsWithPrefix es como [CollectErrors], pero antepone prefix y un
// punto al campo de cada detalle.
func CollectErrorsWithPrefix(err error, errs *[]ValidationErrorDetail, prefix string) error {
	if err == nil {
		return nil
	}
	var v *ValidationError
	if !errors.As(err, &v) {
		return err
	}
	for _, d := range v.Details {
		if prefix != "" {
			d.Field = prefix + "." + d.Field
		}
		*errs = append(*errs, d)
	}
	return nil
}
