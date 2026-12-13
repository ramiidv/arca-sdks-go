package facturacion

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// paramCache guarda las tablas de parámetros. Las consultas simultáneas de la
// misma tabla comparten un solo pedido; los errores no se guardan.
type paramCache struct {
	ttl time.Duration // negativo: sin caché
	mu  sync.Mutex
	m   map[string]*paramEntry
}

type paramEntry struct {
	expira time.Time
	listo  chan struct{} // se cierra cuando data y err ya están
	data   any           // []T
	err    error
}

// conCache devuelve la tabla key, del caché o con consulta. El pedido
// compartido no depende de ctx: si quien llama cancela, deja de esperar sin
// cortar a los demás.
func conCache[T any](ctx context.Context, pc *paramCache, key string, consulta func(context.Context) ([]T, error)) ([]T, error) {
	if pc.ttl < 0 {
		return consulta(ctx)
	}
	abortada := func() error {
		return &common.SoapError{Message: "Consulta de parámetros (" + key + ") abortada", Aborted: true, Cause: context.Cause(ctx)}
	}
	if ctx.Err() != nil {
		return nil, abortada()
	}
	e := pc.entry(key, func(e *paramEntry) {
		data, err := consulta(context.WithoutCancel(ctx))
		e.data, e.err = data, err
	})
	select {
	case <-e.listo:
	case <-ctx.Done():
		return nil, abortada()
	}
	if e.err != nil {
		return nil, e.err
	}
	// Una copia: modificarla no cambia lo guardado.
	return slices.Clone(e.data.([]T)), nil
}

// entry devuelve la entrada vigente de key o crea una y la completa con llenar
// en otra goroutine.
func (pc *paramCache) entry(key string, llenar func(*paramEntry)) *paramEntry {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	if e, ok := pc.m[key]; ok && time.Now().Before(e.expira) {
		return e
	}
	e := &paramEntry{expira: time.Now().Add(pc.ttl), listo: make(chan struct{})}
	if pc.m == nil {
		pc.m = map[string]*paramEntry{}
	}
	pc.m[key] = e
	go func() {
		llenar(e)
		if e.err != nil {
			pc.mu.Lock()
			if pc.m[key] == e {
				delete(pc.m, key)
			}
			pc.mu.Unlock()
		}
		close(e.listo)
	}()
	return e
}

// ClearParamCache borra las tablas de parámetros guardadas en memoria.
func (c *Client) ClearParamCache() {
	c.params.mu.Lock()
	defer c.params.mu.Unlock()
	clear(c.params.m)
}

// tabla consulta una tabla de parámetros, con caché. items saca la lista de la
// respuesta.
func tabla[R, T any](ctx context.Context, c *Client, key, method string, req any, items func(*R) []T) ([]T, error) {
	return conCache(ctx, &c.params, key, func(ctx context.Context) ([]T, error) {
		res, err := consultar[R](ctx, c, c.wsfe, method, req)
		if err != nil {
			return nil, err
		}
		return items(res), nil
	})
}

// TiposComprobante devuelve los tipos de comprobante.
func (c *Client) TiposComprobante(ctx context.Context) ([]Parametro, error) {
	return tabla(ctx, c, "tiposCbte", "FEParamGetTiposCbte", nil, func(r *tiposCbteResp) []Parametro { return r.Items })
}

// TiposConcepto devuelve los tipos de concepto.
func (c *Client) TiposConcepto(ctx context.Context) ([]Parametro, error) {
	return tabla(ctx, c, "tiposConcepto", "FEParamGetTiposConcepto", nil, func(r *tiposConceptoResp) []Parametro { return r.Items })
}

// TiposDocumento devuelve los tipos de documento.
func (c *Client) TiposDocumento(ctx context.Context) ([]Parametro, error) {
	return tabla(ctx, c, "tiposDoc", "FEParamGetTiposDoc", nil, func(r *tiposDocResp) []Parametro { return r.Items })
}

