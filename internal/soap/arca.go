package soap

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/js"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// ArcaOptions son las opciones de [ArcaCall]: las de [Call] más la forma del
// request y de la respuesta.
type ArcaOptions struct {
	Options
	// RequestElement es el nombre del elemento del request (por defecto, el
	// método).
	RequestElement string
	// EmptyBody envía el Body vacío, sin elemento del request (ej: dummy de
	// WSFECRED).
	EmptyBody bool
	// ResponseElement es el nombre del elemento de la respuesta (por
	// defecto, método + "Response").
	ResponseElement string
	// Qualified escribe <metodo xmlns="ns"> y los hijos heredan el namespace
	// (elementFormDefault="qualified", ej: los servicios ASMX como WSFEv1).
	// Si no, escribe <ser:metodo xmlns:ser="ns"> con hijos sin namespace
	// (unqualified, ej: Padrón y WSAA).
	Qualified bool
	// SOAPActionFromMethod usa namespace + método como SOAPAction (con una
	// "/" en el medio si el namespace no termina en "/"). Options.SOAPAction,
	// si no está vacío, tiene prioridad.
	SOAPActionFromMethod bool
}

// ArcaCall hace una llamada a un web service de ARCA: arma el elemento del
// método con los parámetros (ver Qualified), llama a [Call] y devuelve el
// resultado del método (ver [ExtractMethodResult]).
func ArcaCall(ctx context.Context, endpointURL, namespace, method string, params []*xmlutil.Element, opts ArcaOptions) (*xmlutil.Element, error) {
	body := ""
	if !opts.EmptyBody {
		name := opts.RequestElement
		if name == "" {
			name = method
		}
		var el *xmlutil.Element
		if opts.Qualified {
			el = &xmlutil.Element{Name: name, Attrs: []xmlutil.Attr{{Name: "xmlns", Value: namespace}}}
		} else {
			el = &xmlutil.Element{Name: "ser:" + name, Attrs: []xmlutil.Attr{{Name: "xmlns:ser", Value: namespace}}}
		}
		el.Children = params
		var err error
		if body, err = xmlutil.Build(el); err != nil {
			return nil, err
		}
	}
	o := opts.Options
	if o.SOAPAction == "" && opts.SOAPActionFromMethod {
		if strings.HasSuffix(namespace, "/") {
			o.SOAPAction = namespace + method
		} else {
			o.SOAPAction = namespace + "/" + method
		}
	}
	if o.MethodName == "" {
		o.MethodName = method
	}
	doc, err := Call(ctx, endpointURL, body, o)
	if err != nil {
		return nil, err
	}
	return ExtractMethodResult(doc, method, o.kind(), opts.ResponseElement, o.TextOnly)
}

var resultNameRE = regexp.MustCompile(`(Return|Result)$`)

// ExtractMethodResult extrae el resultado de un método de una respuesta
// parseada, con o sin prefijos. Devuelve un [*common.SoapError] si la
// respuesta es un Fault o no tiene la forma esperada.
//
// Si el elemento de respuesta tiene un único resultado {método}Result,
// {método}Return, return u otro *Return/*Result que es un objeto, devuelve
// ese resultado; si no, el elemento de respuesta completo (vacío si la
// respuesta no tiene contenido).
func ExtractMethodResult(doc *xmlutil.Element, method string, kind Kind, responseElement string, textOnly bool) (*xmlutil.Element, error) {
	invalid := func(msg string) error {
		return &common.SoapError{Message: "Respuesta SOAP inválida: " + msg, Uncertain: true}
	}
	envs := doc.Local("Envelope")
	if len(envs) == 0 || (len(envs) == 1 && !envs[0].IsObject()) {
		return nil, invalid("falta Envelope")
	}
	body := soapBody(doc)
	if body == nil {
		return nil, invalid("falta Body")
	}
	if f := faultFromBody(body, textOnly); f != nil {
		return nil, &common.SoapError{
			Message:     "SOAP Fault: " + f.str,
			Fault:       true,
			FaultCode:   f.code,
			FaultString: f.str,
			FaultDetail: f.detail,
			Uncertain:   faultUncertain(kind, f.code),
		}
	}
	key := responseElement
	if key == "" {
		key = method + "Response"
	}
	responses := body.Local(key)
	if len(responses) == 0 {
		return nil, invalid("falta " + key)
	}
	if len(responses) > 1 || !responses[0].IsObject() {
		return &xmlutil.Element{Name: key}, nil
	}
	resp := responses[0]
	name := resp.FindLocal(method+"Result", method+"Return", "return")
	if name == "" {
		keys := childKeys(resp)
		if len(keys) == 1 && resultNameRE.MatchString(keys[0]) {
			name = keys[0]
		}
	}
	if name != "" {
		if r := resp.All(name); len(r) == 1 && r[0].IsObject() {
			return r[0], nil
		}
	}
	return resp, nil
}

