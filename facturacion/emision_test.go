package facturacion_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/url"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

const opCAE, opCAEA = facturacion.OperacionCAE, facturacion.OperacionCAEA

func TestFacturar(t *testing.T) {
	c, tr := cliente(t, respuestas{
		"FECompUltimoAutorizado": {ultimo(4)},
		opCAE:                    {detalleResp(opCAE, 6, 5, "A", observaciones("10234:aviso")+"<CAE>"+cae+"</CAE><CAEFchVto>20261223</CAEFchVto>")},
	})
	f, err := c.Facturar(t.Context(), facturaB(0))
	if err != nil {
		t.Fatal(err)
	}
	want := &facturacion.Factura{
		PtoVta: 1, CbteTipo: facturacion.FacturaB, CbteNro: 5, CAE: cae, CAEVencimiento: fecha("20261223"), TipoCodAut: "E",
		Fecha: fecha("20261213"), DocTipo: common.DocTipoConsumidorFinal, Moneda: "PES", Cotizacion: 1,
		Importes:      facturacion.Importes{Total: 121, Neto: 100, IVA: 21, TransparenciaFiscal: &common.TransparenciaFiscal{IVAContenido: 21}},
		Observaciones: []facturacion.Mensaje{{Code: 10234, Msg: "aviso"}},
	}
	if !reflect.DeepEqual(f, want) {
		t.Errorf("Factura\n  %+v\n  %+v", f, want)
	}
	if metodos(tr) != "FECompUltimoAutorizado FECAESolicitar" {
		t.Errorf("pedidos: %s", metodos(tr))
	}

	// Con el número indicado no se consulta el último.
	c, tr = cliente(t, respuestas{opCAE: {aprobado(6, 9)}})
	if f, err := c.Facturar(t.Context(), facturaB(9)); err != nil || f.CbteNro != 9 || metodos(tr) != opCAE {
		t.Errorf("Facturar con número = %+v, %v (%s)", f, err, metodos(tr))
	}
}

