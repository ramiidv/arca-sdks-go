package facturacion

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Factura es un comprobante autorizado por ARCA.
type Factura struct {
	PtoVta   int
	CbteTipo CbteTipo
	CbteNro  int64
	// CAE es el código de autorización: el CAEA si TipoCodAut es "A".
	CAE string
	// CAEVencimiento es el último día de validez del CAE. Es el valor cero en
	// los comprobantes informados con CAEA.
	CAEVencimiento common.Fecha
	// TipoCodAut es "E" (CAE) o "A" (CAEA).
	TipoCodAut string
	// Fecha es la del comprobante.
	Fecha    common.Fecha
	Importes Importes
	DocTipo  common.DocTipo
	DocNro   int64
	Moneda   string
	// Cotizacion es 0 en moneda extranjera si no se informó (CanMisMonExt "S").
	Cotizacion float64
	// Observaciones son los avisos que vinieron con la aprobación.
	Observaciones []Mensaje
	// Eventos son avisos generales de ARCA: no afectan el resultado.
	Eventos []Mensaje
}

// URLQR devuelve la URL del QR que va en el comprobante impreso. opts puede ser
// nil. Si f no tiene Cotizacion (moneda extranjera con CanMisMonExt "S"),
// completala antes con la que usó ARCA.
func (c *Client) URLQR(f *Factura, opts *common.QROptions) (string, error) {
	return common.GenerarURLQR(common.QRInput{
		Fecha:      f.Fecha,
		CUIT:       c.CUIT(),
		PtoVta:     f.PtoVta,
		TipoCmp:    int(f.CbteTipo),
		NroCmp:     f.CbteNro,
		Importe:    f.Importes.Total,
		Moneda:     f.Moneda,
		Ctz:        f.Cotizacion,
		TipoDocRec: new(int(f.DocTipo)),
		NroDocRec:  fmt.Sprint(f.DocNro),
		TipoCodAut: f.TipoCodAut,
		CodAut:     f.CAE,
	}, opts)
}

// fechaDe lee una fecha de una respuesta. Si no es válida devuelve el valor
// cero: no es motivo para perder el resultado de una emisión.
func fechaDe(s string) common.Fecha {
	f, err := common.ParseFecha(s)
	if err != nil {
		return common.Fecha{}
	}
	return f
}

// Facturar calcula los importes y el IVA de un comprobante y pide su CAE. Nunca
// se reintenta. Si no devuelve una [Factura] autorizada, el error puede ser:
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA rechazó el comprobante, con los motivos en
//     Observaciones. Si [RequiereRecuperacion] es true, el número ya se usó:
//     resolvelo con [Client.Recuperar].
//   - [*WSFEError]: ARCA rechazó el pedido.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso o ARCA lo
//     rechazó.
//   - [*ResultadoIncierto]: no se sabe si se emitió. Resolvelo con
//     [Client.Recuperar].
//   - [*common.SoapError] con Uncertain en false: el pedido no llegó a ARCA.
func (c *Client) Facturar(ctx context.Context, cbte Comprobante) (*Factura, error) {
	armado, err := c.preparar(ctx, c.contexto(), &cbte)
	if err != nil {
		return nil, err
	}
	res, err := c.SolicitarCAE(ctx, SolicitudCAE{PtoVta: cbte.PtoVta, CbteTipo: cbte.CbteTipo, Detalles: []Detalle{armado.Detalle}})
	if err != nil {
		return nil, err
	}
	det := res.Detalles[0]
	f, err := resultadoEmision(OperacionCAE, armado, res.Cabecera, det.DetalleRespuesta, det.CAE, res.Eventos)
	if err != nil {
		return nil, err
	}
	f.CAEVencimiento = fechaDe(det.CAEFchVto)
	return f, nil
}

