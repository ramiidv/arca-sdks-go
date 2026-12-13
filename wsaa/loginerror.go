package wsaa

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
)

var (
	alreadyAuthenticatedRE = regexp.MustCompile(`(?i)alreadyAuthenticated|ya posee un TA`)
	clockSkewCodeRE        = regexp.MustCompile(`(?i)generationTime\.invalid|expirationTime\.expired`)
	expirationInvalidRE    = regexp.MustCompile(`(?i)expirationTime\.invalid`)
	clockSkewTextRE        = regexp.MustCompile(`(?i)generationTime|expirationTime posee una fecha anterior`)
	transientCodeRE        = regexp.MustCompile(`(?i)^(wsaa\.|wsn\.unavailable$)`)
	permanentCodeRE        = regexp.MustCompile(`(?i)^(xml|cms|coe|wsn)\.`)
)

// asSoapError devuelve el SoapError de err, o nil.
func asSoapError(err error) *common.SoapError {
	var se *common.SoapError
	if errors.As(err, &se) {
		return se
	}
	return nil
}

// isAlreadyAuthenticated reconoce "coe.alreadyAuthenticated: El CEE ya posee
// un TA valido para el acceso al WSN solicitado".
func isAlreadyAuthenticated(err error) bool {
	se := asSoapError(err)
	return se != nil && alreadyAuthenticatedRE.MatchString(se.FaultCode+" "+se.FaultString)
}

// isClockSkewError reconoce los errores de WSAA (spec 1.2.2) que indican un
// reloj local desfasado:
//   - xml.generationTime.invalid: generationTime posterior a la hora de WSAA o
//     demasiado antiguo.
//   - xml.expirationTime.expired: expirationTime anterior a la hora de WSAA.
//
// No incluye xml.expirationTime.invalid (vigencia pedida mayor a 24 horas): es
// un error de configuración (TokenTTL), no del reloj.
func isClockSkewError(err error) bool {
	se := asSoapError(err)
	switch {
	case se == nil:
		return false
	case clockSkewCodeRE.MatchString(se.FaultCode):
		return true
	case expirationInvalidRE.MatchString(se.FaultCode):
		return false
	}
	// Sin código reconocible: se mira el texto del Fault.
	return clockSkewTextRE.MatchString(se.FaultString)
}

// isNotSent dice si es seguro que el pedido no se envió (DNS, conexión
// rechazada, TLS).
func isNotSent(e *common.SoapError) bool {
	return !e.Uncertain && !e.Aborted && e.StatusCode == 0 && !e.Fault
}

// classifyLoginError dice qué espera inicia un login fallido (spec de WSAA 1.2.2):
//   - permanente: no se resuelve reintentando (xml.*, cms.*, coe.*, wsn.* salvo
//     wsn.unavailable).
//   - transitorio: wsaa.*, wsn.unavailable, timeout, HTTP 5xx, respuesta
//     ilegible, Fault sin código conocido, o un desfase de reloj que sigue
//     después de corregirlo (skewRetried).
//   - ninguna: no tiene que ver con el TRA enviado: error de red sin enviar, o
//     desfase de reloj (se corrige solo o lo corrige el usuario).
func classifyLoginError(err error, skewRetried bool) failureKind {
	se := asSoapError(err)
	switch {
	case se == nil:
		return failureTransient
	case se.Aborted || isNotSent(se):
		return failureNone
	case isClockSkewError(err):
		if skewRetried {
			return failureTransient
		}
		return failureNone
	}
	code := soap.LocalFaultCode(se.FaultCode)
	if permanentCodeRE.MatchString(code) && !transientCodeRE.MatchString(code) {
		return failurePermanent
	}
	return failureTransient
}

// cooldownError es el error de un pedido durante la espera de un login fallido.
func cooldownError(service string, f loginFailure, wait time.Duration) error {
	seconds := int64(math.Ceil(wait.Seconds()))
	switch f.kind {
	case failureVigente:
		return common.NewTicketVigenteError(service, wait, f.err)
	case failurePermanent:
		until := ""
		if !f.until.IsZero() {
			until = fmt.Sprintf(" (o durante %ds más, PermanentErrorCooldown)", seconds)
		}
		return common.NewAuthError(
			fmt.Sprintf("WSAA rechazó el login para servicio %q con un error que no se resuelve reintentando; "+
				"no se piden nuevos tickets para este servicio hasta corregir la causa y llamar a "+
				"ResetLoginCooldown(%q), ClearTicket(ctx, %q) o ClearAllTickets(ctx)%s: %s", service, service, service, until, f.err),
			common.AuthErrorOptions{Cause: f.err})
	case failureNone, failureTransient:
	}
	return common.NewAuthError(
		fmt.Sprintf("WSAA login para servicio %q falló recientemente; no se reintenta por %ds más (LoginErrorCooldown): %s",
			service, seconds, f.err),
		common.AuthErrorOptions{Cause: f.err, Retryable: true})
}