func TestPedidoFECAESolicitar(t *testing.T) {
	c, tr := cliente(t, respuestas{opCAE: {aprobado(3, 9)}})
	cuit := common.DocTipoCUIT
	_, err := c.Facturar(t.Context(), facturacion.Comprobante{
		PtoVta: 1, CbteTipo: facturacion.NotaCreditoA, CbteNro: 9, Fecha: fecha("20261213"),
		Items:   []facturacion.Item{{Neto: 100, IVA: facturacion.Iva21}},
		DocTipo: &cuit, DocNro: 30500010912, CondicionIVA: common.CondicionIvaResponsableInscripto,
		Servicio: &facturacion.Servicio{Desde: fecha("20261201"), Hasta: fecha("20261210")}, VtoPago: fecha("20261220"),
		Moneda: "DOL", Cotizacion: 1432.1234567, CanMisMonExt: "N",
		Tributos:    []facturacion.Tributo{{ID: facturacion.TributoImpuestosProvinciales, Desc: "IIBB <3%>", BaseImp: 100, Alic: 3, Importe: 3}},
		Opcionales:  []facturacion.Opcional{{ID: "91", Valor: "REMITO"}},
		CbtesAsoc:   []facturacion.ComprobanteRef{{Tipo: facturacion.FacturaA, PtoVta: 1, Nro: 7, CUIT: cuitEmisor, Fecha: fecha("20261201")}},
		Actividades: []int64{620100},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := cuerpo(tr.Calls()[0])
	_, body, _ = strings.Cut(body, `<FECAESolicitar xmlns="`+ns+`">`)
	body, _, _ = strings.Cut(body, "</FECAESolicitar>")
	want := "<Auth><Token>TOKEN</Token><Sign>SIGN</Sign><Cuit>20123456786</Cuit></Auth>" +
		"<FeCAEReq><FeCabReq><CantReg>1</CantReg><PtoVta>1</PtoVta><CbteTipo>3</CbteTipo></FeCabReq><FeDetReq><FECAEDetRequest>" +
		"<Concepto>2</Concepto><DocTipo>80</DocTipo><DocNro>30500010912</DocNro><CbteDesde>9</CbteDesde><CbteHasta>9</CbteHasta>" +
		"<CbteFch>20261213</CbteFch><ImpTotal>124.00</ImpTotal><ImpTotConc>0.00</ImpTotConc><ImpNeto>100.00</ImpNeto>" +
		"<ImpOpEx>0.00</ImpOpEx><ImpTrib>3.00</ImpTrib><ImpIVA>21.00</ImpIVA><FchServDesde>20261201</FchServDesde>" +
		"<FchServHasta>20261210</FchServHasta><FchVtoPago>20261220</FchVtoPago><MonId>DOL</MonId><MonCotiz>1432.123457</MonCotiz>" +
		"<CanMisMonExt>N</CanMisMonExt><CondicionIVAReceptorId>1</CondicionIVAReceptorId>" +
		"<CbtesAsoc><CbteAsoc><Tipo>1</Tipo><PtoVta>1</PtoVta><Nro>7</Nro><Cuit>20123456786</Cuit><CbteFch>20261201</CbteFch></CbteAsoc></CbtesAsoc>" +
		"<Tributos><Tributo><Id>2</Id><Desc>IIBB &lt;3%&gt;</Desc><BaseImp>100.00</BaseImp><Alic>3.00</Alic><Importe>3.00</Importe></Tributo></Tributos>" +
		"<Iva><AlicIva><Id>5</Id><BaseImp>100.00</BaseImp><Importe>21.00</Importe></AlicIva></Iva>" +
		"<Opcionales><Opcional><Id>91</Id><Valor>REMITO</Valor></Opcional></Opcionales>" +
		"<Actividades><Actividad><Id>620100</Id></Actividad></Actividades></FECAEDetRequest></FeDetReq></FeCAEReq>"
	if body != want {
		t.Errorf("pedido\n  %s\n  %s", body, want)
	}
}

func TestDatosInvalidosNoUsanLaRed(t *testing.T) {
	c, tr := cliente(t, nil)
	mal := facturaB(0)
	mal.Items = nil
	_, err := c.Facturar(t.Context(), mal)
	if e := como[*common.ValidationError](t, err); e.Field != "items" {
		t.Errorf("campo %q", e.Field)
	}
	ref := facturacion.ComprobanteRef{Tipo: facturacion.FacturaB, PtoVta: 1, Nro: 1}
	for _, tipo := range []facturacion.CbteTipo{facturacion.FacturaE, 999} {
		r := ref
		r.Tipo = tipo
		for _, emitir := range []func(context.Context, facturacion.ComprobanteRef, facturacion.Comprobante) (*facturacion.Factura, error){c.NotaCredito, c.NotaDebito} {
			cb := facturaB(1)
			cb.CbteTipo = 0
			_, err := emitir(t.Context(), r, cb)
			if e := como[*common.ValidationError](t, err); e.Field != "comprobanteOriginal.tipo" {
				t.Errorf("tipo %d: campo %q", tipo, e.Field)
			}
		}
	}
	_, err = c.NotaCredito(t.Context(), ref, facturaB(1))
	if e := como[*common.ValidationError](t, err); e.Field != "cbteTipo" {
		t.Errorf("nota con CbteTipo: campo %q", e.Field)
	}
	for _, sol := range []facturacion.SolicitudCAE{
		{},
		{PtoVta: 1, CbteTipo: facturacion.FacturaB},
		{PtoVta: 1, CbteTipo: facturacion.FacturaB, Detalles: make([]facturacion.Detalle, 1)},
	} {
		if _, err := c.SolicitarCAE(t.Context(), sol); !errors.Is(err, common.ErrValidation) {
			t.Errorf("SolicitarCAE(%+v): %v", sol, err)
		}
	}
	if n := len(tr.Calls()); n != 0 {
		t.Errorf("%d pedidos con datos inválidos", n)
	}
}

func TestNotas(t *testing.T) {
	c, tr := cliente(t, respuestas{opCAE: {aprobado(8, 3), aprobado(7, 4)}})
	original := facturacion.ComprobanteRef{Tipo: facturacion.FacturaB, PtoVta: 1, Nro: 5}
	otro := facturacion.ComprobanteRef{Tipo: facturacion.FacturaB, PtoVta: 1, Nro: 6}
	cb := facturaB(3)
	cb.CbteTipo, cb.CbtesAsoc = 0, []facturacion.ComprobanteRef{otro}
	if f, err := c.NotaCredito(t.Context(), original, cb); err != nil || f.CbteTipo != facturacion.NotaCreditoB {
		t.Errorf("NotaCredito = %+v, %v", f, err)
	}
	if f, err := c.NotaDebito(t.Context(), original, cb); err != nil || f.CbteTipo != facturacion.NotaDebitoB {
		t.Errorf("NotaDebito = %+v, %v", f, err)
	}
	for i, tipo := range []string{"8", "7"} {
		b := cuerpo(tr.Calls()[i])
		if !strings.Contains(b, "<CbteTipo>"+tipo+"</CbteTipo>") || strings.Index(b, "<Nro>5</Nro>") > strings.Index(b, "<Nro>6</Nro>") {
			t.Errorf("pedido %d: %s", i, b)
		}
	}
	if len(cb.CbtesAsoc) != 1 {
		t.Error("no tiene que modificar el comprobante recibido")
	}

	// Las de exportación van por WSFEX.
	original.Tipo = facturacion.FacturaE
	if _, err := c.NotaCredito(t.Context(), original, cb); !strings.Contains(como[*common.ValidationError](t, err).Message, "CbteTipo 21") {
		t.Errorf("NotaCredito de una factura E: %v", err)
	}
	if _, err := c.NotaDebito(t.Context(), original, cb); !strings.Contains(como[*common.ValidationError](t, err).Message, "CbteTipo 20") {
		t.Errorf("NotaDebito de una factura E: %v", err)
	}
}

func TestRechazos(t *testing.T) {
	for nombre, c := range map[string]struct {
		obs       []string
		recuperar bool
	}{
		"otro motivo":      {[]string{"10015:DocNro inválido"}, false},
		"número":           {[]string{"10015:x", "10016:El número o fecha del comprobante no se corresponde con el próximo a autorizar"}, true},
		"solo la fecha":    {[]string{"10016:Campo CbteFch fuera de rango"}, false},
		"fecha con tildes": {[]string{"10016:La FECHA está mal"}, false},
		// "número" con la tilde como carácter combinante.
		"número descompuesto": {[]string{"10016:fecha o nu\u0301mero"}, true},
		"mensaje ambiguo":     {[]string{"10016:no corresponde"}, true},
		"703 no es de CAE":    {[]string{"703:x"}, false},
	} {
		t.Run(nombre, func(t *testing.T) {
			cl, tr := cliente(t, respuestas{opCAE: {rechazado(opCAE, c.obs...)}})
			_, err := cl.Facturar(t.Context(), facturaB(5))
			r := como[*common.RechazoError](t, err)
			if len(r.Observaciones) != len(c.obs) || r.Operacion != opCAE || !strings.Contains(r.Error(), "6-1-5") {
				t.Errorf("rechazo: %+v", r)
			}
			if got := facturacion.RequiereRecuperacion(err); got != c.recuperar {
				t.Errorf("RequiereRecuperacion = %v", got)
			}
			if len(tr.Calls()) != 1 {
				t.Errorf("%d pedidos", len(tr.Calls()))
			}
		})
	}
	// Los 7xx solo cuentan al informar con CAEA, también en Errors.
	if e := (&common.RechazoError{Operacion: opCAE, ServiceError: common.ServiceError{Errors: []common.ServiceErrorDetail{{Code: 703}}}}); facturacion.RequiereRecuperacion(e) {
		t.Error("RequiereRecuperacion con un 703 de CAE")
	}
	for _, err := range []error{nil, io.EOF, &common.RechazoError{
		Operacion: "FEXAuthorize", Observaciones: []common.ServiceErrorDetail{{Code: 10016, Msg: "número"}},
	}} {
		if facturacion.RequiereRecuperacion(err) {
			t.Errorf("RequiereRecuperacion(%v) = true", err)
		}
	}
}

func TestErroresDeARCA(t *testing.T) {
	facturar := func(r arcatest.Reply) error {
		c, tr := cliente(t, respuestas{opCAE: {r}})
		_, err := c.Facturar(t.Context(), facturaB(5))
		if n := len(tr.Calls()); n != 1 {
			t.Errorf("%d pedidos: una emisión no se reintenta", n)
		}
		return err
	}

	err := facturar(errores(opCAE, "10016:número inválido", "ABC:raro"))
	e := como[*facturacion.WSFEError](t, err)
	if !facturacion.RequiereRecuperacion(err) || !e.TieneCodigo(10016) || e.Errors[1].RawCode != "ABC" || !strings.Contains(e.Error(), "ABC") {
		t.Errorf("WSFEError: %+v", e)
	}
	for _, target := range []error{facturacion.ErrWSFE, common.ErrService, common.ErrArca} {
		if !errors.Is(err, target) {
			t.Errorf("no es %v", target)
		}
	}
	if s := como[*common.ServiceError](t, err); len(s.Errors) != 2 || e.Code() != "ARCA_WSFE_ERROR" {
		t.Errorf("ServiceError: %+v", s)
	}
	if errors.Is(err, facturacion.ErrResultadoIncierto) {
		t.Error("un WSFEError no es incierto")
	}

	// Autenticación: no se emitió, y la causa conserva los errores.
	err = facturar(errores(opCAE, "10000:otro", "600:ValidacionDeToken"))
	if a := como[*common.AuthError](t, err); a.FaultCode != "600" || como[*facturacion.WSFEError](t, a).Errors[1].Code != 600 {
		t.Errorf("AuthError: %+v", a)
	}
	if err = facturar(errores(opCAE, "602:No existen datos")); !errors.Is(err, facturacion.ErrWSFE) || errors.Is(err, common.ErrAuth) {
		t.Errorf("602: %v", err)
	}

	// Un pedido que no salió no es incierto.
	err = facturar(arcatest.RefusedReply())
	if s := como[*common.SoapError](t, err); s.Uncertain || errors.Is(err, facturacion.ErrResultadoIncierto) {
		t.Errorf("conexión rechazada: %+v", s)
	}
}

func TestResultadoIncierto(t *testing.T) {
	cortada := &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}
	for nombre, r := range map[string]arcatest.Reply{
		"conexión cortada":     arcatest.ErrorReply(cortada),
		"HTTP 500":             arcatest.StatusReply(500, "error", nil),
		"HTTP 503":             arcatest.StatusReply(503, "", nil),
		"no es XML":            arcatest.XMLReply("<html>"),
		"sin detalles":         wsfe(opCAE, cabecera(6)),
		"sin cabecera":         wsfe(opCAE, ""),
		"detalle sin número":   wsfe(opCAE, cabecera(6)+"<FeDetResp><FECAEDetResponse><Resultado>A</Resultado></FECAEDetResponse></FeDetResp>"),
		"sin CAE":              detalleResp(opCAE, 6, 5, "A", ""),
		"resultado inesperado": detalleResp(opCAE, 6, 5, "X", ""),
		"error interno 501":    errores(opCAE, "501:Error interno de base de datos"),
		"timeout":              arcatest.HangReply(),
	} {
		t.Run(nombre, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c, tr := cliente(t, respuestas{opCAE: {r}})
				_, err := c.Facturar(t.Context(), facturaB(5))
				e := como[*facturacion.ResultadoIncierto](t, err)
				want := facturacion.Intento{PtoVta: 1, CbteTipo: facturacion.FacturaB, CbteNro: 5, ImporteTotal: 121,
					DocTipo: common.DocTipoConsumidorFinal, Fecha: fecha("20261213")}
				if e.Operacion != opCAE || e.Intento != want || len(e.Intentos) != 1 || e.Cause == nil || !strings.Contains(e.Error(), e.Cause.Error()) {
					t.Errorf("ResultadoIncierto: %+v", e)
				}
				if r, ok := errors.AsType[*common.ResponseError](err); ok && !r.Uncertain {
					t.Errorf("la causa no es incierta: %+v", r)
				}
				if !errors.Is(err, facturacion.ErrResultadoIncierto) || !errors.Is(err, common.ErrArca) || e.Code() != "ARCA_RESULTADO_INCIERTO" {
					t.Error("centinelas")
				}
				// Quien busca un rechazo no tiene que encontrarlo acá.
				if errors.Is(err, facturacion.ErrWSFE) || errors.Is(err, common.ErrService) || facturacion.RequiereRecuperacion(err) {
					t.Errorf("se lee como rechazo: %v", err)
				}
				if len(tr.Calls()) != 1 {
					t.Errorf("%d pedidos: una emisión no se reintenta", len(tr.Calls()))
				}
			})
		})
	}

	t.Run("cancelado después de enviar", func(t *testing.T) {
		c, _ := cliente(t, respuestas{opCAE: {arcatest.HangReply()}})
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancel()
		_, err := c.Facturar(ctx, facturaB(5))
		if !errors.Is(err, facturacion.ErrResultadoIncierto) || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error: %v", err)
		}
	})
	t.Run("cancelado antes de enviar", func(t *testing.T) {
		c, tr := cliente(t, respuestas{opCAE: {aprobado(6, 5)}})
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := c.Facturar(ctx, facturaB(5)); !errors.Is(err, context.Canceled) || errors.Is(err, facturacion.ErrResultadoIncierto) || len(tr.Calls()) != 0 {
			t.Errorf("error: %v (%d pedidos)", err, len(tr.Calls()))
		}
	})
}

