package facturacion

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Los casos de testdata/referencia-ts.json son resultados del SDK de
// TypeScript, que es la referencia (ver generar-referencia.mjs).

type refError struct {
	Field string
	Error string
}

type refAsociado struct {
	Tipo   CbteTipo
	PtoVta int
	Nro    int64
	CUIT   string
	Fecha  common.Fecha
	// En el detalle armado, la fecha es cbteFch.
	CbteFch common.Fecha
}

type refPeriodo struct{ Desde, Hasta, FchDesde, FchHasta common.Fecha }

type refComprobante struct {
	PtoVta          int
	CbteTipo        CbteTipo
	CbteNro         int64
	Items           []Item
	DescuentoGlobal float64
	Concepto        Concepto
	DocTipo         *common.DocTipo
	DocNro          int64
	CondicionIva    common.CondicionIva
	Fecha           common.Fecha
	Servicio        *Servicio
	VtoPago         common.Fecha
	Moneda          string
	Cotizacion      float64
	CanMisMonExt    string
	Tributos        []Tributo
	Opcionales      []Opcional
	CbtesAsoc       []refAsociado
	PeriodoAsoc     *refPeriodo
	Actividades     []int64
	Compradores     []Comprador
}

type refDetalle struct {
	Concepto                                        Concepto
	DocTipo                                         common.DocTipo
	DocNro, CbteDesde, CbteHasta                    int64
	CbteFch                                         common.Fecha
	ImpTotal, ImpTotConc, ImpNeto, ImpOpEx, ImpTrib float64
	ImpIVA                                          float64
	FchServDesde, FchServHasta, FchVtoPago          common.Fecha
	MonID                                           string
	MonCotiz                                        float64
	CanMisMonExt                                    string
	CondicionIvaReceptorID                          common.CondicionIva
	CbtesAsoc                                       []refAsociado
	Tributos                                        []Tributo
	IVA                                             []AlicuotaIva
	Opcionales                                      []Opcional
	Compradores                                     []Comprador
	PeriodoAsoc                                     *refPeriodo
	Actividades                                     []Actividad
}

type refImportes struct {
	Total, Neto, IVA, Exento, NoGravado, Tributos, Descuento float64
	TransparenciaFiscal                                      *common.TransparenciaFiscal
}

type referencia struct {
	Casos []struct {
		O    refComprobante
		Opts struct{ TributosTransparenciaFiscal []TributoTipo }
		R    struct {
			Ok *struct {
				Detail   refDetalle
				Importes refImportes
			}
			refError
		}
	}
	Detalles []struct {
		T CbteTipo
		D refDetalle
		refError
	}
	Tipos map[CbteTipo]struct {
		F      [8]bool
		Asoc   []CbteTipo
		Rec    []common.CondicionIva
		NC, ND CbteTipo
	}
	Resolver [][3]json.RawMessage
	Expos    []struct {
		O  refExpo
		Ok *refSolicitudExpo
		refError
	}
}

// Los tipos de referencia de exportación, con los nombres de TypeScript.

type refAsociadoExpo struct {
	CbteTipo     CbteTipo
	CbtePuntoVta int
	CbteNro      int64
	CbteCUIT     int64
}

type refPermisoExpo struct {
	IDPermiso string
	DstMerc   int
}

type refExpo struct {
	PtoVta           int
	CbteTipo         CbteTipo
	TipoExpo         TipoExpo
	Pais             int
	Cliente          ClienteExpo
	Items            []ItemExpo
	Moneda           string
	Cotizacion       float64
	CanMisMonExt     string
	FormaPago        string
	Idioma           Idioma
	Incoterms        string
	IncotermsDes     string
	PermisoExistente string
	Permisos         []refPermisoExpo
	CbtesAsoc        []refAsociadoExpo
	ObsComerciales   string
	Obs              string
	Fecha            common.Fecha
	FechaPago        common.Fecha
	Opcionales       []Opcional
	Actividades      []int64
	ID               int64
	CbteNro          int64
}

type refItemExpo struct {
	ProCodigo, ProDs                                    string
	ProQty, ProPrecioUni, ProBonificacion, ProTotalItem float64
	ProUmed                                             int
}

