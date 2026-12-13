package padron

import (
	"errors"
	"regexp"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Errores centinela del paquete, para [errors.Is]. Todos menos
// [ErrServicio] indican el motivo.
var (
	// ErrServicio es cualquier [*ServiceError].
	ErrServicio error = centinela("ARCA_PADRON_SERVICE_ERROR")
	// ErrInexistente indica que la CUIT o CUIL no existe.
	ErrInexistente error = centinela("inexistente")
	// ErrInactiva indica que la clave está inactiva.
	ErrInactiva error = centinela("inactiva")
	// ErrIDInvalido indica que ARCA no aceptó la CUIT o CUIL.
	ErrIDInvalido error = centinela("id_invalido")
	// ErrNoAutorizado indica que el certificado no puede usar el servicio o
	// representar a la CUIT de la configuración.
	ErrNoAutorizado error = centinela("no_autorizado")
)

type centinela string

func (c centinela) Error() string { return string(c) }

// ServiceError es un error de negocio de un padrón: la CUIT no existe, la clave
// está inactiva, etc. Motivo es [ErrInexistente], [ErrInactiva],
// [ErrIDInvalido] o [ErrNoAutorizado], y se puede controlar con errors.Is:
//
//	if errors.Is(err, padron.ErrInexistente) { ... }
//
// Es un [*common.ServiceError]: errors.As con un **common.ServiceError también
// lo encuentra.
type ServiceError struct {
	common.ServiceError
	Motivo error
}

// Code devuelve el código estable del error.
func (e *ServiceError) Code() string { return "ARCA_PADRON_SERVICE_ERROR" }

// Is dice si target es el motivo, el centinela de este tipo de error o uno más
// general.
func (e *ServiceError) Is(target error) bool {
	return target == ErrServicio || target == e.Motivo || e.ServiceError.Is(target) //nolint:errorlint // comparación por identidad dentro de un método Is
}

// As permite que errors.As con un **common.ServiceError encuentre el
// ServiceError de e.
func (e *ServiceError) As(target any) bool {
	if p, ok := target.(**common.ServiceError); ok {
		*p = &e.ServiceError
		return true
	}
	return false
}

// motivos son los textos de los errores de negocio en los manuales de A13 (v1.4
// §5.3) y de la constancia (v4.1).
var motivos = []struct {
	re     *regexp.Regexp
	motivo error
}{
	{regexp.MustCompile(`(?i)es inexistente|no existe persona`), ErrInexistente},
	{regexp.MustCompile(`(?i)se encuentra inactiva`), ErrInactiva},
	{regexp.MustCompile(`(?i)id de la persona no es v[aá]lido`), ErrIDInvalido},
	{regexp.MustCompile(`(?i)no autorizado|falta token|debe enviar la cuit representada|no le permite actuar en representaci[oó]n`), ErrNoAutorizado},
}

// motivoDe devuelve el motivo de un mensaje de error de ARCA, o nil si no es uno
// conocido.
func motivoDe(msg string) error {
	for _, m := range motivos {
		if m.re.MatchString(msg) {
			return m.motivo
		}
	}
	return nil
}

func newServiceError(method string, d common.ServiceErrorDetail, motivo, cause error) *ServiceError {
	return &ServiceError{
		ServiceError: common.ServiceError{Message: method + ": " + d.Msg, Errors: []common.ServiceErrorDetail{d}, Cause: cause},
		Motivo:       motivo,
	}
}

// errorDeServicio convierte un SOAP Fault de negocio conocido en un
// [*ServiceError]. Los demás errores quedan como están.
func errorDeServicio(err error, method string) error {
	e, ok := errors.AsType[*common.SoapError](err)
	if !ok {
		return err
	}
	if motivo := motivoDe(e.FaultString); motivo != nil {
		return newServiceError(method, common.ServiceErrorDetail{Msg: e.FaultString, RawCode: e.FaultCode}, motivo, err)
	}
	return err
}