func TestLote(t *testing.T) {
	c, tr := cliente(t, respuestas{opCAE: {
		wsfe(opCAE, strings.Replace(cabecera(6), "<Resultado>A", "<Resultado>P", 1)+"<FeDetResp>"+
			"<FECAEDetResponse><Concepto>1</Concepto><DocTipo>99</DocTipo><DocNro>0</DocNro><CbteDesde>5</CbteDesde><CbteHasta>5</CbteHasta><Resultado>A</Resultado><CAE>"+cae+"</CAE></FECAEDetResponse>"+
			"<FECAEDetResponse><Concepto>1</Concepto><DocTipo>99</DocTipo><DocNro>0</DocNro><CbteDesde>6</CbteDesde><CbteHasta>6</CbteHasta><Resultado>R</Resultado>"+observaciones("10015:x")+"</FECAEDetResponse>"+
			"</FeDetResp>"),
		arcatest.StatusReply(500, "", nil),
	}})
	sol := facturacion.SolicitudCAE{PtoVta: 1, CbteTipo: facturacion.FacturaB}
	for n := int64(5); n <= 6; n++ {
		a, err := c.Armar(facturaB(n))
		if err != nil {
			t.Fatal(err)
		}
		sol.Detalles = append(sol.Detalles, a.Detalle)
	}
	r, err := c.SolicitarCAE(t.Context(), sol)
	if err != nil || r.Cabecera.Resultado != "P" || len(r.Detalles) != 2 || r.Detalles[0].CAE != cae ||
		r.Detalles[1].Resultado != "R" || r.Detalles[1].Observaciones[0].Code != 10015 {
		t.Errorf("SolicitarCAE = %+v, %v", r, err)
	}
	if !strings.Contains(cuerpo(tr.Calls()[0]), "<CantReg>2</CantReg>") {
		t.Error("CantReg")
	}
	_, err = c.SolicitarCAE(t.Context(), sol)
	if e := como[*facturacion.ResultadoIncierto](t, err); len(e.Intentos) != 2 || e.Intentos[1].CbteNro != 6 || e.Intento != e.Intentos[0] {
		t.Errorf("Intentos: %+v", e.Intentos)
	}
}

