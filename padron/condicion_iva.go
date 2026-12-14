package padron

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Fuentes:
//   - Manual de la constancia v4.1: impuesto 20 = monotributo, impuesto 30 = IVA,
//     estadoImpuesto "AC" = activo. Categorías de monotributo (anexo 5.3): 61, 99
//     y 100 son "B MONOTRIBUTO SOCIAL..."; 101 a 104 son "SOCIOS PROY. SERVICIOS /
//     PRODUCTIVO" (efectores sociales, Ley 25.865: también monotributo social); 98
//     es "B ASOCIADO COOPERATIVA" (monotributo común).
//   - Manual de A4 v1.3 §5.3: estados de un impuesto. La constancia informa un
//     código; solo "AC" figura en los manuales, y los demás que se reconocen son
//     las iniciales. "NO APORTANTE" no equivale a "IVA no alcanzado".
//   - Los impuestos 32, 33 y 34 no figuran en los manuales.

const (
	estadoActivo          = "ACTIVO"
	estadoActivoEnTramite = "ACTIVO EN TRAMITE"
	estadoExento          = "EXENTO"
	estadoExentoEnTramite = "EXENTO EN TRAMITE"
)

var abreviaturas = map[string]string{
	"AC": estadoActivo,
	"EX": estadoExento,
	"BP": "BAJA PROVISORIA",
	"BD": "BAJA DEFINITIVA",
	"NA": "NO APORTANTE",
}

var (
	categoriasMonotributoSocial = []int{61, 99, 100, 101, 102, 103, 104}

	reMonotributoSocial = regexp.MustCompile(`(?i)MONOTRIBUTO SOCIAL`)
	rePromovido         = regexp.MustCompile(`(?i)PROMOVID`)
	reIVAExento         = regexp.MustCompile(`(?i)IVA\s+EXENTO`)
	reIVANoAlcanzado    = regexp.MustCompile(`(?i)IVA.*NO\s+ALCANZADO`)
)

// normalizarEstado devuelve el estado de un impuesto en mayúsculas, sin tildes
// ni abreviaturas, o "" si no vino.
func normalizarEstado(estado string) string {
	sinTildes := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToUpper(estado)))
	e := strings.Join(strings.Fields(sinTildes), " ")
	if largo, ok := abreviaturas[e]; ok {
		return largo
	}
	return e
}

// estaActivo dice si un impuesto está vigente. Sin estado cuenta como activo:
// las constancias anteriores a la v3.6 no lo informan.
func estaActivo(estado string) bool {
	return estado == "" || estado == estadoActivo || estado == estadoActivoEnTramite
}

// Contribuyente es una [*Constancia] o una [*PersonaA4], para [CondicionIVA].
type Contribuyente interface {
	situacion() situacion
}

// situacion son los datos que definen la condición frente al IVA.
type situacion struct {
	estadoClave     string
	impuestos       []impuesto
	categoria       *categoria // la de monotributo
	errorConstancia string     // vacío si ARCA emitió la constancia
	errores         []errorRegimen
}

type impuesto struct {
	id                  ImpuestoID
	descripcion, estado string
}

type categoria struct {
	id          int
	descripcion string
}

type errorRegimen struct{ regimen, detalle string }

func (e errorRegimen) String() string { return e.regimen + ": " + e.detalle }

func (c *Constancia) situacion() situacion {
	s := situacion{estadoClave: c.EstadoClave}
	for _, i := range c.Impuestos() {
		s.impuestos = append(s.impuestos, impuesto{i.IDImpuesto, i.DescripcionImpuesto, normalizarEstado(i.EstadoImpuesto)})
	}
	if m := c.Monotributo; m != nil && m.Categoria != nil {
		s.categoria = &categoria{m.Categoria.IDCategoria, m.Categoria.DescripcionCategoria}
	}
	if e := c.ErrorConstancia; e != nil {
		s.errorConstancia = detalle(e.Errores, "")
	}
	if e := c.ErrorRegimenGeneral; e != nil {
		s.errores = append(s.errores, errorRegimen{"régimen general", detalle(e.Errores, e.Mensaje)})
	}
	if e := c.ErrorMonotributo; e != nil {
		s.errores = append(s.errores, errorRegimen{"monotributo", detalle(e.Errores, e.Mensaje)})
	}
	return s
}

func (p *PersonaA4) situacion() situacion {
	s := situacion{estadoClave: p.EstadoClave}
	for _, i := range p.Impuestos {
		s.impuestos = append(s.impuestos, impuesto{i.IDImpuesto, i.DescripcionImpuesto, normalizarEstado(i.Estado)})
	}
	for _, c := range p.Categorias {
		if c.IDImpuesto == ImpuestoMonotributo && estaActivo(normalizarEstado(c.Estado)) {
			s.categoria = &categoria{c.IDCategoria, c.DescripcionCategoria}
			break
		}
	}
	return s
}

// detalle es el texto de un error de la constancia: nunca vacío.
func detalle(errores []string, mensaje string) string {
	var textos []string
	for _, e := range errores {
		if e = strings.TrimSpace(e); e != "" {
			textos = append(textos, e)
		}
	}
	if len(textos) > 0 {
		return strings.Join(textos, "; ")
	}
	if mensaje = strings.TrimSpace(mensaje); mensaje != "" {
		return mensaje
	}
	return "sin detalle"
}

