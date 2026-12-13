package facturacion

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// ClienteExpo es el receptor de un comprobante de exportación. Lleva CUITPais,
// IDImpositivo o los dos (validación 1580).
type ClienteExpo struct {
	Nombre    string
	Domicilio string
	// CUITPais es la CUIT genérica del país del cliente (ver
	// [Client.CUITsPaisExpo]).
	CUITPais int64
	// IDImpositivo es la identificación del cliente en su país.
	IDImpositivo string
}

// ComprobanteExpo son los datos de un comprobante de exportación (factura, nota
// de crédito o nota de débito E) a emitir con [Client.FacturarExpo]. En los
// campos opcionales, el valor cero significa "no informado".
type ComprobanteExpo struct {
	PtoVta int
	// CbteTipo es [FacturaE], [NotaDebitoE] o [NotaCreditoE].
	CbteTipo CbteTipo
	TipoExpo TipoExpo
	// Pais es el código del país de destino (ver [Client.PaisesExpo]).
	Pais    int
	Cliente ClienteExpo
	Items   []ItemExpo
	// Moneda es el código de la moneda (ver [Client.MonedasExpo]).
	Moneda string
	// Cotizacion de la moneda. Obligatoria en moneda extranjera salvo con
	// CanMisMonExt "S": ARCA usa la oficial (validación 1602).
	Cotizacion float64
	// CanMisMonExt indica si se cancela en la misma moneda extranjera: "S" o
	// "N". Solo en [FacturaE] en moneda extranjera (validación 1605).
	CanMisMonExt string
	// FormaPago es obligatoria en [FacturaE] (validación 1620).
	FormaPago string
	// Idioma del comprobante. Por defecto, [IdiomaEspanol].
	Idioma Idioma
	// Incoterms es el código de la cláusula de venta (ver
	// [Client.IncotermsExpo]). Obligatorio en [FacturaE] de bienes (validación
	// 1640).
	Incoterms string
	// IncotermsDesc es su descripción. Requiere Incoterms (validación 1641).
	IncotermsDesc string
	// PermisoExistente indica si hay permiso de embarque: "S" o "N". Solo va en
	// [FacturaE] de bienes, donde por defecto es "N" (validación 1720).
	PermisoExistente string
	// Permisos de embarque. Obligatorios con PermisoExistente "S".
	Permisos []PermisoExpo
	// CbtesAsoc son los comprobantes asociados. Obligatorios en las notas de
	// servicios (validación 2047). Una [FacturaE] solo asocia remitos
	// (validación 1755).
	CbtesAsoc      []AsociadoExpo
	ObsComerciales string
	Obs            string
	// Fecha del comprobante. Por defecto, hoy en Argentina.
	Fecha common.Fecha
	// FechaPago va solo en [FacturaE] (validación 1673). Para servicios y otros
	// es, por defecto, la fecha del comprobante.
	FechaPago common.Fecha
	// Opcionales son los datos opcionales (ver [Client.TiposOpcionalExpo]).
	Opcionales []Opcional
	// Actividades del emisor (ver [Client.ActividadesExpo]).
	Actividades []int64
	// ID identifica el pedido ante WSFEX. Es único por CUIT, no por punto de
	// venta ni por tipo. Por defecto, el último usado + 1. Se indica para
	// reenviar un [*ResultadoInciertoExpo].
	ID int64
	// CbteNro es el número del comprobante. Por defecto, el último autorizado +
	// 1.
	CbteNro int64
}

// IntentoExpo son los datos que, junto con los demás del comprobante, permiten
// reenviar el mismo pedido. Se puede guardar como JSON.
type IntentoExpo struct {
	ID      int64        `json:"id"`
	CbteNro int64        `json:"cbteNro"`
	Fecha   common.Fecha `json:"fecha"`
}

// FacturaExpo es un comprobante de exportación autorizado por ARCA.
type FacturaExpo struct {
	// ID es el del pedido.
	ID int64
	// Reproceso indica que ARCA ya tenía este pedido (el mismo ID) y devolvió la
	// respuesta original: no se autorizó otro comprobante.
	Reproceso bool
	PtoVta    int
	CbteTipo  CbteTipo
	CbteNro   int64
	CAE       string
	// CAEVencimiento es el valor cero si ARCA no lo informó.
	CAEVencimiento common.Fecha
	// Fecha es la del comprobante.
	Fecha common.Fecha
	// Total es el importe total, en la moneda del comprobante.
	Total float64
	// Observaciones son los avisos que vinieron con la aprobación, en un solo
	// texto.
	Observaciones string
	// Eventos son avisos generales de ARCA: no afectan el resultado.
	Eventos []Mensaje
}