func TestArmar(t *testing.T) {
	c, tr := cliente(t, nil)
	a, err := c.Armar(facturaB(5))
	if err != nil || a.Detalle.CbteDesde != 5 || a.Importes.Total != 121 || a.Intento != a.Detalle.Intento(1, facturacion.FacturaB) {
		t.Errorf("Armar = %+v, %v", a, err)
	}
	// Un intento se puede guardar y leer.
	b, err := json.Marshal(a.Intento)
	var i facturacion.Intento
	if err != nil || json.Unmarshal(b, &i) != nil || i != a.Intento {
		t.Errorf("Intento en JSON: %s, %v", b, err)
	}
	for _, cb := range []facturacion.Comprobante{facturaB(0), {CbteNro: 1}} {
		if _, err := c.Armar(cb); !errors.Is(err, common.ErrValidation) {
			t.Errorf("Armar(%+v): %v", cb, err)
		}
	}
	// Sin fecha usa la de hoy en Argentina.
	sinFecha := facturaB(5)
	sinFecha.Fecha = common.Fecha{}
	synctest.Test(t, func(t *testing.T) {
		c, _ := cliente(t, nil)
		time.Sleep(26 * time.Hour) // 2000-01-02 02:00 UTC: todavía es 1 en Argentina.
		if a, err := c.Armar(sinFecha); err != nil || a.Detalle.CbteFch != fecha("20000101") {
			t.Errorf("fecha por defecto: %+v, %v", a, err)
		}
	})
	if len(tr.Calls()) != 0 {
		t.Error("Armar no usa la red")
	}
}

