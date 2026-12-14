package agro_test

import (
	"errors"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
)

const (
	nsLPG = "http://serviciosjava.afip.gob.ar/wslpg/"
	coe1  = "330100012345"

	autWSLPG = "<auth><token>TOKEN</token><sign>SIGN</sign><cuit>" + cuit1 + "</cuit></auth>"

	autorizacionLPG = "<autorizacion><ptoEmision>1</ptoEmision><nroOrden>12</nroOrden><codTipoOperacion>1</codTipoOperacion>" +
		"<nroOpComercial>0</nroOpComercial><fechaLiquidacion>2026-11-01</fechaLiquidacion><precioOperacion>250000.123</precioOperacion>" +
		"<subTotal>7500003.69</subTotal><totalPesoNeto>30000</totalPesoNeto>" +
		"<deducciones><deduccionReturn><deduccion><codigoConcepto>CO</codigoConcepto><alicuotaIva>21.0000</alicuotaIva></deduccion>" +
		"<importeIva>23625.01</importeIva><importeDeduccion>136125.07</importeDeduccion></deduccionReturn>" +
		"<deduccionReturn><deduccion><codigoConcepto>AL</codigoConcepto><alicuotaIva>10.5</alicuotaIva></deduccion>" +
		"<importeIva>105</importeIva><importeDeduccion>1105</importeDeduccion></deduccionReturn></deducciones>" +
		"<retenciones><retencionReturn><retencion><codigoConcepto>RG</codigoConcepto><alicuota>2</alicuota></retencion>" +
		"<importeRetencion>20000</importeRetencion></retencionReturn></retenciones>" +
		"<totalNetoAPagar>8130274.01</totalNetoAPagar><totalIvaRg4310_18>12.5</totalIvaRg4310_18><coe>" + coe1 + "</coe><estado>AC</estado></autorizacion>"
	eventoLPG = "<eventos><evento><codigo>1</codigo><descripcion>Liquidación registrada</descripcion></evento></eventos>"

	// resultadoLPG tiene el resultado de cualquier operación.
	resultadoLPG = "<autorizacion><coe>" + coe1 + "</coe></autorizacion><ajusteUnificado><coe>" + coe1 + "</coe></ajusteUnificado>" +
		"<ajusteContrato><coe>" + coe1 + "</coe></ajusteContrato><coe>" + coe1 + "</coe>" +
		"<liquidaciones><autorizacion><coe>" + coe1 + "</coe></autorizacion></liquidaciones>" +
		"<estadoCertificado>AC</estadoCertificado><nroOrden>12</nroOrden>"
)

var (
	error1105 = errorARCA("<codigo>1105</codigo>", "El número de orden ya fue utilizado.")
	error1021 = errorARCA("<codigo>1021</codigo>", "Error al generar el archivo pdf.")
	error600  = errorARCA("<codigo>600</codigo>", "No existen datos en nuestros registros.")

	detalle1105 = common.ServiceErrorDetail{Code: 1105, Msg: "El número de orden ya fue utilizado."}
	detalle1021 = common.ServiceErrorDetail{Code: 1021, Msg: "Error al generar el archivo pdf."}
	eventos1    = []agro.CodigoDescripcion{{Codigo: "1", Descripcion: "Liquidación registrada"}}
)

func respLPG(elemento, contenido, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Response(elemento, "<"+contenido+">"+inner+"</"+contenido+">", nsLPG))
}

var (
	elementoLPG  = regexp.MustCompile(`<xsd:element name="(\w+)" type="tns:(\w+)"`)
	contenidoLPG = regexp.MustCompile(`(?s)<xsd:complexType name="(\w+)">\s*<xsd:sequence>\s*<xsd:element\s[^>]*?name="(\w+)"`)
)

// operacionLPG es una operación de WSLPG, según el WSDL.
type operacionLPG struct {
	operacionWSDL
	nombre string
	// contenido es el elemento de la respuesta que tiene el resultado.
	contenido string
}

// leerWSLPG son las operaciones por el nombre del método que las llama, en
// minúsculas.
func leerWSLPG(t *testing.T) map[string]operacionLPG {
	t.Helper()
	const archivo = "../testdata/wsdl/wslpg.wsdl"
	b, err := os.ReadFile(archivo)
	if err != nil {
		t.Fatal(err)
	}
	tipos, contenidos := map[string]string{}, map[string]string{}
	for _, m := range elementoLPG.FindAllStringSubmatch(string(b), -1) {
		tipos[m[1]] = m[2]
	}
	for _, m := range contenidoLPG.FindAllStringSubmatch(string(b), -1) {
		contenidos[m[1]] = m[2]
	}
	ops := map[string]operacionLPG{}
	for nombre, op := range leerWSDL(t, archivo) {
		ops[strings.ToLower(nombre)] = operacionLPG{op, nombre, contenidos[tipos[op.respuesta]]}
	}
	return ops
}

