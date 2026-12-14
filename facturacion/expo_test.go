package facturacion_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
)

const (
	nsExpo = "http://ar.gov.afip.dif.fexv1/"
	opExpo = facturacion.OperacionExpo
	sinErr = "<FEXErr><ErrCode>0</ErrCode><ErrMsg>OK</ErrMsg></FEXErr><FEXEvents><EventCode>0</EventCode><EventMsg>OK</EventMsg></FEXEvents>"
)

// wsfex arma la respuesta de una operación de WSFEX, sin errores ni eventos.
func wsfex(method, inner string) arcatest.Reply { return wsfexCon(method, inner, sinErr) }

func wsfexCon(method, inner, final string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Response(method+"Response", "<"+method+"Result>"+inner+final+"</"+method+"Result>", nsExpo))
}

func errorExpo(method, code, msg string) arcatest.Reply {
	return wsfexCon(method, "", "<FEXErr><ErrCode>"+code+"</ErrCode><ErrMsg>"+msg+"</ErrMsg></FEXErr>")
}

// El último ID es 41, y el último número, 9.
var (
	ultimoID   = wsfex("FEXGetLast_ID", "<FEXResultGet><Id>41</Id></FEXResultGet>")
	ultimoExpo = wsfex("FEXGetLast_CMP", "<FEXResult_LastCMP><Cbte_nro>9</Cbte_nro><Cbte_fecha>20261209</Cbte_fecha></FEXResult_LastCMP>")
)

// resultAuth arma el FEXResultAuth del ID 42 y el punto de venta 3; extra es lo que sigue a
// Cbte_nro.
func resultAuth(tipo, nro int, extra string) string {
	return fmt.Sprintf("<FEXResultAuth><Id>42</Id><Cuit>%s</Cuit><Cbte_tipo>%d</Cbte_tipo><Punto_vta>3</Punto_vta><Cbte_nro>%d</Cbte_nro>%s</FEXResultAuth>",
		cuitEmisor, tipo, nro, extra)
}

// autorizadaExpo es la aprobación del ID 42.
func autorizadaExpo(tipo, nro int, reproceso string) arcatest.Reply {
	return wsfex(opExpo, resultAuth(tipo, nro, "<Cae>"+cae+"</Cae><Fch_venc_Cae>20261223</Fch_venc_Cae><Fch_cbte>20261210</Fch_cbte>"+
		"<Resultado>A</Resultado><Reproceso>"+reproceso+"</Reproceso>"))
}

func bienes() facturacion.ComprobanteExpo {
	return facturacion.ComprobanteExpo{
		PtoVta: 3, CbteTipo: facturacion.FacturaE, TipoExpo: facturacion.ExpoBienes, Pais: 203,
		Cliente: facturacion.ClienteExpo{Nombre: "ACME LTDA", CUITPais: 50000000059, Domicilio: "Rua 1, São Paulo", IDImpositivo: "12.345/0001-90"},
		Moneda:  facturacion.MonedaDolares, Cotizacion: 1015.5, FormaPago: "Transferencia", Incoterms: "FOB", Fecha: fecha("20261210"),
		Items: []facturacion.ItemExpo{
			{Codigo: "A1", Descripcion: "Vino tinto", Cantidad: 3, Unidad: 7, PrecioUnitario: 10.1},
			{Codigo: "A2", Descripcion: "Vino blanco", Cantidad: 1, Unidad: 7, PrecioUnitario: 5, Bonificacion: 0.5},
		},
	}
}

func reenvio() facturacion.ComprobanteExpo {
	c := bienes()
	c.ID, c.CbteNro = 42, 10
	return c
}