// consultado arma la respuesta de FECompConsultar de la factura B 1-5.
func consultado(cambios ...string) arcatest.Reply {
	x := strings.NewReplacer(cambios...).Replace("<ResultGet><Concepto>1</Concepto><DocTipo>99</DocTipo><DocNro>0</DocNro>" +
		"<CbteDesde>5</CbteDesde><CbteHasta>5</CbteHasta><CbteFch>20261213</CbteFch><ImpTotal>121</ImpTotal><ImpTotConc>0</ImpTotConc>" +
		"<ImpNeto>100</ImpNeto><ImpOpEx>0</ImpOpEx><ImpTrib>0</ImpTrib><ImpIVA>21</ImpIVA><FchServDesde/><FchServHasta/><FchVtoPago/>" +
		"<MonId>PES</MonId><MonCotiz>1</MonCotiz><Iva><AlicIva><Id>5</Id><BaseImp>100</BaseImp><Importe>21</Importe></AlicIva></Iva>" +
		"<Resultado>A</Resultado><CodAutorizacion>" + cae + "</CodAutorizacion><EmisionTipo>CAE</EmisionTipo><FchVto>20261223</FchVto>" +
		"<FchProceso>20261213120000</FchProceso><PtoVta>1</PtoVta><CbteTipo>6</CbteTipo></ResultGet>")
	return wsfe("FECompConsultar", x)
}