// Cómo es cada emisión. Las demás son consultas.
var emisionesLPG = map[string]struct {
	// crea un comprobante: con errores y el COE, es incierta.
	crea bool
	// sinCOE acepta un resultado sin COE.
	sinCOE bool
}{
	"LiquidacionAutorizar":        {crea: true},
	"LPGAnularContraDocumento":    {crea: true},
	"LiquidacionAjustarUnificado": {crea: true},
	"LiquidacionAjustarContrato":  {crea: true},
	"AsociarLiquidacionAContrato": {},
	"LPGAutorizarAnticipo":        {crea: true},
	"LPGCancelarAnticipo":         {crea: true},
	"LSGAutorizar":                {crea: true},
	"LSGAnularContraDocumento":    {crea: true},
	"LSGAjustarXCOE":              {crea: true},
	"LSGAjustarXContrato":         {crea: true},
	"LSGAsociarAContrato":         {},
	"CGAutorizar":                 {crea: true},
	"CGInformarCalidad":           {},
	"CGSolicitarAnulacion":        {sinCOE: true},
	"CGConfirmarAnulacion":        {sinCOE: true},
}

// Todas las operaciones, con datos en todos los campos: los elementos y el
// SOAPAction son los del WSDL.
func TestOperacionesLPG(t *testing.T) {
	ops := leerWSLPG(t)
	// Status y las que el manual discontinuó.
	llamadas := map[string]bool{"dummy": true, "liquidacionanular": true, "lsganular": true}
	emisiones := 0

	for _, m := range metodos(t, &agro.LPG{}) {
		t.Run(m.nombre, func(t *testing.T) {
			clave := strings.ToLower(m.nombre)
			op, ok := ops[clave]
			if !ok || op.contenido == "" {
				t.Fatalf("no está en el WSDL: %+v", op)
			}
			llamadas[clave] = true
			emision, esEmision := emisionesLPG[m.nombre]
			if esEmision {
				emisiones++
			}
			llamar := func(replies ...arcatest.Reply) (any, []*arcatest.Request, error) {
				c, tr := cliente(t, replies...)
				r, err := m.llamar(t.Context(), c.LPG)
				return r, tr.Calls(), err
			}

			r, calls, err := llamar(respLPG(op.respuesta, op.contenido, resultadoLPG))
			if err != nil || len(calls) != 1 {
				t.Fatalf("%v (%d pedidos)", err, len(calls))
			}
			if c := calls[0]; c.Method != op.pedido || c.SOAPAction != op.soapAction || !strings.Contains(cuerpo(c), "<ser:"+op.pedido+" xmlns:ser=\""+nsLPG+"\">"+autWSLPG) {
				t.Errorf("pedido %s, SOAPAction %s\n%s", c.Method, c.SOAPAction, c.Body)
			}
			if esEmision && !emision.sinCOE && coeDe(r) != coe1 {
				t.Errorf("respuesta: %+v", r)
			}

			for _, resultado := range []string{"", resultadoLPG} {
				_, calls, err = llamar(respLPG(op.respuesta, op.contenido, resultado+errores(error1105, error600)))
				e, ok := errors.AsType[*agro.ServiceError](err)
				if !ok || len(e.Errors) != 2 || e.Errors[0] != detalle1105 || e.Servicio != "WSLPG" || e.Operacion != op.nombre || len(calls) != 1 {
					t.Fatalf("%+v (%d pedidos)", err, len(calls))
				}
				if incierto := emision.crea && resultado != ""; e.Uncertain != incierto || agro.EsIncierto(err) != incierto || (incierto && e.ID != coe1) {
					t.Errorf("con el resultado %q: %+v", resultado, e)
				}
			}

			// Una emisión sin el resultado es incierta.
			if esEmision {
				inner := ""
				if !emision.sinCOE {
					inner = eventoLPG
				}
				_, _, err = llamar(respLPG(op.respuesta, op.contenido, inner))
				if !errors.Is(err, common.ErrResponse) || !agro.EsIncierto(err) {
					t.Errorf("sin el resultado: %v", err)
				}
				_, _, err = llamar(arcatest.XMLReply(arcatest.Response(op.respuesta, "", nsLPG)))
				if !errors.Is(err, common.ErrResponse) || !agro.EsIncierto(err) {
					t.Errorf("con la respuesta vacía: %v", err)
				}
			}

			pedidos := 3
			if esEmision {
				pedidos = 1
			}
			_, calls, err = llamar(slices.Repeat([]arcatest.Reply{arcatest.StatusReply(503, "", nil)}, 3)...)
			if !errors.Is(err, common.ErrSoap) || len(calls) != pedidos || (esEmision && !agro.EsIncierto(err)) {
				t.Errorf("con un 503: %v (%d pedidos)", err, len(calls))
			}
		})
	}
	if emisiones != len(emisionesLPG) {
		t.Errorf("%d emisiones", emisiones)
	}
	for op := range ops {
		if !llamadas[op] {
			t.Errorf("falta la operación %s", op)
		}
	}
}

