package mtxca_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/mtxca"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// facturaA es el ejemplo de factura A del manual, con un ítem al 21%.
func facturaA(cambios ...func(*mtxca.Comprobante)) mtxca.Comprobante {
	c := mtxca.Comprobante{
		CodigoTipoComprobante: mtxca.FacturaA, NumeroPuntoVenta: 4000, NumeroComprobante: 1, FechaEmision: fecha("20261101"),
		CodigoTipoDocumento: common.DocTipoCUIT, NumeroDocumento: "30-00000000-7", CondicionIVAReceptor: 1,
		ImporteGravado: 100, ImporteSubtotal: 100, ImporteOtrosTributos: 1, ImporteTotal: 122,
		CodigoMoneda: mtxca.MonedaPesos, CotizacionMoneda: 1, Observaciones: "Observaciones comerciales", CodigoConcepto: mtxca.ConceptoProductos,
		OtrosTributos: []mtxca.OtroTributo{{Codigo: 99, Descripcion: "Otro tributo", BaseImponible: 100, Importe: 1}},
		Items: []mtxca.Item{{
			UnidadesMtx: 123456, CodigoMtx: "0123456789913", Codigo: "P0001", Descripcion: "Producto P0001", Cantidad: 1, CodigoUnidadMedida: 7,
			PrecioUnitario: new(100.0), CodigoCondicionIVA: mtxca.IVA21, ImporteIVA: new(21.0), ImporteItem: 121,
		}},
		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
	}
	for _, f := range cambios {
		f(&c)
	}
	return c
}

// facturaB es el ejemplo de factura B del manual: un ítem al 21% y uno exento.
func facturaB(cambios ...func(*mtxca.Comprobante)) mtxca.Comprobante {
	item := mtxca.Item{
		UnidadesMtx: 1, CodigoMtx: "0123456789913", Descripcion: "Producto 1", Cantidad: 1, CodigoUnidadMedida: 1,
		PrecioUnitario: new(121.0), CodigoCondicionIVA: mtxca.IVA21, ImporteItem: 121,
	}
	exento := item
	exento.Descripcion, exento.PrecioUnitario, exento.CodigoCondicionIVA, exento.ImporteItem = "Producto 2", new(100.0), mtxca.Exento, 100
	c := mtxca.Comprobante{
		CodigoTipoComprobante: mtxca.FacturaB, NumeroPuntoVenta: 4000, NumeroComprobante: 1,
		CodigoTipoDocumento: common.DocTipoDNI, NumeroDocumento: "24999999", CondicionIVAReceptor: 5,
		ImporteGravado: 100, ImporteExento: 100, ImporteSubtotal: 200, ImporteOtrosTributos: 0.01, ImporteTotal: 221.01,
		CodigoMoneda: mtxca.MonedaPesos, CotizacionMoneda: 1, CodigoConcepto: mtxca.ConceptoProductos,
		OtrosTributos: []mtxca.OtroTributo{{Codigo: 99, Descripcion: "Otro", BaseImponible: 100, Importe: 0.01}},
		Items:         []mtxca.Item{item, exento},
		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
	}
	for _, f := range cambios {
		f(&c)
	}
	return c
}

func sinNumero(c *mtxca.Comprobante) { c.NumeroComprobante = 0 }

// ajuste es una nota de débito con importes que no pasan las reglas de
// Autorizar.
func ajuste(c *mtxca.Comprobante) { c.CodigoTipoComprobante, c.ImporteTotal = mtxca.NotaDebitoA, 500 }

// paraCAEA convierte un comprobante en uno para informar con CAEA.
func paraCAEA(c *mtxca.Comprobante) {
	c.CodigoAutorizacion, c.FechaHoraGen = caea, time.Date(2026, 11, 1, 13, 30, 5, 0, time.UTC)
}

