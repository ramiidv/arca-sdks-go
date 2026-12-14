package mtxca

import (
	"errors"
	"fmt"
	"slices"

	"github.com/ramiidv/arca-sdks-go/common"
)

// ErrResultadoIncierto es el centinela de [*ResultadoIncierto], para
// [errors.Is]. Un ResultadoIncierto es además un [common.ErrArca].
var ErrResultadoIncierto error = centinela("ARCA_RESULTADO_INCIERTO")

type centinela string

func (c centinela) Error() string { return string(c) }

// Operaciones de emisión, como aparecen en Operacion de [*ResultadoIncierto] y de
// [*common.RechazoError].
const (
	OperacionCAE               = "autorizarComprobante"
	OperacionAjusteIVA         = "autorizarAjusteIVA"
	OperacionCAEA              = "informarComprobanteCAEA"
	OperacionAjusteIVACAEA     = "informarAjusteIVACAEA"
	OperacionNoUtilizado       = "informarCAEANoUtilizado"
	OperacionNoUtilizadoPtoVta = "informarCAEANoUtilizadoPtoVta"
)

// Códigos de error de ARCA que distingue el SDK.
const (
	// CodigoNumeroNoCorrelativo: el número no es el siguiente al último
	// autorizado.
	CodigoNumeroNoCorrelativo = 102
	// CodigoSolicitudConcurrente: ARCA ya estaba procesando otra solicitud del
	// mismo punto de venta y tipo.
	CodigoSolicitudConcurrente = 135

	// codigoSinComprobantes: no hay comprobantes para el punto de venta y el
	// tipo.
	codigoSinComprobantes = 1502
)

// ResultadoIncierto indica que no se sabe si ARCA registró el comprobante: hubo
// un timeout, un error de red o un HTTP 5xx, la llamada se canceló después de
// enviarse, o la respuesta no se pudo interpretar. El SDK no reintenta las
// emisiones.
//
// Para resolverlo, pasá Intento a [Client.Recuperar], que dice si quedó
// autorizado, si no se emitió (y se puede reintentar con el mismo número) o si
// hay un conflicto.
type ResultadoIncierto struct {
	Message string
	// Operacion es la operación que quedó incierta, por ejemplo [OperacionCAE].
	Operacion string
	// Intento son los datos del comprobante enviado.
	Intento Intento
	Cause   error
}

// esIncierto dice si ARCA pudo haber procesado un pedido que terminó en err.
func esIncierto(err error) bool {
	if s, ok := errors.AsType[*common.SoapError](err); ok {
		return s.Uncertain
	}
	r, ok := errors.AsType[*common.ResponseError](err)
	return ok && r.Uncertain
}

func newResultadoIncierto(operacion string, i Intento, cause error) *ResultadoIncierto {
	return &ResultadoIncierto{
		Message: fmt.Sprintf("Resultado incierto de %s para el comprobante %d-%d-%d: %v. "+
			"No se reintentó. Usar Recuperar con el Intento del error para saber si quedó autorizado.",
			operacion, i.CodigoTipoComprobante, i.NumeroPuntoVenta, i.NumeroComprobante, cause),
		Operacion: operacion,
		Intento:   i,
		Cause:     cause,
	}
}

// Error devuelve el mensaje.
func (e *ResultadoIncierto) Error() string { return e.Message }

// Unwrap devuelve la causa.
func (e *ResultadoIncierto) Unwrap() error { return e.Cause }

// Code devuelve el código estable del error.
func (e *ResultadoIncierto) Code() string { return "ARCA_RESULTADO_INCIERTO" }

// Is dice si target es el centinela de este tipo de error o de uno más general.
func (e *ResultadoIncierto) Is(target error) bool {
	return target == ErrResultadoIncierto || target == common.ErrArca //nolint:errorlint // comparación por identidad dentro de un método Is
}

// RequiereRecuperacion dice si el error de una autorización con CAE indica que el
// número puede estar usado: ARCA rechazó este envío, pero un intento anterior con
// el mismo número pudo haberse autorizado. Resolvelo con [Client.Recuperar]
// antes de dar el comprobante por rechazado.
//
// Es true con los errores [CodigoNumeroNoCorrelativo] y
// [CodigoSolicitudConcurrente]. Con cualquier otro error es false.
func RequiereRecuperacion(err error) bool {
	r, ok := errors.AsType[*common.RechazoError](err)
	return ok && (r.Operacion == OperacionCAE || r.Operacion == OperacionAjusteIVA) &&
		slices.ContainsFunc(r.Errors, func(d common.ServiceErrorDetail) bool {
			return d.Code == CodigoNumeroNoCorrelativo || d.Code == CodigoSolicitudConcurrente
		})
}

// soloCodigo dice si err son solo errores de ARCA con el código indicado.
func soloCodigo(err error, codigo int) bool {
	e, ok := errors.AsType[*common.ServiceError](err)
	return ok && !slices.ContainsFunc(e.Errors, func(d common.ServiceErrorDetail) bool { return d.Code != codigo })
}