func TestFacturarExpo(t *testing.T) {
	c, tr := cliente(t, respuestas{"FEXGetLast_ID": {ultimoID}, "FEXGetLast_CMP": {ultimoExpo}, opExpo: {autorizadaExpo(19, 10, "N")}})
	cbte := bienes()
	f, err := c.FacturarExpo(t.Context(), cbte)
	if err != nil {
		t.Fatal(err)
	}
	want := &facturacion.FacturaExpo{
		ID: 42, PtoVta: 3, CbteTipo: facturacion.FacturaE, CbteNro: 10, CAE: cae,
		CAEVencimiento: fecha("20261223"), Fecha: fecha("20261210"), Total: 34.8,
	}
	if !reflect.DeepEqual(f, want) {
		t.Errorf("FacturarExpo = %+v", f)
	}
	if cbte.ID != 0 || cbte.Items[0].Total != 0 {
		t.Error("no tiene que modificar el comprobante recibido")
	}
	for _, r := range tr.Calls() {
		b := cuerpo(r)
		if r.URL != "https://wswhomo.afip.gov.ar/wsfexv1/service.asmx" || r.SOAPAction != nsExpo+r.Method {
			t.Errorf("%s: pedido a %s (%s)", r.Method, r.URL, r.SOAPAction)
		}
		switch r.Method {
		case "FEXGetLast_CMP":
			// Los parámetros van dentro de Auth.
			if !strings.Contains(b, "<Cuit>"+cuitEmisor+"</Cuit><Pto_venta>3</Pto_venta><Cbte_Tipo>19</Cbte_Tipo></Auth></FEXGetLast_CMP>") {
				t.Errorf("FEXGetLast_CMP: %s", b)
			}
		case opExpo:
			const cmp = "</Auth><Cmp><Id>42</Id><Fecha_cbte>20261210</Fecha_cbte><Cbte_Tipo>19</Cbte_Tipo><Punto_vta>3</Punto_vta><Cbte_nro>10</Cbte_nro>" +
				"<Tipo_expo>1</Tipo_expo><Permiso_existente>N</Permiso_existente><Dst_cmp>203</Dst_cmp><Cliente>ACME LTDA</Cliente>" +
				"<Cuit_pais_cliente>50000000059</Cuit_pais_cliente><Domicilio_cliente>Rua 1, São Paulo</Domicilio_cliente>" +
				"<Id_impositivo>12.345/0001-90</Id_impositivo><Moneda_Id>DOL</Moneda_Id><Moneda_ctz>1015.500000</Moneda_ctz><Imp_total>34.80</Imp_total>" +
				"<Forma_pago>Transferencia</Forma_pago><Incoterms>FOB</Incoterms><Idioma_cbte>1</Idioma_cbte><Items>" +
				"<Item><Pro_codigo>A1</Pro_codigo><Pro_ds>Vino tinto</Pro_ds><Pro_qty>3.000000</Pro_qty><Pro_umed>7</Pro_umed>" +
				"<Pro_precio_uni>10.100000</Pro_precio_uni><Pro_bonificacion>0.000000</Pro_bonificacion><Pro_total_item>30.30</Pro_total_item></Item>" +
				"<Item><Pro_codigo>A2</Pro_codigo><Pro_ds>Vino blanco</Pro_ds><Pro_qty>1.000000</Pro_qty><Pro_umed>7</Pro_umed>" +
				"<Pro_precio_uni>5.000000</Pro_precio_uni><Pro_bonificacion>0.500000</Pro_bonificacion><Pro_total_item>4.50</Pro_total_item></Item></Items></Cmp>"
			if !strings.Contains(b, cmp) {
				t.Errorf("FEXAuthorize: %s", b)
			}
		}
	}
	if len(tr.Calls()) != 3 {
		t.Errorf("pedidos: %s", metodos(tr))
	}
}