// aprobado es la respuesta de ARCA a una autorización con CAE.
func aprobado(op string, tipo, nro int, resultado, extra string) arcatest.Reply {
	return resp(op, fmt.Sprintf("<resultado>%s</resultado><comprobanteResponse><cuit>%s</cuit><codigoTipoComprobante>%d</codigoTipoComprobante>"+
		"<numeroPuntoVenta>4000</numeroPuntoVenta><numeroComprobante>%d</numeroComprobante><fechaEmision>2026-11-01</fechaEmision>"+
		"<CAE>%s</CAE><fechaVencimientoCAE>2026-11-11</fechaVencimientoCAE></comprobanteResponse>%s", resultado, cuitEmisor, tipo, nro, cae, extra))
}

func TestAutorizar(t *testing.T) {
	c, tr := cliente(t, respuestas{mtxca.OperacionCAE: {aprobado(mtxca.OperacionCAE, 1, 1, "O", codigos("arrayObservaciones", "504:GTIN no registrado")+evento)}})
	cbte := facturaA(func(c *mtxca.Comprobante) {
		c.FechaEmision = common.Fecha{}
		c.CancelaEnMismaMonedaExtranjera = "N"
		c.ComprobantesAsociados = []mtxca.ComprobanteAsociado{{CodigoTipoComprobante: 1, NumeroPuntoVenta: 1, NumeroComprobante: 5, CUIT: "30000000007", FechaEmision: fecha("20261001")}}
		c.DatosAdicionales = []mtxca.DatoAdicional{{T: 2, C1: "0"}}
		c.Actividades = []mtxca.Actividad{{Codigo: 120010}, {Codigo: 463300}}
	})
	got, err := c.AutorizarSinReglas(t.Context(), cbte)
	if err != nil {
		t.Fatal(err)
	}
	// El comprobante que se devuelve es el enviado más lo que asignó ARCA.
	cbte.FechaEmision, cbte.CodigoTipoAutorizacion, cbte.CodigoAutorizacion, cbte.FechaVencimiento = fecha("20261101"), "E", cae, fecha("20261111")
	want := &mtxca.ComprobanteAutorizado{
		Comprobante: cbte, Resultado: "O",
		Observaciones: []mtxca.CodigoDescripcion{{Codigo: 504, Descripcion: "GTIN no registrado"}},
		Evento:        &mtxca.CodigoDescripcion{Codigo: 2, Descripcion: "Aviso"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v\nse esperaba %+v", got, want)
	}
	r := tr.Calls()[0]
	pedido := `autorizarComprobanteRequest xmlns:ser="` + ns + `"><authRequest><token>TOKEN</token><sign>SIGN</sign><cuitRepresentada>20123456786</cuitRepresentada></authRequest>` +
		"<comprobanteCAERequest><codigoTipoComprobante>1</codigoTipoComprobante><numeroPuntoVenta>4000</numeroPuntoVenta><numeroComprobante>1</numeroComprobante>" +
		"<codigoTipoDocumento>80</codigoTipoDocumento><numeroDocumento>30000000007</numeroDocumento><condicionIVAReceptor>1</condicionIVAReceptor>" +
		"<importeGravado>100.00</importeGravado><importeSubtotal>100.00</importeSubtotal><importeOtrosTributos>1.00</importeOtrosTributos><importeTotal>122.00</importeTotal>" +
		"<codigoMoneda>PES</codigoMoneda><cotizacionMoneda>1.000000</cotizacionMoneda><cancelaEnMismaMonedaExtranjera>N</cancelaEnMismaMonedaExtranjera>" +
		"<observaciones>Observaciones comerciales</observaciones><codigoConcepto>1</codigoConcepto>" +
		"<arrayComprobantesAsociados><comprobanteAsociado><codigoTipoComprobante>1</codigoTipoComprobante><numeroPuntoVenta>1</numeroPuntoVenta>" +
		"<numeroComprobante>5</numeroComprobante><cuit>30000000007</cuit><fechaEmision>2026-10-01</fechaEmision></comprobanteAsociado></arrayComprobantesAsociados>" +
		"<arrayOtrosTributos><otroTributo><codigo>99</codigo><descripcion>Otro tributo</descripcion><baseImponible>100.00</baseImponible><importe>1.00</importe></otroTributo></arrayOtrosTributos>" +
		"<arrayItems><item><unidadesMtx>123456</unidadesMtx><codigoMtx>0123456789913</codigoMtx><codigo>P0001</codigo><descripcion>Producto P0001</descripcion>" +
		"<cantidad>1.000000</cantidad><codigoUnidadMedida>7</codigoUnidadMedida><precioUnitario>100.000000</precioUnitario><codigoCondicionIVA>5</codigoCondicionIVA>" +
		"<importeIVA>21.00</importeIVA><importeItem>121.00</importeItem></item></arrayItems>" +
		"<arraySubtotalesIVA><subtotalIVA><codigo>5</codigo><importe>21.00</importe></subtotalIVA></arraySubtotalesIVA>" +
		"<arrayDatosAdicionales><datoAdicional><t>2</t><c1>0</c1></datoAdicional></arrayDatosAdicionales>" +
		"<arrayActividades><actividad><codigo>120010</codigo></actividad><actividad><codigo>463300</codigo></actividad></arrayActividades></comprobanteCAERequest></"
	if r.SOAPAction != ns+mtxca.OperacionCAE || !strings.Contains(cuerpo(r), pedido) {
		t.Errorf("pedido %s\n%s\nse esperaba\n%s", r.SOAPAction, cuerpo(r), pedido)
	}
}

// Los importes se redondean mitad al par sobre el decimal.
func TestRedondeo(t *testing.T) {
	c, tr := cliente(t, respuestas{mtxca.OperacionCAE: {aprobado(mtxca.OperacionCAE, 1, 1, "A", "")}})
	if _, err := c.AutorizarSinReglas(t.Context(), facturaA(func(c *mtxca.Comprobante) {
		c.ImporteTotal, c.ImporteGravado, c.ImporteExento, c.ImporteOtrosTributos, c.CotizacionMoneda = 122.004999, 100.005, 8.575, 8.565, 1.0000001
		i := &c.Items[0]
		i.Cantidad, *i.PrecioUnitario, i.ImporteItem = 1.23456789, 0.1+0.2, 1.005
	})); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"importeTotal>122.00", "importeGravado>100.00", "importeExento>8.58", "importeOtrosTributos>8.56", "cotizacionMoneda>1.000000",
		"cantidad>1.234568", "precioUnitario>0.300000", "importeItem>1.00",
	} {
		if !strings.Contains(tr.Calls()[0].Body, "<"+want+"<") {
			t.Errorf("falta %s", want)
		}
	}
}

