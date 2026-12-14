package mtxca

import (
	"context"

	"github.com/ramiidv/arca-sdks-go/common"
)

// TiposComprobante devuelve los tipos de comprobante.
func (c *Client) TiposComprobante(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarTiposComprobante", func(r *tiposComprobanteResp) []CodigoDescripcion { return r.Items })
}

// TiposDocumento devuelve los tipos de documento.
func (c *Client) TiposDocumento(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarTiposDocumento", func(r *tiposDocumentoResp) []CodigoDescripcion { return r.Items })
}

// AlicuotasIVA devuelve las alícuotas de IVA.
func (c *Client) AlicuotasIVA(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarAlicuotasIVA", func(r *alicuotasIVAResp) []CodigoDescripcion { return r.Items })
}

// CondicionesIVA devuelve las condiciones de IVA de los ítems.
func (c *Client) CondicionesIVA(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarCondicionesIVA", func(r *condicionesIVAResp) []CodigoDescripcion { return r.Items })
}

// CondicionesIVAReceptor devuelve las condiciones frente al IVA del receptor que
// admite un tipo de comprobante (RG 5616).
func (c *Client) CondicionesIVAReceptor(ctx context.Context, tipo CbteTipo) ([]CodigoDescripcion, error) {
	r, err := consultar[condicionesReceptorResp](ctx, c, "consultarCondicionesIVAReceptor", "consultaCondicionesIVAReceptorRequest",
		condicionesReceptorReq{CodigoTipoComprobante: tipo})
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// UnidadesMedida devuelve las unidades de medida.
func (c *Client) UnidadesMedida(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarUnidadesMedida", func(r *unidadesMedidaResp) []CodigoDescripcion { return r.Items })
}

// TiposTributo devuelve los tipos de tributo.
func (c *Client) TiposTributo(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarTiposTributo", func(r *tiposTributoResp) []CodigoDescripcion { return r.Items })
}

// TiposDatosAdicionales devuelve los tipos de datos adicionales.
func (c *Client) TiposDatosAdicionales(ctx context.Context) ([]CodigoDescripcion, error) {
	return tabla(ctx, c, "consultarTiposDatosAdicionales", func(r *tiposDatosAdicionalesResp) []CodigoDescripcion { return r.Items })
}

// Monedas devuelve las monedas.
func (c *Client) Monedas(ctx context.Context) ([]Moneda, error) {
	return tabla(ctx, c, "consultarMonedas", func(r *monedasResp) []Moneda { return r.Items })
}

// Actividades devuelve las actividades vigentes del emisor.
func (c *Client) Actividades(ctx context.Context) ([]ActividadVigente, error) {
	return tabla(ctx, c, "consultarActividadesVigentes", func(r *actividadesResp) []ActividadVigente { return r.Items })
}

// PuntosVenta devuelve los puntos de venta del emisor habilitados para WSMTXCA.
func (c *Client) PuntosVenta(ctx context.Context) ([]PuntoVenta, error) {
	return tabla(ctx, c, "consultarPuntosVenta", func(r *puntosVentaResp) []PuntoVenta { return r.Items })
}

// PuntosVentaCAE devuelve los puntos de venta habilitados para emitir con CAE.
func (c *Client) PuntosVentaCAE(ctx context.Context) ([]PuntoVenta, error) {
	return tabla(ctx, c, "consultarPuntosVentaCAE", func(r *puntosVentaResp) []PuntoVenta { return r.Items })
}

// PuntosVentaCAEA devuelve los puntos de venta habilitados para emitir con CAEA.
func (c *Client) PuntosVentaCAEA(ctx context.Context) ([]PuntoVenta, error) {
	return tabla(ctx, c, "consultarPuntosVentaCAEA", func(r *puntosVentaResp) []PuntoVenta { return r.Items })
}

// Cotizacion devuelve la cotización de una moneda para una fecha. Con fecha en su
// valor cero, la de hoy.
func (c *Client) Cotizacion(ctx context.Context, moneda string, fecha common.Fecha) (*Cotizacion, error) {
	if fecha.IsZero() {
		fecha = common.FechaDe(c.WSAA().Now())
	}
	r, err := consultar[cotizacionResp](ctx, c, "consultarCotizacionMoneda", "", cotizacionReq{CodigoMoneda: moneda, FechaCotizacion: fecha})
	if err != nil {
		return nil, err
	}
	return &Cotizacion{CodigoMoneda: moneda, Fecha: fecha, Valor: r.Valor, Evento: r.Evento}, nil
}

// tabla consulta una tabla sin parámetros. items saca la lista de la respuesta.
func tabla[R, T any](ctx context.Context, c *Client, method string, items func(*R) []T) ([]T, error) {
	r, err := consultar[R](ctx, c, method, "", nil)
	if err != nil {
		return nil, err
	}
	return items(r), nil
}
