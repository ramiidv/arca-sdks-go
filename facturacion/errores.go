package facturacion

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
)

// Errores centinela del paquete, para [errors.Is]. Cumplen además los de
// [common]: un [*WSFEError] es un [common.ErrService] y los dos son
// [common.ErrArca].
var (
	ErrWSFE              error = centinela("ARCA_WSFE_ERROR")
	ErrResultadoIncierto error = centinela("ARCA_RESULTADO_INCIERTO")

	ErrResultadoInciertoExpo error = centinela("ARCA_RESULTADO_INCIERTO_EXPO")
	ErrConflictoExpo         error = centinela("ARCA_CONFLICTO_EXPO")
)

type centinela string

func (c centinela) Error() string { return string(c) }

// WSFEError son los errores con los que ARCA respondió un pedido. En una
// emisión significa que rechazó el pedido: no se emitió nada.
//
// No llegan como WSFEError los errores internos de ARCA (500, 501, 502), que
// no garantizan nada y en una emisión son un [*ResultadoIncierto]; los de
// autenticación (600, 601), que son un [*common.AuthError] con el WSFEError
// como causa; ni el rechazo de un comprobante puntual, que es un
// [*common.RechazoError].
//
// Es un [*common.ServiceError]: errors.As con un **ServiceError también lo
// encuentra.
type WSFEError struct {
	common.ServiceError
}

func newWSFEError(servicio string, errs []common.ServiceErrorDetail) *WSFEError {
	return &WSFEError{common.ServiceError{
		Message: servicio + " Error: " + soap.FormatServiceErrors(errs),
		Errors:  errs,
	}}
}

// Code devuelve el código estable del error.
func (e *WSFEError) Code() string { return "ARCA_WSFE_ERROR" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *WSFEError) Is(target error) bool {
	return target == ErrWSFE || e.ServiceError.Is(target) //nolint:errorlint // comparación por identidad dentro de un método Is
}

// As permite que errors.As con un **common.ServiceError encuentre el
// ServiceError de e.
func (e *WSFEError) As(target any) bool {
	if p, ok := target.(**common.ServiceError); ok {
		*p = &e.ServiceError
		return true
	}
	return false
}

// TieneCodigo dice si ARCA devolvió el código de error indicado.
func (e *WSFEError) TieneCodigo(code int) bool { return tieneCodigo(e.Errors, code) }

func tieneCodigo(errs []common.ServiceErrorDetail, codes ...int) bool {
	return slices.ContainsFunc(errs, func(d common.ServiceErrorDetail) bool { return slices.Contains(codes, d.Code) })
}

// authErrorDe convierte un error de autenticación que ARCA devolvió en el
// bloque de errores en un AuthError, con el WSFEError como causa. No es
// reintentable y no borra el ticket: WSAA no emite otro mientras el actual siga
// vigente, y el 600 también se usa cuando la CUIT no está en las relaciones del
// certificado (el ticket sigue sirviendo para otras CUIT).
func authErrorDe(e *WSFEError, codigosAuth []int) *common.AuthError {
	i := max(0, slices.IndexFunc(e.Errors, func(d common.ServiceErrorDetail) bool { return slices.Contains(codigosAuth, d.Code) }))
	codigo := e.Errors[i].RawCode
	if codigo == "" {
		codigo = strconv.Itoa(e.Errors[i].Code)
	}
	return common.NewAuthError(
		e.Message+". Revisar el certificado, la relación con el servicio en ARCA y la CUIT representada.",
		common.AuthErrorOptions{Cause: e, FaultCode: codigo},
	)
}

// Operaciones que pueden rechazar un comprobante, como aparecen en Operacion de
// [*ResultadoIncierto] y de [*common.RechazoError].
const (
	OperacionCAE           = "FECAESolicitar"
	OperacionCAEA          = "FECAEARegInformativo"
	OperacionConsultar     = "FECompConsultar"
	OperacionSinMovimiento = "FECAEASinMovimientoInformar"
	OperacionExpo          = "FEXAuthorize"
)

// ResultadoIncierto indica que no se sabe si ARCA emitió el comprobante: hubo
// un timeout, un error de red o un HTTP 5xx, la llamada se canceló después de
// enviarse, o la respuesta no se pudo interpretar. El SDK no reintenta las
// emisiones.
//
// Para resolverlo, pasá Intento a [Client.Recuperar], que dice si quedó
// autorizado, si no se emitió (y se puede reintentar con el mismo número) o si
// hay un conflicto.
type ResultadoIncierto struct {
	Message string
	// Operacion es la operación que quedó incierta: [OperacionCAE] u
	// [OperacionCAEA].
	Operacion string
	// Intento son los datos del primer comprobante enviado.
	Intento Intento
	// Intentos son los de todos los comprobantes del pedido: más de uno solo en
	// un lote de [Client.SolicitarCAE] o [Client.RegistrarCAEA].
	Intentos []Intento
	Cause    error
}

// newResultadoIncierto requiere al menos un intento.
func newResultadoIncierto(operacion string, intentos []Intento, cause error) *ResultadoIncierto {
	i := intentos[0]
	return &ResultadoIncierto{
		Message: fmt.Sprintf("Resultado incierto de %s para el comprobante %d-%d-%d%s. "+
			"No se reintentó. Usar Recuperar con el Intento del error para saber si quedó autorizado.",
			operacion, i.CbteTipo, i.PtoVta, i.CbteNro, dosPuntos(cause)),
		Operacion: operacion,
		Intento:   i,
		Intentos:  intentos,
		Cause:     cause,
	}
}

