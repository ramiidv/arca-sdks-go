package soap

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

func params(kv ...string) []*xmlutil.Element {
	var out []*xmlutil.Element
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, xmlutil.NewElement(kv[i], kv[i+1]))
	}
	return out
}

func arcaCall(t *testing.T, resp string, ns, method string, p []*xmlutil.Element, o ArcaOptions) (*xmlutil.Element, *fakeTransport, error) {
	t.Helper()
	client, ft := mock(t, ok(resp))
	o.HTTPClient = client
	r, err := ArcaCall(context.Background(), testURL, ns, method, p, o)
	return r, ft, err
}

func TestArcaCallSinNamespaceEnLosHijos(t *testing.T) {
	_, ft, err := arcaCall(t, okEnvelope, "http://a13.soap.ws.server.puc.sr/", "dummy", params("token", "t", "sign", "s"), ArcaOptions{})
	if err != nil {
		t.Fatal(err)
	}
	body := ft.calls[0].body
	if !strings.Contains(body, `<ser:dummy xmlns:ser="http://a13.soap.ws.server.puc.sr/">`) ||
		!regexp.MustCompile(`<token>t</token>\s*<sign>s</sign>`).MatchString(body) {
		t.Errorf("body = %s", body)
	}
}

func TestArcaCallDesenvuelveReturn(t *testing.T) {
	resp := soapEnvelope(`<ns2:getPersonaResponse xmlns:ns2="http://a13.soap.ws.server.puc.sr/">` +
		`<personaReturn><metadata><servidor>x</servidor></metadata><persona><idPersona>20123456789</idPersona></persona></personaReturn>` +
		`</ns2:getPersonaResponse>`)
	r, _, err := arcaCall(t, resp, "http://a13.soap.ws.server.puc.sr/", "getPersona", nil, ArcaOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.First("persona").First("idPersona").ScalarText(true); got != "20123456789" {
		t.Errorf("idPersona = %q", got)
	}
}

func TestArcaCallFault(t *testing.T) {
	client, _ := mock(t, ok(soapFault("soap:Server", "x")))
	_, err := ArcaCall(context.Background(), testURL, "http://x/", "dummy", nil, ArcaOptions{Options: Options{HTTPClient: client}})
	se := soapErr(t, err)
	if se.FaultString != "x" || se.Uncertain {
		t.Errorf("%+v", se)
	}
}

func TestArcaCallQualifiedYSOAPAction(t *testing.T) {
	const ns = "http://ar.gov.afip.dif.FEV1/"
	resp := soapEnvelope(`<FEDummyResponse xmlns="` + ns + `"><FEDummyResult><AppServer>OK</AppServer></FEDummyResult></FEDummyResponse>`)
	auth := &xmlutil.Element{Name: "Auth"}
	auth.Add(xmlutil.NewElement("Token", "t"))
	r, ft, err := arcaCall(t, resp, ns, "FEDummy", []*xmlutil.Element{auth}, ArcaOptions{Qualified: true})
	if err != nil {
		t.Fatal(err)
	}
	body := ft.calls[0].body
	if !strings.Contains(body, `<FEDummy xmlns="`+ns+`">`) || !regexp.MustCompile(`<Auth>\s*<Token>t</Token>\s*</Auth>`).MatchString(body) {
		t.Errorf("body = %s", body)
	}
	if !reflect.DeepEqual(r.Value(true), map[string]any{"AppServer": "OK"}) {
		t.Errorf("result = %#v", r.Value(true))
	}

	dummy := soapEnvelope(`<dummyResponse/>`)
	cases := []struct {
		ns   string
		o    ArcaOptions
		want string
	}{
		{ns, ArcaOptions{SOAPActionFromMethod: true}, `"` + ns + `dummy"`},
		{"http://impl.service.wsmtxca.afip.gov.ar/service", ArcaOptions{SOAPActionFromMethod: true}, `"http://impl.service.wsmtxca.afip.gov.ar/service/dummy"`},
		{ns, ArcaOptions{}, `""`},
		{ns, ArcaOptions{SOAPActionFromMethod: true, Options: Options{SOAPAction: "explicita"}}, `"explicita"`},
	}
	for _, c := range cases {
		_, ft, err := arcaCall(t, dummy, c.ns, "dummy", nil, c.o)
		if err != nil {
			t.Fatal(err)
		}
		if got := ft.calls[0].header.Get("SOAPAction"); got != c.want {
			t.Errorf("SOAPAction = %s, quiero %s", got, c.want)
		}
	}
}

func TestArcaCallRequestYResponseElement(t *testing.T) {
	const ns = "http://ar.gov.afip.dif.FEV1/"
	r, ft, err := arcaCall(t, soapEnvelope(`<ns2:dummyResponse xmlns:ns2="x"><return><appserver>OK</appserver></return></ns2:dummyResponse>`),
		ns, "dummy", nil, ArcaOptions{EmptyBody: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ft.calls[0].body, "<soapenv:Body></soapenv:Body>") || !reflect.DeepEqual(r.Value(true), map[string]any{"appserver": "OK"}) {
		t.Errorf("body vacío: %s / %#v", ft.calls[0].body, r.Value(true))
	}
	r, ft, err = arcaCall(t, soapEnvelope(`<ns2:consultarResp xmlns:ns2="x"><consultarReturn><a>1</a></consultarReturn></ns2:consultarResp>`),
		ns, "consultar", params("p", "1"), ArcaOptions{RequestElement: "consultarReq", ResponseElement: "consultarResp"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ft.calls[0].body, `<ser:consultarReq xmlns:ser="`+ns+`">`) || !reflect.DeepEqual(r.Value(true), map[string]any{"a": 1.0}) {
		t.Errorf("custom: %s / %#v", ft.calls[0].body, r.Value(true))
	}
}

func parse(t *testing.T, x string) *xmlutil.Element {
	t.Helper()
	doc, err := xmlutil.Parse(x, xmlutil.ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestExtractMethodResult(t *testing.T) {
	client := parse(t, soapFault("soap:Client", "Mal request"))
	for _, kind := range []Kind{Consulta, Emision} {
		_, err := ExtractMethodResult(client, "dummy", kind, "", false)
		se := soapErr(t, err)
		if se.FaultCode != "soap:Client" || se.FaultString != "Mal request" || se.Uncertain {
			t.Errorf("%s: %+v", kind, se)
		}
	}
	_, err := ExtractMethodResult(parse(t, soapFault("soap:Server", "Error interno")), "dummy", Emision, "", false)
	if !soapErr(t, err).Uncertain {
		t.Error("Fault Server en emisión es incierto")
	}

	r, err := ExtractMethodResult(parse(t, soapEnvelope(`<ns2:getPersonaResponse xmlns:ns2="x"><ns2:return><a>1</a></ns2:return></ns2:getPersonaResponse>`)), "getPersona", Consulta, "", false)
	if err != nil || !reflect.DeepEqual(r.Value(true), map[string]any{"a": 1.0}) {
		t.Errorf("con prefijos: %v %#v", err, r.Value(true))
	}
	r, err = ExtractMethodResult(parse(t, soapEnvelope(`<dummyResponse/>`)), "dummy", Consulta, "", false)
	if err != nil || len(r.Children) != 0 || r.HasText() {
		t.Errorf("vacío: %v %#v", err, r)
	}
	r, _ = ExtractMethodResult(parse(t, soapEnvelope(`<mResponse xmlns="http://x/"><OtroResult><v>1</v></OtroResult></mResponse>`)), "m", Consulta, "", false)
	if !reflect.DeepEqual(r.Value(true), map[string]any{"v": 1.0}) {
		t.Errorf("*Result con otro nombre: %#v", r.Value(true))
	}
	r, _ = ExtractMethodResult(parse(t, soapEnvelope(`<mResponse xmlns="http://x/"><mResult>42</mResult></mResponse>`)), "m", Consulta, "", false)
	if !reflect.DeepEqual(r.Value(true), map[string]any{"@_xmlns": "http://x/", "mResult": 42.0}) {
		t.Errorf("*Result primitivo: %#v", r.Value(true))
	}
	for x, msg := range map[string]string{
		`<a/>`: "falta Envelope",
		`<soapenv:Envelope xmlns:soapenv="u"><soapenv:Body/></soapenv:Envelope>`: "falta Body",
		soapEnvelope(`<otro/>`): "falta dummyResponse",
	} {
		_, err := ExtractMethodResult(parse(t, x), "dummy", Consulta, "", false)
		se := soapErr(t, err)
		if se.Message != "Respuesta SOAP inválida: "+msg || !se.Uncertain {
			t.Errorf("%s: %+v", x, se)
		}
	}
}

func result(t *testing.T, inner string) *xmlutil.Element {
	t.Helper()
	return parse(t, "<r>"+inner+"</r>").First("r")
}

func TestServiceErrors(t *testing.T) {
	d := func(code int, msg, raw string) common.ServiceErrorDetail {
		return common.ServiceErrorDetail{Code: code, Msg: msg, RawCode: raw}
	}
	cases := []struct {
		xml  string
		want []common.ServiceErrorDetail
	}{
		{`<Errors><Err><Code>600</Code><Msg>ValidacionDeToken</Msg></Err><Err><Code>601</Code><Msg>CUIT</Msg></Err></Errors>`,
			[]common.ServiceErrorDetail{d(600, "ValidacionDeToken", ""), d(601, "CUIT", "")}},
		{`<errors><error><code>1</code><msg>a</msg></error></errors>`, []common.ServiceErrorDetail{d(1, "a", "")}},
		{`<errors><err><code>2</code><msg>b</msg></err></errors>`, []common.ServiceErrorDetail{d(2, "b", "")}},
		{`<arrayErrores><codigoDescripcion><codigo>101</codigo><descripcion>uno</descripcion></codigoDescripcion><codigoDescripcion><codigo>102</codigo><descripcion>dos</descripcion></codigoDescripcion></arrayErrores>` +
			`<arrayErroresFormato><codigoDescripcion><codigo>5</codigo><descripcion>formato</descripcion></codigoDescripcion></arrayErroresFormato>`,
			[]common.ServiceErrorDetail{d(101, "uno", ""), d(102, "dos", ""), d(5, "formato", "")}},
		{`<arrayErroresFormato><codigoDescripcionString><codigo>FMT01</codigo><descripcion>Formato inválido</descripcion></codigoDescripcionString><codigoDescripcionString><codigo>7</codigo><descripcion>otro</descripcion></codigoDescripcionString></arrayErroresFormato>`,
			[]common.ServiceErrorDetail{d(0, "Formato inválido", "FMT01"), d(7, "otro", "")}},
		{`<errores><error><codigo>1</codigo><descripcion>negocio</descripcion></error></errores><erroresFormato><error><codigo>CTG01</codigo><descripcion>Campo precioRefTn mal formado</descripcion></error><error><codigo>2</codigo><descripcion>fecha</descripcion></error></erroresFormato>`,
			[]common.ServiceErrorDetail{d(1, "negocio", ""), d(0, "Campo precioRefTn mal formado", "CTG01"), d(2, "fecha", "")}},
		{`<errores><error><codigo>CPE-1</codigo><descripcion>Patente inválida</descripcion></error><error><codigo>12</codigo><descripcion>x</descripcion></error></errores>`,
			[]common.ServiceErrorDetail{d(0, "Patente inválida", "CPE-1"), d(12, "x", "")}},
		{`<Err><Code>3</Code></Err>`, []common.ServiceErrorDetail{d(3, "Error desconocido", "")}},
		{`<Errors>texto</Errors>`, []common.ServiceErrorDetail{d(0, "texto", "")}},
		{`<erroresFormato/>`, nil},
		{`<Errors/>`, nil},
		{`<resultado>A</resultado>`, nil},
	}
	for _, c := range cases {
		got := ExtractServiceErrors(result(t, c.xml), false)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n %+v\n quiero %+v", c.xml, got, c.want)
		}
	}
	// Con parseNumbers, "007" es el código 7 igual que sin él.
	if got := ExtractServiceErrors(result(t, `<Errors><Err><Code>007</Code><Msg>m</Msg></Err></Errors>`), false); got[0].Code != 7 {
		t.Errorf("007 = %+v", got)
	}
}

func TestCheckServiceErrors(t *testing.T) {
	err := CheckServiceErrors(result(t, `<Errors><Err><Code>600</Code><Msg>ValidacionDeToken</Msg></Err><Err><Code>601</Code><Msg>CUIT</Msg></Err></Errors>`), "WSFE", false)
	var se *common.ServiceError
	if !errors.As(err, &se) || se.Message != "WSFE: [600] ValidacionDeToken, [601] CUIT" || !errors.Is(err, common.ErrService) {
		t.Errorf("err = %v", err)
	}
	if CheckServiceErrors(result(t, `<Errors><Err><Code>0</Code><Msg>ok</Msg></Err><Err><Code>10</Code><Msg>mal</Msg></Err></Errors>`), "X", false) == nil {
		t.Error("cualquier error con código distinto de 0 falla")
	}
	if err := CheckServiceErrors(result(t, `<Errors><Err><Code>0</Code><Msg>ok</Msg></Err></Errors>`), "X", false); err != nil {
		t.Error(err)
	}
	if CheckServiceErrors(result(t, `<errores><error><codigo>ABC</codigo><descripcion>x</descripcion></error></errores>`), "X", false) == nil {
		t.Error("un código no numérico falla")
	}
	if CheckServiceErrors(result(t, `<resultado>A</resultado>`), "X", false) != nil || CheckServiceErrors(nil, "X", false) != nil {
		t.Error("sin errores no falla")
	}
	if got := FormatServiceErrors([]common.ServiceErrorDetail{{Code: 600, Msg: "No autorizado"}, {Code: -1, Msg: "Fuera de servicio", RawCode: "E-01"}}); got != "[600] No autorizado, [E-01] Fuera de servicio" {
		t.Errorf("FormatServiceErrors = %q", got)
	}
	if FormatServiceErrors(nil) != "" {
		t.Error("sin detalles, vacío")
	}
}

func TestParseNumbersEnLaRespuesta(t *testing.T) {
	resp := soapEnvelope(`<ns2:getPersonaResponse xmlns:ns2="http://a/"><personaReturn>` +
		`<valor>10.50</valor><exp>1E3</exp><cero>007</cero><entero>42</entero><cuit>20111111112</cuit>` +
		`<attr id="12">5</attr></personaReturn></ns2:getPersonaResponse>`)
	r, _, err := arcaCall(t, resp, "http://a/", "getPersona", nil, ArcaOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Value(true).(map[string]any); got["valor"] != 10.5 || got["exp"] != 1000.0 || got["entero"] != 42.0 || got["cuit"] != "20111111112" || got["cero"] != "007" {
		t.Errorf("parseNumbers: %#v", got)
	}
	want := map[string]any{"valor": "10.50", "exp": "1E3", "cero": "007", "entero": "42", "cuit": "20111111112", "attr": map[string]any{"@_id": "12", "#text": "5"}}
	if got := r.Value(false); !reflect.DeepEqual(got, want) {
		t.Errorf("sin parseNumbers: %#v", got)
	}
}