func TestNumeracion(t *testing.T) {
	autorizar := (*mtxca.Client).Autorizar
	ajustar := (*mtxca.Client).AutorizarAjusteIVA
	for nombre, x := range map[string]struct {
		op     string
		emitir func(*mtxca.Client, context.Context, mtxca.Comprobante) (*mtxca.ComprobanteAutorizado, error)
		cbte   mtxca.Comprobante
		ultimo arcatest.Reply
		nro    int
		pide   bool
	}{
		"último + 1":            {mtxca.OperacionCAE, autorizar, facturaA(sinNumero), ultimo(41), 42, true},
		"sin anteriores":        {mtxca.OperacionCAE, autorizar, facturaA(sinNumero), resp(opUltimo, errores("1502:Sin comprobantes")), 1, true},
		"con número":            {mtxca.OperacionCAE, autorizar, facturaA(func(c *mtxca.Comprobante) { c.NumeroComprobante = 7 }), nil, 7, false},
		"ajuste con último + 1": {mtxca.OperacionAjusteIVA, ajustar, facturaA(ajuste, sinNumero), ultimo(6), 7, true},
	} {
		t.Run(nombre, func(t *testing.T) {
			c, tr := cliente(t, respuestas{opUltimo: {x.ultimo}, x.op: {aprobado(x.op, int(x.cbte.CodigoTipoComprobante), x.nro, "A", "")}})
			a, err := x.emitir(c, t.Context(), x.cbte)
			if err != nil || a.NumeroComprobante != int64(x.nro) || a.Resultado != "A" {
				t.Fatalf("%+v, %v", a, err)
			}
			want := x.op
			if x.pide {
				want = opUltimo + " " + x.op
			}
			calls := tr.Calls()
			if metodos(tr) != want || !strings.Contains(calls[len(calls)-1].Body, fmt.Sprintf("<numeroComprobante>%d</numeroComprobante>", x.nro)) {
				t.Errorf("pedidos %q", metodos(tr))
			}
		})
	}
	// Si falla la consulta del último número no se emite nada.
	c, tr := cliente(t, respuestas{opUltimo: {resp(opUltimo, errores("1501:No habilitado"))}})
	_, err := c.Autorizar(t.Context(), facturaA(sinNumero))
	esperar(t, err, common.ErrService)
	if metodos(tr) != opUltimo {
		t.Errorf("pedidos %q", metodos(tr))
	}
	// Después del último número posible no hay siguiente.
	c, tr = cliente(t, respuestas{opUltimo: {ultimo(99999999)}})
	if _, err := c.Autorizar(t.Context(), facturaA(sinNumero)); campos(err) != "numeroComprobante" || metodos(tr) != opUltimo {
		t.Errorf("%v (%s)", err, metodos(tr))
	}
}

