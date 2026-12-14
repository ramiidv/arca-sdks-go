package fecred

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// EsIncierto dice si err, de una operación que modifica algo en ARCA, deja el
// resultado incierto: se cortó la conexión, venció el tiempo, la respuesta no se
// pudo leer o trae errores junto con un resultado que no es un rechazo, y la
// operación pudo haberse registrado. Antes de repetirla,
// consultá el estado con [Client.ConsultarCtaCte] o
// [Client.ConsultarHistorialEstadosCtaCte].
func EsIncierto(err error) bool {
	if errors.Is(err, common.ErrAuth) { // su causa puede ser incierta, pero la operación no se hizo
		return false
	}
	if e, ok := errors.AsType[*common.SoapError](err); ok {
		return e.Uncertain
	}
	e, ok := errors.AsType[*common.ResponseError](err)
	return ok && e.Uncertain
}

// Reintentable dice si ARCA no hizo la operación por un problema momentáneo
// (error 1103, "reinténtelo más tarde") y se puede repetir más tarde.
func Reintentable(err error) bool {
	e, ok := errors.AsType[*common.ServiceError](err)
	return ok && slices.ContainsFunc(e.Errors, func(d common.ServiceErrorDetail) bool { return d.Code == 1103 })
}

// Los errores de la autenticación de los servicios Java de ARCA son wscommon_N:
// el faultcode completo o el inicio del faultstring. Un Fault que los menciona en
// el medio del texto no es de autenticación.
var (
	authFaultCodeRE   = regexp.MustCompile(`(?i)^(?:[\w.-]+:)?wscommon_\d+$`)
	authFaultStringRE = regexp.MustCompile(`(?i)^wscommon_\d+\b`)
)

// errorDeAutenticacion convierte en un *common.AuthError el Fault con el que ARCA
// rechaza las credenciales, antes de procesar la operación. Otro error lo
// devuelve tal cual.
func errorDeAutenticacion(err error) error {
	e, ok := errors.AsType[*common.SoapError](err)
	if !ok || !authFaultCodeRE.MatchString(strings.TrimSpace(e.FaultCode)) && !authFaultStringRE.MatchString(strings.TrimSpace(e.FaultString)) {
		return err
	}
	return common.NewAuthError("WSFECRED: "+cmp.Or(e.FaultString, e.FaultCode), common.AuthErrorOptions{Cause: err})
}

// errorDeARCA devuelve el error de una respuesta: un *common.RechazoError si es
// una emisión con resultado R, un *common.ResponseError incierto si es una emisión
// con otro resultado y con errores, un *common.ServiceError si trae solo errores,
// o nil.
func errorDeARCA(res *xmlutil.Element, method string, kind soap.Kind) error {
	errs := soap.ExtractServiceErrors(res, true)
	obs := observaciones(res, method)
	todos := slices.Concat(errs, obs)
	resultado := ""
	if r := res.First("resultado"); kind == soap.Emision && r != nil {
		resultado = strings.TrimSpace(r.ScalarText(false))
	}
	if resultado == "R" {
		msg := "WSFECRED " + method + ": operación rechazada (resultado R)"
		if len(todos) > 0 {
			msg += ": " + soap.FormatServiceErrors(todos)
		}
		return &common.RechazoError{ServiceError: common.ServiceError{Message: msg, Errors: errs}, Observaciones: obs, Operacion: method}
	}
	if slices.ContainsFunc(errs, func(d common.ServiceErrorDetail) bool { return d.Code != 0 || d.RawCode != "" }) {
		msg := "WSFECRED " + method + ": " + soap.FormatServiceErrors(todos)
		if resultado != "" {
			// Sin los errores en Cause: un *common.ServiceError indica que ARCA no la procesó.
			return &common.ResponseError{Message: msg + " (la respuesta también trae resultado " + resultado + ": verificá el estado antes de reintentar)", Uncertain: true}
		}
		return &common.ServiceError{Message: msg, Errors: todos}
	}
	return nil
}

// observaciones son las de la respuesta, como detalle de un error. Si no se
// pueden leer, el error se informa igual, sin ellas.
func observaciones(res *xmlutil.Element, method string) []common.ServiceErrorDetail {
	var r observacionesResp
	if schema.Decode(res, &r, method, schema.DecodeOptions{}) != nil {
		return nil
	}
	var out []common.ServiceErrorDetail
	for _, o := range r.Observaciones {
		out = append(out, common.ServiceErrorDetail{Code: o.Codigo, Msg: o.Descripcion})
	}
	return out
}
