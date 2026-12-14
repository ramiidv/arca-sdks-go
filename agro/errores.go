package agro

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// ErrServicio es el centinela de [*ServiceError], para [errors.Is].
var ErrServicio error = centinela("ARCA_AGRO_SERVICE_ERROR")

type centinela string

func (c centinela) Error() string { return string(c) }

// ServiceError son los errores de negocio con los que ARCA respondió una
// operación. En una emisión significa que la rechazó, salvo que Uncertain sea
// true.
//
// Es un [*common.ServiceError]: errors.As con un **common.ServiceError también
// lo encuentra.
type ServiceError struct {
	common.ServiceError
	// Servicio es WSCPE o WSLPG.
	Servicio string
	// Operacion es la operación de ARCA.
	Operacion string
	// Uncertain es true si la respuesta a una emisión trae errores y también el
	// resultado: no se sabe si quedó hecha. Consultala antes de reintentar.
	Uncertain bool
	// ID es el número de CTG (WSCPE) o el COE (WSLPG) que vino en la respuesta, si
	// vino.
	ID string
}

// Code devuelve el código estable del error.
func (e *ServiceError) Code() string { return "ARCA_AGRO_SERVICE_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ServiceError) Is(target error) bool {
	return target == ErrServicio || e.ServiceError.Is(target) //nolint:errorlint // comparación por identidad dentro de un método Is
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

// TieneCodigo dice si ARCA devolvió el código de error indicado.
func (e *ServiceError) TieneCodigo(code int) bool {
	return slices.ContainsFunc(e.Errors, func(d common.ServiceErrorDetail) bool { return d.Code == code })
}

// EsIncierto dice si, después de una emisión que devolvió err, no se sabe
// si ARCA la procesó: hubo un timeout, un error de red o una respuesta que no se
// pudo interpretar. Antes de reintentar hay que consultar si quedó hecha.
func EsIncierto(err error) bool {
	if errors.Is(err, common.ErrAuth) { // su causa puede ser incierta, pero la operación no se hizo
		return false
	}
	if e, ok := errors.AsType[*common.SoapError](err); ok {
		return e.Uncertain
	}
	if e, ok := errors.AsType[*common.ResponseError](err); ok {
		return e.Uncertain
	}
	if e, ok := errors.AsType[*ServiceError](err); ok {
		return e.Uncertain
	}
	return false
}

// FaultCPE es el detalle de un SOAP Fault de WSCPE.
type FaultCPE struct {
	UUID      string
	Timestamp string
	// BusinessErrorID identifica el error de negocio que informó ARCA.
	BusinessErrorID  string
	ExceptionDetails string
	ServerName       string
}

// FaultDe devuelve el detalle del SOAP Fault de WSCPE que causó err, o nil si no
// hubo uno.
func FaultDe(err error) *FaultCPE {
	e, ok := errors.AsType[*common.SoapError](err)
	if !ok {
		return nil
	}
	detail, _ := e.FaultDetail.(map[string]any)
	for k, v := range detail {
		ex, ok := v.(map[string]any)
		if !ok || (k != "Exception" && !strings.HasSuffix(k, ":Exception")) {
			continue
		}
		texto := func(campo string) string {
			if x := ex[campo]; x != nil && esEscalar(x) {
				return xmlutil.JSString(x)
			}
			return ""
		}
		return &FaultCPE{
			UUID:             texto("uuid"),
			Timestamp:        texto("timestamp"),
			BusinessErrorID:  texto("businessErrorId"),
			ExceptionDetails: texto("exceptionDetails"),
			ServerName:       texto("serverName"),
		}
	}
	return nil
}

func esEscalar(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return false
	}
	return true
}

// servicio tiene los códigos con significado especial de cada web service.
type servicio struct {
	nombre string
	// admitido es el código de "Error al generar el archivo pdf": la operación
	// quedó hecha, y el error va a Advertencias.
	admitido int
	// sinRegistros es el código con el que una consulta responde que no
	// encontró nada.
	sinRegistros int
}

func (s servicio) esFatal(d common.ServiceErrorDetail) bool {
	return d.RawCode != "" || d.Code != s.admitido
}

// soloSinRegistros dice si el único error que cancela la operación es el de una
// consulta sin resultados.
func (s servicio) soloSinRegistros(errs []common.ServiceErrorDetail) bool {
	fatales := slices.DeleteFunc(slices.Clone(errs), func(d common.ServiceErrorDetail) bool { return !s.esFatal(d) })
	return len(fatales) > 0 && !slices.ContainsFunc(fatales, func(d common.ServiceErrorDetail) bool {
		return d.RawCode != "" || d.Code != s.sinRegistros
	})
}

// controlar devuelve los errores admitidos de una respuesta, o un
// [*ServiceError] si hay alguno que no lo es. id es el identificador que trae la
// respuesta, e incierto indica que es una emisión y que la respuesta trae el
// resultado.
func (s servicio) controlar(errs []common.ServiceErrorDetail, operacion, id string, incierto bool) ([]common.ServiceErrorDetail, error) {
	if !slices.ContainsFunc(errs, s.esFatal) {
		return errs, nil
	}
	msg := s.nombre + " " + operacion + ": " + soap.FormatServiceErrors(errs)
	if incierto {
		msg += " (la respuesta trae el resultado: verificá el estado antes de reintentar)"
	}
	return nil, &ServiceError{
		ServiceError: common.ServiceError{Message: msg, Errors: errs},
		Servicio:     s.nombre,
		Operacion:    operacion,
		Uncertain:    incierto,
		ID:           id,
	}
}

// respuestaSin es el error de una respuesta sin un dato imprescindible.
func (s servicio) respuestaSin(operacion, dato string, kind soap.Kind) error {
	return &common.ResponseError{
		Message:   s.nombre + " " + operacion + ": la respuesta no tiene " + dato,
		Uncertain: kind == soap.Emision,
	}
}

var codigoRE = regexp.MustCompile(`^-?\d+$`)

// erroresDe devuelve los errores de una respuesta: errores.error[] y
// erroresFormato.error[]. Los que tienen el código 0 no son errores; los que no
// tienen código, sí.
func erroresDe(node *xmlutil.Element) []common.ServiceErrorDetail {
	var out []common.ServiceErrorDetail
	for _, nombre := range []string{"errores", "erroresFormato"} {
		for _, contenedor := range node.All(nombre) {
			items := contenedor.All("error")
			if !contenedor.IsObject() {
				items = []*xmlutil.Element{contenedor}
			}
			for _, item := range items {
				if d, ok := errorDe(item); ok {
					out = append(out, d)
				}
			}
		}
	}
	return out
}

func errorDe(item *xmlutil.Element) (common.ServiceErrorDetail, bool) {
	if !item.IsObject() {
		return common.ServiceErrorDetail{Msg: item.Text()}, item.HasText()
	}
	d := common.ServiceErrorDetail{Msg: "Error desconocido"}
	if m := item.First("descripcion"); m != nil {
		d.Msg = m.Text()
	}
	codigo := strings.TrimSpace(texto(item, "codigo"))
	if codigo == "" {
		return d, true
	}
	if n, err := strconv.Atoi(codigo); err == nil && codigoRE.MatchString(codigo) {
		d.Code = n
		return d, n != 0
	}
	d.RawCode = codigo
	return d, true
}

// texto es el texto del elemento que está en la ruta, o "" si no está.
func texto(node *xmlutil.Element, ruta ...string) string {
	for _, nombre := range ruta {
		if node = node.First(nombre); node == nil {
			return ""
		}
	}
	return node.Text()
}
