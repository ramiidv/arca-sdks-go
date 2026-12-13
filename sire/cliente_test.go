package sire_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/sire"
)

const (
	ns             = "http://www.afip.gob.ar/sire/c2005/"
	urlTesting     = "https://ws-aplicativos-reca.homo.afip.gob.ar/sire/ws/v1/c2005/2005"
	porNumero      = "consultarCertificadoPorNumero"
	porComprobante = "consultarCertificadoPorComprobante"

	numero  = "2005000000000000000012345"
	numero2 = "2005000000000000000012346"
	emitido = "<certificadoNro>00000000000000000012345</certificadoNro><codigoSeguridad>9876</codigoSeguridad>"
	server  = "soapenv:Server"
	client  = "soapenv:Client"

	headerInfo = `<tns:HeaderInfo xmlns:tns="` + ns + `"><ambiente> urlTesting - 207 </ambiente><fecha>2026-11-01T14:43:01.733-03:00</fecha>` +
		"<vCore>2020.4</vCore><v2005>2020.70</v2005></tns:HeaderInfo>"
)

func respuesta(method, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.EnvelopeWithHeader(headerInfo, "<tns:"+method+`Response xmlns:tns="`+ns+`">`+inner+"</tns:"+method+"Response>"))
}

// fault responde como SIRE: los textos van sin escapar, con espacios alrededor.
func fault(code, str, detail string) arcatest.Reply {
	return arcatest.StatusReply(http.StatusInternalServerError, arcatest.EnvelopeWithHeader(headerInfo,
		"<soapenv:Fault>\n<faultcode>\n  "+code+"\n</faultcode>\n"+str+"<faultactor>\n</faultactor>\n<detail>\n  "+detail+"\n\n</detail></soapenv:Fault>"), nil)
}

func faultstring(s string) string { return "<faultstring>\n  " + s + "\n</faultstring>" }

func cliente(t *testing.T, replies ...arcatest.Reply) (*sire.Client, *arcatest.Transport) {
	t.Helper()
	return clienteCon(t, nil, replies...)
}

