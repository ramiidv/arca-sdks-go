package sire

import (
	"errors"
	"html"
	"regexp"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
)

// Operaciones que ARCA puede rechazar, como aparecen en Operacion de
// [*common.RechazoError].
const (
	OperacionEmitir = "emitir"
	OperacionAnular = "anular"
)

// ErrNoConsta indica que ARCA no tiene el certificado consultado con
// [Client.Consultar]. Se controla con [errors.Is]; el error es un
// [*common.ServiceError].
var ErrNoConsta = errors.New("el certificado no consta")

// EsIncierto dice si err deja sin saber cómo terminó una emisión o una
// anulación: ARCA pudo haberla registrado aunque la respuesta no llegó o no se
// pudo leer. No hay que reintentarla sin averiguarlo antes con
// [Client.ConsultarPorComprobante] o [Client.Consultar].
//
// Con cualquier otro error es false: es seguro que no se registró nada.
func EsIncierto(err error) bool {
	// Un problema con el ticket es anterior al envío, aunque su causa sea un
	// timeout de WSAA.
	if errors.Is(err, common.ErrAuth) {
		return false
	}
	if e, ok := errors.AsType[*common.SoapError](err); ok {
		return e.Uncertain
	}
	e, ok := errors.AsType[*common.ResponseError](err)
	return ok && e.Uncertain
}

var (
	// rechazoRE son los rechazos previos a procesar el pedido que ARCA manda
	// como error de sistema (soapenv:Server). Va anclado: un error interno que
	// mencione estos textos en el medio no da certeza de que no se emitió.
	rechazoRE = regexp.MustCompile(`(?i)^(XML invalido|Request mal formado)\b`)
	// authRE son los errores de token y sign: MISSING_AUTHENTICATION_TOKEN,
	// CANT_PARSE_TOKEN, CANT_VERIFY_SIGN, BAD_SERVICE (el ticket es de otro
	// servicio) y CANT_VERIFY_DATA (el token y el sign no se corresponden).
	authRE = regexp.MustCompile(`^([A-Z_]*(TOKEN|SIGN)[A-Z_]*|BAD_SERVICE|CANT_VERIFY_DATA)$`)
	// noConstaRE lleva el texto completo: hay otros rechazos que dicen "no
	// consta", por ejemplo el de una CUIT que no es agente de retención.
	noConstaRE = regexp.MustCompile(`(?i)no consta en nuestras bases el certificado`)
)

// errorDeSIRE convierte los SOAP Fault que indican que ARCA no procesó el
// pedido: en un [*common.AuthError] si es por el token o el sign, y en un
// [*common.ServiceError] si es un rechazo. Según el manual (4.1), un
// soapenv:Client es un error en los datos, y un soapenv:Server, uno de sistema;
// salvo rechazoRE, estos quedan como están, porque pudieron ocurrir después de
// registrar el certificado.
func errorDeSIRE(err error, method string) error {
	e, ok := errors.AsType[*common.SoapError](err)
	if !ok || !e.Fault {
		return err
	}
	// Es seguro que no se registró nada, aunque ARCA lo mande como error de
	// sistema: quien encuentre la causa con errors.As no tiene que verla
	// incierta.
	causa := *e
	causa.Uncertain = false

	detalle := ""
	switch d := e.FaultDetail.(type) {
	case string:
		detalle = limpiar(d)
	case map[string]any:
		s, _ := d["#text"].(string)
		detalle = limpiar(s)
	}
	msg := limpiar(e.FaultString)
	if msg == "" || msg == "SOAP Fault desconocido" {
		switch {
		case detalle != "":
			msg = detalle
		case msg == "":
			msg = "SOAP Fault sin descripción"
		}
	}
	prefijo := "SIRE " + method + ": "
	if authRE.MatchString(msg) {
		if detalle != "" && detalle != msg {
			msg += " (" + detalle + ")"
		}
		return common.NewAuthError(prefijo+msg, common.AuthErrorOptions{Cause: &causa})
	}
	if soap.LocalFaultCode(e.FaultCode) == "Client" || rechazoRE.MatchString(msg) {
		return &common.ServiceError{Message: prefijo + msg, Errors: []common.ServiceErrorDetail{{Msg: msg}}, Cause: &causa}
	}
	return err
}

// limpiar resuelve las entidades de un texto de un Fault, que ARCA escapa dos
// veces (&amp;apos;).
func limpiar(s string) string { return strings.TrimSpace(html.UnescapeString(s)) }