type refSolicitudExpo struct {
	ID               int64
	FechaCbte        common.Fecha
	CbteTipo         CbteTipo
	PuntoVta         int
	CbteNro          int64
	TipoExpo         TipoExpo
	PermisoExistente string
	Permisos         []refPermisoExpo
	DstCmp           int
	Cliente          string
	CUITPaisCliente  int64
	DomicilioCliente string
	IDImpositivo     string
	MonedaID         string
	MonedaCtz        float64
	CanMisMonExt     string
	ObsComerciales   string
	ImpTotal         float64
	Obs              string
	CmpsAsoc         []refAsociadoExpo
	FormaPago        string
	Incoterms        string
	IncotermsDs      string
	IdiomaCbte       Idioma
	Items            []refItemExpo
	Opcionales       []Opcional
	FechaPago        common.Fecha
	Actividades      []Actividad
}

func (o refExpo) comprobante() ComprobanteExpo {
	return ComprobanteExpo{
		PtoVta: o.PtoVta, CbteTipo: o.CbteTipo, TipoExpo: o.TipoExpo, Pais: o.Pais, Cliente: o.Cliente, Items: o.Items,
		Moneda: o.Moneda, Cotizacion: o.Cotizacion, CanMisMonExt: o.CanMisMonExt, FormaPago: o.FormaPago, Idioma: o.Idioma,
		Incoterms: o.Incoterms, IncotermsDesc: o.IncotermsDes, PermisoExistente: o.PermisoExistente,
		Permisos: convertir(o.Permisos, func(p refPermisoExpo) PermisoExpo { return PermisoExpo{p.IDPermiso, p.DstMerc} }),
		CbtesAsoc: convertir(o.CbtesAsoc, func(a refAsociadoExpo) AsociadoExpo {
			return AsociadoExpo{a.CbteTipo, a.CbtePuntoVta, a.CbteNro, a.CbteCUIT}
		}),
		ObsComerciales: o.ObsComerciales, Obs: o.Obs, Fecha: o.Fecha, FechaPago: o.FechaPago, Opcionales: o.Opcionales,
		Actividades: o.Actividades, ID: o.ID, CbteNro: o.CbteNro,
	}
}

func (s refSolicitudExpo) solicitud() SolicitudExpo {
	return SolicitudExpo{
		ID: s.ID, FechaCbte: s.FechaCbte, CbteTipo: s.CbteTipo, PuntoVta: s.PuntoVta, CbteNro: s.CbteNro, TipoExpo: s.TipoExpo,
		PermisoExistente: s.PermisoExistente,
		Permisos:         convertir(s.Permisos, func(p refPermisoExpo) PermisoExpo { return PermisoExpo{p.IDPermiso, p.DstMerc} }),
		DstCmp:           s.DstCmp, Cliente: s.Cliente, CUITPaisCliente: s.CUITPaisCliente, DomicilioCliente: s.DomicilioCliente,
		IDImpositivo: s.IDImpositivo, MonedaID: s.MonedaID, MonedaCtz: s.MonedaCtz, CanMisMonExt: s.CanMisMonExt,
		ObsComerciales: s.ObsComerciales, ImpTotal: s.ImpTotal, Obs: s.Obs,
		CmpsAsoc: convertir(s.CmpsAsoc, func(a refAsociadoExpo) AsociadoExpo {
			return AsociadoExpo{a.CbteTipo, a.CbtePuntoVta, a.CbteNro, a.CbteCUIT}
		}),
		FormaPago: s.FormaPago, Incoterms: s.Incoterms, IncotermsDs: s.IncotermsDs, IdiomaCbte: s.IdiomaCbte,
		Items: convertir(s.Items, func(i refItemExpo) ItemExpo {
			return ItemExpo{i.ProCodigo, i.ProDs, i.ProQty, i.ProUmed, i.ProPrecioUni, i.ProBonificacion, i.ProTotalItem}
		}),
		Opcionales: s.Opcionales, FechaPago: s.FechaPago, Actividades: s.Actividades,
	}
}

func (a refAsociado) ref() ComprobanteRef {
	f := a.Fecha
	if f.IsZero() {
		f = a.CbteFch
	}
	return ComprobanteRef{Tipo: a.Tipo, PtoVta: a.PtoVta, Nro: a.Nro, CUIT: a.CUIT, Fecha: f}
}