// childKeys son las claves del objeto de TS que no son atributos: los nombres
// de los hijos y "#text" si tiene texto.
func childKeys(e *xmlutil.Element) []string {
	var keys []string
	for _, c := range e.Children {
		seen := false
		for _, k := range keys {
			if k == c.Name {
				seen = true
				break
			}
		}
		if !seen {
			keys = append(keys, c.Name)
		}
	}
	if e.HasText() {
		keys = append(keys, "#text")
	}
	return keys
}

// errorContainers son los contenedores de errores de negocio conocidos y los
// nombres de sus ítems:
//   - WSFE: Errors.Err[]{Code,Msg}
//   - errors.error[] / errors.err[]
//   - servicios Java (WSMTXCA, WSFECRED): arrayErrores y arrayErroresFormato,
//     con ítems codigoDescripcion[] o codigoDescripcionString[]
//   - WSCPE / WSLPG: errores.error[]{codigo,descripcion}
//   - WSLPG: erroresFormato.error[]{codigo,descripcion}
var errorContainers = []struct {
	name  string
	items []string
}{
	{"Errors", []string{"Err", "err", "Error", "error"}},
	{"errors", []string{"error", "err", "Err"}},
	{"Err", nil},
	{"arrayErrores", []string{"codigoDescripcion", "codigoDescripcionString"}},
	{"arrayErroresFormato", []string{"codigoDescripcion", "codigoDescripcionString"}},
	{"errores", []string{"error", "err"}},
	{"erroresFormato", []string{"error", "err"}},
}

var (
	codeKeys = []string{"Code", "code", "codigo", "Codigo"}
	msgKeys  = []string{"Msg", "msg", "descripcion", "Descripcion", "message", "mensaje"}
	intRE    = regexp.MustCompile(`^-?\d+$`)
)

// isBlank dice si el valor es un string vacío en TS (elemento sin hijos, sin
// texto y sin atributos).
func isBlank(e *xmlutil.Element) bool { return !e.IsObject() && !e.HasText() }

// firstOf devuelve los hijos del primer nombre de keys que existe.
func firstOf(e *xmlutil.Element, keys []string) []*xmlutil.Element {
	for _, k := range keys {
		if v := e.All(k); len(v) > 0 {
			return v
		}
	}
	return nil
}

// ExtractServiceErrors extrae los errores de negocio de una respuesta, sin
// devolver error. Reconoce los formatos de WSFE, de los servicios Java
// (WSMTXCA, WSFECRED), de WSCPE y WSLPG (errores y erroresFormato) y
// errors.error[] / errors.err[]. Code es numérico; si el servicio devolvió un
// código no numérico, Code es 0 y RawCode tiene el original. textOnly es
// parseNumbers: false.
func ExtractServiceErrors(result *xmlutil.Element, textOnly bool) []common.ServiceErrorDetail {
	if result == nil {
		return nil
	}
	var out []common.ServiceErrorDetail
	for _, c := range errorContainers {
		for _, container := range result.All(c.name) {
			if isBlank(container) {
				continue
			}
			items := []*xmlutil.Element{container}
			if container.IsObject() {
				for _, n := range c.items {
					if v := container.All(n); len(v) > 0 {
						items = v
						break
					}
				}
			}
			for _, item := range items {
				if d, ok := toServiceError(item, textOnly); ok {
					out = append(out, d)
				}
			}
		}
	}
	return out
}

func toServiceError(item *xmlutil.Element, textOnly bool) (common.ServiceErrorDetail, bool) {
	if isBlank(item) {
		return common.ServiceErrorDetail{}, false
	}
	if !item.IsObject() {
		return common.ServiceErrorDetail{Msg: item.ScalarText(!textOnly)}, true
	}
	msg, ok := textOf(firstOf(item, msgKeys), textOnly)
	if !ok {
		msg = "Error desconocido"
	}
	raw, ok := textOf(firstOf(item, codeKeys), textOnly)
	raw = js.Trim(raw)
	if !ok || raw == "" {
		return common.ServiceErrorDetail{Msg: msg}, true
	}
	if intRE.MatchString(raw) {
		if n, err := strconv.Atoi(raw); err == nil {
			return common.ServiceErrorDetail{Code: n, Msg: msg}, true
		}
	}
	return common.ServiceErrorDetail{Msg: msg, RawCode: raw}, true
}

// FormatServiceErrors arma la lista "[código] mensaje" separada por comas,
// con el código original si no era numérico.
func FormatServiceErrors(details []common.ServiceErrorDetail) string {
	parts := make([]string, len(details))
	for i, d := range details {
		code := d.RawCode
		if code == "" {
			code = strconv.Itoa(d.Code)
		}
		parts[i] = "[" + code + "] " + d.Msg
	}
	return strings.Join(parts, ", ")
}

// CheckServiceErrors devuelve un [*common.ServiceError] si la respuesta tiene
// algún error de negocio con código distinto de 0 (o no numérico).
func CheckServiceErrors(result *xmlutil.Element, serviceName string, textOnly bool) error {
	errs := ExtractServiceErrors(result, textOnly)
	for _, e := range errs {
		if e.Code != 0 || e.RawCode != "" {
			return &common.ServiceError{Message: serviceName + ": " + FormatServiceErrors(errs), Errors: errs}
		}
	}
	return nil
}