func TestRecuperar(t *testing.T) {
	recuperar := func(t *testing.T, r ...arcatest.Reply) (*facturacion.Recuperacion, error) {
		t.Helper()
		c, tr := cliente(t, respuestas{"FECompUltimoAutorizado": {ultimo(5)}, "FECompConsultar": r})
		a, err := c.Armar(facturaB(5))
		if err != nil {
			t.Fatal(err)
		}
		rec, err := c.Recuperar(t.Context(), a.Intento)
		if strings.Contains(metodos(tr), opCAE) {
			t.Error("Recuperar solo consulta")
		}
		return rec, err
	}
	c, tr := cliente(t, respuestas{"FECompUltimoAutorizado": {ultimo(4)}})
	r, err := c.Recuperar(t.Context(), facturacion.Intento{PtoVta: 1, CbteTipo: facturacion.FacturaB, CbteNro: 5})
	if err != nil || *r != (facturacion.Recuperacion{Estado: facturacion.NoEmitido}) || len(tr.Calls()) != 1 {
		t.Errorf("no emitido = %+v, %v", r, err)
	}

	r, err = recuperar(t, consultado())
	if err != nil {
		t.Fatal(err)
	}
	want := &facturacion.Factura{
		PtoVta: 1, CbteTipo: facturacion.FacturaB, CbteNro: 5, CAE: cae, CAEVencimiento: fecha("20261223"), TipoCodAut: "E",
		Fecha: fecha("20261213"), DocTipo: common.DocTipoConsumidorFinal, Moneda: "PES", Cotizacion: 1,
		Importes: facturacion.Importes{Total: 121, Neto: 100, IVA: 21, TransparenciaFiscal: &common.TransparenciaFiscal{IVAContenido: 21}},
	}
	if r.Estado != facturacion.Autorizado || !reflect.DeepEqual(r.Factura, want) || r.Encontrado == nil || r.Encontrado.CbteDesde != 5 {
		t.Errorf("autorizado = %+v\n  %+v", r.Factura, want)
	}
	if r, err = recuperar(t, consultado("CAE</EmisionTipo>", "CAEA</EmisionTipo>", "ImpTotal>121<", "ImpTotal>121.01<")); err != nil ||
		r.Estado != facturacion.Autorizado || r.Factura.TipoCodAut != "A" {
		t.Errorf("con CAEA y un centavo de diferencia = %+v, %v", r, err)
	}
	for _, cambio := range [][]string{
		{"ImpTotal>121<", "ImpTotal>121.02<"}, {"DocNro>0<", "DocNro>1<"}, {"DocTipo>99<", "DocTipo>96<"}, {"CbteFch>20261213<", "CbteFch>20261212<"},
		{"ImpTotal>121<", "ImpTotal>500<", "Resultado>A<", "Resultado>R<"},
	} {
		if r, err = recuperar(t, consultado(cambio...)); err != nil || r.Estado != facturacion.Conflicto || r.Encontrado == nil || r.Factura != nil {
			t.Errorf("%v = %+v, %v", cambio, r, err)
		}
	}
	_, err = recuperar(t, consultado("Resultado>A<", "Resultado>R<"))
	if e := como[*common.RechazoError](t, err); e.Operacion != facturacion.OperacionConsultar {
		t.Errorf("rechazado: %+v", e)
	}
	for _, cambio := range [][]string{{"Resultado>A<", "Resultado>Z<"}, {cae, ""}} {
		if _, err = recuperar(t, consultado(cambio...)); !errors.Is(err, common.ErrResponse) {
			t.Errorf("%v: %v", cambio, err)
		}
	}
	if _, err = recuperar(t, wsfe("FECompConsultar", "")); !errors.Is(err, common.ErrResponse) {
		t.Errorf("sin ResultGet: %v", err)
	}
	if _, err = recuperar(t, errores("FECompConsultar", "602:No existen datos")); !errors.Is(err, facturacion.ErrWSFE) {
		t.Errorf("602: %v", err)
	}
}