func refs(l []refAsociado) []ComprobanteRef {
	var out []ComprobanteRef
	for _, a := range l {
		out = append(out, a.ref())
	}
	return out
}

func (p *refPeriodo) periodo() *PeriodoAsociado {
	if p == nil {
		return nil
	}
	if p.Desde.IsZero() {
		return &PeriodoAsociado{Desde: p.FchDesde, Hasta: p.FchHasta}
	}
	return &PeriodoAsociado{Desde: p.Desde, Hasta: p.Hasta}
}

func (o refComprobante) comprobante() Comprobante {
	return Comprobante{
		PtoVta: o.PtoVta, CbteTipo: o.CbteTipo, CbteNro: o.CbteNro, Items: o.Items, DescuentoGlobal: o.DescuentoGlobal,
		Concepto: o.Concepto, DocTipo: o.DocTipo, DocNro: o.DocNro, CondicionIVA: o.CondicionIva, Fecha: o.Fecha,
		Servicio: o.Servicio, VtoPago: o.VtoPago, Moneda: o.Moneda, Cotizacion: o.Cotizacion, CanMisMonExt: o.CanMisMonExt,
		Tributos: o.Tributos, Opcionales: o.Opcionales, CbtesAsoc: refs(o.CbtesAsoc), PeriodoAsoc: o.PeriodoAsoc.periodo(),
		Actividades: o.Actividades, Compradores: o.Compradores,
	}
}

func (d refDetalle) detalle() Detalle {
	return Detalle{
		Concepto: d.Concepto, DocTipo: d.DocTipo, DocNro: d.DocNro, CbteDesde: d.CbteDesde, CbteHasta: d.CbteHasta,
		CbteFch: d.CbteFch, ImpTotal: d.ImpTotal, ImpTotConc: d.ImpTotConc, ImpNeto: d.ImpNeto, ImpOpEx: d.ImpOpEx,
		ImpTrib: d.ImpTrib, ImpIVA: d.ImpIVA, FchServDesde: d.FchServDesde, FchServHasta: d.FchServHasta,
		FchVtoPago: d.FchVtoPago, MonID: d.MonID, MonCotiz: d.MonCotiz, CanMisMonExt: d.CanMisMonExt,
		CondicionIVAReceptor: d.CondicionIvaReceptorID, CbtesAsoc: refs(d.CbtesAsoc), Tributos: d.Tributos, IVA: d.IVA,
		Opcionales: d.Opcionales, Compradores: d.Compradores, PeriodoAsoc: d.PeriodoAsoc.periodo(), Actividades: d.Actividades,
	}
}