// ErrSinCondicionIVA indica que el padrón no alcanza para saber la condición
// frente al IVA.
var ErrSinCondicionIVA = errors.New("no se puede determinar la condición frente al IVA")

// CondicionIVA dice la condición frente al IVA de un contribuyente, para
// facturarle, según su constancia de inscripción o sus datos de A4. No consulta
// a ARCA.
//
//   - Monotributo activo: monotributista, social o independiente promovido,
//     según la categoría. Tiene prioridad sobre el IVA.
//   - IVA activo: responsable inscripto.
//   - IVA exento o no alcanzado: esa condición.
//
// motivo explica de dónde sale. También advierte si la CUIT no está activa o si
// ARCA informó errores en la constancia, aunque se haya podido determinar la
// condición: conviene revisarlo antes de facturar.
//
// Si no alcanza con los datos del padrón, el error es [ErrSinCondicionIVA], con
// el motivo en su texto. No supone que es consumidor final: también puede ser un
// sujeto no categorizado.
func CondicionIVA(c Contribuyente) (condicion common.CondicionIva, motivo string, err error) {
	condicion, motivo = c.situacion().condicionIVA()
	if condicion == 0 {
		return 0, "", fmt.Errorf("%w: %s", ErrSinCondicionIVA, motivo)
	}
	return condicion, motivo, nil
}

// condicionIVA devuelve la condición, o 0 si no se puede determinar, y el
// motivo.
func (s situacion) condicionIVA() (common.CondicionIva, string) {
	var avisoClave, notaConstancia, notaErrores string
	if s.estadoClave != "" && !strings.EqualFold(s.estadoClave, EstadoClaveActivo) {
		avisoClave = " Atención: la CUIT tiene estado " + s.estadoClave + "."
	}
	if s.errorConstancia != "" {
		notaConstancia = " Atención: ARCA informó un error en la constancia (" + s.errorConstancia + ")."
	}
	detalles := make([]string, len(s.errores))
	regimenes := make([]string, len(s.errores))
	for i, e := range s.errores {
		detalles[i], regimenes[i] = e.String(), e.regimen
	}
	errores := strings.Join(detalles, " | ")
	if errores != "" {
		notaErrores = " ARCA informó errores en la constancia (" + errores + ")."
	}
	advertencia := avisoClave + notaConstancia + notaErrores

	if s.esMonotributista() {
		cond, texto := s.monotributo()
		return cond, texto + "." + advertencia
	}
	activo := func(id ImpuestoID, re *regexp.Regexp) bool {
		return slices.ContainsFunc(s.impuestos, func(i impuesto) bool {
			return estaActivo(i.estado) && (i.id == id || re != nil && re.MatchString(i.descripcion))
		})
	}
	if activo(ImpuestoIVA, nil) {
		return common.CondicionIvaResponsableInscripto, "Inscripto en IVA (impuesto 30)." + advertencia
	}
	for _, i := range s.impuestos {
		if i.id == ImpuestoIVA && (i.estado == estadoExento || i.estado == estadoExentoEnTramite) {
			return common.CondicionIvaExento, "IVA (impuesto 30) en estado " + i.estado + "." + advertencia
		}
	}
	if activo(ImpuestoIVAExento, reIVAExento) {
		return common.CondicionIvaExento, "IVA exento (impuesto 32)." + advertencia
	}
	if activo(ImpuestoIVANoAlcanzado, reIVANoAlcanzado) {
		return common.CondicionIvaIVANoAlcanzado, "IVA no alcanzado (impuesto 34)." + advertencia
	}

	switch {
	case activo(ImpuestoIVANoInscripto, nil):
		return 0, "Figura como IVA responsable no inscripto (impuesto 33): la categoría fue eliminada (Ley 25.865) y no " +
			"tiene condición frente al IVA equivalente para facturar; verificá la situación del contribuyente." + advertencia
	case s.errorConstancia != "":
		return 0, "ARCA no emitió la constancia: " + s.errorConstancia + "." + avisoClave + notaErrores
	case errores != "":
		return 0, "ARCA no informó datos de " + strings.Join(regimenes, " ni de ") + " (" + errores + ")." + avisoClave
	}
	return 0, "No figura inscripto en IVA ni en monotributo: el padrón no alcanza para determinar la condición " +
		"(puede ser consumidor final o sujeto no categorizado según la operación)." + advertencia
}

// esMonotributista: si figura el impuesto 20 manda su estado, aunque haya una
// categoría.
func (s situacion) esMonotributista() bool {
	if i := slices.IndexFunc(s.impuestos, func(i impuesto) bool { return i.id == ImpuestoMonotributo }); i >= 0 {
		return estaActivo(s.impuestos[i].estado)
	}
	return s.categoria != nil
}

func (s situacion) monotributo() (common.CondicionIva, string) {
	const comun = "Inscripto en monotributo (impuesto 20)"
	c := s.categoria
	if c == nil {
		return common.CondicionIvaMonotributista, comun
	}
	desc := fmt.Sprintf(" (categoría %d - %s)", c.id, strings.TrimSpace(c.descripcion))
	switch {
	case slices.Contains(categoriasMonotributoSocial, c.id) || reMonotributoSocial.MatchString(c.descripcion):
		return common.CondicionIvaMonotributoSocial, "Monotributo social" + desc
	case rePromovido.MatchString(c.descripcion):
		return common.CondicionIvaMonotributoIndependientePromovido, "Monotributo trabajador independiente promovido" + desc
	}
	return common.CondicionIvaMonotributista, comun + desc
}