// coeDe es el COE del resultado de cualquier operación.
func coeDe(r any) string {
	v := reflect.ValueOf(r).Elem()
	for _, campo := range []string{"Autorizacion", "AjusteUnificado", "AjusteContrato"} {
		if f := v.FieldByName(campo); f.IsValid() {
			v = f
		}
	}
	if l := v.FieldByName("Liquidaciones"); l.IsValid() {
		v = l.Index(0).FieldByName("Autorizacion").Elem()
	}
	return v.FieldByName("COE").String()
}

// El 1021 indica que ARCA no pudo generar el PDF: la operación quedó hecha.
func TestAdvertenciasLPG(t *testing.T) {
	ops := leerWSLPG(t)
	resultados := 0
	for _, m := range metodos(t, &agro.LPG{}) {
		op := ops[strings.ToLower(m.nombre)]
		c, _ := cliente(t, respLPG(op.respuesta, op.contenido, resultadoLPG+errores(error1021)))
		r, err := m.llamar(t.Context(), c.LPG)
		if err != nil {
			t.Errorf("%s: %v", m.nombre, err)
			continue
		}
		if reflect.ValueOf(r).Kind() != reflect.Pointer {
			continue // una lista o un número
		}
		resultados++
		if got := campoDe(r, "Advertencias").Interface(); !reflect.DeepEqual(got, []common.ServiceErrorDetail{detalle1021}) {
			t.Errorf("%s: %+v", m.nombre, got)
		}
	}
	if resultados != 25 {
		t.Errorf("%d resultados", resultados)
	}
}

// El 600 es una consulta sin resultados, pero solo en las listas.
func TestSinResultadosLPG(t *testing.T) {
	ops := leerWSLPG(t)
	listas := 0
	for _, m := range metodos(t, &agro.LPG{}) {
		op := ops[strings.ToLower(m.nombre)]
		llamar := func(inner string) (reflect.Value, error) {
			c, _ := cliente(t, respLPG(op.respuesta, op.contenido, inner))
			r, err := m.llamar(t.Context(), c.LPG)
			return reflect.ValueOf(r), err
		}
		r, err := llamar(errores(error600, error1021))
		if r.Kind() != reflect.Slice {
			if e, _ := errors.AsType[*agro.ServiceError](err); e == nil || !e.TieneCodigo(600) || e.Uncertain {
				t.Errorf("%s: %v", m.nombre, err)
			}
			continue
		}
		listas++
		if err != nil || r.Len() != 0 {
			t.Errorf("%s: %+v, %v", m.nombre, r, err)
		}
		if r, err := llamar(""); err != nil || r.Len() != 0 {
			t.Errorf("%s vacía: %+v, %v", m.nombre, r, err)
		}
		if _, err := llamar(errores(error600, error1105)); err == nil {
			t.Errorf("%s: 600 con otro error", m.nombre)
		}
	}
	if listas != 17 {
		t.Errorf("%d listas", listas)
	}

	// Si falta el contenedor, no es una lista vacía.
	for _, inner := range []string{
		"<otro>1</otro>", "<liqPorContratoCons>texto</liqPorContratoCons>",
		`<liqPorContratoCons xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>`,
	} {
		c, _ := cliente(t, arcatest.XMLReply(arcatest.Response("lsgConsultarXContratoResp", inner, nsLPG)))
		_, err := c.LPG.LSGConsultarXContrato(t.Context(), porContrato())
		if err == nil || err.Error() != "WSLPG lsgConsultarXContrato: la respuesta no tiene <liqPorContratoCons>" || agro.EsIncierto(err) {
			t.Errorf("%s: %v", inner, err)
		}
	}
}

