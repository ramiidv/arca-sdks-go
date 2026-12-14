package xmlutil

import (
	"errors"
	"regexp"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/js"
)

// doctypeRE detecta una declaración DOCTYPE: SOAP no admite DTDs y un parser
// que las procesa expandiría las entidades declaradas.
var doctypeRE = regexp.MustCompile(`(?i)<!DOCTYPE`)

// HasDoctype dice si data tiene una declaración <!DOCTYPE (sin distinguir
// mayúsculas).
func HasDoctype(data string) bool { return doctypeRE.MatchString(data) }

// ParseOptions son las opciones de [Parse].
type ParseOptions struct {
	// StripPrefixes quita los prefijos de namespace de los elementos y los
	// atributos (soap:Envelope → Envelope, xsi:nil → nil) y descarta los
	// atributos xmlns, como removeNSPrefix de fast-xml-parser. Es lo que usa
	// el cliente SOAP, porque cada servidor de ARCA usa prefijos distintos.
	StripPrefixes bool
}

// Parse lee un documento XML con las mismas reglas que fast-xml-parser en el
// SDK de TypeScript: recorta los textos, resuelve las entidades después de
// recortar, deja tal cual las entidades desconocidas, ignora los comentarios
// y no exige que la etiqueta de cierre coincida con la de apertura. Devuelve
// un elemento raíz sin nombre cuyos hijos son los elementos de primer nivel
// (incluida la declaración <?xml ...?>, como "?xml").
//
// Devuelve un [*common.ResponseError] si data tiene una declaración
// <!DOCTYPE, sin parsear nada, y un error de sintaxis si hay una etiqueta,
// un comentario, una sección CDATA o una instrucción sin cerrar, o demasiados
// elementos anidados.
func Parse(data string, opts ParseOptions) (*Element, error) {
	if HasDoctype(data) {
		return nil, &common.ResponseError{Message: "XML con declaración <!DOCTYPE: no se procesa"}
	}
	p := parser{data: normalizeNewlines(data), strip: opts.StripPrefixes}
	if err := p.parse(); err != nil {
		return nil, err
	}
	return p.root, nil
}

// maxNestedTags es el límite de elementos anidados de fast-xml-parser. Las
// funciones que recorren el árbol son recursivas: sin un límite, una respuesta
// armada para eso agotaría la pila, y en Go eso termina el proceso.
const maxNestedTags = 100

// SyntaxError es un error de sintaxis del XML.
type SyntaxError struct{ Msg string }

func (e *SyntaxError) Error() string { return "XML inválido: " + e.Msg }