// Los elementos que se envían vacíos o no se envían.
func TestPedidoFEXAuthorize(t *testing.T) {
	servicios := func(c *facturacion.ComprobanteExpo) { c.TipoExpo, c.Incoterms = facturacion.ExpoServicios, "" }
	for nombre, c := range map[string]struct {
		tipo   int
		cambio func(*facturacion.ComprobanteExpo)
		tiene  []string
		falta  []string
	}{
		"servicios": {19, servicios, []string{"<Permiso_existente/>", "<Fecha_pago>20261210</Fecha_pago>"}, []string{"<Incoterms"}},
		"nota de crédito": {21, func(c *facturacion.ComprobanteExpo) {
			c.CbteTipo, c.FormaPago = facturacion.NotaCreditoE, ""
			c.CbtesAsoc = []facturacion.AsociadoExpo{{CbteTipo: facturacion.FacturaE, PtoVta: 3, CbteNro: 9, CUIT: 20123456786}}
		}, []string{"<Permiso_existente/>", "<Cmps_asoc><Cmp_asoc><Cbte_tipo>19</Cbte_tipo><Cbte_punto_vta>3</Cbte_punto_vta>" +
			"<Cbte_nro>9</Cbte_nro><Cbte_cuit>20123456786</Cbte_cuit></Cmp_asoc></Cmps_asoc>"}, []string{"<Fecha_pago", "<Forma_pago"}},
		"permisos": {19, func(c *facturacion.ComprobanteExpo) {
			c.PermisoExistente, c.Permisos = "S", []facturacion.PermisoExpo{{ID: "26001EC01000001A"}}
		}, []string{"<Permiso_existente>S</Permiso_existente><Permisos><Permiso><Id_permiso>26001EC01000001A</Id_permiso><Dst_merc>0</Dst_merc></Permiso></Permisos><Dst_cmp>"}, nil},
		"moneda extranjera sin cotización": {19, func(c *facturacion.ComprobanteExpo) { c.Cotizacion, c.CanMisMonExt = 0, "S" },
			[]string{"<Moneda_Id>DOL</Moneda_Id><CanMisMonExt>S</CanMisMonExt>"}, []string{"<Moneda_ctz"}},
		"cliente con identificación propia": {19, func(c *facturacion.ComprobanteExpo) { c.Cliente.CUITPais = 0 },
			[]string{"<Cuit_pais_cliente>0</Cuit_pais_cliente>"}, nil},
		"renglones sin cantidad": {19, func(c *facturacion.ComprobanteExpo) {
			c.Items = []facturacion.ItemExpo{
				{Descripcion: "Vino", Cantidad: 10, Unidad: 7, PrecioUnitario: 10},
				{Descripcion: "Seña", Unidad: facturacion.UnidadSena, Total: -20},
				{Descripcion: "Bonificación", Unidad: facturacion.UnidadBonificacion, Total: -5.5},
				{Descripcion: "Muestra sin cargo", Unidad: facturacion.UnidadSinCantidad},
			}
		}, []string{"<Imp_total>74.50</Imp_total>", "<Pro_qty>0.000000</Pro_qty><Pro_umed>97</Pro_umed><Pro_precio_uni>0.000000</Pro_precio_uni>" +
			"<Pro_bonificacion>0.000000</Pro_bonificacion><Pro_total_item>-20.00</Pro_total_item>"}, []string{"<Pro_codigo"}},
	} {
		t.Run(nombre, func(t *testing.T) {
			cl, tr := cliente(t, respuestas{opExpo: {autorizadaExpo(c.tipo, 10, "N")}})
			cbte := reenvio()
			c.cambio(&cbte)
			if _, err := cl.FacturarExpo(t.Context(), cbte); err != nil {
				t.Fatal(err)
			}
			if metodos(tr) != opExpo {
				t.Errorf("con ID y CbteNro no consulta los últimos: %s", metodos(tr))
			}
			b := cuerpo(tr.Calls()[0])
			for _, x := range c.tiene {
				if !strings.Contains(b, x) {
					t.Errorf("falta %s en\n%s", x, b)
				}
			}
			for _, x := range c.falta {
				if strings.Contains(b, x) {
					t.Errorf("sobra %s en\n%s", x, b)
				}
			}
		})
	}
}

// Lo que no está en la referencia de TypeScript: valores que en Go son posibles y
// allá no, o al revés.
func TestDatosInvalidosExpo(t *testing.T) {
	c, tr := cliente(t, respuestas{})
	item := func(f func(*facturacion.ItemExpo)) func(*facturacion.ComprobanteExpo) {
		return func(c *facturacion.ComprobanteExpo) { f(&c.Items[0]) }
	}
	for _, x := range []struct {
		campo  string
		cambio func(*facturacion.ComprobanteExpo)
	}{
		{"pais", func(c *facturacion.ComprobanteExpo) { c.Pais = -1 }},
		{"items[0].cantidad", item(func(i *facturacion.ItemExpo) { i.Cantidad = math.NaN() })},
		{"items[0].precioUnitario", item(func(i *facturacion.ItemExpo) { i.PrecioUnitario = math.Inf(1) })},
		{"items[0].bonificacion", item(func(i *facturacion.ItemExpo) { i.Bonificacion = math.NaN() })},
		{"items[0].total", item(func(i *facturacion.ItemExpo) { i.Cantidad, i.PrecioUnitario, i.Unidad, i.Total = 0, 0, 0, math.NaN() })},
		{"items[0].total", item(func(i *facturacion.ItemExpo) { i.Cantidad, i.PrecioUnitario, i.Unidad = 0, 0, facturacion.UnidadSena })},
		{"items[0].total", item(func(i *facturacion.ItemExpo) {
			i.Cantidad, i.PrecioUnitario, i.Unidad = 0, 0, facturacion.UnidadBonificacion
		})},
		{"items[0]", item(func(i *facturacion.ItemExpo) { i.Cantidad, i.PrecioUnitario = 1e7, 1e6 })},
		{"items[0]", item(func(i *facturacion.ItemExpo) { i.Bonificacion = 1e13 + 30.3 })},
		{"cotizacion", func(c *facturacion.ComprobanteExpo) { c.Cotizacion = math.NaN() }},
		// Los detecta el control contra el WSDL.
		{"idiomaCbte", func(c *facturacion.ComprobanteExpo) { c.Idioma = -1 }},
		{"cmpsAsoc[0].cbteCuit", func(c *facturacion.ComprobanteExpo) {
			c.CbtesAsoc = []facturacion.AsociadoExpo{{CbteTipo: 88, PtoVta: 1, CbteNro: 1}}
		}},
	} {
		cbte := bienes()
		x.cambio(&cbte)
		_, err := c.FacturarExpo(t.Context(), cbte)
		if e := como[*common.ValidationError](t, err); !strings.HasSuffix(e.Field, x.campo) {
			t.Errorf("campo %q, se esperaba %q (%v)", e.Field, x.campo, err)
		}
	}
	if _, err := c.AutorizarExpo(t.Context(), facturacion.SolicitudExpo{}); !errors.Is(err, common.ErrValidation) {
		t.Errorf("AutorizarExpo sin datos: %v", err)
	}
	if n := len(tr.Calls()); n != 0 {
		t.Errorf("%d pedidos con datos inválidos", n)
	}
}