// FacturarExpo calcula los totales de un comprobante de exportación y pide su
// CAE. Nunca se reintenta.
//
// Si no vienen ID y CbteNro usa los siguientes a los últimos, sin ningún
// bloqueo. El ID es único por CUIT: hay que emitir de a un comprobante de
// exportación por CUIT, no solo por punto de venta.
//
// Si no devuelve una [FacturaExpo] autorizada, el error puede ser:
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA rechazó el comprobante, con el motivo en
//     Observaciones.
//   - [*WSFEError]: ARCA rechazó el pedido.
//   - [*ConflictoExpo]: otro pedido ya había usado el ID. Este comprobante no se
//     autorizó: se puede volver a emitir sin ID.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso o ARCA lo
//     rechazó.
//   - [*ResultadoInciertoExpo]: no se sabe si se autorizó. Se resuelve
//     reenviando el comprobante con el ID, el CbteNro y la Fecha de su Intento.
//   - [*common.SoapError] con Uncertain en false: el pedido no llegó a ARCA.
func (c *Client) FacturarExpo(ctx context.Context, cbte ComprobanteExpo) (*FacturaExpo, error) {
	if err := cbte.validar(); err != nil {
		return nil, err
	}
	sol, err := cbte.solicitud(c.contexto().hoy)
	if err != nil {
		return nil, err
	}
	if err := c.numerarExpo(ctx, sol); err != nil {
		return nil, err
	}
	r, err := c.AutorizarExpo(ctx, *sol)
	if err != nil {
		return nil, err
	}
	// Con un ID nuevo, un reproceso es de otra emisión que usó el mismo.
	if cbte.ID == 0 && r.Reproceso == "S" {
		return nil, newConflictoExpo(sol, r, `WSFEX respondió Reproceso="S" con un Id nuevo`)
	}
	if r.Resultado == "R" {
		msg := fmt.Sprintf("%s: ARCA rechazó el comprobante %d-%d-%d (Id %d)", OperacionExpo, sol.CbteTipo, sol.PuntoVta, sol.CbteNro, sol.ID)
		var obs []Mensaje
		if r.MotivosObs != "" {
			obs = []Mensaje{{Msg: r.MotivosObs}} // un texto libre, sin código
		}
		return nil, newRechazo(OperacionExpo, msg, obs)
	}
	if r.CAE == "" {
		return nil, newResultadoInciertoExpo(sol, &common.ResponseError{
			Message: OperacionExpo + " aprobó el comprobante sin informar el CAE", Uncertain: true,
		})
	}
	return &FacturaExpo{
		ID:             r.ID,
		Reproceso:      r.Reproceso == "S",
		PtoVta:         r.PuntoVta,
		CbteTipo:       r.CbteTipo,
		CbteNro:        r.CbteNro,
		CAE:            r.CAE,
		CAEVencimiento: fechaDe(r.FchVencCAE),
		Fecha:          sol.FechaCbte,
		Total:          sol.ImpTotal,
		Observaciones:  r.MotivosObs,
		Eventos:        r.Eventos,
	}, nil
}