// normalizeNewlines reemplaza \r\n y \r sueltos por \n, como el parser de TS.
func normalizeNewlines(s string) string {
	if !strings.Contains(s, "\r") {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

type parser struct {
	data  string
	strip bool
	xml11 bool
	root  *Element
	stack []*Element
	cur   *Element
	text  strings.Builder
}

func (p *parser) parse() error {
	p.root = &Element{}
	p.cur = p.root
	d := p.data
	for i := 0; i < len(d); i++ {
		if d[i] != '<' {
			p.text.WriteByte(d[i])
			continue
		}
		var next byte
		if i+1 < len(d) {
			next = d[i+1]
		}
		switch {
		case next == '/':
			end := strings.IndexByte(d[i:], '>')
			if end < 0 {
				return &SyntaxError{"etiqueta de cierre sin '>'"}
			}
			end += i
			p.flushText(p.cur)
			if len(p.stack) > 0 {
				p.cur = p.stack[len(p.stack)-1]
				p.stack = p.stack[:len(p.stack)-1]
			} else {
				p.cur = p.root
			}
			p.text.Reset()
			i = end
		case next == '?':
			exp, end, ok := tagExp(d, i+1, "?>")
			if !ok {
				return &SyntaxError{"instrucción <? sin cerrar"}
			}
			p.flushText(p.cur)
			name, attrExp, present := splitTag(exp, false)
			attrs := p.attributes(attrExp)
			if name == "?xml" {
				if v, ok := (&Element{Attrs: attrs}).Attr("version"); ok && js.Number(v) == 1.1 {
					p.xml11 = true
				}
			}
			el := &Element{Name: name}
			if name != attrExp && present {
				el.Attrs = attrs
			}
			p.cur.Children = append(p.cur.Children, el)
			i = end + 1
		case strings.HasPrefix(d[i:], "<!--"):
			end := strings.Index(d[i+4:], "-->")
			if end < 0 {
				return &SyntaxError{"comentario sin cerrar"}
			}
			i = i + 4 + end + 2
		case strings.HasPrefix(d[i:], "<!["):
			end := strings.Index(d[i:], "]]>")
			if end < 0 {
				return &SyntaxError{"sección CDATA sin cerrar"}
			}
			end += i
			p.flushText(p.cur)
			start := min(i+9, end)
			p.cur.parts = append(p.cur.parts, d[start:end])
			i = end + 2
		case strings.HasPrefix(d[i:], "<!D"):
			// DOCTYPE: Parse ya lo rechazó; cualquier otra cosa con <!D es inválida.
			return &SyntaxError{"declaración <!D no admitida"}
		default:
			exp, end, ok := tagExp(d, i+1, ">")
			if !ok {
				return &SyntaxError{"etiqueta sin cerrar"}
			}
			if p.cur != p.root {
				p.flushText(p.cur)
			}
			name, attrExp, present := splitTag(exp, p.strip)
			selfClosing := false
			if attrExp != "" && attrExp[len(attrExp)-1] == '/' {
				selfClosing = true
				if strings.HasSuffix(name, "/") {
					name = name[:len(name)-1]
					attrExp = name
				} else {
					attrExp = attrExp[:len(attrExp)-1]
				}
				present = name != attrExp
			}
			el := &Element{Name: name}
			if name != attrExp && present {
				el.Attrs = p.attributes(attrExp)
			}
			p.cur.Children = append(p.cur.Children, el)
			if !selfClosing {
				// Como en fast-xml-parser, el límite no cuenta el elemento raíz.
				if len(p.stack) > maxNestedTags {
					return &SyntaxError{"demasiados elementos anidados"}
				}
				p.stack = append(p.stack, p.cur)
				p.cur = el
			}
			p.text.Reset()
			i = end
		}
	}
	return nil
}

// flushText guarda el texto acumulado en el elemento: recortado, con las
// entidades resueltas y solo si no quedó vacío.
func (p *parser) flushText(el *Element) {
	t := p.text.String()
	p.text.Reset()
	t = js.Trim(t)
	if t == "" {
		return
	}
	el.parts = append(el.parts, decodeEntities(t, p.xml11))
}

// tagExp lee el contenido de una etiqueta desde start hasta closing, sin
// cortar dentro de un valor entre comillas, y reemplaza los tabs fuera de
// las comillas por espacios. Devuelve el contenido y la posición de closing.
func tagExp(d string, start int, closing string) (string, int, bool) {
	var b strings.Builder
	seg := start
	for i := start; i < len(d); i++ {
		switch c := d[i]; c {
		case '"', '\'':
			j := strings.IndexByte(d[i+1:], c)
			if j < 0 {
				return "", 0, false
			}
			i += 1 + j
		case closing[0]:
			if len(closing) == 1 || (i+1 < len(d) && d[i+1] == closing[1]) {
				b.WriteString(d[seg:i])
				return b.String(), i, true
			}
		case '\t':
			b.WriteString(d[seg:i])
			b.WriteByte(' ')
			seg = i + 1
		}
	}
	return "", 0, false
}

// splitTag separa el nombre de la etiqueta de sus atributos (en el primer
// espacio). Con strip quita el prefijo del nombre. present dice si hay
// atributos después del nombre.
func splitTag(exp string, strip bool) (name, attrExp string, present bool) {
	name, attrExp, present = exp, exp, true
	if i := strings.IndexFunc(exp, js.IsSpace); i >= 0 {
		name = exp[:i]
		attrExp = strings.TrimLeftFunc(exp[i+1:], js.IsSpace)
	}
	if strip {
		if c := strings.IndexByte(name, ':'); c >= 0 {
			name = name[c+1:]
			present = name != exp[c+1:]
		}
	}
	return name, attrExp, present
}

// attrRE es la expresión de fast-xml-parser para los atributos.
var attrRE = regexp.MustCompile(`([^\s=]+)\s*(=\s*(?:"([^"]*)"|'([^']*)'))?`)

// attributes lee los atributos de una etiqueta: el valor recortado y con las
// entidades resueltas. Descarta los que no tienen valor. Con strip quita los
// prefijos y descarta las declaraciones xmlns.
func (p *parser) attributes(exp string) []Attr {
	var out []Attr
	index := map[string]int{}
	for _, m := range attrRE.FindAllStringSubmatchIndex(exp, -1) {
		name := p.attrName(exp[m[2]:m[3]])
		if name == "" || m[4] < 0 {
			continue
		}
		var v string
		if m[6] >= 0 {
			v = exp[m[6]:m[7]]
		} else {
			v = exp[m[8]:m[9]]
		}
		v = decodeEntities(js.Trim(v), p.xml11)
		if i, ok := index[name]; ok {
			out[i].Value = v
			continue
		}
		index[name] = len(out)
		out = append(out, Attr{Name: name, Value: v})
	}
	return out
}

// attrName aplica removeNSPrefix al nombre de un atributo: xmlns y xmlns:x
// se descartan ("") y un prefijo único se quita.
func (p *parser) attrName(name string) string {
	if !p.strip {
		return name
	}
	parts := strings.Split(name, ":")
	if parts[0] == "xmlns" {
		return ""
	}
	if len(parts) == 2 {
		return parts[1]
	}
	return name
}

// IsSyntaxError dice si err es un error de sintaxis de [Parse].
func IsSyntaxError(err error) bool {
	var se *SyntaxError
	return errors.As(err, &se)
}