func clienteCon(t *testing.T, cambio func(*sire.Config), replies ...arcatest.Reply) (*sire.Client, *arcatest.Transport) {
	t.Helper()
	tr := arcatest.NewTransport(replies...)
	cert, key := arcatest.TestCert()
	cfg := sire.Config{Config: arca.Config{CUIT: "20-12345678-6", Cert: cert, Key: key, HTTPClient: tr.Client(),
		TicketStorage: arcatest.FakeTicketStorage{}, Retries: new(3), RetryDelay: new(time.Duration(0))}}
	if cambio != nil {
		cambio(&cfg)
	}
	c, err := sire.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

func fecha(s string) common.Fecha {
	f, err := common.ParseFecha(s)
	if err != nil {
		panic(err)
	}
	return f
}

func hora(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func factura() sire.Certificado {
	return sire.Certificado{
		Regimen: 831, Condicion: sire.Inscripto, FechaRetencion: hora("2026-10-30T11:16:00-03:00"), ImporteRetencion: 2100, ImporteBaseCalculo: 20000,
		TipoComprobante: sire.Factura, FechaComprobante: fecha("20261030"), NumeroComprobante: "00003-00008497", ImporteComprobante: 24200.456,
		CUITRetenido: "30-50001091-2",
	}
}

var (
	anulacion = sire.Anulacion{NumeroCertificado: "0000000000012345", MotivoAnulacion: sire.MotivoOtros}
	consulta  = sire.ConsultaComprobante{Periodo: "202610", TipoComprobante: sire.Factura, NumeroComprobante: "00003-00008497"}
)

func TestNew(t *testing.T) {
	cert, key := arcatest.TestCert()
	if _, err := sire.New(sire.Config{Config: arca.Config{CUIT: "20123456789", Cert: cert, Key: key}}); !errors.Is(err, common.ErrValidation) {
		t.Errorf("CUIT inválida: %v", err)
	}
	_, err := sire.New(sire.Config{Config: arca.Config{CUIT: "20123456786", Cert: cert, Key: key}, SIREEndpoint: "http://example.com"})
	if err == nil || !strings.Contains(err.Error(), "sireEndpoint") {
		t.Errorf("endpoint inválido: %v", err)
	}
}

func cuerpo(r *arcatest.Request) string {
	lineas := strings.Split(r.Body, "\n")
	for i, l := range lineas {
		lineas[i] = strings.TrimSpace(l)
	}
	return strings.Join(lineas, "")
}

// controlar compara un pedido completo: el elemento, los namespaces, el orden y
// los valores.
func controlar(t *testing.T, r *arcatest.Request, method, datos string) {
	t.Helper()
	want := "<soapenv:Body><ser:" + method + ` xmlns:ser="` + ns + `"><token>TOKEN</token><sign>SIGN</sign><cuitAgente>20123456786</cuitAgente>` + datos +
		"</ser:" + method + "></soapenv:Body>"
	body := cuerpo(r)
	if r.URL != urlTesting || r.Header.Get("SOAPAction") != `""` || !strings.Contains(body, want) {
		t.Errorf("%s %q\n%s\nse esperaba\n%s", r.URL, r.Header.Get("SOAPAction"), body, want)
	}
}

func TestEmitir(t *testing.T) {
	const comun = "<importeRetencion>2100.00</importeRetencion><importeBaseCalculo>20000.00</importeBaseCalculo>"
	notaCredito := factura()
	notaCredito.CodigoTrazabilidad = "OP-1"
	notaCredito.ImposibilidadRetencion, notaCredito.MotivoNoRetencion = true, "Sin fondos & más"
	notaCredito.RegimenExclusion, notaCredito.PorcentajeExclusion, notaCredito.FechaPublicacion = true, 50, fecha("20260101")
	notaCredito.TipoComprobante, notaCredito.MotivoEmisionNotaCredito = sire.NotaCredito, "Devolución"
	notaCredito.NumeroCertificadoOriginal, notaCredito.ImporteCertificadoOriginal = "0000000000012345", new(0.0)
	notaCredito.FechaRetencionCertificadoOriginal = hora("2026-10-01T15:00:00.25Z")
	granos := factura()
	granos.Regimen, granos.Condicion, granos.NumeroComprobante, granos.ImporteComprobante = 999, 0, "", -1234.5
	granos.TipoComprobante, granos.COE, granos.COEOriginal = sire.LiquidacionPrimariaGranosAjusteNegativo, "330200000002", "330100000001"
	granos.NumeroCertificadoOriginal, granos.ImporteCertificadoOriginal, granos.FechaRetencionCertificadoOriginal = "1", new(100.5), hora("2026-10-01T00:00:00-03:00")
	pecuario := factura()
	pecuario.TipoComprobante, pecuario.CAE = sire.CVLPAPecuario, "01345678901234"

	for nombre, x := range map[string]struct {
		cert sire.Certificado
		want string
	}{
		"factura": {factura(), "<version>100</version><impuesto>216</impuesto><regimen>831</regimen>" +
			"<fechaRetencion>2026-10-30T11:16:00.000-03:00</fechaRetencion><condicion>1</condicion><imposibilidadRetencion>false</imposibilidadRetencion>" + comun +
			"<regimenExclusion>false</regimenExclusion><tipoComprobante>1</tipoComprobante><fechaComprobante>2026-10-30T00:00:00.000-03:00</fechaComprobante>" +
			"<numeroComprobante>00003-00008497</numeroComprobante><importeComprobante>24200.46</importeComprobante><cuitRetenido>30500010912</cuitRetenido>"},
		"nota de crédito": {notaCredito, "<version>100</version><codigoTrazabilidad>OP-1</codigoTrazabilidad><impuesto>216</impuesto><regimen>831</regimen>" +
			"<fechaRetencion>2026-10-30T11:16:00.000-03:00</fechaRetencion><condicion>1</condicion><imposibilidadRetencion>true</imposibilidadRetencion>" +
			"<motivoNoRetencion>Sin fondos &amp; más</motivoNoRetencion>" + comun + "<regimenExclusion>true</regimenExclusion><porcentajeExclusion>50.00</porcentajeExclusion>" +
			"<fechaPublicacion>2026-01-01T00:00:00.000-03:00</fechaPublicacion><tipoComprobante>3</tipoComprobante>" +
			"<fechaComprobante>2026-10-30T00:00:00.000-03:00</fechaComprobante><numeroComprobante>00003-00008497</numeroComprobante>" +
			"<importeComprobante>24200.46</importeComprobante><motivoEmisionNotaCredito>Devolución</motivoEmisionNotaCredito><cuitRetenido>30500010912</cuitRetenido>" +
			"<numeroCertificadoOriginal>0000000000012345</numeroCertificadoOriginal>" +
			"<fechaRetencionCertificadoOriginal>2026-10-01T12:00:00.250-03:00</fechaRetencionCertificadoOriginal><importeCertificadoOriginal>0.00</importeCertificadoOriginal>"},
		"granos": {granos, "<version>100</version><impuesto>216</impuesto><regimen>999</regimen><fechaRetencion>2026-10-30T11:16:00.000-03:00</fechaRetencion>" +
			"<imposibilidadRetencion>false</imposibilidadRetencion>" + comun + "<regimenExclusion>false</regimenExclusion><tipoComprobante>46</tipoComprobante>" +
			"<fechaComprobante>2026-10-30T00:00:00.000-03:00</fechaComprobante><coe>330200000002</coe><coeOriginal>330100000001</coeOriginal>" +
			"<importeComprobante>-1234.50</importeComprobante><cuitRetenido>30500010912</cuitRetenido><numeroCertificadoOriginal>1</numeroCertificadoOriginal>" +
			"<fechaRetencionCertificadoOriginal>2026-10-01T00:00:00.000-03:00</fechaRetencionCertificadoOriginal><importeCertificadoOriginal>100.50</importeCertificadoOriginal>"},
		"con CAE": {pecuario, "<version>100</version><impuesto>216</impuesto><regimen>831</regimen>" +
			"<fechaRetencion>2026-10-30T11:16:00.000-03:00</fechaRetencion><condicion>1</condicion><imposibilidadRetencion>false</imposibilidadRetencion>" + comun +
			"<regimenExclusion>false</regimenExclusion><tipoComprobante>27</tipoComprobante><fechaComprobante>2026-10-30T00:00:00.000-03:00</fechaComprobante>" +
			"<numeroComprobante>00003-00008497</numeroComprobante><cae>01345678901234</cae><importeComprobante>24200.46</importeComprobante><cuitRetenido>30500010912</cuitRetenido>"},
	} {
		t.Run(nombre, func(t *testing.T) {
			c, tr := cliente(t, respuesta("emitir", emitido))
			got, err := c.Emitir(t.Context(), x.cert)
			if err != nil || *got != (sire.CertificadoEmitido{CertificadoNro: "00000000000000000012345", CodigoSeguridad: "9876"}) {
				t.Fatalf("Emitir = %+v, %v", got, err)
			}
			controlar(t, tr.Calls()[0], "emitir", "<certificado>"+x.want+"</certificado>")
		})
	}
}

func TestAnular(t *testing.T) {
	// Los textos que parecen números no se tocan.
	ok := respuesta("anular", "<certificadoNro>0012</certificadoNro><codigoSeguridad>1.50</codigoSeguridad>")
	c, tr := cliente(t, ok, ok)
	if got, err := c.Anular(t.Context(), anulacion); err != nil || *got != (sire.CertificadoEmitido{CertificadoNro: "0012", CodigoSeguridad: "1.50"}) {
		t.Fatalf("Anular = %+v, %v", got, err)
	}
	a := anulacion
	a.CodigoTrazabilidad = "ANUL-1"
	if _, err := c.Anular(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	const datos = "<impuesto>216</impuesto><numeroCertificado>0000000000012345</numeroCertificado><motivoAnulacion>4</motivoAnulacion></certificadoAnulacion>"
	controlar(t, tr.Calls()[0], "anular", "<certificadoAnulacion><version>100</version>"+datos)
	controlar(t, tr.Calls()[1], "anular", "<certificadoAnulacion><version>100</version><codigoTrazabilidad>ANUL-1</codigoTrazabilidad>"+datos)
}

// emisiones son las dos operaciones que modifican algo en ARCA.
var emisiones = map[string]func(context.Context, *sire.Client) (*sire.CertificadoEmitido, error){
	sire.OperacionEmitir: func(ctx context.Context, c *sire.Client) (*sire.CertificadoEmitido, error) {
		return c.Emitir(ctx, factura())
	},
	sire.OperacionAnular: func(ctx context.Context, c *sire.Client) (*sire.CertificadoEmitido, error) {
		return c.Anular(ctx, anulacion)
	},
}

// causaCierta controla que quien busque el SoapError de un rechazo no lo vea
// como incierto.
func causaCierta(t *testing.T, err error, faultCode string) {
	t.Helper()
	causa, ok := errors.AsType[*common.SoapError](err)
	if !ok || causa.Uncertain || causa.FaultCode != faultCode || sire.EsIncierto(err) {
		t.Errorf("%v: causa %+v, incierto %t", err, causa, sire.EsIncierto(err))
	}
}

func TestRechazos(t *testing.T) {
	for _, x := range []struct{ code, str, detail, want string }{
		{client, faultstring("No existe persona con id 30500010912."), "x", "No existe persona con id 30500010912."},
		// ARCA escapa dos veces.
		{client, faultstring("La CUIT del agente de retenci&amp;#243;n debe ser una relaci&amp;#xF3;n delegada."), "", "La CUIT del agente de retención debe ser una relación delegada."},
		{server, faultstring("XML invalido, no cumple el schema: &amp;apos;abc&amp;apos; is not a valid value."), "", "XML invalido, no cumple el schema: 'abc' is not a valid value."},
		{server, faultstring("Request mal formado"), "", "Request mal formado"},
		// No es un código de autenticación.
		{client, faultstring("BAD_SERVICES"), "", "BAD_SERVICES"},
		// Sin faultstring.
		{client, "", "R&amp;#233;gimen inexistente", "Régimen inexistente"},
		{client, "<faultstring/>", `<a:x xmlns:a="u">1</a:x>Régimen`, "Régimen"},
		{client, "<faultstring/>", "", "SOAP Fault sin descripción"},
		{client, "<faultstring/>", "<x>1</x>", "SOAP Fault sin descripción"},
		{client, "", "", "SOAP Fault desconocido"},
	} {
		for op, emitir := range emisiones {
			c, tr := cliente(t, fault(x.code, x.str, x.detail))
			got, err := emitir(t.Context(), c)
			e, ok := errors.AsType[*common.RechazoError](err)
			if !ok || got != nil || e.Operacion != op || e.Error() != "SIRE "+op+": "+x.want || !reflect.DeepEqual(e.Errors, []common.ServiceErrorDetail{{Msg: x.want}}) {
				t.Errorf("%s %q: %+v, %v", op, x.want, got, err)
				continue
			}
			causaCierta(t, err, x.code)
			if !errors.Is(err, common.ErrRechazo) || !errors.Is(err, common.ErrService) || errors.Is(err, common.ErrAuth) || len(tr.Calls()) != 1 {
				t.Errorf("%s %q: %v (%d pedidos)", op, x.want, err, len(tr.Calls()))
			}
		}
	}
}

func TestTicketRechazado(t *testing.T) {
	consultar := func(ctx context.Context, c *sire.Client) (*sire.CertificadoEmitido, error) {
		_, err := c.Consultar(ctx, numero)
		return nil, err
	}
	for _, x := range []struct{ code, str, detail, want string }{
		{server, "MISSING_AUTHENTICATION_TOKEN", "MISSING_AUTHENTICATION_TOKEN", "MISSING_AUTHENTICATION_TOKEN"},
		{server, "CANT_PARSE_TOKEN", "", "CANT_PARSE_TOKEN"},
		{client, "EXPIRED_TOKEN", "", "EXPIRED_TOKEN"},
		{server, "CANT_VERIFY_SIGN", "No se pudo verificar la firma", "CANT_VERIFY_SIGN (No se pudo verificar la firma)"},
		{server, "BAD_SERVICE", "V2 - El service (wsfecred) no es igual", "BAD_SERVICE (V2 - El service (wsfecred) no es igual)"},
		{server, "CANT_VERIFY_DATA", "No se pudo verificar la firma", "CANT_VERIFY_DATA (No se pudo verificar la firma)"},
	} {
		for op, llamar := range map[string]func(context.Context, *sire.Client) (*sire.CertificadoEmitido, error){
			"emitir": emisiones["emitir"], "anular": emisiones["anular"], porNumero: consultar,
		} {
			c, tr := cliente(t, fault(x.code, faultstring(x.str), x.detail))
			_, err := llamar(t.Context(), c)
			e, ok := errors.AsType[*common.AuthError](err)
			if !ok || e.Error() != "SIRE "+op+": "+x.want || e.FaultCode != x.code || e.StatusCode != http.StatusInternalServerError || errors.Is(err, common.ErrService) || len(tr.Calls()) != 1 {
				t.Errorf("%s: %+v (%d pedidos)", op, err, len(tr.Calls()))
				continue
			}
			causaCierta(t, err, x.code)
		}
	}
}

func TestResultadoIncierto(t *testing.T) {
	for nombre, reply := range map[string]arcatest.Reply{
		"error de sistema":          fault(server, faultstring("Error de conexión a la base de datos"), ""),
		"código desconocido":        fault(server, faultstring("INTERNAL_ERROR"), ""),
		"rechazo en el medio":       fault(server, faultstring("Error al procesar: XML invalido en la respuesta de padrón"), ""),
		"rechazo en el medio (2)":   fault(server, faultstring("Timeout. Request mal formado en el log"), ""),
		"rechazo con otra palabra":  fault(server, faultstring("XML invalidos"), ""),
		"token en el medio":         fault(server, faultstring("Error con el TOKEN"), ""),
		"HTTP 503":                  arcatest.StatusReply(503, "<html>Service Unavailable</html>", nil),
		"respuesta que no es SOAP":  arcatest.XMLReply("<html/>"),
		"respuesta de otro método":  respuesta("dummy", ""),
		"conexión cortada":          arcatest.ErrorReply(io.ErrUnexpectedEOF),
		"no responde":               arcatest.HangReply(),
		"fault de sistema sin nada": fault("", "", ""),
	} {
		for op, emitir := range emisiones {
			c, tr := clienteCon(t, func(cfg *sire.Config) { cfg.Timeout = 50 * time.Millisecond }, reply)
			got, err := emitir(t.Context(), c)
			e, ok := errors.AsType[*common.SoapError](err)
			if !ok || got != nil || !e.Uncertain || !sire.EsIncierto(err) || errors.Is(err, common.ErrService) || len(tr.Calls()) != 1 {
				t.Errorf("%s, %s: %+v, %v (%d pedidos)", nombre, op, got, err, len(tr.Calls()))
			}
		}
	}
	for inner, want := range map[string]string{
		"<certificadoNro></certificadoNro><codigoSeguridad>1</codigoSeguridad>": "Respuesta inválida: %Response.certificadoNro vacío",
		"<codigoSeguridad>ABC</codigoSeguridad>":                                "Respuesta inválida: falta %Response.certificadoNro",
		"<certificadoNro>1</certificadoNro>":                                    "Respuesta inválida: falta %Response.codigoSeguridad",
	} {
		for op, emitir := range emisiones {
			c, _ := cliente(t, respuesta(op, inner))
			got, err := emitir(t.Context(), c)
			e, ok := errors.AsType[*common.ResponseError](err)
			if !ok || got != nil || !e.Uncertain || !sire.EsIncierto(err) || e.Error() != "SIRE "+op+": "+strings.ReplaceAll(want, "%", op) {
				t.Errorf("%s: %+v, %v", op, got, err)
			}
		}
	}
}

// Estos errores dan certeza de que no se registró nada.
func TestSinEnviar(t *testing.T) {
	for op, emitir := range emisiones {
		c, tr := cliente(t, arcatest.RefusedReply())
		if _, err := emitir(t.Context(), c); !errors.Is(err, common.ErrSoap) || sire.EsIncierto(err) || len(tr.Calls()) != 1 {
			t.Errorf("%s: %v", op, err)
		}
		// El timeout es de WSAA: el pedido no llegó a SIRE.
		c, _ = clienteCon(t, func(cfg *sire.Config) { cfg.TicketStorage, cfg.Retries = nil, new(0) }, arcatest.StatusReply(503, "", nil))
		_, err := emitir(t.Context(), c)
		if causa, ok := errors.AsType[*common.SoapError](err); !ok || !causa.Uncertain || !errors.Is(err, common.ErrAuth) || sire.EsIncierto(err) {
			t.Errorf("%s sin ticket: %v", op, err)
		}
		c, tr = cliente(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := emitir(ctx, c); err == nil || sire.EsIncierto(err) || len(tr.Calls()) != 0 {
			t.Errorf("%s cancelada: %v", op, err)
		}
	}
	if sire.EsIncierto(nil) || sire.EsIncierto(io.EOF) || sire.EsIncierto(&common.ResponseError{}) {
		t.Error("EsIncierto con otros errores")
	}
}

func certXML(n string) string {
	return "<numeroCertificado>" + n + "</numeroCertificado><formulario>2005</formulario><version>100</version><cuitAgenteRetencion>20123456786</cuitAgenteRetencion>" +
		"<codigoTrazabilidad>007</codigoTrazabilidad><estado>EMITIDO</estado><fechaConsulta>2026-11-01T10:00:00.000-03:00</fechaConsulta><impuesto>216</impuesto>" +
		"<regimen>831</regimen><fechaRetencion>2026-10-30T00:00:00-03:00</fechaRetencion><condicion>1</condicion><imposibilidadRetencion>true</imposibilidadRetencion>" +
		"<motivoNoRetencion>No</motivoNoRetencion><importeRetencion>2100.50</importeRetencion><importeBaseCalculo>2.0E4</importeBaseCalculo>" +
		"<regimenExclusion>true</regimenExclusion><porcentajeExclusion>50.0</porcentajeExclusion><fechaPublicacion>2026-01-01T00:00:00-03:00</fechaPublicacion>" +
		"<tipoComprobante>1</tipoComprobante><fechaComprobante>2026-10-29T00:00:00-03:00</fechaComprobante><numeroComprobante>00003-00008497</numeroComprobante>" +
		"<coe>330100000001</coe><coeOriginal>330100000002</coeOriginal><cae>01234567890123</cae><importeComprobante>-24200.00</importeComprobante>" +
		"<motivoEmisionNotaCredito>Dev</motivoEmisionNotaCredito><cuitRetenido>30500010912</cuitRetenido><numeroCertificadoOriginal>0012</numeroCertificadoOriginal>" +
		"<fechaRetencionCertificadoOriginal>2026-10-01T00:00:00-03:00</fechaRetencionCertificadoOriginal><importeCertificadoOriginal>0</importeCertificadoOriginal>" +
		"<motivoAnulacion>4</motivoAnulacion>"
}

func TestConsultar(t *testing.T) {
	c, tr := cliente(t, respuesta(porNumero, "<certificado>"+certXML(numero)+"</certificado>"))
	got, err := c.Consultar(t.Context(), " "+numero+" ")
	if err != nil {
		t.Fatal(err)
	}
	want := sire.CertificadoConsultado{
		NumeroCertificado: numero, Formulario: "2005", Version: 100, CUITAgenteRetencion: "20123456786", CodigoTrazabilidad: "007", Estado: "EMITIDO",
		FechaConsulta: "2026-11-01T10:00:00.000-03:00", Impuesto: 216, Regimen: 831, FechaRetencion: "2026-10-30T00:00:00-03:00", Condicion: sire.Inscripto,
		ImposibilidadRetencion: true, MotivoNoRetencion: "No", ImporteRetencion: 2100.5, ImporteBaseCalculo: 20000, RegimenExclusion: true, PorcentajeExclusion: 50,
		FechaPublicacion: "2026-01-01T00:00:00-03:00", TipoComprobante: sire.Factura, FechaComprobante: "2026-10-29T00:00:00-03:00", NumeroComprobante: "00003-00008497",
		COE: "330100000001", COEOriginal: "330100000002", CAE: "01234567890123", ImporteComprobante: -24200, MotivoEmisionNotaCredito: "Dev", CUITRetenido: "30500010912",
		NumeroCertificadoOriginal: "0012", FechaRetencionCertificadoOriginal: "2026-10-01T00:00:00-03:00", ImporteCertificadoOriginal: new(0.0), MotivoAnulacion: sire.MotivoOtros,
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("Consultar = %+v\nse esperaba %+v", *got, want)
	}
	controlar(t, tr.Calls()[0], porNumero, "<numeroCertificado>"+numero+"</numeroCertificado>")
}

const xsi = ` xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" `

// Las formas del XSD y las del manual.
func TestFormasDeLaRespuesta(t *testing.T) {
	uno, dos := certXML(numero), certXML(numero2)
	for inner, n := range map[string]int{
		"<certificados>" + uno + "</certificados>":                                                                  1,
		"<certificados>" + uno + "</certificados><certificados>" + dos + "</certificados>":                          2,
		"<certificado>" + uno + "</certificado><certificado>" + dos + "</certificado>":                              2,
		"<certificados><certificado>" + uno + "</certificado><certificado>" + dos + "</certificado></certificados>": 2,
		"<certificados" + xsi + `xsi:type="tns:lista"><certificado>` + uno + "</certificado></certificados>":        1,
		"<certificados" + xsi + `xsi:nil="true"/>`:                                                                  0,
		"<certificados><certificado/></certificados>":                                                               0,
		"<certificados/>": 0,
		"":                0,
	} {
		c, _ := cliente(t, respuesta(porComprobante, inner), respuesta(porNumero, inner))
		l, err := c.ConsultarPorComprobante(t.Context(), consulta)
		if err != nil || len(l) != n || (n > 0 && l[0].NumeroCertificado != numero) || (n > 1 && l[1].NumeroCertificado != numero2) {
			t.Errorf("%s: %d certificados, %v", inner, len(l), err)
		}
		cert, err := c.Consultar(t.Context(), numero)
		if n == 0 {
			if cert != nil || !errors.Is(err, sire.ErrNoConsta) || !errors.Is(err, common.ErrService) {
				t.Errorf("%s: %+v, %v", inner, cert, err)
			}
		} else if err != nil || cert.NumeroCertificado != numero {
			t.Errorf("%s: %+v, %v", inner, cert, err)
		}
	}
}

func TestPedidoPorComprobante(t *testing.T) {
	granos := sire.ConsultaComprobante{Periodo: "202610", TipoComprobante: sire.LiquidacionPrimariaGranos, NumeroComprobante: "330100000001"}
	c, tr := cliente(t, respuesta(porComprobante, ""), respuesta(porComprobante, ""))
	for i, x := range []struct {
		consulta sire.ConsultaComprobante
		want     string
	}{
		{consulta, "<periodo>202610</periodo><tipoComprobante>1</tipoComprobante><numeroComprobante>00003-00008497</numeroComprobante>"},
		{granos, "<periodo>202610</periodo><tipoComprobante>45</tipoComprobante><numeroComprobante>330100000001</numeroComprobante>"},
	} {
		if _, err := c.ConsultarPorComprobante(t.Context(), x.consulta); err != nil {
			t.Fatal(err)
		}
		controlar(t, tr.Calls()[i], porComprobante, x.want)
	}
}

func TestErroresDeConsultas(t *testing.T) {
	const noConsta = "No consta en nuestras bases el Certificado informado"
	for _, x := range []struct {
		reply arcatest.Reply
		want  error // nil: sin resultados
		msg   string
	}{
		{fault(client, faultstring(noConsta), ""), nil, noConsta},
		// Otros "no consta" no son una búsqueda sin resultados.
		{fault(client, faultstring("La CUIT 20267565393 no consta como agente de retención"), ""), common.ErrService, "La CUIT 20267565393 no consta como agente de retención"},
		{fault(server, faultstring(noConsta), ""), common.ErrSoap, ""},
		{fault(client, faultstring("Periodo inválido"), ""), common.ErrService, "Periodo inválido"},
		{fault(server, faultstring("XML invalido, no cumple el schema: periodo"), ""), common.ErrService, "XML invalido, no cumple el schema: periodo"},
		{fault(server, faultstring("Error interno"), ""), common.ErrSoap, ""},
	} {
		c, tr := cliente(t, x.reply, x.reply)
		cert, err := c.Consultar(t.Context(), numero)
		l, err2 := c.ConsultarPorComprobante(t.Context(), consulta)
		if cert != nil || l != nil || len(tr.Calls()) != 2 || sire.EsIncierto(err) || errors.Is(err, common.ErrRechazo) {
			t.Errorf("%s: %+v, %+v, %v, %v (%d pedidos)", x.msg, cert, l, err, err2, len(tr.Calls()))
		}
		if x.want == nil {
			if !errors.Is(err, sire.ErrNoConsta) || err2 != nil {
				t.Errorf("%s: %v, %v", x.msg, err, err2)
			}
		} else if !errors.Is(err, x.want) || !errors.Is(err2, x.want) || errors.Is(err, sire.ErrNoConsta) {
			t.Errorf("%s: %v, %v", x.msg, err, err2)
		}
		if e, ok := errors.AsType[*common.ServiceError](err); ok && (e.Error() != "SIRE "+porNumero+": "+x.msg || !reflect.DeepEqual(e.Errors, []common.ServiceErrorDetail{{Msg: x.msg}})) {
			t.Errorf("%+v", e)
		}
	}
	c, _ := cliente(t, respuesta(porNumero, "<certificado><importeRetencion>abc</importeRetencion></certificado>"))
	_, err := c.Consultar(t.Context(), numero)
	if e, ok := errors.AsType[*common.ResponseError](err); !ok || e.Uncertain || !strings.HasPrefix(e.Error(), "SIRE "+porNumero+": Respuesta inválida: "+porNumero+"Response.certificado.importeRetencion") {
		t.Errorf("respuesta ilegible: %v", err)
	}
	// Una consulta se reintenta.
	c, tr := cliente(t, arcatest.StatusReply(503, "", nil), respuesta(porComprobante, ""))
	if l, err := c.ConsultarPorComprobante(t.Context(), consulta); err != nil || len(l) != 0 || len(tr.Calls()) != 2 {
		t.Errorf("%+v, %v (%d pedidos)", l, err, len(tr.Calls()))
	}
}

func TestStatus(t *testing.T) {
	const ok = "<appserver>OK</appserver><authserver>OK</authserver><dbserver>OK</dbserver>"
	// Es una consulta: el 503 se reintenta.
	c, tr := clienteCon(t, func(cfg *sire.Config) { cfg.Production, cfg.TicketStorage = true, nil }, arcatest.StatusReply(503, "", nil), respuesta("dummy", ok))
	want := sire.Estado{
		ServiceStatus: arca.ServiceStatus{Server: arca.ServerStatus{AppServer: "OK", DBServer: "OK", AuthServer: "OK"}},
		Ambiente:      "urlTesting - 207", Fecha: "2026-11-01T14:43:01.733-03:00", VCore: "2020.4", V2005: "2020.70",
	}
	if s := c.Status(t.Context()); s != want || !s.OK() || len(tr.Calls()) != 2 {
		t.Errorf("Status = %+v (%d pedidos)", s, len(tr.Calls()))
	}
	if r := tr.Calls()[0]; r.URL != "https://ws-aplicativos-reca.afip.gob.ar/sire/ws/v1/c2005/2005" || r.Header.Get("SOAPAction") != `""` ||
		!strings.Contains(r.Body, `<soapenv:Body><ser:dummy xmlns:ser="`+ns+`"`) || strings.Contains(r.Body, "token") {
		t.Errorf("pedido: %+v", r)
	}

	sinHeader := arcatest.XMLReply(arcatest.Response("dummyResponse", ok, ns))
	c, tr = clienteCon(t, func(cfg *sire.Config) { cfg.SIREEndpoint = "https://proxy.test/sire" },
		sinHeader, respuesta("dummy", "<appserver>OK</appserver>"), respuesta("otro", ""), fault(client, faultstring("XML invalido"), ""))
	if s := c.Status(t.Context()); !s.OK() || s.Ambiente != "" || tr.Calls()[0].URL != "https://proxy.test/sire" {
		t.Errorf("sin HeaderInfo: %+v", s)
	}
	if s := c.Status(t.Context()); !errors.Is(s.Err, common.ErrResponse) || !strings.Contains(s.Err.Error(), "dbserver") {
		t.Errorf("incompleto: %+v", s)
	}
	if s := c.Status(t.Context()); !errors.Is(s.Err, common.ErrSoap) {
		t.Errorf("otra respuesta: %+v", s)
	}
	// Un Fault de dummy no es un rechazo.
	if s := c.Status(t.Context()); !errors.Is(s.Err, common.ErrSoap) || errors.Is(s.Err, common.ErrService) {
		t.Errorf("Fault: %+v", s)
	}
}