func cargarReferencia(t *testing.T) *referencia {
	t.Helper()
	b, err := os.ReadFile("testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	var r referencia
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return &r
}

func campoYMensaje(err error) refError {
	var ve *common.ValidationError
	if errors.As(err, &ve) {
		return refError{ve.Field, ve.Message}
	}
	return refError{}
}

// Los mensajes que cambian a propósito: los nombres de la API de Go, o un campo
// que en Go está en un solo lugar.
var mensajesDeGo = strings.NewReplacer(
	"usar facturarExpo", "usar FacturarExpo",
	"Usar enum CondicionIva; se puede obtener del padrón con condicionIvaDesdePadron (@ramiidv/arca-padron).",
	"Usar las constantes common.CondicionIva*; se puede obtener del padrón con el paquete padron.",
	"servicio.vtoPago (o vtoPago)", "vtoPago",
	"servicio (desde, hasta, vtoPago)", "servicio (desde, hasta)",
	"es requerido y debe ser un número", "es requerido y debe ser distinto de 0",
)

var camposDeGo = strings.NewReplacer("servicio.vtoPago", "vtoPago", "invoices[", "detalles[")

func (e refError) enGo() refError {
	return refError{camposDeGo.Replace(e.Field), mensajesDeGo.Replace(e.Error)}
}

func TestParidadComprobantes(t *testing.T) {
	hoy, _ := common.ParseFecha("20261213")
	ok := 0
	for i, c := range cargarReferencia(t).Casos {
		ctx := contexto{cuit: 20123456786, hoy: hoy, tope: common.MontoIdentificacionConsumidorFinal, tributos: c.Opts.TributosTransparenciaFiscal}
		cbte := c.O.comprobante()
		imp, iva, err := ctx.validarYTotalizar(&cbte)
		if c.R.Ok == nil {
			if got, want := campoYMensaje(err), c.R.enGo(); got != want {
				t.Errorf("caso %d:\n  Go %+v\n  TS %+v", i, got, want)
			}
			continue
		}
		if err != nil {
			t.Errorf("caso %d: %v", i, err)
			continue
		}
		ok++
		if want := Importes(c.R.Ok.Importes); !reflect.DeepEqual(imp, want) {
			t.Errorf("caso %d: importes\n  Go %+v %+v\n  TS %+v %+v", i, imp, imp.TransparenciaFiscal, want, want.TransparenciaFiscal)
		}
		if got, want := armarDetalle(&cbte, cbte.CbteNro, hoy, imp, iva), c.R.Ok.Detail.detalle(); !reflect.DeepEqual(got, want) {
			t.Errorf("caso %d: detalle\n  Go %+v\n  TS %+v", i, got, want)
		}
	}
	if ok < 500 {
		t.Errorf("solo %d casos válidos", ok)
	}
}

func TestParidadDetalles(t *testing.T) {
	ctx := contexto{tope: common.MontoIdentificacionConsumidorFinal}
	for i, c := range cargarReferencia(t).Detalles {
		d := c.D.detalle()
		if got, want := campoYMensaje(ctx.validarDetalle(0, &d, c.T)), c.enGo(); got != want {
			t.Errorf("detalle %d:\n  Go %+v\n  TS %+v", i, got, want)
		}
	}
}

func TestParidadTipos(t *testing.T) {
	ref := cargarReferencia(t)
	for n := CbteTipo(0); n < 1000; n++ {
		w := ref.Tipos[n]
		if got := [8]bool{n.EsClaseA(), n.EsClaseB(), n.EsClaseC(), n.EsClaseE(), n.EsFCE(), n.EsNotaCredito(), n.EsNotaDebito(), n.esRemito()}; got != w.F {
			t.Errorf("tipo %d: clases %v, TS %v", n, got, w.F)
		}
		if got := n.CbtesAsociables(); !slices.Equal(got, w.Asoc) || (got == nil) != (w.Asoc == nil) {
			t.Errorf("tipo %d: asociables %v, TS %v", n, got, w.Asoc)
		}
		if got := n.receptoresAdmitidos(); !slices.Equal(got, w.Rec) {
			t.Errorf("tipo %d: receptores %v, TS %v", n, got, w.Rec)
		}
		nc, okNC := n.NotaCredito()
		nd, okND := n.NotaDebito()
		if w.F != [8]bool{} && (nc != w.NC || nd != w.ND || okNC != (nc != 0) || okND != (nd != 0)) {
			t.Errorf("tipo %d: notas %d y %d, TS %d y %d", n, nc, nd, w.NC, w.ND)
		}
	}
	for _, r := range ref.Resolver {
		var emisor, receptor common.CondicionIva
		var want struct {
			Ok CbteTipo
			refError
		}
		for i, dst := range []any{&emisor, &receptor, &want} {
			if err := json.Unmarshal(r[i], dst); err != nil {
				t.Fatal(err)
			}
		}
		got, err := ResolverCbteTipo(emisor, receptor)
		if got != want.Ok || campoYMensaje(err) != want.refError {
			t.Errorf("ResolverCbteTipo(%d, %d) = %d, %v; TS %+v", emisor, receptor, got, err, want)
		}
	}
}

func TestParidadExpo(t *testing.T) {
	hoy, _ := common.ParseFecha("20261213")
	ok := 0
	for i, c := range cargarReferencia(t).Expos {
		cbte := c.O.comprobante()
		err := cbte.validar()
		var got *SolicitudExpo
		if err == nil {
			got, err = cbte.solicitud(hoy)
		}
		if c.Ok == nil {
			if got, want := campoYMensaje(err), c.enGo(); got != want {
				t.Errorf("caso %d:\n  Go %+v\n  TS %+v", i, got, want)
			}
			continue
		}
		ok++
		if want := c.Ok.solicitud(); err != nil || !reflect.DeepEqual(*got, want) {
			t.Errorf("caso %d: %v\n  Go %+v\n  TS %+v", i, err, got, want)
		}
	}
	if ok < 400 {
		t.Errorf("solo %d casos válidos", ok)
	}
}