func porContrato() agro.LiquidacionPorContratoParams {
	return agro.LiquidacionPorContratoParams{NroContrato: 123456, CUITComprador: cuit1, CUITVendedor: cuit2, CodGrano: 23}
}

func liquidacionLPG(t *testing.T) agro.LiquidacionAutorizarParams {
	t.Helper()
	return agro.LiquidacionAutorizarParams{
		Liquidacion: agro.LiquidacionLPG{
			PtoEmision: 1, NroOrden: 12, CUITComprador: cuit1, NroActComprador: 40, NroIngBrutoComprador: 901234567,
			CodTipoOperacion: "1", EsLiquidacionPropia: agro.No, EsCanje: "N", CodPuerto: 14, DesPuertoLocalidad: "Rosario", CodGrano: 31,
			CUITVendedor: "30-71234567-1", NroIngBrutoVendedor: 900123, ActuaCorredor: agro.No, LiquidaCorredor: agro.No,
			FechaPrecioOperacion: fecha(t, "2026-10-30"), PrecioRefTn: 250000.12345, CodGradoEnt: agro.GradoG2, ValGradoEnt: 1, FactorEnt: 100,
			PrecioFleteTn: 1000, AlicIVAOperacion: new(10.5), CampaniaPPal: 2526, CodLocalidadProcedencia: 3, CodProvProcedencia: 1,
			Certificados: []agro.CertificadoDepositoLPG{{
				TipoCertificadoDeposito: agro.CertificadoElectronico, NroCertificadoDeposito: 101200604, PesoNeto: 30000,
				CodLocalidadProcedencia: 3, CodProvProcedencia: 1, Campania: 2526, FechaCierre: fecha(t, "2026-10-28"),
			}},
		},
		Deducciones:  []agro.DeduccionLPG{{CodigoConcepto: "CO", DetalleAclaratorio: "Comisión", ComisionGastosAdm: new(1.5), AlicuotaIVA: 21}},
		Retenciones:  []agro.RetencionLPG{{CodigoConcepto: "RG", BaseCalculo: new(1000000.0), Alicuota: 2}},
		Percepciones: []agro.PercepcionLPG{{Descripcion: "Percepción IIBB", ImporteFinal: 1500}},
	}
}

func TestLiquidacionAutorizar(t *testing.T) {
	c, tr := cliente(t, respLPG("liquidacionResp", "liqReturn", autorizacionLPG+eventoLPG))
	r, err := c.LPG.LiquidacionAutorizar(t.Context(), liquidacionLPG(t))
	if err != nil {
		t.Fatal(err)
	}
	const want = "<liquidacion><ptoEmision>1</ptoEmision><nroOrden>12</nroOrden><cuitComprador>" + cuit1 + "</cuitComprador>" +
		"<nroActComprador>40</nroActComprador><nroIngBrutoComprador>901234567</nroIngBrutoComprador><codTipoOperacion>1</codTipoOperacion>" +
		"<esLiquidacionPropia>N</esLiquidacionPropia><esCanje>N</esCanje><codPuerto>14</codPuerto><desPuertoLocalidad>Rosario</desPuertoLocalidad>" +
		"<codGrano>31</codGrano><cuitVendedor>" + cuit2 + "</cuitVendedor><nroIngBrutoVendedor>900123</nroIngBrutoVendedor>" +
		"<actuaCorredor>N</actuaCorredor><liquidaCorredor>N</liquidaCorredor><fechaPrecioOperacion>2026-10-30</fechaPrecioOperacion>" +
		"<precioRefTn>250000.123</precioRefTn><codGradoEnt>G2</codGradoEnt><valGradoEnt>1.00000000</valGradoEnt><factorEnt>100.00000000</factorEnt>" +
		"<precioFleteTn>1000.00</precioFleteTn><alicIvaOperacion>10.5000</alicIvaOperacion><campaniaPPal>2526</campaniaPPal>" +
		"<codLocalidadProcedencia>3</codLocalidadProcedencia><codProvProcedencia>1</codProvProcedencia>" +
		"<certificados><certificado><tipoCertificadoDeposito>332</tipoCertificadoDeposito><nroCertificadoDeposito>101200604</nroCertificadoDeposito>" +
		"<pesoNeto>30000</pesoNeto><codLocalidadProcedencia>3</codLocalidadProcedencia><codProvProcedencia>1</codProvProcedencia>" +
		"<campania>2526</campania><fechaCierre>2026-10-28</fechaCierre></certificado></certificados></liquidacion>" +
		"<deducciones><deduccion><codigoConcepto>CO</codigoConcepto><detalleAclaratorio>Comisión</detalleAclaratorio>" +
		"<comisionGastosAdm>1.50</comisionGastosAdm><alicuotaIva>21.0000</alicuotaIva></deduccion></deducciones>" +
		"<retenciones><retencion><codigoConcepto>RG</codigoConcepto><baseCalculo>1000000.00000000000</baseCalculo><alicuota>2.0000</alicuota></retencion></retenciones>" +
		"<percepciones><percepcion><descripcion>Percepción IIBB</descripcion><importeFinal>1500.00</importeFinal></percepcion></percepciones>"
	if got := cuerpo(tr.Calls()[0]); !strings.Contains(got, autWSLPG+want) {
		t.Errorf("pedido:\n%s", got)
	}
	esperado := &agro.LiquidacionResultado{
		Autorizacion: agro.LiquidacionAutorizadaLPG{
			PtoEmision: 1, NroOrden: 12, CodTipoOperacion: "1", FechaLiquidacion: "2026-11-01", PrecioOperacion: 250000.123, SubTotal: 7500003.69, TotalPesoNeto: 30000,
			Deducciones: []agro.DeduccionLiquidadaLPG{
				{Deduccion: &agro.DeduccionLPGRespuesta{CodigoConcepto: "CO", AlicuotaIVA: 21}, ImporteIVA: 23625.01, ImporteDeduccion: 136125.07},
				{Deduccion: &agro.DeduccionLPGRespuesta{CodigoConcepto: "AL", AlicuotaIVA: 10.5}, ImporteIVA: 105, ImporteDeduccion: 1105},
			},
			Retenciones:     []agro.RetencionLiquidadaLPG{{Retencion: &agro.RetencionLPGRespuesta{CodigoConcepto: "RG", Alicuota: 2}, ImporteRetencion: 20000}},
			TotalNetoAPagar: 8130274.01, TotalIVARG4310: 12.5, COE: coe1, Estado: "AC",
		},
		Eventos: eventos1,
	}
	if !reflect.DeepEqual(r, esperado) {
		t.Errorf("respuesta: %+v", r)
	}
}