// NotaCredito emite la nota de crédito que corresponde al comprobante original
// (ver [CbteTipo.NotaCredito]), que va primero entre los asociados. cbte no
// lleva CbteTipo. Devuelve los mismos errores que [Client.Facturar].
func (c *Client) NotaCredito(ctx context.Context, original ComprobanteRef, cbte Comprobante) (*Factura, error) {
	tipo, ok := original.Tipo.NotaCredito()
	return c.nota(ctx, "Crédito", tipo, ok, original, cbte)
}

// NotaDebito emite la nota de débito que corresponde al comprobante original
// (ver [CbteTipo.NotaDebito]), que va primero entre los asociados. cbte no lleva
// CbteTipo. Devuelve los mismos errores que [Client.Facturar].
func (c *Client) NotaDebito(ctx context.Context, original ComprobanteRef, cbte Comprobante) (*Factura, error) {
	tipo, ok := original.Tipo.NotaDebito()
	return c.nota(ctx, "Débito", tipo, ok, original, cbte)
}

func (c *Client) nota(ctx context.Context, clase string, tipo CbteTipo, ok bool, original ComprobanteRef, cbte Comprobante) (*Factura, error) {
	const campo = "comprobanteOriginal.tipo"
	switch {
	case original.Tipo.EsClaseE():
		destino := NotaCreditoE
		if clase == "Débito" {
			destino = NotaDebitoE
		}
		return nil, invalido(campo, original.Tipo,
			"las Notas de %s de exportación (tipo %d) se emiten por WSFEX: usar FacturarExpo con CbteTipo %d y CbtesAsoc", clase, destino, destino)
	case !ok:
		return nil, invalido(campo, original.Tipo, "No se puede inferir el tipo de Nota de %s para CbteTipo %d: "+
			"no es un comprobante que una Nota de %s de WSFEv1 pueda asociar (validaciones 10040, 10157 y 10183)", clase, original.Tipo, clase)
	case cbte.CbteTipo != 0 && cbte.CbteTipo != tipo:
		return nil, invalido("cbteTipo", cbte.CbteTipo,
			"cbteTipo no se indica: la Nota de %s para CbteTipo %d es %d", clase, original.Tipo, tipo)
	}
	cbte.CbteTipo = tipo
	cbte.CbtesAsoc = append([]ComprobanteRef{original}, cbte.CbtesAsoc...)
	return c.Facturar(ctx, cbte)
}

// Armar valida un comprobante y lo arma sin enviarlo ni usar la red. cbte tiene
// que llevar CbteNro.
//
// Para no perder el rastro de una emisión si el proceso se corta, guardá el
// Intento del resultado antes de emitir y pasalo después a [Client.Recuperar].
func (c *Client) Armar(cbte Comprobante) (*Armado, error) {
	if cbte.CbteNro == 0 {
		return nil, invalido("cbteNro", nil, "cbteNro es requerido para armar un comprobante")
	}
	cc := c.contexto()
	imp, iva, err := cc.validarYTotalizar(&cbte)
	if err != nil {
		return nil, err
	}
	return armar(&cbte, cbte.CbteNro, cc.hoy, imp, iva), nil
}

func armar(cbte *Comprobante, nro int64, hoy common.Fecha, imp Importes, iva []AlicuotaIva) *Armado {
	d := armarDetalle(cbte, nro, hoy, imp, iva)
	return &Armado{Detalle: d, Importes: imp, Intento: d.Intento(cbte.PtoVta, cbte.CbteTipo)}
}

// preparar valida, calcula los importes y, recién después, consulta el número
// si no viene: un dato inválido no gasta una consulta.
func (c *Client) preparar(ctx context.Context, cc contexto, cbte *Comprobante) (*Armado, error) {
	imp, iva, err := cc.validarYTotalizar(cbte)
	if err != nil {
		return nil, err
	}
	nro := cbte.CbteNro
	if nro == 0 {
		ultimo, err := c.UltimoComprobante(ctx, cbte.PtoVta, cbte.CbteTipo)
		if err != nil {
			return nil, err
		}
		nro = ultimo + 1
	}
	return armar(cbte, nro, cc.hoy, imp, iva), nil
}