func TestConsultasSeReintentan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, tr := cliente(t, respuestas{"FECompUltimoAutorizado": {arcatest.StatusReply(503, "", nil), ultimo(8)}})
		if n, err := c.UltimoComprobante(t.Context(), 1, facturacion.FacturaB); err != nil || n != 8 || len(tr.Calls()) != 2 {
			t.Errorf("UltimoComprobante = %d, %v (%d pedidos)", n, err, len(tr.Calls()))
		}
	})
	c, _ := cliente(t, respuestas{"FECompUltimoAutorizado": {wsfe("FECompUltimoAutorizado", "<PtoVta>1</PtoVta><CbteTipo>6</CbteTipo>")}})
	if _, err := c.UltimoComprobante(t.Context(), 1, facturacion.FacturaB); !errors.Is(err, common.ErrResponse) {
		t.Errorf("sin CbteNro: %v", err)
	}
	if _, err := c.UltimoComprobante(t.Context(), 0, facturacion.FacturaB); !errors.Is(err, common.ErrValidation) {
		t.Errorf("sin punto de venta: %v", err)
	}
}

func TestURLQR(t *testing.T) {
	c, _ := cliente(t, respuestas{opCAE: {aprobado(6, 5)}})
	f, err := c.Facturar(t.Context(), facturaB(5))
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.URLQR(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	b, err := base64.StdEncoding.DecodeString(u.Query().Get("p"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"ver":1,"fecha":"2026-12-13","cuit":20123456786,"ptoVta":1,"tipoCmp":6,"nroCmp":5,"importe":121,"moneda":"PES","ctz":1,` +
		`"tipoDocRec":99,"nroDocRec":0,"tipoCodAut":"E","codAut":` + cae + `}`
	if string(b) != want {
		t.Errorf("QR\n  %s\n  %s", b, want)
	}
	f.CAE = ""
	if _, err := c.URLQR(f, nil); !errors.Is(err, common.ErrValidation) {
		t.Errorf("sin CAE: %v", err)
	}
}

// sinTicket es un storage vacío: el cliente tiene que pedir un ticket a WSAA.
type sinTicket struct{ arcatest.FakeTicketStorage }

func (sinTicket) Get(context.Context, string, func(error)) (*wsaa.Ticket, error) { return nil, nil }

func TestSinAutenticacion(t *testing.T) {
	c, tr := cliente(t, respuestas{"loginCms": {arcatest.FaultReply("ns1:cms.cert.untrusted", "Certificado no emitido por AC de confianza")}},
		func(c *facturacion.Config) { c.TicketStorage = sinTicket{} })
	a, err := c.Armar(facturaB(5))
	if err != nil {
		t.Fatal(err)
	}
	for nombre, f := range map[string]func() error{
		"emisión con número": func() error { _, err := c.Facturar(t.Context(), facturaB(5)); return err },
		"emisión sin número": func() error { _, err := c.Facturar(t.Context(), facturaB(0)); return err },
		"sin movimiento":     func() error { _, err := c.InformarSinMovimientoCAEA(t.Context(), codCAEA, 1); return err },
		"recuperar":          func() error { _, err := c.Recuperar(t.Context(), a.Intento); return err },
		"caea":               func() error { _, err := c.FacturarCAEA(t.Context(), codCAEA, facturaB(5), time.Now()); return err },
	} {
		if err := f(); !errors.Is(err, common.ErrAuth) || errors.Is(err, facturacion.ErrResultadoIncierto) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	for _, m := range strings.Fields(metodos(tr)) {
		if m != "loginCms" {
			t.Errorf("se llamó a %s sin ticket", m)
		}
	}
	if _, err := c.InformarSinMovimientoCAEA(t.Context(), codCAEA, 0); !errors.Is(err, common.ErrValidation) {
		t.Errorf("sin punto de venta: %v", err)
	}
}

func TestVencimientoIlegible(t *testing.T) {
	c, _ := cliente(t, respuestas{opCAE: {detalleResp(opCAE, 6, 5, "A", "<CAE>"+cae+"</CAE><CAEFchVto>NULL</CAEFchVto>")}})
	if f, err := c.Facturar(t.Context(), facturaB(5)); err != nil || f.CAE != cae || !f.CAEVencimiento.IsZero() {
		t.Errorf("una fecha ilegible no tiene que perder el CAE: %+v, %v", f, err)
	}
}