// CondicionesIva devuelve las condiciones frente al IVA del receptor. clase
// filtra por clase de comprobante ("A", "B", "C"...); vacía, devuelve todas.
func (c *Client) CondicionesIva(ctx context.Context, clase string) ([]CondicionIvaInfo, error) {
	return tabla(ctx, c, "condicionesIva:"+clase, "FEParamGetCondicionIvaReceptor", condicionIvaReq{clase},
		func(r *condicionesIvaResp) []CondicionIvaInfo { return r.Items })
}

// TiposIva devuelve las alícuotas de IVA.
func (c *Client) TiposIva(ctx context.Context) ([]Parametro, error) {
	return tabla(ctx, c, "tiposIva", "FEParamGetTiposIva", nil, func(r *tiposIvaResp) []Parametro { return r.Items })
}

// Monedas devuelve las monedas.
func (c *Client) Monedas(ctx context.Context) ([]MonedaInfo, error) {
	return tabla(ctx, c, "monedas", "FEParamGetTiposMonedas", nil, func(r *monedasResp) []MonedaInfo { return r.Items })
}

// TiposTributo devuelve los tipos de tributo.
func (c *Client) TiposTributo(ctx context.Context) ([]Parametro, error) {
	return tabla(ctx, c, "tiposTrib", "FEParamGetTiposTributos", nil, func(r *tiposTributoResp) []Parametro { return r.Items })
}

// TiposOpcional devuelve los tipos de datos opcionales.
func (c *Client) TiposOpcional(ctx context.Context) ([]Parametro, error) {
	return tabla(ctx, c, "tiposOpc", "FEParamGetTiposOpcional", nil, func(r *tiposOpcionalResp) []Parametro { return r.Items })
}

// Actividades devuelve las actividades del emisor.
func (c *Client) Actividades(ctx context.Context) ([]ActividadInfo, error) {
	return tabla(ctx, c, "actividades", "FEParamGetActividades", nil, func(r *actividadesResp) []ActividadInfo { return r.Items })
}

// Paises devuelve los países.
func (c *Client) Paises(ctx context.Context) ([]Pais, error) {
	return tabla(ctx, c, "tiposPaises", "FEParamGetTiposPaises", nil, func(r *paisesResp) []Pais { return r.Items })
}

// PuntosVenta devuelve los puntos de venta del emisor, o nil si no tiene
// ninguno. No usa el caché.
func (c *Client) PuntosVenta(ctx context.Context) ([]PuntoVenta, error) {
	r, err := consultar[ptosVentaResp](ctx, c, c.wsfe, "FEParamGetPtosVenta", nil)
	if err != nil {
		return nil, sinResultadosComoVacio(err, sinResultados)
	}
	return r.Items, nil
}

// Cotizacion devuelve la cotización oficial de una moneda. Con fecha en su
// valor cero, la vigente. No usa el caché.
func (c *Client) Cotizacion(ctx context.Context, moneda string, fecha common.Fecha) (*Cotizacion, error) {
	const method = "FEParamGetCotizacion"
	r, err := consultar[cotizacionResp](ctx, c, c.wsfe, method, cotizacionReq{MonID: moneda, FchCotiz: fecha})
	if err != nil {
		return nil, err
	}
	if r.Cotizacion == nil {
		return nil, sinCampo(method, "ResultGet")
	}
	if r.Cotizacion.MonID == "" {
		r.Cotizacion.MonID = moneda
	}
	return r.Cotizacion, nil
}

// CantMaxRegistros devuelve cuántos comprobantes admite como máximo un pedido
// de [Client.SolicitarCAE].
func (c *Client) CantMaxRegistros(ctx context.Context) (int, error) {
	r, err := consultar[regXReqResp](ctx, c, c.wsfe, "FECompTotXRequest", nil)
	if err != nil {
		return 0, err
	}
	return r.RegXReq, nil
}