// resultadoEmision arma la Factura de una emisión de un comprobante. Un rechazo
// es un *common.RechazoError; una respuesta que no permite saber si se emitió,
// un *ResultadoIncierto.
func resultadoEmision(operacion string, a *Armado, cab *CabeceraRespuesta, det DetalleRespuesta, codigo string, eventos []Mensaje) (*Factura, error) {
	incierto := func(format string, args ...any) error {
		return newResultadoIncierto(operacion, []Intento{a.Intento},
			&common.ResponseError{Message: fmt.Sprintf(format, args...), Uncertain: true})
	}
	f := &Factura{
		PtoVta:        cab.PtoVta,
		CbteTipo:      cab.CbteTipo,
		CbteNro:       det.CbteDesde,
		CAE:           codigo,
		TipoCodAut:    "E",
		Fecha:         a.Detalle.CbteFch,
		Importes:      a.Importes,
		DocTipo:       det.DocTipo,
		DocNro:        det.DocNro,
		Moneda:        a.Detalle.MonID,
		Cotizacion:    a.Detalle.MonCotiz,
		Observaciones: det.Observaciones,
		Eventos:       eventos,
	}
	switch {
	case det.Resultado == "R":
		return nil, rechazo(operacion, f.CbteTipo, f.PtoVta, f.CbteNro, det.Observaciones)
	case det.Resultado != "A":
		return nil, incierto("%s: Resultado inesperado %q", operacion, det.Resultado)
	case codigo == "":
		return nil, incierto("%s aprobó el comprobante sin informar el CAE", operacion)
	}
	return f, nil
}

// rechazo es el error de un comprobante con Resultado "R". En WSFEv1 los
// motivos vienen como observaciones.
func rechazo(operacion string, tipo CbteTipo, ptoVta int, nro int64, obs []Mensaje) error {
	msg := fmt.Sprintf("%s: ARCA rechazó el comprobante %d-%d-%d", operacion, tipo, ptoVta, nro)
	return newRechazo(operacion, msg, obs)
}

func newRechazo(operacion, msg string, obs []Mensaje) error {
	detalles := make([]common.ServiceErrorDetail, len(obs))
	for i, o := range obs {
		detalles[i] = common.ServiceErrorDetail{Code: o.Code, Msg: o.Msg}
	}
	if len(detalles) > 0 {
		msg += ": " + soap.FormatServiceErrors(detalles)
	}
	return &common.RechazoError{
		ServiceError:  common.ServiceError{Message: msg},
		Observaciones: detalles,
		Operacion:     operacion,
	}
}

// emitir llama a una operación de emisión y decodifica la respuesta en out.
// Nunca reintenta, y si no hay certeza de que ARCA no la procesó devuelve un
// *ResultadoIncierto.
func (c *Client) emitir(ctx context.Context, operacion, elemento string, req any, intentos []Intento, out any) error {
	params, err := schema.Encode(req, operacion, nil)
	if err != nil {
		return err
	}
	auth, err := c.auth(ctx, c.wsfe)
	if err != nil {
		return err
	}
	res, err := c.wsfe.llamar(ctx, operacion, []*xmlutil.Element{auth, {Name: elemento, Children: params}}, soap.Emision)
	if err != nil {
		if esIncierto(err) {
			return newResultadoIncierto(operacion, intentos, err)
		}
		return err
	}
	if e := erroresDe(res); e != nil && tieneCodigo(e.Errors, erroresInternosWSFE...) {
		return newResultadoIncierto(operacion, intentos, e)
	}
	// Con errores de negocio o de autenticación no se emitió nada.
	if err := errorWSFE(res); err != nil {
		return err
	}
	if err := schema.Decode(res, out, operacion, schema.DecodeOptions{Emision: true, OmitEmptyLists: true}); err != nil {
		return newResultadoIncierto(operacion, intentos, err)
	}
	return nil
}