// solicitud arma el pedido, sin ID ni CbteNro si no vienen. Lo controla contra
// el WSDL: un dato inválido no gasta consultas.
func (c *ComprobanteExpo) solicitud(hoy common.Fecha) (*SolicitudExpo, error) {
	s := &SolicitudExpo{
		ID:               c.ID,
		FechaCbte:        c.Fecha,
		CbteTipo:         c.CbteTipo,
		PuntoVta:         c.PtoVta,
		CbteNro:          c.CbteNro,
		TipoExpo:         c.TipoExpo,
		PermisoExistente: c.PermisoExistente,
		Permisos:         c.Permisos,
		DstCmp:           c.Pais,
		Cliente:          c.Cliente.Nombre,
		CUITPaisCliente:  c.Cliente.CUITPais,
		DomicilioCliente: c.Cliente.Domicilio,
		IDImpositivo:     c.Cliente.IDImpositivo,
		MonedaID:         c.Moneda,
		MonedaCtz:        c.Cotizacion,
		CanMisMonExt:     c.CanMisMonExt,
		ObsComerciales:   c.ObsComerciales,
		Obs:              c.Obs,
		CmpsAsoc:         c.CbtesAsoc,
		FormaPago:        c.FormaPago,
		Incoterms:        c.Incoterms,
		IncotermsDs:      c.IncotermsDesc,
		IdiomaCbte:       c.Idioma,
		Opcionales:       c.Opcionales,
		FechaPago:        c.FechaPago,
	}
	if s.FechaCbte.IsZero() {
		s.FechaCbte = hoy
	}
	if s.IdiomaCbte == 0 {
		s.IdiomaCbte = IdiomaEspanol
	}
	if c.esFacturaDeBienes() && s.PermisoExistente == "" {
		s.PermisoExistente = "N"
	}
	// Obligatoria para servicios y otros (validación 1672).
	if c.CbteTipo == FacturaE && c.TipoExpo != ExpoBienes && s.FechaPago.IsZero() {
		s.FechaPago = s.FechaCbte
	}
	for _, a := range c.Actividades {
		s.Actividades = append(s.Actividades, Actividad{ID: a})
	}
	var total int64
	for i, it := range c.Items {
		if sinCantidad(it.Unidad) {
			it.Total = redondear(it.Total)
		} else {
			it.Total = redondear(it.Cantidad*it.PrecioUnitario - it.Bonificacion)
		}
		if !esFinito(it.Total) || it.Total <= -maxImporte || it.Total >= maxImporte {
			return nil, invalido(fmt.Sprintf("items[%d]", i), it.Total, "el total de items[%d] tiene hasta 13 enteros", i)
		}
		total += centavos(it.Total)
		s.Items = append(s.Items, it)
	}
	if total < 0 {
		return nil, invalido("items", nil, "el total de los items no puede ser negativo (validación 1610)")
	}
	s.ImpTotal = pesos(total)

	prueba := *s
	prueba.ID, prueba.CbteNro = max(s.ID, 1), max(s.CbteNro, 1)
	if _, err := schema.Encode(prueba, OperacionExpo, nil); err != nil {
		return nil, err
	}
	return s, nil
}

// numerarExpo completa el ID y el número que falten, en paralelo.
func (c *Client) numerarExpo(ctx context.Context, s *SolicitudExpo) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg      sync.WaitGroup
		once    sync.Once
		primero error
	)
	siguiente := func(dst *int64, ultimo func() (int64, error)) {
		if *dst != 0 {
			return
		}
		wg.Go(func() {
			n, err := ultimo()
			if err != nil {
				once.Do(func() { primero = err })
				cancel()
				return
			}
			*dst = n + 1
		})
	}
	siguiente(&s.ID, func() (int64, error) { return c.UltimoIDExpo(ctx) })
	siguiente(&s.CbteNro, func() (int64, error) { return c.UltimoComprobanteExpo(ctx, s.PuntoVta, s.CbteTipo) })
	wg.Wait()
	return primero
}

// AutorizarExpo pide el CAE de un comprobante de exportación ya armado
// (FEXAuthorize). Nunca se reintenta.
//
// Devuelve la respuesta tal cual: un rechazo no es un error sino una respuesta
// con Resultado "R". Los errores son los de [Client.FacturarExpo], menos
// [*common.RechazoError]. Un [*ResultadoInciertoExpo] se resuelve enviando otra
// vez su Solicitud.
func (c *Client) AutorizarExpo(ctx context.Context, sol SolicitudExpo) (*RespuestaExpo, error) {
	params, err := schema.Encode(sol, OperacionExpo, nil)
	if err != nil {
		return nil, err
	}
	auth, err := c.auth(ctx, c.wsfex)
	if err != nil {
		return nil, err
	}
	res, err := c.wsfex.llamar(ctx, OperacionExpo, []*xmlutil.Element{auth, {Name: "Cmp", Children: params}}, soap.Emision)
	if err != nil {
		if esIncierto(err) {
			return nil, newResultadoInciertoExpo(&sol, err)
		}
		return nil, err
	}
	if e := fexErr(res); e != nil && tieneCodigo(e.Errors, erroresInternosWSFEX...) {
		return nil, newResultadoInciertoExpo(&sol, e)
	}
	if err := errorWSFEX(res); err != nil {
		return nil, err
	}
	var out autorizarExpoResp
	if err := schema.Decode(res, &out, OperacionExpo, schema.DecodeOptions{Emision: true, OmitEmptyLists: true}); err != nil {
		return nil, newResultadoInciertoExpo(&sol, err)
	}
	r := out.Resultado
	if r == nil || (r.Resultado != "A" && r.Resultado != "R") {
		return nil, newResultadoInciertoExpo(&sol, &common.ResponseError{
			Message: "Respuesta de " + OperacionExpo + " sin FEXResultAuth.Resultado", Uncertain: true,
		})
	}
	r.Eventos = out.Eventos.mensajes()
	if r.CbteTipo != sol.CbteTipo || r.PuntoVta != sol.PuntoVta || r.CbteNro != sol.CbteNro {
		return nil, newConflictoExpo(&sol, r, "la respuesta es de otro comprobante")
	}
	return r, nil
}