func TestRespuestasExpo(t *testing.T) {
	emitir := func(t *testing.T, cbte facturacion.ComprobanteExpo, r arcatest.Reply) (*facturacion.FacturaExpo, error) {
		c, tr := cliente(t, respuestas{"FEXGetLast_ID": {ultimoID}, "FEXGetLast_CMP": {ultimoExpo}, opExpo: {r}})
		f, err := c.FacturarExpo(t.Context(), cbte)
		if n := strings.Count(metodos(tr), opExpo); n != 1 {
			t.Errorf("%d pedidos: una emisión no se reintenta", n)
		}
		return f, err
	}
	const evento = "<FEXErr><ErrCode>0</ErrCode></FEXErr><FEXEvents><EventCode>12</EventCode><EventMsg>Aviso</EventMsg></FEXEvents>"

	t.Run("con observaciones", func(t *testing.T) {
		f, err := emitir(t, reenvio(), wsfexCon(opExpo, resultAuth(19, 10, "<Cae>"+cae+"</Cae><Resultado>A</Resultado><Motivos_Obs>ojo</Motivos_Obs>"), evento))
		if err != nil || f.Observaciones != "ojo" || !reflect.DeepEqual(f.Eventos, []facturacion.Mensaje{{Code: 12, Msg: "Aviso"}}) || !f.CAEVencimiento.IsZero() {
			t.Errorf("FacturarExpo = %+v, %v", f, err)
		}
	})
	t.Run("rechazo", func(t *testing.T) {
		for _, obs := range []string{"Cotizacion fuera de rango", ""} {
			_, err := emitir(t, reenvio(), wsfex(opExpo, resultAuth(19, 10, "<Resultado>R</Resultado><Motivos_Obs>"+obs+"</Motivos_Obs>")))
			e := como[*common.RechazoError](t, err)
			if e.Operacion != opExpo || !strings.Contains(e.Error(), "19-3-10 (Id 42)") || facturacion.RequiereRecuperacion(err) {
				t.Errorf("rechazo: %+v", e)
			}
			if obs == "" && len(e.Observaciones) != 0 || obs != "" && (e.Observaciones[0].Msg != obs || !strings.Contains(e.Error(), obs)) {
				t.Errorf("observaciones: %+v", e.Observaciones)
			}
		}
	})
	t.Run("FEXErr", func(t *testing.T) {
		_, err := emitir(t, reenvio(), errorExpo(opExpo, "1720", "Permisos: no debe enviarse"))
		if e := como[*facturacion.WSFEError](t, err); !e.TieneCodigo(1720) || e.Error() != "WSFEX Error: [1720] Permisos: no debe enviarse" {
			t.Errorf("FEXErr: %v", err)
		}
	})
	t.Run("autenticación", func(t *testing.T) {
		for _, code := range []string{"1000", "1001"} {
			_, err := emitir(t, reenvio(), errorExpo(opExpo, code, "Usuario no autorizado"))
			if e := como[*common.AuthError](t, err); e.FaultCode != code || e.Retryable || !errors.Is(err, facturacion.ErrWSFE) {
				t.Errorf("%s: %+v", code, e)
			}
		}
	})
	t.Run("sin conexión", func(t *testing.T) {
		_, err := emitir(t, reenvio(), arcatest.RefusedReply())
		if e := como[*common.SoapError](t, err); e.Uncertain || errors.Is(err, facturacion.ErrResultadoInciertoExpo) {
			t.Errorf("sin conexión: %v", err)
		}
	})
	t.Run("ID usado por otro comprobante", func(t *testing.T) {
		conflicto := func(cbte facturacion.ComprobanteExpo, r arcatest.Reply, nro int64) {
			t.Helper()
			_, err := emitir(t, cbte, r)
			e := como[*facturacion.ConflictoExpo](t, err)
			if e.Solicitud.ID != 42 || e.Solicitud.CbteNro != 10 || e.Respuesta.CbteNro != nro || e.Code() != "ARCA_CONFLICTO_EXPO" ||
				!errors.Is(err, facturacion.ErrConflictoExpo) || !errors.Is(err, common.ErrArca) || !strings.Contains(e.Error(), "el 19-3-10 no se autorizó") {
				t.Errorf("conflicto: %+v", e)
			}
		}
		conflicto(bienes(), autorizadaExpo(19, 77, "S"), 77)
		conflicto(reenvio(), autorizadaExpo(20, 10, "S"), 10)
		otroPtoVta := wsfex(opExpo, strings.Replace(resultAuth(19, 10, "<Resultado>A</Resultado>"), "<Punto_vta>3", "<Punto_vta>4", 1))
		conflicto(reenvio(), otroPtoVta, 10)
		// El mismo comprobante, pero con un ID recién calculado.
		conflicto(bienes(), autorizadaExpo(19, 10, "S"), 10)
	})
	t.Run("reenvío ya autorizado", func(t *testing.T) {
		if f, err := emitir(t, reenvio(), autorizadaExpo(19, 10, "S")); err != nil || !f.Reproceso || f.CAE != cae {
			t.Errorf("reenvío = %+v, %v", f, err)
		}
	})
}