// emisiones son todas las operaciones que nunca se reintentan. comprobante dice
// si un resultado incierto lleva el intento.
var emisiones = map[string]struct {
	comprobante bool
	emitir      func(context.Context, *mtxca.Client) error
}{
	mtxca.OperacionCAE: {true, func(ctx context.Context, c *mtxca.Client) error { _, err := c.Autorizar(ctx, facturaA()); return err }},
	mtxca.OperacionAjusteIVA: {true, func(ctx context.Context, c *mtxca.Client) error {
		_, err := c.AutorizarAjusteIVA(ctx, facturaA(ajuste))
		return err
	}},
	mtxca.OperacionCAEA: {true, func(ctx context.Context, c *mtxca.Client) error {
		_, err := c.InformarComprobanteCAEA(ctx, facturaA(paraCAEA))
		return err
	}},
	mtxca.OperacionAjusteIVACAEA: {true, func(ctx context.Context, c *mtxca.Client) error {
		_, err := c.InformarAjusteIVACAEA(ctx, facturaA(ajuste, paraCAEA))
		return err
	}},
	mtxca.OperacionNoUtilizado: {false, func(ctx context.Context, c *mtxca.Client) error {
		_, err := c.InformarCAEANoUtilizado(ctx, caea)
		return err
	}},
	mtxca.OperacionNoUtilizadoPtoVta: {false, func(ctx context.Context, c *mtxca.Client) error {
		_, err := c.InformarCAEANoUtilizadoPtoVta(ctx, caea, 4000)
		return err
	}},
}

func TestRechazo(t *testing.T) {
	for op, e := range emisiones {
		t.Run(op, func(t *testing.T) {
			c, tr := cliente(t, respuestas{op: {
				resp(op, "<resultado>R</resultado>"+codigos("arrayObservaciones", "190:Falta condición")+errores("102:No correlativo", "115:Total incorrecto")),
				resp(op, "<resultado>R</resultado>"+codigos("arrayObservaciones", "190:Falta condición")),
				resp(op, "<resultado>R</resultado>"),
				resp(op, errores("10010:No empadronado")),
			}})
			obs := []common.ServiceErrorDetail{{Code: 190, Msg: "Falta condición"}}
			for _, want := range []*common.RechazoError{
				{ServiceError: common.ServiceError{Message: ": [102] No correlativo, [115] Total incorrecto",
					Errors: []common.ServiceErrorDetail{{Code: 102, Msg: "No correlativo"}, {Code: 115, Msg: "Total incorrecto"}}}, Observaciones: obs},
				{ServiceError: common.ServiceError{Message: ": [190] Falta condición"}, Observaciones: obs},
				{},
			} {
				want.Message, want.Operacion = "WSMTXCA "+op+": rechazado"+want.Message, op
				err := e.emitir(t.Context(), c)
				if got := como[*common.RechazoError](t, err); !reflect.DeepEqual(got, want) {
					t.Errorf("%+v\nse esperaba %+v", got, want)
				}
				if !errors.Is(err, common.ErrRechazo) || errors.Is(err, mtxca.ErrResultadoIncierto) {
					t.Errorf("centinelas de %v", err)
				}
			}
			// Con errores y sin resultado ARCA no llegó a evaluar el comprobante.
			err := e.emitir(t.Context(), c)
			if s := como[*common.ServiceError](t, err); s.Errors[0].Code != 10010 || errors.Is(err, common.ErrRechazo) || errors.Is(err, mtxca.ErrResultadoIncierto) {
				t.Errorf("error sin resultado: %v", err)
			}
			if n := len(tr.Calls()); n != 4 {
				t.Errorf("%d pedidos, se esperaban 4", n)
			}
		})
	}
}