// esIncierto dice si ARCA pudo haber procesado un pedido que terminó en err.
func esIncierto(err error) bool {
	s, ok := errors.AsType[*common.SoapError](err)
	return ok && s.Uncertain
}

// sinDetalle es el error de una respuesta de emisión que no trae la cabecera o
// los detalles.
func sinDetalle(operacion string, intentos []Intento) error {
	return newResultadoIncierto(operacion, intentos,
		&common.ResponseError{Message: "Respuesta de " + operacion + " sin FeCabResp/FeDetResp", Uncertain: true})
}

// SolicitarCAE pide el CAE de uno o más comprobantes ya armados
// (FECAESolicitar). Nunca se reintenta.
//
// Devuelve la respuesta tal cual: el rechazo de un comprobante no es un error
// sino un detalle con Resultado "R". Los errores son los de [Client.Facturar],
// menos [*common.RechazoError].
func (c *Client) SolicitarCAE(ctx context.Context, sol SolicitudCAE) (*RespuestaCAE, error) {
	if err := validarCabecera(sol.PtoVta, sol.CbteTipo, len(sol.Detalles)); err != nil {
		return nil, err
	}
	cc := c.contexto()
	intentos := make([]Intento, len(sol.Detalles))
	for i := range sol.Detalles {
		d := &sol.Detalles[i]
		if err := cc.validarDetalle(i, d, sol.CbteTipo); err != nil {
			return nil, err
		}
		intentos[i] = d.Intento(sol.PtoVta, sol.CbteTipo)
	}
	req := feCAEReq{
		Cabecera: cabeceraPedido{CantReg: len(sol.Detalles), PtoVta: sol.PtoVta, CbteTipo: sol.CbteTipo},
		Detalles: sol.Detalles,
	}
	out := new(RespuestaCAE)
	if err := c.emitir(ctx, "FECAESolicitar", "FeCAEReq", req, intentos, out); err != nil {
		return nil, err
	}
	if out.Cabecera == nil || len(out.Detalles) == 0 {
		return nil, sinDetalle(OperacionCAE, intentos)
	}
	return out, nil
}

// UltimoComprobante devuelve el número del último comprobante autorizado para
// el punto de venta y el tipo, o 0 si no hay ninguno.
func (c *Client) UltimoComprobante(ctx context.Context, ptoVta int, tipo CbteTipo) (int64, error) {
	r, err := consultar[ultimoResp](ctx, c, c.wsfe, "FECompUltimoAutorizado", ultimoReq{PtoVta: ptoVta, CbteTipo: tipo})
	if err != nil {
		return 0, err
	}
	return r.CbteNro, nil
}

// ConsultarComprobante devuelve los datos que tiene ARCA de un comprobante. Si
// no existe, el error es un [*WSFEError] con el código 602.
func (c *Client) ConsultarComprobante(ctx context.Context, ptoVta int, tipo CbteTipo, nro int64) (*ComprobanteConsultado, error) {
	r, err := consultar[consultarResp](ctx, c, c.wsfe, "FECompConsultar", consultarReq{feCompConsReq{CbteTipo: tipo, CbteNro: nro, PtoVta: ptoVta}})
	if err != nil {
		return nil, err
	}
	if r.Comprobante == nil {
		return nil, sinCampo(OperacionConsultar, "ResultGet")
	}
	r.Comprobante.Eventos = r.Eventos
	return r.Comprobante, nil
}

// EstadoRecuperacion es lo que se sabe de un intento de emisión después de
// consultar a ARCA.
type EstadoRecuperacion string

// Estados de un intento.
const (
	// Autorizado: ARCA autorizó el comprobante con los datos del intento.
	Autorizado EstadoRecuperacion = "autorizado"
	// NoEmitido: ARCA no tiene ese número. Reintentar con el mismo CbteNro es
	// seguro.
	NoEmitido EstadoRecuperacion = "no_emitido"
	// Conflicto: el número existe, pero con otros datos: lo usó otra emisión.
	Conflicto EstadoRecuperacion = "conflicto"
)