func TestResultadoInciertoExpo(t *testing.T) {
	for nombre, r := range map[string]arcatest.Reply{
		"conexión cortada":     arcatest.ErrorReply(&net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}),
		"HTTP 503":             arcatest.StatusReply(503, "", nil),
		"timeout":              arcatest.HangReply(),
		"error interno 501":    errorExpo(opExpo, "501", "Error interno de base de datos"),
		"error interno 505":    errorExpo(opExpo, "505", "transacción activa"),
		"sin resultado":        wsfex(opExpo, ""),
		"resultado inesperado": wsfex(opExpo, resultAuth(19, 10, "<Resultado>X</Resultado>")),
		"número ilegible":      wsfex(opExpo, strings.Replace(resultAuth(19, 10, "<Resultado>A</Resultado>"), "<Cbte_nro>10", "<Cbte_nro>diez", 1)),
		"sin CAE":              wsfex(opExpo, resultAuth(19, 10, "<Resultado>A</Resultado>")),
	} {
		t.Run(nombre, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c, tr := cliente(t, respuestas{
					"FEXGetLast_ID": {ultimoID}, "FEXGetLast_CMP": {ultimoExpo}, opExpo: {r, autorizadaExpo(19, 10, "S")},
				})
				cbte := bienes()
				_, err := c.FacturarExpo(t.Context(), cbte)
				e := como[*facturacion.ResultadoInciertoExpo](t, err)
				if e.Intento != (facturacion.IntentoExpo{ID: 42, CbteNro: 10, Fecha: fecha("20261210")}) || e.Cause == nil || e.Code() != "ARCA_RESULTADO_INCIERTO_EXPO" {
					t.Errorf("ResultadoInciertoExpo: %+v", e)
				}
				if !errors.Is(err, facturacion.ErrResultadoInciertoExpo) || !errors.Is(err, common.ErrArca) ||
					errors.Is(err, facturacion.ErrWSFE) || errors.Is(err, common.ErrService) {
					t.Errorf("centinelas: %v", err)
				}
				if r, ok := errors.AsType[*common.ResponseError](err); ok && !r.Uncertain {
					t.Errorf("la causa no es incierta: %+v", r)
				}
				if metodos(tr) == "" || strings.Count(metodos(tr), opExpo) != 1 {
					t.Errorf("pedidos: %s", metodos(tr))
				}

				// El reenvío, con el intento guardado como JSON o con la solicitud.
				b, err := json.Marshal(e.Intento)
				var i facturacion.IntentoExpo
				if err != nil || json.Unmarshal(b, &i) != nil {
					t.Fatalf("JSON: %s, %v", b, err)
				}
				cbte.ID, cbte.CbteNro, cbte.Fecha = i.ID, i.CbteNro, i.Fecha
				f, err := c.FacturarExpo(t.Context(), cbte)
				if err != nil || !f.Reproceso {
					t.Fatalf("reenvío = %+v, %v", f, err)
				}
				if _, err := c.AutorizarExpo(t.Context(), e.Solicitud); err != nil {
					t.Fatal(err)
				}
				calls := tr.Calls()
				n := len(calls)
				if a, b := cuerpo(calls[n-3]), cuerpo(calls[n-1]); n != 5 || a != b || cuerpo(calls[n-2]) != a {
					t.Errorf("los reenvíos no son iguales al original (%s)\n%s\n%s", metodos(tr), a, b)
				}
			})
		})
	}
}

