package facturacion

import (
	"context"
	"fmt"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// SolicitarCAEA pide un CAEA para una quincena: periodo es AAAAMM y orden, 1 o
// 2. Si ya existe, ARCA devuelve un error: usá [Client.ConsultarCAEA].
func (c *Client) SolicitarCAEA(ctx context.Context, periodo string, orden int) (*CAEA, error) {
	return c.caea(ctx, "FECAEASolicitar", periodo, orden)
}

// ConsultarCAEA devuelve el CAEA de una quincena: periodo es AAAAMM y orden, 1 o
// 2.
func (c *Client) ConsultarCAEA(ctx context.Context, periodo string, orden int) (*CAEA, error) {
	return c.caea(ctx, "FECAEAConsultar", periodo, orden)
}

func (c *Client) caea(ctx context.Context, method, periodo string, orden int) (*CAEA, error) {
	r, err := consultar[caeaResp](ctx, c, c.wsfe, method, caeaReq{Periodo: periodo, Orden: orden})
	if err != nil {
		return nil, err
	}
	if r.CAEA == nil {
		return nil, sinCampo(method, "ResultGet.CAEA")
	}
	r.CAEA.Eventos = r.Eventos
	return r.CAEA, nil
}

// RegistrarCAEA informa uno o más comprobantes ya armados que se emitieron con
// CAEA (FECAEARegInformativo). Nunca se reintenta.
//
// Devuelve la respuesta tal cual: el rechazo de un comprobante no es un error
// sino un detalle con Resultado "R". Los errores son los de
// [Client.SolicitarCAE].
func (c *Client) RegistrarCAEA(ctx context.Context, sol SolicitudCAEA) (*RespuestaCAEA, error) {
	if err := validarCabecera(sol.PtoVta, sol.CbteTipo, len(sol.Detalles)); err != nil {
		return nil, err
	}
	cc := c.contextoCAEA()
	intentos := make([]Intento, len(sol.Detalles))
	for i := range sol.Detalles {
		d := &sol.Detalles[i]
		if err := cc.validarDetalle(i, &d.Detalle, sol.CbteTipo); err != nil {
			return nil, err
		}
		f := fmt.Sprintf("detalles[%d].", i)
		if d.CAEA == "" {
			return nil, invalido(f+"caea", nil, "caea es requerido")
		}
		if d.CbteFchHsGen == "" {
			return nil, invalido(f+"cbteFchHsGen", nil, "cbteFchHsGen (yyyymmddhhmmss) es requerido desde la RG 5782 (validación 1440)")
		}
		if err := validarFechaHora(f+"cbteFchHsGen", d.CbteFchHsGen); err != nil {
			return nil, err
		}
		intentos[i] = d.Intento(sol.PtoVta, sol.CbteTipo)
	}
	req := feCAEARegInfReq{
		Cabecera: cabeceraPedido{CantReg: len(sol.Detalles), PtoVta: sol.PtoVta, CbteTipo: sol.CbteTipo},
		Detalles: sol.Detalles,
	}
	out := new(RespuestaCAEA)
	if err := c.emitir(ctx, "FECAEARegInformativo", "FeCAEARegInfReq", req, intentos, out); err != nil {
		return nil, err
	}
	if out.Cabecera == nil || len(out.Detalles) == 0 {
		return nil, sinDetalle(OperacionCAEA, intentos)
	}
	return out, nil
}

// FacturarCAEA informa un comprobante emitido en contingencia con un CAEA.
// Calcula los importes y el IVA como [Client.Facturar] y devuelve los mismos
// errores; con la validación 703, [RequiereRecuperacion] es true: el número ya
// se informó.
//
// generado es cuándo se generó el comprobante (RG 5782). Si cbte no lleva
// Fecha, se usa la de generado, nunca la del informe.
//
// No controla Config.MontoIdentificacionConsumidorFinal: el comprobante ya se
// emitió.
func (c *Client) FacturarCAEA(ctx context.Context, caea string, cbte Comprobante, generado time.Time) (*Factura, error) {
	if !catorceDigitosRE.MatchString(caea) {
		return nil, invalido("caea", caea, "caea debe tener 14 dígitos")
	}
	if generado.IsZero() {
		return nil, invalido("generado", nil,
			"generado (CbteFchHsGen) es requerido: fecha y hora en que se generó el comprobante de contingencia (RG 5782)")
	}
	if cbte.Fecha.IsZero() {
		cbte.Fecha = common.FechaDe(generado)
	}
	armado, err := c.preparar(ctx, c.contextoCAEA(), &cbte)
	if err != nil {
		return nil, err
	}
	res, err := c.RegistrarCAEA(ctx, SolicitudCAEA{PtoVta: cbte.PtoVta, CbteTipo: cbte.CbteTipo, Detalles: []DetalleCAEA{
		{Detalle: armado.Detalle, CAEA: caea, CbteFchHsGen: formatFechaHora(generado)},
	}})
	if err != nil {
		return nil, err
	}
	det := res.Detalles[0]
	if det.CAEA == "" {
		det.CAEA = caea
	}
	f, err := resultadoEmision(OperacionCAEA, armado, res.Cabecera, det.DetalleRespuesta, det.CAEA, res.Eventos)
	if err != nil {
		return nil, err
	}
	f.TipoCodAut = "A"
	return f, nil
}

// InformarSinMovimientoCAEA informa que un punto de venta no tuvo movimientos
// con un CAEA. Nunca se reintenta.
//
// Si ARCA lo rechaza devuelve un [*common.RechazoError]. Un [*common.SoapError]
// o un [*common.ResponseError] con Uncertain en true indica que no se sabe si
// quedó informado: verificalo con [Client.ConsultarSinMovimientoCAEA].
func (c *Client) InformarSinMovimientoCAEA(ctx context.Context, caea string, ptoVta int) (*RespuestaSinMovimiento, error) {
	const method = "FECAEASinMovimientoInformar"
	params, err := schema.Encode(sinMovInformarReq{PtoVta: ptoVta, CAEA: caea}, method, nil)
	if err != nil {
		return nil, err
	}
	auth, err := c.auth(ctx, c.wsfe)
	if err != nil {
		return nil, err
	}
	res, err := c.wsfe.llamar(ctx, method, append([]*xmlutil.Element{auth}, params...), soap.Emision)
	if err != nil {
		return nil, err
	}
	if e := erroresDe(res); e != nil && tieneCodigo(e.Errors, erroresInternosWSFE...) {
		// Sin Cause: un *WSFEError en la cadena se leería como "no se informó".
		return nil, &common.SoapError{
			Message:   method + ": error interno de ARCA, no se sabe si quedó informado: " + e.Message,
			Uncertain: true,
		}
	}
	if err := errorWSFE(res); err != nil {
		return nil, err
	}
	out := new(RespuestaSinMovimiento)
	err = schema.Decode(res, out, method, schema.DecodeOptions{Emision: true, OmitEmptyLists: true})
	switch {
	case err != nil || (out.Resultado != "A" && out.Resultado != "R"):
		return nil, &common.ResponseError{Message: "Respuesta de " + method + " sin Resultado", Uncertain: true, Cause: err}
	case out.Resultado == "R":
		// La respuesta no trae observaciones: los avisos vienen en los eventos.
		return nil, newRechazo(OperacionSinMovimiento, fmt.Sprintf(
			"%s: ARCA rechazó el informe sin movimiento del CAEA %s (punto de venta %d)", method, caea, ptoVta), out.Eventos)
	}
	return out, nil
}

// ConsultarSinMovimientoCAEA devuelve los informes "sin movimiento" de un CAEA
// para un punto de venta, o nil si no hay ninguno.
func (c *Client) ConsultarSinMovimientoCAEA(ctx context.Context, caea string, ptoVta int) ([]SinMovimiento, error) {
	r, err := consultar[sinMovConsResp](ctx, c, c.wsfe, "FECAEASinMovimientoConsultar", sinMovConsultarReq{CAEA: caea, PtoVta: ptoVta})
	if err != nil {
		return nil, sinResultadosComoVacio(err, sinMovimientos, sinResultados)
	}
	return r.Items, nil
}