func TestResultadoIncierto(t *testing.T) {
	cortada := &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}
	for op, e := range emisiones {
		for nombre, r := range map[string]arcatest.Reply{
			"timeout":               arcatest.HangReply(),
			"conexión cortada":      arcatest.ErrorReply(cortada),
			"HTTP 503":              arcatest.StatusReply(503, "Service Unavailable", nil),
			"Fault del servidor":    arcatest.FaultReply("soapenv:Server", "Error interno"),
			"no es XML":             arcatest.XMLReply("<html"),
			"sin resultado":         resp(op, ""),
			"resultado desconocido": resp(op, "<resultado>X</resultado>"),
			"aprobado sin datos":    resp(op, "<resultado>A</resultado>"),
			"aprobado vacío":        resp(op, "<resultado>A</resultado><comprobanteResponse/><comprobanteCAEAResponse/>"),
			"errores ilegibles":     resp(op, "<resultado>R</resultado>"+errores("x:No es un código")),
		} {
			t.Run(op+"/"+nombre, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					c, tr := cliente(t, respuestas{op: {r}}, func(c *mtxca.Config) { c.Retries, c.Timeout = new(3), time.Second })
					err := e.emitir(t.Context(), c)
					if n := len(tr.Calls()); n != 1 {
						t.Errorf("%d pedidos: una emisión no se reintenta", n)
					}
					soapErr, esSoap := errors.AsType[*common.SoapError](err)
					respErr, esResp := errors.AsType[*common.ResponseError](err)
					if (!esSoap || !soapErr.Uncertain) && (!esResp || !respErr.Uncertain) {
						t.Errorf("la causa no es incierta: %v", err)
					}
					if errors.Is(err, common.ErrRechazo) {
						t.Error("no es un rechazo")
					}
					if !e.comprobante {
						if errors.Is(err, mtxca.ErrResultadoIncierto) {
							t.Error("no hay un comprobante para recuperar")
						}
						return
					}
					i := como[*mtxca.ResultadoIncierto](t, err)
					if i.Operacion != op || i.Intento.NumeroComprobante != 1 || i.Intento.NumeroDocumento != "30000000007" ||
						i.Cause == nil || !strings.Contains(i.Error(), i.Cause.Error()) || !strings.Contains(i.Error(), "-4000-1:") {
						t.Errorf("%+v", i)
					}
					if !errors.Is(err, mtxca.ErrResultadoIncierto) || !errors.Is(err, common.ErrArca) || i.Code() != "ARCA_RESULTADO_INCIERTO" ||
						mtxca.ErrResultadoIncierto.Error() != i.Code() {
						t.Error("centinelas")
					}
				})
			})
		}
	}
}

