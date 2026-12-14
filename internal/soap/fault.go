package soap

import (
	"regexp"

	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// fault es un SOAP Fault de una respuesta.
type fault struct {
	code   string
	str    string
	detail any
}

const faultDesconocido = "SOAP Fault desconocido"

// textOf es el texto de un valor de la respuesta como textOf en TS: del
// primer elemento si se repite; de "#text" si tiene atributos o hijos y, si
// no, de su hijo Text o Value (SOAP 1.2: <Reason><Text>, <Code><Value>). ok es
// false si no hay valor.
func textOf(elems []*xmlutil.Element, textOnly bool) (string, bool) {
	if len(elems) == 0 {
		return "", false
	}
	e := elems[0]
	if !e.IsObject() || e.HasText() {
		return e.ScalarText(!textOnly), true
	}
	return textOf(e.Local("Text", "Value"), textOnly)
}

// soapBody devuelve el Body del Envelope de una respuesta parseada, con o sin
// prefijos. Un Body vacío o de solo texto no cuenta (en TS no es un objeto);
// varios Body cuentan como uno sin contenido.
func soapBody(doc *xmlutil.Element) *xmlutil.Element {
	envs := doc.Local("Envelope")
	if len(envs) != 1 {
		return nil
	}
	bodies := envs[0].Local("Body")
	switch {
	case len(bodies) > 1:
		return &xmlutil.Element{Name: bodies[0].Name}
	case len(bodies) == 1 && bodies[0].IsObject():
		return bodies[0]
	}
	return nil
}

// faultFromBody extrae faultcode, faultstring y detail (SOAP 1.1) o Code,
// Reason y Detail (SOAP 1.2) del Body.
func faultFromBody(body *xmlutil.Element, textOnly bool) *fault {
	faults := body.Local("Fault")
	switch {
	case len(faults) == 0:
		return nil
	case len(faults) > 1:
		return &fault{str: faultDesconocido}
	}
	f := faults[0]
	if !f.IsObject() {
		s := f.ScalarText(!textOnly)
		if s == "" {
			s = faultDesconocido
		}
		return &fault{str: s}
	}
	out := &fault{str: faultDesconocido}
	out.code, _ = textOf(f.Local("faultcode", "Code"), textOnly)
	if s, ok := textOf(f.Local("faultstring", "Reason"), textOnly); ok {
		out.str = s
	}
	switch d := f.Local("detail", "Detail"); {
	case len(d) == 1:
		if v := d[0].Value(!textOnly); v != "" {
			out.detail = v
		}
	case len(d) > 1:
		vals := make([]any, len(d))
		for i, x := range d {
			vals[i] = x.Value(!textOnly)
		}
		out.detail = vals
	}
	return out
}

var clientFaultRE = regexp.MustCompile(`^(Client|Sender)(\.|$)`)

// LocalFaultCode devuelve el nombre local de un faultcode
// (ns1:cms.cert.expired → cms.cert.expired).
func LocalFaultCode(code string) string {
	for i := len(code) - 1; i >= 0; i-- {
		if code[i] == ':' {
			return code[i+1:]
		}
	}
	return code
}

// isClientFault dice si el Fault es de tipo Client (SOAP 1.1) o Sender (SOAP
// 1.2): el servidor rechazó el request sin procesarlo.
func isClientFault(code string) bool {
	return clientFaultRE.MatchString(LocalFaultCode(code))
}

// faultUncertain: un Fault es una respuesta del servidor. En consultas es
// cierto que no cambió nada; en emisiones se mantiene incierto por prudencia
// (algunos servicios devuelven Faults ante errores internos que pudieron
// ocurrir después de procesar), salvo los Client/Sender.
func faultUncertain(kind Kind, code string) bool {
	return kind == Emision && !isClientFault(code)
}