func TestNumeracionExpo(t *testing.T) {
	// El error es el de la consulta que falló, no la cancelación de la otra.
	c, tr := cliente(t, respuestas{"FEXGetLast_ID": {errorExpo("FEXGetLast_ID", "1014", "x")}, "FEXGetLast_CMP": {arcatest.HangReply()}})
	_, err := c.FacturarExpo(t.Context(), bienes())
	if !errors.Is(err, facturacion.ErrWSFE) || strings.Contains(metodos(tr), opExpo) {
		t.Errorf("error: %v (%s)", err, metodos(tr))
	}

	// Solo consulta lo que falta.
	c, tr = cliente(t, respuestas{"FEXGetLast_ID": {ultimoID}, opExpo: {autorizadaExpo(19, 10, "N")}})
	cbte := reenvio()
	cbte.ID = 0
	if _, err := c.FacturarExpo(t.Context(), cbte); err != nil || metodos(tr) != "FEXGetLast_ID "+opExpo {
		t.Errorf("con CbteNro: %v (%s)", err, metodos(tr))
	}
}

func TestAutorizarExpo(t *testing.T) {
	c, _ := cliente(t, respuestas{opExpo: {wsfex(opExpo, resultAuth(19, 1, "<Resultado>R</Resultado><Motivos_Obs>x</Motivos_Obs>"))}})
	r, err := c.AutorizarExpo(t.Context(), facturacion.SolicitudExpo{
		ID: 1, CbteTipo: facturacion.FacturaE, FechaCbte: fecha("20261210"), PuntoVta: 3, CbteNro: 1, TipoExpo: facturacion.ExpoServicios,
		DstCmp: 203, Cliente: "X", CUITPaisCliente: 50000000059, DomicilioCliente: "Y", MonedaID: "DOL", MonedaCtz: 1000, ImpTotal: 10,
		IdiomaCbte: facturacion.IdiomaEspanol, FechaPago: fecha("20261210"),
		Items: []facturacion.ItemExpo{{Descripcion: "Servicio", Cantidad: 1, Unidad: 7, PrecioUnitario: 10, Total: 10}},
	})
	// Un rechazo se devuelve tal cual.
	if err != nil || r.Resultado != "R" || r.MotivosObs != "x" || r.CUIT != 20123456786 {
		t.Errorf("AutorizarExpo = %+v, %v", r, err)
	}
}