// Recuperacion es el resultado de [Client.Recuperar].
type Recuperacion struct {
	Estado EstadoRecuperacion
	// Factura es el comprobante, si Estado es [Autorizado].
	Factura *Factura
	// Encontrado es el comprobante que tiene ARCA, si Estado es [Autorizado] o
	// [Conflicto].
	Encontrado *ComprobanteConsultado
}

// Recuperar resuelve un [*ResultadoIncierto]: consulta a ARCA si el comprobante
// de un intento quedó autorizado. Solo hace consultas.
//
// Si el último autorizado es menor que el número del intento, no se emitió. Si
// no, compara el importe total (con una tolerancia de 0,01), el documento del
// receptor y la fecha. Si coinciden pero ARCA lo informa rechazado devuelve un
// [*common.RechazoError], como la emisión.
//
// Dos emisiones iguales (mismo total, receptor y fecha) que hayan obtenido el
// mismo número por enviarse a la vez no se pueden distinguir: emití de a una por
// punto de venta y tipo.
//
// Después de un timeout conviene esperar unos segundos antes de llamar: ARCA
// puede seguir procesando el pedido original.
func (c *Client) Recuperar(ctx context.Context, intento Intento) (*Recuperacion, error) {
	ultimo, err := c.UltimoComprobante(ctx, intento.PtoVta, intento.CbteTipo)
	if err != nil {
		return nil, err
	}
	if ultimo < intento.CbteNro {
		return &Recuperacion{Estado: NoEmitido}, nil
	}
	cons, err := c.ConsultarComprobante(ctx, intento.PtoVta, intento.CbteTipo, intento.CbteNro)
	if err != nil {
		return nil, err
	}
	if !intento.coincide(cons) {
		return &Recuperacion{Estado: Conflicto, Encontrado: cons}, nil
	}
	f, err := c.facturaDeConsulta(cons)
	if err != nil {
		return nil, err
	}
	return &Recuperacion{Estado: Autorizado, Factura: f, Encontrado: cons}, nil
}

// facturaDeConsulta arma la Factura de un comprobante consultado.
func (c *Client) facturaDeConsulta(r *ComprobanteConsultado) (*Factura, error) {
	switch {
	case r.Resultado == "R":
		return nil, rechazo(OperacionConsultar, r.CbteTipo, r.PtoVta, r.CbteDesde, r.Observaciones)
	case r.Resultado != "" && r.Resultado != "A":
		return nil, &common.ResponseError{Message: fmt.Sprintf("FECompConsultar: Resultado inesperado %q", r.Resultado)}
	case r.CodAutorizacion == "":
		return nil, &common.ResponseError{Message: fmt.Sprintf(
			"FECompConsultar: el comprobante %d-%d-%d no tiene CodAutorizacion", r.CbteTipo, r.PtoVta, r.CbteDesde)}
	}
	f := &Factura{
		PtoVta:         r.PtoVta,
		CbteTipo:       r.CbteTipo,
		CbteNro:        r.CbteDesde,
		CAE:            r.CodAutorizacion,
		CAEVencimiento: fechaDe(r.FchVto),
		TipoCodAut:     "E",
		Fecha:          fechaDe(r.CbteFch),
		Importes: Importes{
			Total: r.ImpTotal, Neto: r.ImpNeto, IVA: r.ImpIVA,
			Exento: r.ImpOpEx, NoGravado: r.ImpTotConc, Tributos: r.ImpTrib,
		},
		DocTipo:       r.DocTipo,
		DocNro:        r.DocNro,
		Moneda:        r.MonID,
		Cotizacion:    r.MonCotiz,
		Observaciones: r.Observaciones,
		Eventos:       r.Eventos,
	}
	if r.EmisionTipo == "CAEA" {
		f.TipoCodAut = "A"
	}
	if !r.CbteTipo.EsClaseC() {
		tf := TransparenciaFiscal(r.IVA, r.Tributos, c.tributos)
		f.Importes.TransparenciaFiscal = &tf
	}
	return f, nil
}