// fexErr devuelve el FEXErr de una respuesta de WSFEX, o nil si no trae uno con
// código distinto de 0.
func fexErr(res *xmlutil.Element) *WSFEError {
	e := res.First("FEXErr")
	if e == nil {
		return nil
	}
	texto := func(name string) string {
		if x := e.First(name); x != nil {
			return x.Text()
		}
		return ""
	}
	raw := strings.TrimSpace(texto("ErrCode"))
	d := common.ServiceErrorDetail{Msg: texto("ErrMsg")}
	if n, err := strconv.Atoi(raw); err != nil {
		d.RawCode = raw
	} else {
		d.Code = n
	}
	if d.Code == 0 && d.RawCode == "" {
		return nil
	}
	return newWSFEError("WSFEX", []common.ServiceErrorDetail{d})
}

// errorWSFEX es el error con el que WSFEX rechazó el pedido, o nil.
func errorWSFEX(res *xmlutil.Element) error { return errorDeNegocio(fexErr(res), erroresAuthWSFEX) }

// UltimoComprobanteExpo devuelve el número del último comprobante de exportación
// autorizado para el punto de venta y el tipo, o 0 si no hay ninguno.
func (c *Client) UltimoComprobanteExpo(ctx context.Context, ptoVta int, tipo CbteTipo) (int64, error) {
	const method = "FEXGetLast_CMP"
	r, err := consultar[ultimoExpoResp](ctx, c, c.wsfex, method, ultimoExpoReq{PtoVta: ptoVta, CbteTipo: tipo})
	if err != nil {
		return 0, err
	}
	if r.Ultimo == nil {
		return 0, sinCampo(method, "FEXResult_LastCMP.Cbte_nro")
	}
	return r.Ultimo.CbteNro, nil
}

// UltimoIDExpo devuelve el último ID de pedido usado por la CUIT.
func (c *Client) UltimoIDExpo(ctx context.Context) (int64, error) {
	const method = "FEXGetLast_ID"
	r, err := consultar[ultimoIDResp](ctx, c, c.wsfex, method, nil)
	if err != nil {
		return 0, err
	}
	if r.Ultimo == nil {
		return 0, sinCampo(method, "FEXResultGet.Id")
	}
	return r.Ultimo.ID, nil
}

// ConsultarComprobanteExpo devuelve los datos que tiene ARCA de un comprobante
// de exportación.
func (c *Client) ConsultarComprobanteExpo(ctx context.Context, ptoVta int, tipo CbteTipo, nro int64) (*ComprobanteExpoConsultado, error) {
	const method = "FEXGetCMP"
	r, err := consultar[consultarExpoResp](ctx, c, c.wsfex, method, consultarExpoReq{getCmpExpo{CbteTipo: tipo, PuntoVta: ptoVta, CbteNro: nro}})
	if err != nil {
		return nil, err
	}
	if r.Comprobante == nil {
		return nil, sinCampo(method, "FEXResultGet")
	}
	r.Comprobante.Eventos = r.Eventos.mensajes()
	return r.Comprobante, nil
}

// VerificarPermisoExpo consulta un permiso de embarque para un país de destino
// de la mercadería. Devuelve el estado que informa ARCA: "OK" si existe.
func (c *Client) VerificarPermisoExpo(ctx context.Context, permiso PermisoExpo) (string, error) {
	const method = "FEXCheck_Permiso"
	r, err := consultar[permisoResp](ctx, c, c.wsfex, method, permisoReq(permiso))
	if err != nil {
		return "", err
	}
	if r.Permiso == nil || r.Permiso.Status == "" {
		return "", sinCampo(method, "FEXResultGet.Status")
	}
	return r.Permiso.Status, nil
}

// CotizacionExpo devuelve la cotización de una moneda en WSFEX. Con fecha en su
// valor cero, la vigente.
func (c *Client) CotizacionExpo(ctx context.Context, moneda string, fecha common.Fecha) (*Cotizacion, error) {
	const method = "FEXGetPARAM_Ctz"
	r, err := consultar[cotizacionExpoResp](ctx, c, c.wsfex, method, cotizacionExpoReq{MonID: moneda, FchCotiz: fecha})
	if err != nil {
		return nil, err
	}
	if r.Cotizacion == nil {
		return nil, sinCampo(method, "FEXResultGet.Mon_ctz")
	}
	return &Cotizacion{MonID: moneda, MonCotiz: r.Cotizacion.Ctz, FchCotiz: r.Cotizacion.Fecha}, nil
}

