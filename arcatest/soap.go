package arcatest

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// Envelope arma un envelope SOAP 1.1 con el contenido indicado en el Body.
func Envelope(body string) string { return EnvelopeWithHeader("", body) }

// EnvelopeWithHeader es como [Envelope], con contenido también en el Header.
func EnvelopeWithHeader(header, body string) string {
	if header != "" {
		header = "<soapenv:Header>" + header + "</soapenv:Header>"
	}
	return `<?xml version="1.0" encoding="UTF-8"?>` +
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">` +
		header + `<soapenv:Body>` + body + `</soapenv:Body></soapenv:Envelope>`
}

// Response arma el envelope con la respuesta de una operación:
// <element xmlns="namespace">inner</element>. En los servicios ASMX (WSFEv1)
// el resultado va envuelto: Response("FEDummyResponse",
// "<FEDummyResult>...</FEDummyResult>", ns).
func Response(element, inner, namespace string) string {
	return Envelope("<" + element + ` xmlns="` + xmlutil.Escape(namespace) + `">` + inner + "</" + element + ">")
}

// Fault arma el envelope con un SOAP Fault. Los textos se escapan.
func Fault(faultCode, faultString string) string {
	return Envelope("<soapenv:Fault><faultcode>" + xmlutil.Escape(faultCode) + "</faultcode><faultstring>" +
		xmlutil.Escape(faultString) + "</faultstring></soapenv:Fault>")
}

// ticketLifetime es la vida de un ticket de WSAA.
const ticketLifetime = 12 * time.Hour

// LoginResponse arma la respuesta de WSAA a un login, con el token indicado,
// el sign "sign-{token}" y el vencimiento expiration.
func LoginResponse(token string, expiration time.Time) string {
	iso := func(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
	ta := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<loginTicketResponse version="1.0"><header>` +
		`<source>CN=wsaahomo, O=AFIP, C=AR, SERIALNUMBER=CUIT 33693450239</source>` +
		`<destination>SERIALNUMBER=CUIT 20123456786, CN=test</destination>` +
		`<uniqueId>123456</uniqueId>` +
		`<generationTime>` + iso(expiration.Add(-ticketLifetime)) + `</generationTime>` +
		`<expirationTime>` + iso(expiration) + `</expirationTime>` +
		`</header><credentials><token>` + xmlutil.Escape(token) + `</token><sign>sign-` + xmlutil.Escape(token) +
		`</sign></credentials></loginTicketResponse>`
	return Response("loginCmsResponse", "<loginCmsReturn>"+xmlutil.Escape(ta)+"</loginCmsReturn>", wsaa.Namespace)
}

// methodElement devuelve el primer elemento del Body de un envelope, o nil.
func methodElement(xml string) *xmlutil.Element {
	doc, err := xmlutil.Parse(xml, xmlutil.ParseOptions{StripPrefixes: true})
	if err != nil {
		return nil
	}
	env := doc.First("Envelope")
	if env == nil {
		return nil
	}
	body := env.First("Body")
	if body == nil || len(body.Children) == 0 {
		return nil
	}
	return body.Children[0]
}

// RequestParams devuelve los parámetros de un pedido (Request.Body): el
// contenido del elemento de la operación, sin prefijos de namespace. Cada valor
// es un string (el texto tal como se envió), un map[string]any (un elemento con
// hijos o atributos; los atributos van como "@_nombre") o un []any (un elemento
// repetido).
func RequestParams(xml string) (map[string]any, error) {
	m := methodElement(xml)
	if m == nil {
		return nil, errors.New("arcatest: el pedido no tiene una operación en el Body")
	}
	if v, ok := m.Value(false).(map[string]any); ok {
		return v, nil
	}
	return map[string]any{}, nil
}

// ChildOrder devuelve los nombres, sin prefijo, de los hijos directos del
// primer elemento tag del XML, en el orden en que aparecen: ARCA exige el orden
// del esquema.
func ChildOrder(xml, tag string) ([]string, error) {
	doc, err := xmlutil.Parse(xml, xmlutil.ParseOptions{StripPrefixes: true})
	if err != nil {
		return nil, err
	}
	_, local, ok := strings.Cut(tag, ":")
	if !ok {
		local = tag
	}
	e := findElement(doc, local)
	if e == nil {
		return nil, fmt.Errorf("arcatest: no se encontró <%s>", tag)
	}
	names := make([]string, len(e.Children))
	for i, c := range e.Children {
		names[i] = c.Name
	}
	return names, nil
}

// findElement busca en profundidad el primer elemento con ese nombre.
func findElement(e *xmlutil.Element, name string) *xmlutil.Element {
	for _, c := range e.Children {
		if c.Name == name {
			return c
		}
		if found := findElement(c, name); found != nil {
			return found
		}
	}
	return nil
}