// RequiereRecuperacion dice si el error de una emisión indica que el número ya
// se usó: ARCA rechazó este envío, pero un intento anterior con el mismo número
// pudo haberse autorizado. Resolvelo con [Client.Recuperar] antes de dar el
// comprobante por rechazado.
//
// Es true con la validación 10016 cuando se refiere al número (si es solo por
// la fecha, hay que corregirla) y, al informar comprobantes con CAEA, con la
// 703. Con cualquier otro error es false.
func RequiereRecuperacion(err error) bool {
	var r *common.RechazoError
	if errors.As(err, &r) {
		if r.Operacion != OperacionCAE && r.Operacion != OperacionCAEA {
			return false
		}
		return numeroUsado(r.Errors, r.Operacion == OperacionCAEA) || numeroUsado(r.Observaciones, r.Operacion == OperacionCAEA)
	}
	var w *WSFEError
	// Los códigos 7xx son solo de las validaciones de CAEA.
	return errors.As(err, &w) && numeroUsado(w.Errors, true)
}

func numeroUsado(errs []common.ServiceErrorDetail, caea bool) bool {
	for _, e := range errs {
		if e.Code == CodigoNumeroNoCorresponde && !esRechazoPorFecha(e.Msg) || caea && e.Code == CodigoCAEANumeroNoCorresponde {
			return true
		}
	}
	return false
}

var (
	mencionaNumeroRE = regexp.MustCompile(`\bnumero\b|\bnro\b|cbtedesde|proximo a autorizar`)
	mencionaFechaRE  = regexp.MustCompile(`\bfecha\b|cbtefch`)
)

// esRechazoPorFecha dice si un mensaje 10016 se refiere solo a la fecha. Uno que
// menciona el número, o es ambiguo, cuenta como posible número usado: recuperar
// es solo una consulta.
func esRechazoPorFecha(msg string) bool {
	sinTildes := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(msg))
	return mencionaFechaRE.MatchString(sinTildes) && !mencionaNumeroRE.MatchString(sinTildes)
}

// ResolverCbteTipo devuelve la factura (A, B o C) que corresponde según la
// condición frente al IVA del emisor y del receptor. Para las notas, usá
// [CbteTipo.NotaCredito] y [CbteTipo.NotaDebito] sobre el resultado.
//
// Un responsable inscripto emite A a otros responsables inscriptos y a
// monotributistas (RG 5003/2021), y B al resto; un monotributista o exento,
// siempre C. No cubre exportación, FCE MiPyME ni clase M.
func ResolverCbteTipo(emisor, receptor common.CondicionIva) (CbteTipo, error) {
	switch emisor {
	case common.CondicionIvaMonotributista, common.CondicionIvaMonotributoSocial,
		common.CondicionIvaMonotributoIndependientePromovido, common.CondicionIvaExento:
		return FacturaC, nil
	case common.CondicionIvaResponsableInscripto:
		for _, t := range []CbteTipo{FacturaA, FacturaB} {
			for _, r := range t.receptoresAdmitidos() {
				if r == receptor {
					return t, nil
				}
			}
		}
		return 0, invalido("receptor", receptor, "condición frente al IVA del receptor desconocida: %d", receptor)
	}
	return 0, invalido("emisor", emisor, "la condición frente al IVA %d no puede emitir comprobantes A, B ni C "+
		"(solo Responsable Inscripto, Monotributista o Exento)", emisor)
}

// formatFechaHora escribe un instante como yyyymmddhhmmss en hora de Argentina.
func formatFechaHora(t time.Time) string { return t.In(common.UbicacionAR()).Format("20060102150405") }