// tablaExpo consulta una tabla de WSFEX, sin caché. items saca la lista de la
// respuesta.
func tablaExpo[R, T any](ctx context.Context, c *Client, method string, req any, items func(*R) []T) ([]T, error) {
	r, err := consultar[R](ctx, c, c.wsfex, method, req)
	if err != nil {
		return nil, err
	}
	return items(r), nil
}

// convertir pasa los ítems de una tabla, con los nombres de WSFEX, al tipo
// público.
func convertir[I, T any](items []I, conv func(I) T) []T {
	if items == nil {
		return nil
	}
	out := make([]T, len(items))
	for i, it := range items {
		out[i] = conv(it)
	}
	return out
}

// TiposComprobanteExpo devuelve los tipos de comprobante de exportación.
func (c *Client) TiposComprobanteExpo(ctx context.Context) ([]Parametro, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_Cbte_Tipo", nil, func(r *cbtesExpoResp) []Parametro {
		return convertir(r.Items, func(i cbteExpo) Parametro { return Parametro(i) })
	})
}

// TiposExpo devuelve los tipos de exportación.
func (c *Client) TiposExpo(ctx context.Context) ([]Parametro, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_Tipo_Expo", nil, func(r *tiposExpoResp) []Parametro {
		return convertir(r.Items, func(i tipoExpoInfo) Parametro { return Parametro(i) })
	})
}

// IdiomasExpo devuelve los idiomas.
func (c *Client) IdiomasExpo(ctx context.Context) ([]Parametro, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_Idiomas", nil, func(r *idiomasResp) []Parametro {
		return convertir(r.Items, func(i idiomaInfo) Parametro { return Parametro(i) })
	})
}

// UnidadesMedidaExpo devuelve las unidades de medida.
func (c *Client) UnidadesMedidaExpo(ctx context.Context) ([]Parametro, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_UMed", nil, func(r *unidadesResp) []Parametro {
		return convertir(r.Items, func(i unidadInfo) Parametro { return Parametro(i) })
	})
}

// TiposOpcionalExpo devuelve los tipos de datos opcionales.
func (c *Client) TiposOpcionalExpo(ctx context.Context) ([]Parametro, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_Opcionales", nil, func(r *opcionalesExpoResp) []Parametro {
		return convertir(r.Items, func(i opcionalExpo) Parametro { return Parametro(i) })
	})
}

// MonedasExpo devuelve las monedas.
func (c *Client) MonedasExpo(ctx context.Context) ([]MonedaInfo, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_MON", nil, func(r *monedasExpoResp) []MonedaInfo {
		return convertir(r.Items, func(i monedaExpo) MonedaInfo { return MonedaInfo(i) })
	})
}

// MonedasCotizadasExpo devuelve las monedas con su cotización a una fecha. Con
// fecha en su valor cero, la vigente.
func (c *Client) MonedasCotizadasExpo(ctx context.Context, fecha common.Fecha) ([]MonedaCotizada, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_MON_CON_COTIZACION", monedasCotizadasReq{fecha},
		func(r *monedasCotizadasResp) []MonedaCotizada { return r.Items })
}

// IncotermsExpo devuelve las cláusulas de venta.
func (c *Client) IncotermsExpo(ctx context.Context) ([]Incoterm, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_Incoterms", nil, func(r *incotermsResp) []Incoterm { return r.Items })
}

// PaisesExpo devuelve los países de destino.
func (c *Client) PaisesExpo(ctx context.Context) ([]Pais, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_DST_pais", nil, func(r *paisesExpoResp) []Pais {
		return convertir(r.Items, func(i paisExpo) Pais { return Pais(i) })
	})
}

// CUITsPaisExpo devuelve las CUIT genéricas de los países (ver
// [ClienteExpo.CUITPais]).
func (c *Client) CUITsPaisExpo(ctx context.Context) ([]CUITPais, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_DST_CUIT", nil, func(r *cuitsPaisResp) []CUITPais { return r.Items })
}

// PuntosVentaExpo devuelve los puntos de venta del emisor habilitados para
// exportación.
func (c *Client) PuntosVentaExpo(ctx context.Context) ([]PuntoVentaExpo, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_PtoVenta", nil, func(r *ptosVentaExpoResp) []PuntoVentaExpo { return r.Items })
}

// ActividadesExpo devuelve las actividades del emisor.
func (c *Client) ActividadesExpo(ctx context.Context) ([]ActividadInfo, error) {
	return tablaExpo(ctx, c, "FEXGetPARAM_Actividades", nil, func(r *actividadesExpoResp) []ActividadInfo { return r.Items })
}
