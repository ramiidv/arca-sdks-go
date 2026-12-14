package mtxca

import (
	"context"
	"fmt"
	"slices"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Autorizar pide el CAE de un comprobante. Antes de enviarlo valida las reglas
// del manual de WSMTXCA (ver [Client.Validar]). Nunca se reintenta. Si no
// devuelve un comprobante autorizado, el error puede ser:
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA rechazó el comprobante, con los motivos en
//     Errors. Si [RequiereRecuperacion] es true, el número puede estar usado:
//     resolvelo con [Client.Recuperar].
//   - [*common.ServiceError]: ARCA rechazó el pedido, o la consulta del último
//     número.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso.
//   - [*ResultadoIncierto]: no se sabe si se emitió. Resolvelo con
//     [Client.Recuperar].
//   - [*common.SoapError] con Uncertain en false: ARCA no procesó el pedido.
func (c *Client) Autorizar(ctx context.Context, cbte Comprobante) (*ComprobanteAutorizado, error) {
	return c.autorizar(ctx, OperacionCAE, cbte, (*reglas).cae)
}

// AutorizarSinReglas es [Client.Autorizar] sin las reglas del manual: valida solo
// el formato de los campos y los CUIT. Sirve para un caso que ARCA acepta y el
// SDK rechaza.
func (c *Client) AutorizarSinReglas(ctx context.Context, cbte Comprobante) (*ComprobanteAutorizado, error) {
	return c.autorizar(ctx, OperacionCAE, cbte, nil)
}

// AutorizarAjusteIVA pide el CAE de un ajuste de IVA: una nota de débito o de
// crédito A, B o M con sus propias reglas (por ejemplo, ImporteSubtotal en 0).
// Valida solo el formato de los campos y los CUIT. Devuelve los mismos errores
// que [Client.Autorizar].
func (c *Client) AutorizarAjusteIVA(ctx context.Context, cbte Comprobante) (*ComprobanteAutorizado, error) {
	return c.autorizar(ctx, OperacionAjusteIVA, cbte, nil)
}

func (c *Client) autorizar(ctx context.Context, operacion string, cbte Comprobante, aplicar func(*reglas)) (*ComprobanteAutorizado, error) {
	numerar := cbte.NumeroComprobante == 0
	if numerar {
		cbte.NumeroComprobante = 1
	}
	// Un dato inválido no gasta una consulta.
	params, err := c.codificar(&cbte, false, aplicar)
	if err != nil {
		return nil, err
	}
	if numerar {
		ultimo, err := c.UltimoComprobante(ctx, cbte.NumeroPuntoVenta, cbte.CodigoTipoComprobante)
		if err != nil {
			return nil, err
		}
		cbte.NumeroComprobante = ultimo + 1
		if params, err = c.codificar(&cbte, false, nil); err != nil {
			return nil, err
		}
	}
	res, r, err := emitir[autorizarResp](ctx, c, operacion, []*xmlutil.Element{{Name: "comprobanteCAERequest", Children: params}}, new(cbte.Intento()))
	if err != nil {
		return nil, err
	}
	a := res.Comprobante
	cbte.CodigoTipoComprobante, cbte.NumeroPuntoVenta, cbte.NumeroComprobante = a.CodigoTipoComprobante, a.NumeroPuntoVenta, a.NumeroComprobante
	cbte.FechaEmision = a.FechaEmision
	cbte.CodigoTipoAutorizacion, cbte.CodigoAutorizacion, cbte.FechaVencimiento = "E", a.CAE, a.FechaVencimientoCAE
	return &ComprobanteAutorizado{Comprobante: cbte, Resultado: r.Resultado, Observaciones: r.Observaciones, Evento: r.Evento}, nil
}

// emitir llama a una operación de emisión, que nunca se reintenta, y decodifica
// la respuesta de una operación aprobada en un T. Un rechazo es un
// *common.RechazoError; errores sin resultado, un *common.ServiceError; una
// respuesta que no permite saber el resultado, un *common.ResponseError con
// Uncertain. Con intento (el del comprobante enviado), los errores inciertos son
// un *ResultadoIncierto.
func emitir[T any](ctx context.Context, c *Client, operacion string, params []*xmlutil.Element, intento *Intento) (*T, *resultadoResp, error) {
	// Un error del ticket nunca es incierto: todavía no se envió nada.
	params, err := c.conAuth(ctx, params)
	if err != nil {
		return nil, nil, err
	}
	out, r, err := enviar[T](ctx, c, operacion, params)
	if err != nil && intento != nil && esIncierto(err) {
		err = newResultadoIncierto(operacion, *intento, err)
	}
	return out, r, err
}

func enviar[T any](ctx context.Context, c *Client, operacion string, params []*xmlutil.Element) (*T, *resultadoResp, error) {
	res, err := c.llamar(ctx, operacion, params, soap.Emision)
	if err != nil {
		return nil, nil, err
	}
	opts := schema.DecodeOptions{Emision: true, OmitEmptyLists: true}
	r := new(resultadoResp)
	if err := schema.Decode(res, r, operacion, opts); err != nil {
		return nil, nil, err
	}
	switch r.Resultado {
	case "A", "O":
	case "R":
		return nil, nil, rechazo(operacion, r)
	case "":
		if err := erroresDe(res, operacion); err != nil {
			return nil, nil, err
		}
		return nil, nil, &common.ResponseError{Message: "Respuesta inválida: falta " + operacion + ".resultado", Uncertain: true}
	default:
		return nil, nil, &common.ResponseError{
			Message:   fmt.Sprintf("Respuesta inválida: valor %q inesperado en %s.resultado", r.Resultado, operacion),
			Uncertain: true,
		}
	}
	out := new(T)
	if err := schema.Decode(res, out, operacion, opts); err != nil {
		return nil, nil, err
	}
	return out, r, nil
}

// rechazo es el error de una emisión con resultado "R". El mensaje lista los
// errores o, si no vino ninguno, las observaciones.
func rechazo(operacion string, r *resultadoResp) error {
	errs, obs := detalles(r.Errores), detalles(r.Observaciones)
	motivos := errs
	if len(motivos) == 0 {
		motivos = obs
	}
	msg := "WSMTXCA " + operacion + ": rechazado"
	if len(motivos) > 0 {
		msg += ": " + soap.FormatServiceErrors(motivos)
	}
	return &common.RechazoError{
		ServiceError:  common.ServiceError{Message: msg, Errors: errs},
		Observaciones: obs,
		Operacion:     operacion,
	}
}

func detalles(l []CodigoDescripcion) []common.ServiceErrorDetail {
	var out []common.ServiceErrorDetail
	for _, d := range l {
		out = append(out, common.ServiceErrorDetail{Code: d.Codigo, Msg: d.Descripcion})
	}
	return out
}

// Validar controla, sin enviarlo ni usar la red, un comprobante para autorizar
// con CAE: el formato de los campos y las reglas del manual de WSMTXCA por las
// que ARCA lo rechazaría (importes, ítems, receptor, fechas, moneda, FCE y
// comprobantes asociados, entre otras). Devuelve un [*common.ValidationError] con
// todos los problemas. El mensaje de cada regla lleva el código de la validación.
func (c *Client) Validar(cbte Comprobante) error {
	if cbte.NumeroComprobante == 0 {
		cbte.NumeroComprobante = 1
	}
	_, err := c.codificar(&cbte, false, (*reglas).cae)
	return err
}

// codificar valida un comprobante y lo arma con los elementos en el orden que
// pide ARCA. caea dice si es para informar con CAEA. Las reglas (nil: ninguna)
// se controlan solo si el formato de los campos es válido.
func (c *Client) codificar(cbte *Comprobante, caea bool, aplicar func(*reglas)) ([]*xmlutil.Element, error) {
	cc := *cbte
	cc.NumeroDocumento = sinGuiones(cc.NumeroDocumento)
	cc.Compradores = slices.Clone(cc.Compradores)
	for i := range cc.Compradores {
		cc.Compradores[i].NumeroDocumento = sinGuiones(cc.Compradores[i].NumeroDocumento)
	}
	return schema.Encode(cc, "comprobante", func(errs *[]common.ValidationErrorDetail) {
		r := &reglas{c: &cc, cuit: c.CUIT(), tope: c.tope}
		r.autorizacion(caea)
		r.documentos()
		if aplicar != nil && len(*errs) == 0 && len(r.errs) == 0 {
			aplicar(r)
		}
		*errs = append(*errs, r.errs...)
	})
}

// EstadoRecuperacion es lo que se sabe de un intento de emisión después de
// consultar a ARCA.
type EstadoRecuperacion string

// Estados de un intento.
const (
	// Autorizado: ARCA tiene el comprobante con los datos del intento.
	Autorizado EstadoRecuperacion = "autorizado"
	// NoEmitido: ARCA no tiene ese número. Reintentar con el mismo número es
	// seguro.
	NoEmitido EstadoRecuperacion = "no_emitido"
	// Conflicto: el número existe, pero con otros datos: lo usó otra emisión.
	Conflicto EstadoRecuperacion = "conflicto"
)

// Recuperacion es el resultado de [Client.Recuperar].
type Recuperacion struct {
	Estado EstadoRecuperacion
	// Comprobante es el que tiene ARCA con ese número, si Estado es [Autorizado]
	// o [Conflicto].
	Comprobante *ComprobanteAutorizado
}

// Recuperar resuelve un [*ResultadoIncierto]: consulta a ARCA si el comprobante
// de un intento quedó autorizado, o informado si era con CAEA. Solo hace
// consultas.
//
// Si el último número de ARCA es menor que el del intento, no se emitió. Si no,
// compara el importe total (con una tolerancia de 0,01), el documento del
// receptor y, si el intento la tiene, la fecha.
//
// Después de un timeout conviene esperar unos segundos antes de llamar: ARCA
// puede seguir procesando el pedido original.
func (c *Client) Recuperar(ctx context.Context, intento Intento) (*Recuperacion, error) {
	ultimo, err := c.UltimoComprobante(ctx, intento.NumeroPuntoVenta, intento.CodigoTipoComprobante)
	if err != nil {
		return nil, err
	}
	if ultimo < intento.NumeroComprobante {
		return &Recuperacion{Estado: NoEmitido}, nil
	}
	cbte, err := c.ConsultarComprobante(ctx, intento.NumeroPuntoVenta, intento.CodigoTipoComprobante, intento.NumeroComprobante)
	if err != nil {
		return nil, err
	}
	if !intento.coincide(&cbte.Comprobante) {
		return &Recuperacion{Estado: Conflicto, Comprobante: cbte}, nil
	}
	if cbte.CodigoAutorizacion == "" {
		return nil, &common.ResponseError{Message: fmt.Sprintf("consultarComprobante: el comprobante %d-%d-%d no tiene codigoAutorizacion",
			cbte.CodigoTipoComprobante, cbte.NumeroPuntoVenta, cbte.NumeroComprobante)}
	}
	return &Recuperacion{Estado: Autorizado, Comprobante: cbte}, nil
}