func TestConsultasExpo(t *testing.T) {
	const get = "FEXGetCMP"
	inner := "<FEXResultGet><Id>42</Id><Fecha_cbte>20261210</Fecha_cbte><Cbte_tipo>19</Cbte_tipo><Punto_vta>3</Punto_vta><Cbte_nro>10</Cbte_nro>" +
		"<Tipo_expo>2</Tipo_expo><Dst_cmp>203</Dst_cmp><Cuit_pais_cliente>55000002206</Cuit_pais_cliente><Moneda_Id>DOL</Moneda_Id>" +
		"<Moneda_ctz>1015.500000</Moneda_ctz><Imp_total>100.00</Imp_total><Idioma_cbte>1</Idioma_cbte><Items><Item><Pro_codigo>007</Pro_codigo>" +
		"<Pro_ds>Servicio</Pro_ds><Pro_qty>1.333333</Pro_qty><Pro_umed>7</Pro_umed><Pro_precio_uni>75</Pro_precio_uni>" +
		"<Pro_bonificacion>0</Pro_bonificacion><Pro_total_item>100</Pro_total_item></Item></Items><Fecha_cbte_cae>20261210</Fecha_cbte_cae>" +
		"<Cae>06123456789012</Cae><Resultado>A</Resultado><Motivos_Obs>Obs X</Motivos_Obs></FEXResultGet>"
	c, tr := cliente(t, respuestas{
		get:                {wsfexCon(get, inner, "<FEXEvents><EventCode>7</EventCode><EventMsg>e</EventMsg></FEXEvents>"), wsfex(get, "")},
		"FEXGetLast_CMP":   {ultimoExpo, errorExpo("FEXGetLast_CMP", "1520", "Punto de venta invalido"), wsfex("FEXGetLast_CMP", "")},
		"FEXGetLast_ID":    {ultimoID, errorExpo("FEXGetLast_ID", "E-1", "Error raro"), wsfex("FEXGetLast_ID", "")},
		"FEXGetPARAM_Ctz":  {wsfex("FEXGetPARAM_Ctz", "<FEXResultGet><Mon_ctz>1015.5</Mon_ctz><Mon_fecha>20261209</Mon_fecha></FEXResultGet>"), wsfex("FEXGetPARAM_Ctz", "")},
		"FEXCheck_Permiso": {wsfex("FEXCheck_Permiso", "<FEXResultGet><Status>OK</Status></FEXResultGet>"), wsfex("FEXCheck_Permiso", "<FEXResultGet/>")},
	}, func(c *facturacion.Config) { c.Retries = new(0) })
	ctx := t.Context()
	pedido := func(want string) {
		t.Helper()
		calls := tr.Calls()
		if b := cuerpo(calls[len(calls)-1]); !strings.Contains(b, want) {
			t.Errorf("falta %s en\n%s", want, b)
		}
	}
	sinCampo := func(err error) {
		t.Helper()
		if !errors.Is(err, common.ErrResponse) {
			t.Errorf("sin el dato: %v", err)
		}
	}

	r, err := c.ConsultarComprobanteExpo(ctx, 3, facturacion.FacturaE, 10)
	if err != nil || r.CAE != "06123456789012" || r.CUITPaisCliente != 55000002206 || r.MonedaCtz != 1015.5 || r.ImpTotal != 100 || r.MotivosObs != "Obs X" ||
		len(r.Items) != 1 || r.Items[0].Codigo != "007" || r.Items[0].Cantidad != 1.333333 || len(r.Eventos) != 1 {
		t.Errorf("ConsultarComprobanteExpo = %+v, %v", r, err)
	}
	pedido("</Auth><Cmp><Cbte_tipo>19</Cbte_tipo><Punto_vta>3</Punto_vta><Cbte_nro>10</Cbte_nro></Cmp>")
	_, err = c.ConsultarComprobanteExpo(ctx, 3, facturacion.FacturaE, 10)
	sinCampo(err)

	if n, err := c.UltimoComprobanteExpo(ctx, 3, facturacion.FacturaE); err != nil || n != 9 {
		t.Errorf("UltimoComprobanteExpo = %d, %v", n, err)
	}
	if _, err := c.UltimoComprobanteExpo(ctx, 3, facturacion.FacturaE); !como[*facturacion.WSFEError](t, err).TieneCodigo(1520) {
		t.Errorf("con FEXErr: %v", err)
	}
	_, err = c.UltimoComprobanteExpo(ctx, 3, facturacion.FacturaE)
	sinCampo(err)

	if n, err := c.UltimoIDExpo(ctx); err != nil || n != 41 {
		t.Errorf("UltimoIDExpo = %d, %v", n, err)
	}
	if _, err := c.UltimoIDExpo(ctx); como[*facturacion.WSFEError](t, err).Errors[0].RawCode != "E-1" || err.Error() != "WSFEX Error: [E-1] Error raro" {
		t.Errorf("con un código no numérico: %v", err)
	}
	_, err = c.UltimoIDExpo(ctx)
	sinCampo(err)

	if x, err := c.CotizacionExpo(ctx, "DOL", fecha("20261209")); err != nil || *x != (facturacion.Cotizacion{MonID: "DOL", MonCotiz: 1015.5, FchCotiz: "20261209"}) {
		t.Errorf("CotizacionExpo = %+v, %v", x, err)
	}
	pedido("</Auth><Mon_id>DOL</Mon_id><FchCotiz>20261209</FchCotiz></FEXGetPARAM_Ctz>")
	_, err = c.CotizacionExpo(ctx, "DOL", common.Fecha{})
	sinCampo(err)
	pedido("</Auth><Mon_id>DOL</Mon_id></FEXGetPARAM_Ctz>")

	if s, err := c.VerificarPermisoExpo(ctx, facturacion.PermisoExpo{ID: "26001EC01000001A", Pais: 203}); err != nil || s != "OK" {
		t.Errorf("VerificarPermisoExpo = %q, %v", s, err)
	}
	pedido("</Auth><ID_Permiso>26001EC01000001A</ID_Permiso><Dst_merc>203</Dst_merc></FEXCheck_Permiso>")
	_, err = c.VerificarPermisoExpo(ctx, facturacion.PermisoExpo{ID: "x", Pais: 203})
	sinCampo(err)
}