// Estos errores dicen con certeza que no se emitió nada.
func TestErroresCiertos(t *testing.T) {
	for op, e := range emisiones {
		for nombre, r := range map[string]arcatest.Reply{
			"Fault del cliente":  arcatest.FaultReply("soapenv:Client", "Token vencido"),
			"conexión rechazada": arcatest.RefusedReply(),
		} {
			c, tr := cliente(t, respuestas{op: {r}})
			err := e.emitir(t.Context(), c)
			if s := como[*common.SoapError](t, err); s.Uncertain || errors.Is(err, mtxca.ErrResultadoIncierto) || len(tr.Calls()) != 1 {
				t.Errorf("%s, %s: %v (%d pedidos)", op, nombre, err, len(tr.Calls()))
			}
		}
		// Un error del ticket, aunque su causa sea incierta, es anterior al envío.
		c, tr := cliente(t, nil, func(c *mtxca.Config) { c.TicketStorage = ticketRoto{} })
		if err := e.emitir(t.Context(), c); !errors.Is(err, common.ErrAuth) || errors.Is(err, mtxca.ErrResultadoIncierto) {
			t.Errorf("%s: %v (%s)", op, err, metodos(tr))
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		c, tr = cliente(t, respuestas{op: {ultimo(1)}})
		if err := e.emitir(ctx, c); !errors.Is(err, context.Canceled) || errors.Is(err, mtxca.ErrResultadoIncierto) || len(tr.Calls()) != 0 {
			t.Errorf("%s cancelada: %v (%d pedidos)", op, err, len(tr.Calls()))
		}
	}
}

type ticketRoto struct{ arcatest.FakeTicketStorage }

func (ticketRoto) Get(context.Context, string, func(error)) (*wsaa.Ticket, error) {
	return nil, &common.AuthError{Message: "sin ticket", Cause: &common.SoapError{Message: "corte", Uncertain: true}}
}

func TestRequiereRecuperacion(t *testing.T) {
	rechazo := func(op string, codigos ...int) error {
		e := &common.RechazoError{Operacion: op}
		for _, c := range codigos {
			e.Errors = append(e.Errors, common.ServiceErrorDetail{Code: c})
		}
		return fmt.Errorf("envuelto: %w", e)
	}
	for _, x := range []struct {
		err  error
		want bool
	}{
		{rechazo(mtxca.OperacionCAE, 115, mtxca.CodigoNumeroNoCorrelativo), true},
		{rechazo(mtxca.OperacionAjusteIVA, mtxca.CodigoSolicitudConcurrente), true},
		{rechazo(mtxca.OperacionCAE, 115), false},
		{rechazo(mtxca.OperacionCAEA, mtxca.CodigoNumeroNoCorrelativo), false},
		{&common.ServiceError{Errors: []common.ServiceErrorDetail{{Code: 102}}}, false},
		{nil, false},
	} {
		if got := mtxca.RequiereRecuperacion(x.err); got != x.want {
			t.Errorf("RequiereRecuperacion(%v) = %v", x.err, got)
		}
	}
}

func TestIntento(t *testing.T) {
	c := facturaA(func(c *mtxca.Comprobante) { c.ImporteTotal = 122.005 })
	i := c.Intento()
	const want = `{"codigoTipoComprobante":1,"numeroPuntoVenta":4000,"numeroComprobante":1,"importeTotal":122,"codigoTipoDocumento":80,"numeroDocumento":"30000000007","fechaEmision":"20261101"}`
	b, err := json.Marshal(i)
	var vuelta mtxca.Intento
	if err != nil || string(b) != want || json.Unmarshal(b, &vuelta) != nil || vuelta != i {
		t.Errorf("JSON %s, %v", b, err)
	}
}

func TestRecuperar(t *testing.T) {
	const op = "consultarComprobante"
	enARCA := func(total, doc, extra string) arcatest.Reply {
		return resp(op, "<comprobante><codigoTipoComprobante>6</codigoTipoComprobante><numeroPuntoVenta>4000</numeroPuntoVenta><numeroComprobante>5</numeroComprobante>"+
			"<fechaEmision>2026-11-01</fechaEmision>"+extra+doc+"<importeSubtotal>100</importeSubtotal><importeTotal>"+total+"</importeTotal>"+
			"<codigoMoneda>PES</codigoMoneda><codigoConcepto>1</codigoConcepto><arrayItems><item><descripcion>x</descripcion>"+
			"<codigoUnidadMedida>7</codigoUnidadMedida><codigoCondicionIVA>5</codigoCondicionIVA><importeItem>121</importeItem></item></arrayItems></comprobante>")
	}
	const conCAE = "<codigoTipoAutorizacion>E</codigoTipoAutorizacion><codigoAutorizacion>" + cae + "</codigoAutorizacion>"
	const dni = "<codigoTipoDocumento>96</codigoTipoDocumento><numeroDocumento>00012345</numeroDocumento>"
	i := mtxca.Intento{CodigoTipoComprobante: 6, NumeroPuntoVenta: 4000, NumeroComprobante: 5, ImporteTotal: 121, FechaEmision: fecha("20261101")}
	conDNI := i
	conDNI.CodigoTipoDocumento, conDNI.NumeroDocumento = common.DocTipoDNI, "12345"
	sinFecha, otraFecha, anonimo, otroTipo := i, i, i, conDNI
	sinFecha.FechaEmision, otraFecha.FechaEmision = common.Fecha{}, fecha("20261102")
	anonimo.CodigoTipoDocumento, anonimo.NumeroDocumento = common.DocTipoConsumidorFinal, "0"
	otroTipo.CodigoTipoDocumento = common.DocTipoCUIT
	for nombre, x := range map[string]struct {
		intento mtxca.Intento
		ultimo  int
		cbte    arcatest.Reply
		want    mtxca.EstadoRecuperacion
	}{
		"no emitido":             {i, 4, nil, mtxca.NoEmitido},
		"autorizado":             {i, 5, enARCA("121", "", conCAE), mtxca.Autorizado},
		"con emisiones después":  {i, 9, enARCA("121", "", conCAE), mtxca.Autorizado},
		"diferencia de 0,01":     {i, 5, enARCA("121.01", "", conCAE), mtxca.Autorizado},
		"diferencia de 0,02":     {i, 5, enARCA("120.98", "", conCAE), mtxca.Conflicto},
		"sin fecha":              {sinFecha, 5, enARCA("121", "", conCAE), mtxca.Autorizado},
		"otra fecha":             {otraFecha, 5, enARCA("121", "", conCAE), mtxca.Conflicto},
		"consumidor final":       {anonimo, 5, enARCA("121", "", conCAE), mtxca.Autorizado},
		"documento con ceros":    {conDNI, 5, enARCA("121", dni, conCAE), mtxca.Autorizado},
		"otro receptor":          {i, 5, enARCA("121", dni, conCAE), mtxca.Conflicto},
		"otro tipo de documento": {otroTipo, 5, enARCA("121", dni, conCAE), mtxca.Conflicto},
	} {
		c, tr := cliente(t, respuestas{opUltimo: {ultimo(x.ultimo)}, op: {x.cbte}})
		r, err := c.Recuperar(t.Context(), x.intento)
		if err != nil || r.Estado != x.want {
			t.Errorf("%s: %+v, %v", nombre, r, err)
			continue
		}
		if x.want == mtxca.NoEmitido {
			if r.Comprobante != nil || metodos(tr) != opUltimo {
				t.Errorf("%s: %+v (%s)", nombre, r, metodos(tr))
			}
		} else if r.Comprobante.CodigoAutorizacion != cae {
			t.Errorf("%s: %+v", nombre, r.Comprobante)
		}
	}
	// No se puede dar por autorizado un comprobante sin CAE, ni decidir nada si
	// fallan las consultas.
	c, _ := cliente(t, respuestas{
		opUltimo: {ultimo(5), ultimo(5), resp(opUltimo, errores("1501:x"))},
		op:       {enARCA("121", "", ""), resp(op, errores("1602:x"))},
	})
	_, err := c.Recuperar(t.Context(), i)
	if !errors.Is(err, common.ErrResponse) || !strings.Contains(err.Error(), "6-4000-5") {
		t.Error(err)
	}
	for range 2 {
		_, err = c.Recuperar(t.Context(), i)
		esperar(t, err, common.ErrService)
	}
}