func TestResultadoInciertoLPG(t *testing.T) {
	autorizar := func(replies ...arcatest.Reply) error {
		c, tr := clienteCon(t, func(cfg *agro.Config) { cfg.Timeout = 50 * time.Millisecond }, arcatest.NewTransport(replies...))
		_, err := c.LPG.LiquidacionAutorizar(t.Context(), liquidacionLPG(t))
		if n := len(tr.Calls()); n != 1 {
			t.Errorf("%d pedidos", n)
		}
		return err
	}
	for nombre, reply := range map[string]arcatest.Reply{
		"no responde": arcatest.HangReply(),
		"fault":       arcatest.FaultReply("S:Server", "Error interno"),
		"coe vacío":   respLPG("liquidacionResp", "liqReturn", "<autorizacion><coe/></autorizacion>"),
	} {
		if err := autorizar(reply); !agro.EsIncierto(err) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	for nombre, reply := range map[string]arcatest.Reply{
		"conexión rechazada": arcatest.RefusedReply(),
		"rechazo":            respLPG("liquidacionResp", "liqReturn", errores(error1105)),
	} {
		if err := autorizar(reply); err == nil || agro.EsIncierto(err) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if err := autorizar(respLPG("liquidacionResp", "liqReturn", eventoLPG)); err.Error() != "WSLPG liquidacionAutorizar: la respuesta no tiene autorizacion.coe" {
		t.Error(err)
	}

	// Un dato secundario que no se entiende se omite: ARCA aceptó la operación.
	c, _ := cliente(t, respLPG("liquidacionResp", "liqReturn", "<autorizacion><totalPesoNeto>n/a</totalPesoNeto><subTotal>2</subTotal><coe>"+coe1+"</coe></autorizacion>"+
		"<eventos><evento><descripcion>sin código</descripcion></evento><evento><codigo>2</codigo><descripcion>ok</descripcion></evento></eventos>"))
	r, err := c.LPG.LiquidacionAutorizar(t.Context(), liquidacionLPG(t))
	if err != nil || !reflect.DeepEqual(r, &agro.LiquidacionResultado{
		Autorizacion: agro.LiquidacionAutorizadaLPG{SubTotal: 2, COE: coe1}, Eventos: []agro.CodigoDescripcion{{Codigo: "2", Descripcion: "ok"}},
	}) {
		t.Errorf("%+v, %v", r, err)
	}
}

func TestConsultasLPG(t *testing.T) {
	enviado := func(t *testing.T, tr *arcatest.Transport, want string) {
		t.Helper()
		if got := cuerpo(tr.Calls()[0]); !strings.Contains(got, autWSLPG+want+"</ser:") {
			t.Errorf("pedido: %s", got)
		}
	}
	t.Run("por COE", func(t *testing.T) {
		const cons = "<liquidacion><cuitComprador>" + cuit1 + "</cuitComprador><codProvProcedencia>0</codProvProcedencia></liquidacion>" + autorizacionLPG + "<pdf>JVBERi0=</pdf>"
		c, tr := cliente(t, respLPG("liqConsXCoeResp", "liqConsReturn", cons))
		r, err := c.LPG.LiquidacionXCOEConsultar(t.Context(), coe1, true)
		if err != nil || r.Autorizacion.COE != coe1 || r.PDF != "JVBERi0=" || r.Liquidacion.CUITComprador != cuit1 || *r.Liquidacion.CodProvProcedencia != 0 {
			t.Errorf("%+v, %v", r, err)
		}
		enviado(t, tr, "<coe>"+coe1+"</coe><pdf>S</pdf>")

		c, tr = cliente(t, respLPG("ajusteXcoeConsResp", "ajusteConsReturn", "<ajusteUnificado><coe>"+coe1+"</coe></ajusteUnificado>"))
		if _, err := c.LPG.AjusteXCOEConsultar(t.Context(), coe1, false); err != nil {
			t.Error(err)
		}
		enviado(t, tr, "<coe>"+coe1+"</coe>")
	})
	t.Run("por número de orden", func(t *testing.T) {
		c, tr := cliente(t, respLPG("CgConsultarXNroOrdenResp", "oReturn", "<autorizacion><coe>"+coe1+"</coe></autorizacion><cabecera><cuitCorredor>0</cuitCorredor></cabecera>"))
		r, err := c.LPG.CGConsultarXNroOrden(t.Context(), 1, 12)
		if err != nil || r.Autorizacion.COE != coe1 || r.Cabecera.CUITCorredor != agro.SinCorredor {
			t.Errorf("%+v, %v", r, err)
		}
		enviado(t, tr, "<ptoEmision>1</ptoEmision><nroOrden>12</nroOrden>")

		// Sin el COE, una consulta no es incierta.
		c, _ = cliente(t, respLPG("CgConsultarXNroOrdenResp", "oReturn", ""))
		if _, err := c.LPG.CGConsultarXNroOrden(t.Context(), 1, 12); !errors.Is(err, common.ErrResponse) || agro.EsIncierto(err) {
			t.Error(err)
		}
	})
	t.Run("último número de orden", func(t *testing.T) {
		c, tr := cliente(t, respLPG("liqUltNroOrdenResp", "liqUltNroOrdenReturn", "<nroOrden>12</nroOrden>"))
		if n, err := c.LPG.LiquidacionUltimoNroOrdenConsultar(t.Context(), 1); n != 12 || err != nil {
			t.Error(n, err)
		}
		enviado(t, tr, "<ptoEmision>1</ptoEmision>")
		c, _ = cliente(t, respLPG("liqUltNroOrdenResp", "liqUltNroOrdenReturn", ""))
		if _, err := c.LPG.LiquidacionUltimoNroOrdenConsultar(t.Context(), 1); !errors.Is(err, common.ErrResponse) {
			t.Error(err)
		}
	})
	t.Run("por contrato", func(t *testing.T) {
		c, tr := cliente(t, respLPG("liquidacionPorContratoConsultarResp", "liqPorContratoCons", "<coeRelacionados><coe>1</coe><coe>2</coe></coeRelacionados>"))
		l, err := c.LPG.LiquidacionPorContratoConsultar(t.Context(), porContrato())
		if err != nil || !slices.Equal(l, []string{"1", "2"}) {
			t.Error(l, err)
		}
		enviado(t, tr, "<nroContrato>123456</nroContrato><cuitComprador>"+cuit1+"</cuitComprador><cuitVendedor>"+cuit2+"</cuitVendedor><codGrano>23</codGrano>")
	})
	t.Run("secundaria", func(t *testing.T) {
		c, _ := cliente(t, respLPG("lsgConsultarXCoeResp", "oReturn",
			"<liquidaciones><liquidacion><todalPercepciones>231.24</todalPercepciones></liquidacion><autorizacion><coe>"+coe1+"</coe></autorizacion></liquidaciones>"+
				"<liquidaciones><ajuste><tipoAjuste>C</tipoAjuste><req><importeAjustar21>10</importeAjustar21></req></ajuste></liquidaciones>"))
		r, err := c.LPG.LSGConsultarXCOE(t.Context(), coe1, false)
		if err != nil || len(r.Liquidaciones) != 2 || r.Liquidaciones[0].Liquidacion.TotalPercepciones != 231.24 || r.Liquidaciones[1].Ajuste.Req.ImporteAjustar21 != 10 {
			t.Errorf("%+v, %v", r, err)
		}
		c, _ = cliente(t, respLPG("lsgConsultarXCoeResp", "oReturn", eventoLPG))
		if _, err := c.LPG.LSGConsultarXCOE(t.Context(), coe1, false); !errors.Is(err, common.ErrResponse) || agro.EsIncierto(err) {
			t.Error(err)
		}
	})
	t.Run("certificables", func(t *testing.T) {
		c, tr := cliente(t, respLPG("cgBuscarCtgResp", "oReturn", "<ctg><nroCtg>010100012345</nroCtg><kilosConfirmados>30000</kilosConfirmados></ctg>"))
		l, err := c.LPG.CGBuscarCTG(t.Context(), agro.CGBuscarCTGParams{
			TipoCertificado: agro.CertificadoPrimaria, CUITDepositante: cuit3, CodGrano: 23, Campania: 2526, FechaConfirmacionCTGDes: fecha(t, "2026-11-01"),
		})
		if err != nil || !slices.Equal(l, []agro.CTGCertificableLPG{{NroCTG: "010100012345", KilosConfirmados: 30000}}) {
			t.Error(l, err)
		}
		enviado(t, tr, "<tipoCertificado>P</tipoCertificado><cuitDepositante>"+cuit3+"</cuitDepositante><codGrano>23</codGrano><campania>2526</campania>"+
			"<fechaConfirmacionCtgDes>2026-11-01</fechaConfirmacionCtgDes>")

		c, _ = cliente(t, respLPG("cgBuscarCertConSaldoDisponibleResp", "oReturn", "<certificado><coe>"+coe1+"</coe><kilosDisponibles>1000</kilosDisponibles></certificado>"))
		s, err := c.LPG.CGBuscarCertConSaldoDisponible(t.Context(), agro.CGBuscarCertConSaldoDisponibleParams{CUITDepositante: cuit3, CodGrano: 23, Campania: 2526})
		if err != nil || !slices.Equal(s, []agro.CertificadoConSaldoLPG{{COE: coe1, KilosDisponibles: 1000}}) {
			t.Error(s, err)
		}
	})
}

// Cada tabla viene en un elemento propio.
func TestTablasLPG(t *testing.T) {
	ops := leerWSLPG(t)
	tablas := map[string]string{
		"ProvinciasConsultar": "provincias", "LocalidadXProvinciaConsultar": "localidades", "TipoOperacionXActividadConsultar": "tiposOperacion",
		"PuertoConsultar": "puertos", "TipoActividadConsultar": "tiposActividad", "TipoActividadRepresentadoConsultar": "tiposActividad",
		"TipoCertificadoDepositoConsultar": "tiposCertDep", "TipoRetencionConsultar": "tiposRetencion", "TipoDeduccionConsultar": "tiposDeduccion",
		"TipoGranoConsultar": "granos", "CodigoGradoReferenciaConsultar": "gradosRef", "CampaniasConsultar": "campanias",
	}
	const item = "<codigoDescripcion><codigo>01</codigo><descripcion>Uno</descripcion></codigoDescripcion>"
	for _, m := range metodos(t, &agro.LPG{}) {
		tabla, ok := tablas[m.nombre]
		if !ok {
			continue
		}
		delete(tablas, m.nombre)
		op := ops[strings.ToLower(m.nombre)]
		c, _ := cliente(t, respLPG(op.respuesta, op.contenido, "<"+tabla+">"+item+item+"</"+tabla+">"))
		l, err := m.llamar(t.Context(), c.LPG)
		uno := agro.CodigoDescripcion{Codigo: "01", Descripcion: "Uno"}
		if err != nil || !reflect.DeepEqual(l, []agro.CodigoDescripcion{uno, uno}) {
			t.Errorf("%s: %+v, %v", m.nombre, l, err)
		}
	}
	if len(tablas) > 0 {
		t.Errorf("sin probar: %v", tablas)
	}

	c, tr := cliente(t, respLPG("gradoEntregadoResp", "gradoEntReturn", "<gradoEnt><gradoEnt>"+item+"<valor>1.01</valor></gradoEnt></gradoEnt>"),
		respLPG("localidadResp", "localidadesReturn", ""))
	l, err := c.LPG.CodigoGradoEntregadoXTipoGranoConsultar(t.Context(), 31)
	if err != nil || !slices.Equal(l, []agro.GradoEntregadoLPG{{CodigoDescripcion: agro.CodigoDescripcion{Codigo: "01", Descripcion: "Uno"}, Valor: 1.01}}) {
		t.Errorf("%+v, %v", l, err)
	}
	if _, err := c.LPG.LocalidadXProvinciaConsultar(t.Context(), "01"); err != nil || !strings.Contains(cuerpo(tr.Calls()[1]), "<codProvincia>01</codProvincia>") {
		t.Error(err, cuerpo(tr.Calls()[1]))
	}
}

func TestAnulacionCG(t *testing.T) {
	c, tr := cliente(t, respLPG("cgSolicitarAnulacionResp", "oReturn", eventoLPG),
		respLPG("cgConfirmarAnulacionResp", "oReturn", "<estadoCertificado>AN</estadoCertificado>"),
		respLPG("cgConfirmarAnulacionResp", "oReturn", ""))
	// El estado es opcional.
	r, err := c.LPG.CGSolicitarAnulacion(t.Context(), coe1, false)
	if err != nil || !reflect.DeepEqual(r, &agro.AnulacionCertificacionResultado{Eventos: eventos1}) {
		t.Errorf("%+v, %v", r, err)
	}
	r, err = c.LPG.CGConfirmarAnulacion(t.Context(), coe1, true)
	if err != nil || r.EstadoCertificado != "AN" || !strings.Contains(cuerpo(tr.Calls()[1]), "<coe>"+coe1+"</coe><pdf>S</pdf>") {
		t.Errorf("%+v, %v", r, err)
	}
	if _, err = c.LPG.CGConfirmarAnulacion(t.Context(), coe1, true); err == nil || err.Error() != "WSLPG cgConfirmarAnulacion: la respuesta no tiene <oReturn> con datos" {
		t.Error(err)
	}
}

func TestEmisionesLPG(t *testing.T) {
	c, tr := cliente(t,
		respLPG("LpgCancelarAnticipoResp", "liqConsReturn", autorizacionLPG),
		respLPG("cgAutorizarResp", "oReturn", autorizacionLPG),
		respLPG("cgAutorizarResp", "oReturn", autorizacionLPG),
	)
	// La constancia es obligatoria en el pedido, se pida o no.
	if _, err := c.LPG.LPGCancelarAnticipo(t.Context(), agro.CancelarAnticipoParams{COE: coe1, PtoEmision: 1, NroOrden: 13}); err != nil {
		t.Error(err)
	}
	p := certificacion()
	p.Cabecera.CUITCorredor = agro.SinCorredor
	if _, err := c.LPG.CGAutorizar(t.Context(), p); err != nil {
		t.Error(err)
	}
	p.Cabecera.CUITCorredor = "20-11111111-2"
	if _, err := c.LPG.CGAutorizar(t.Context(), p); err != nil {
		t.Error(err)
	}
	for i, want := range []string{
		"<coe>" + coe1 + "</coe><ptoEmision>1</ptoEmision><nroOrden>13</nroOrden><pdf>N</pdf>",
		"<campania>2526</campania><cuitCorredor>0</cuitCorredor></cabecera><retiroTransferencia><certificadoDeposito>",
		"<cuitCorredor>" + cuit5 + "</cuitCorredor>",
	} {
		if got := cuerpo(tr.Calls()[i]); !strings.Contains(got, want) {
			t.Errorf("pedido %d: %s", i, got)
		}
	}
}

func certificacion() agro.CGAutorizarParams {
	return agro.CGAutorizarParams{
		Cabecera: agro.CabeceraCG{
			TipoCertificado: agro.CertificadoRetiro, PtoEmision: 1, NroOrden: 3, NroIngBrutoDepositario: 901234567,
			TitularGrano: "T", CUITDepositante: cuit3, CodGrano: 23, Campania: 2526,
		},
		RetiroTransferencia: &agro.RetiroTransferenciaCG{
			CertificadoDeposito: agro.CertificadoDepositoCG{COECertificadoDeposito: "330200000001", PesoNeto: 10000}, NroActDepositario: 40, CUITReceptor: cuit2,
		},
	}
}