func TestTablasExpo(t *testing.T) {
	parametro := func(prefijo, id string) string {
		return fmt.Sprintf("<%[1]s_Id>%[2]s</%[1]s_Id><%[1]s_Ds>uno</%[1]s_Ds><%[1]s_vig_desde>20100917</%[1]s_vig_desde><%[1]s_vig_hasta>NULL</%[1]s_vig_hasta>", prefijo, id)
	}
	param := facturacion.Parametro{ID: 7, Desc: "uno", FchDesde: "20100917", FchHasta: "NULL"}
	pedir := func(f any) func(*facturacion.Client, context.Context) (any, error) {
		return func(c *facturacion.Client, ctx context.Context) (any, error) {
			out := reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(c), reflect.ValueOf(ctx)})
			err, _ := out[1].Interface().(error)
			return out[0].Interface(), err
		}
	}
	type cl = *facturacion.Client
	for _, x := range []struct {
		method, item, inner string
		f                   func(*facturacion.Client, context.Context) (any, error)
		want                any
	}{
		{"FEXGetPARAM_Cbte_Tipo", "Cbte_Tipo", parametro("Cbte", "7"), pedir(cl.TiposComprobanteExpo), []facturacion.Parametro{param}},
		{"FEXGetPARAM_Tipo_Expo", "Tex", parametro("Tex", "7"), pedir(cl.TiposExpo), []facturacion.Parametro{param}},
		{"FEXGetPARAM_Idiomas", "Idi", parametro("Idi", "7"), pedir(cl.IdiomasExpo), []facturacion.Parametro{param}},
		{"FEXGetPARAM_UMed", "UMed", parametro("Umed", "7"), pedir(cl.UnidadesMedidaExpo), []facturacion.Parametro{param}},
		{"FEXGetPARAM_Opcionales", "Opc", parametro("Opc", "7"), pedir(cl.TiposOpcionalExpo), []facturacion.Parametro{param}},
		{"FEXGetPARAM_MON", "Mon", parametro("Mon", "DOL"), pedir(cl.MonedasExpo),
			[]facturacion.MonedaInfo{{ID: "DOL", Desc: "uno", FchDesde: "20100917", FchHasta: "NULL"}}},
		{"FEXGetPARAM_Incoterms", "Inc", parametro("Inc", "FOB"), pedir(cl.IncotermsExpo),
			[]facturacion.Incoterm{{ID: "FOB", Desc: "uno", FchDesde: "20100917", FchHasta: "NULL"}}},
		{"FEXGetPARAM_DST_pais", "DST_pais", "<DST_Codigo>203</DST_Codigo><DST_Ds>BRASIL</DST_Ds>", pedir(cl.PaisesExpo),
			[]facturacion.Pais{{ID: 203, Desc: "BRASIL"}}},
		{"FEXGetPARAM_DST_CUIT", "DST_cuit", "<DST_CUIT>50000000059</DST_CUIT><DST_Ds>BRASIL</DST_Ds>", pedir(cl.CUITsPaisExpo),
			[]facturacion.CUITPais{{CUIT: 50000000059, Desc: "BRASIL"}}},
		{"FEXGetPARAM_PtoVenta", "PtoVenta", "<Pve_Nro>3</Pve_Nro><Pve_Bloqueado>N</Pve_Bloqueado><Pve_FchBaja>NULL</Pve_FchBaja>", pedir(cl.PuntosVentaExpo),
			[]facturacion.PuntoVentaExpo{{Nro: 3, Bloqueado: "N", FchBaja: "NULL"}}},
		{"FEXGetPARAM_Actividades", "ActividadTipo", "<Id>620100</Id><Orden>1</Orden><Desc>Consultoría</Desc>", pedir(cl.ActividadesExpo),
			[]facturacion.ActividadInfo{{ID: 620100, Orden: 1, Desc: "Consultoría"}}},
		{"FEXGetPARAM_MON_CON_COTIZACION", "Mon_CON_Cotizacion", "<Mon_Id>DOL</Mon_Id><Mon_Ds>Dólar</Mon_Ds><Mon_ctz>1015.5</Mon_ctz><Fecha_ctz>20261209</Fecha_ctz>",
			pedir(func(c *facturacion.Client, ctx context.Context) ([]facturacion.MonedaCotizada, error) {
				return c.MonedasCotizadasExpo(ctx, common.Fecha{})
			}), []facturacion.MonedaCotizada{{ID: "DOL", Desc: "Dólar", Cotizacion: 1015.5, Fecha: "20261209"}}},
	} {
		t.Run(x.method, func(t *testing.T) {
			item := "ClsFEXResponse_" + x.item
			c, tr := cliente(t, respuestas{x.method: {
				wsfex(x.method, "<FEXResultGet><"+item+">"+x.inner+"</"+item+"></FEXResultGet>"), wsfex(x.method, ""), errorExpo(x.method, "1000", "x"),
			}})
			if got, err := x.f(c, t.Context()); err != nil || !reflect.DeepEqual(got, x.want) {
				t.Errorf("= %+v, %v; se esperaba %+v", got, err, x.want)
			}
			if b := cuerpo(tr.Calls()[0]); !strings.Contains(b, "</Auth></"+x.method+">") {
				t.Errorf("solo lleva Auth: %s", b)
			}
			if got, err := x.f(c, t.Context()); err != nil || !reflect.ValueOf(got).IsNil() {
				t.Errorf("vacía = %+v, %v", got, err)
			}
			if _, err := x.f(c, t.Context()); !errors.Is(err, common.ErrAuth) {
				t.Errorf("con error: %v", err)
			}
		})
	}

	const cotizadas = "FEXGetPARAM_MON_CON_COTIZACION"
	c, tr := cliente(t, respuestas{cotizadas: {wsfex(cotizadas, "")}})
	if _, err := c.MonedasCotizadasExpo(t.Context(), fecha("20261209")); err != nil || !strings.Contains(cuerpo(tr.Calls()[0]), "</Auth><Fecha_CTZ>20261209</Fecha_CTZ>") {
		t.Errorf("con fecha: %v\n%s", err, cuerpo(tr.Calls()[0]))
	}
}