// Error devuelve el mensaje.
func (e *ResultadoIncierto) Error() string { return e.Message }

// Unwrap devuelve la causa, salvo que sea un [*WSFEError] (un error interno de
// ARCA): ese error solo se ve en Cause, porque quien lo busca con errors.As
// entiende que el comprobante no se emitió.
func (e *ResultadoIncierto) Unwrap() error { return causaVisible(e.Cause) }

func causaVisible(cause error) error {
	if _, ok := cause.(*WSFEError); ok { //nolint:errorlint // la causa la arma el paquete, sin envolver
		return nil
	}
	return cause
}

// dosPuntos devuelve ": " y el mensaje de la causa, o "" si no hay.
func dosPuntos(cause error) string {
	if cause == nil {
		return ""
	}
	return ": " + cause.Error()
}

// Code devuelve el código estable del error.
func (e *ResultadoIncierto) Code() string { return "ARCA_RESULTADO_INCIERTO" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ResultadoIncierto) Is(target error) bool {
	return target == ErrResultadoIncierto || target == common.ErrArca //nolint:errorlint // ídem
}

// ResultadoInciertoExpo indica que no se sabe si ARCA autorizó un comprobante de
// exportación, por los mismos motivos que [*ResultadoIncierto].
//
// WSFEX lo resuelve con un reenvío: si el mismo pedido, con el mismo ID, ya
// estaba autorizado, devuelve el CAE original sin duplicar nada. Se reenvía con
// [Client.FacturarExpo], copiando el ID, el CbteNro y la Fecha de Intento en el
// mismo comprobante, o con [Client.AutorizarExpo] y Solicitud. No hay que usar
// otro ID ni otro número: se podría autorizar otro comprobante.
type ResultadoInciertoExpo struct {
	Message string
	Intento IntentoExpo
	// Solicitud es el pedido que se envió.
	Solicitud SolicitudExpo
	Cause     error
}

func newResultadoInciertoExpo(s *SolicitudExpo, cause error) *ResultadoInciertoExpo {
	return &ResultadoInciertoExpo{
		Message: fmt.Sprintf("Resultado incierto de %s (Id %d) para el comprobante %d-%d-%d%s. No se reintentó. "+
			`Reenviar la misma solicitud con el mismo Id (WSFEX responde Reproceso="S" si ya estaba autorizada).`,
			OperacionExpo, s.ID, s.CbteTipo, s.PuntoVta, s.CbteNro, dosPuntos(cause)),
		Intento:   IntentoExpo{ID: s.ID, CbteNro: s.CbteNro, Fecha: s.FechaCbte},
		Solicitud: *s,
		Cause:     cause,
	}
}

// Error devuelve el mensaje.
func (e *ResultadoInciertoExpo) Error() string { return e.Message }

// Unwrap devuelve la causa, salvo que sea un [*WSFEError] (ver
// [ResultadoIncierto.Unwrap]).
func (e *ResultadoInciertoExpo) Unwrap() error { return causaVisible(e.Cause) }

// Code devuelve el código estable del error.
func (e *ResultadoInciertoExpo) Code() string { return "ARCA_RESULTADO_INCIERTO_EXPO" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ResultadoInciertoExpo) Is(target error) bool {
	return target == ErrResultadoInciertoExpo || target == common.ErrArca //nolint:errorlint // ídem
}

// ConflictoExpo indica que otro pedido ya había usado el ID, que es único por
// CUIT: WSFEX devolvió la respuesta de ese otro en lugar de autorizar este. Pasa
// si dos emisiones de la misma CUIT corren a la vez o si se reutiliza un ID.
//
// El comprobante de Solicitud no se autorizó: se puede volver a emitir con otro
// ID.
type ConflictoExpo struct {
	Message string
	// Solicitud es el pedido que se envió.
	Solicitud SolicitudExpo
	// Respuesta es la del pedido que ya usaba el ID.
	Respuesta *RespuestaExpo
}

func newConflictoExpo(s *SolicitudExpo, r *RespuestaExpo, detalle string) *ConflictoExpo {
	return &ConflictoExpo{
		Message: fmt.Sprintf("%s: el Id %d ya fue usado (%s). WSFEX devolvió el comprobante %d-%d-%d; el %d-%d-%d no se autorizó. "+
			"Reintentar con otro Id (UltimoIDExpo + 1) y serializar las emisiones por CUIT.",
			OperacionExpo, s.ID, detalle, r.CbteTipo, r.PuntoVta, r.CbteNro, s.CbteTipo, s.PuntoVta, s.CbteNro),
		Solicitud: *s,
		Respuesta: r,
	}
}

// Error devuelve el mensaje.
func (e *ConflictoExpo) Error() string { return e.Message }

// Code devuelve el código estable del error.
func (e *ConflictoExpo) Code() string { return "ARCA_CONFLICTO_EXPO" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ConflictoExpo) Is(target error) bool {
	return target == ErrConflictoExpo || target == common.ErrArca //nolint:errorlint // ídem
}

// sinResultadosComoVacio devuelve nil si err son solo errores de ARCA con los
// códigos indicados (los de una consulta sin resultados); si no, err.
func sinResultadosComoVacio(err error, codigos ...int) error {
	var e *WSFEError
	if !errors.As(err, &e) {
		return err
	}
	for _, d := range e.Errors {
		if !slices.Contains(codigos, d.Code) {
			return err
		}
	}
	return nil
}
