package padron

import (
	"errors"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

const limitada = "La CUIT del contribuyente fue limitada en los términos de la RG AFIP 3832/16."

// constancia arma una con impuestos del régimen general, en estado activo salvo
// que tengan otro.
func constancia(impuestos ...Impuesto) *Constancia {
	for i := range impuestos {
		if impuestos[i].EstadoImpuesto == "" {
			impuestos[i].EstadoImpuesto = "AC"
		}
	}
	return &Constancia{IDPersona: "20111111112", EstadoClave: "ACTIVO", RegimenGeneral: &RegimenGeneral{Impuestos: impuestos}}
}

func imp(id ImpuestoID, estado string) Impuesto {
	return Impuesto{IDImpuesto: id, EstadoImpuesto: estado}
}

func (c *Constancia) con(f func(*Constancia)) *Constancia { f(c); return c }

func monotributo(id int, desc string, impuestos ...Impuesto) *Constancia {
	return &Constancia{EstadoClave: "ACTIVO", Monotributo: &Monotributo{
		Impuestos: impuestos, Categoria: &Categoria{IDCategoria: id, DescripcionCategoria: desc},
	}}
}

func TestCondicionIVA(t *testing.T) {
	const (
		ri     = common.CondicionIvaResponsableInscripto
		mono   = common.CondicionIvaMonotributista
		social = common.CondicionIvaMonotributoSocial
		exento = common.CondicionIvaExento
	)
	conError := func(msgs ...string) func(*Constancia) {
		return func(c *Constancia) { c.ErrorConstancia = &ErrorConstancia{Errores: msgs} }
	}
	activo20 := imp(ImpuestoMonotributo, "AC")
	a4 := func(estado string) *PersonaA4 {
		return &PersonaA4{Impuestos: []ImpuestoA4{{IDImpuesto: ImpuestoIVA, Estado: estado}}}
	}
	const noFigura = "No figura inscripto en IVA ni en monotributo: el padrón no alcanza para determinar la condición " +
		"(puede ser consumidor final o sujeto no categorizado según la operación)."

	for nombre, c := range map[string]struct {
		de     Contribuyente
		want   common.CondicionIva // 0: no se puede determinar
		motivo string
	}{
		"IVA":                       {constancia(imp(10, ""), imp(30, "")), ri, "Inscripto en IVA (impuesto 30)."},
		"IVA en trámite":            {constancia(imp(30, "ACTIVO EN TRAMITE")), ri, "Inscripto en IVA (impuesto 30)."},
		"IVA sin estado":            {&Constancia{RegimenGeneral: &RegimenGeneral{Impuestos: []Impuesto{{IDImpuesto: 30}}}}, ri, "Inscripto en IVA (impuesto 30)."},
		"IVA de baja":               {constancia(imp(30, "BD")), 0, noFigura},
		"IVA no aportante":          {constancia(imp(30, "NA")), 0, noFigura},
		"IVA no aportante, entero":  {constancia(imp(30, "NO APORTANTE")), 0, noFigura},
		"IVA EX":                    {constancia(imp(30, "EX")), exento, "IVA (impuesto 30) en estado EXENTO."},
		"IVA exento en trámite":     {constancia(imp(30, "Exento  en trámite ")), exento, "IVA (impuesto 30) en estado EXENTO EN TRAMITE."},
		"IVA exento, descompuesto":  {constancia(imp(30, "Exento en trámite")), exento, "IVA (impuesto 30) en estado EXENTO EN TRAMITE."},
		"impuesto 32":               {constancia(imp(32, "")), exento, "IVA exento (impuesto 32)."},
		"exento por descripción":    {constancia(Impuesto{IDImpuesto: 5, DescripcionImpuesto: "Iva  exento"}), exento, "IVA exento (impuesto 32)."},
		"impuesto 32 de baja":       {constancia(imp(32, "BD")), 0, noFigura},
		"impuesto 34":               {constancia(imp(34, "")), common.CondicionIvaIVANoAlcanzado, "IVA no alcanzado (impuesto 34)."},
		"no alcanzado, descripción": {constancia(Impuesto{IDImpuesto: 5, DescripcionImpuesto: "IVA - no alcanzado"}), common.CondicionIvaIVANoAlcanzado, "IVA no alcanzado (impuesto 34)."},
		"impuesto 33": {constancia(imp(33, "")), 0, "Figura como IVA responsable no inscripto (impuesto 33): la categoría fue eliminada " +
			"(Ley 25.865) y no tiene condición frente al IVA equivalente para facturar; verificá la situación del contribuyente."},
		"impuesto 33 de baja": {constancia(imp(33, "BD")), 0, noFigura},
		"solo ganancias":      {constancia(imp(11, "")), 0, noFigura},
		"CUIT inactiva": {constancia(imp(30, "")).con(func(c *Constancia) { c.EstadoClave = "INACTIVO" }), ri,
			"Inscripto en IVA (impuesto 30). Atención: la CUIT tiene estado INACTIVO."},

		"monotributo":             {monotributo(36, " B LOCACIONES DE SERVICIO ", activo20), mono, "Inscripto en monotributo (impuesto 20) (categoría 36 - B LOCACIONES DE SERVICIO)."},
		"monotributo, solo el 20": {constancia(activo20), mono, "Inscripto en monotributo (impuesto 20)."},
		"monotributo e IVA":       {constancia(imp(30, ""), activo20), mono, "Inscripto en monotributo (impuesto 20)."},
		"categoría sin impuesto":  {monotributo(36, "B"), mono, "Inscripto en monotributo (impuesto 20) (categoría 36 - B)."},
		"monotributo de baja":     {monotributo(36, "B", imp(20, "BD")), 0, noFigura},
		"social 61":               {monotributo(61, "B MONOTRIBUTO SOCIAL AGROP.", activo20), social, "Monotributo social (categoría 61 - B MONOTRIBUTO SOCIAL AGROP.)."},
		"social 104":              {monotributo(104, "E 3 SOCIOS PROY. PRODUCTIVO", activo20), social, "Monotributo social (categoría 104 - E 3 SOCIOS PROY. PRODUCTIVO)."},
		"social por descripción":  {monotributo(7, "Monotributo social", activo20), social, "Monotributo social (categoría 7 - Monotributo social)."},
		"cooperativa":             {monotributo(98, "B ASOCIADO COOPERATIVA", activo20), mono, "Inscripto en monotributo (impuesto 20) (categoría 98 - B ASOCIADO COOPERATIVA)."},
		"independiente promovido": {monotributo(500, "Trabajador independiente promovido"), common.CondicionIvaMonotributoIndependientePromovido,
			"Monotributo trabajador independiente promovido (categoría 500 - Trabajador independiente promovido)."},

		"IVA con error de constancia": {constancia(imp(30, "")).con(conError(limitada)), ri,
			"Inscripto en IVA (impuesto 30). Atención: ARCA informó un error en la constancia (" + limitada + ")."},
		"sin constancia":                {constancia().con(conError(limitada, " ", "otro")), 0, "ARCA no emitió la constancia: " + limitada + "; otro."},
		"sin constancia ni detalle":     {constancia().con(conError("  ")), 0, "ARCA no emitió la constancia: sin detalle."},
		"sin constancia, con ganancias": {constancia(imp(11, "")).con(conError("x")), 0, "ARCA no emitió la constancia: x."},
		"sin constancia ni régimen": {constancia().con(func(c *Constancia) {
			conError("x")(c)
			c.EstadoClave = "INACTIVO"
			c.ErrorRegimenGeneral = &ErrorRegimen{Mensaje: "No cumple"}
		}), 0, "ARCA no emitió la constancia: x. Atención: la CUIT tiene estado INACTIVO. ARCA informó errores en la constancia (régimen general: No cumple)."},
		"sin los regímenes": {constancia().con(func(c *Constancia) {
			c.ErrorRegimenGeneral = &ErrorRegimen{Errores: []string{"a", "b"}, Mensaje: "m"}
			c.ErrorMonotributo = &ErrorRegimen{}
		}), 0, "ARCA no informó datos de régimen general ni de monotributo (régimen general: a; b | monotributo: sin detalle)."},

		"A4, IVA":          {a4("ACTIVO"), ri, "Inscripto en IVA (impuesto 30)."},
		"A4, exento":       {a4("EXENTO"), exento, "IVA (impuesto 30) en estado EXENTO."},
		"A4, baja":         {a4("BAJA DEFINITIVA"), 0, noFigura},
		"A4, no aportante": {a4("NO APORTANTE"), 0, noFigura},
		"A4, monotributo": {&PersonaA4{
			Impuestos: []ImpuestoA4{{IDImpuesto: 20, Estado: "ACTIVO"}},
			Categorias: []CategoriaA4{
				{IDCategoria: 1, IDImpuesto: ImpuestoAutonomos, Estado: "ACTIVO"},
				{IDCategoria: 99, IDImpuesto: 20, Estado: "BAJA DEFINITIVA"},
				{IDCategoria: 36, DescripcionCategoria: "B", IDImpuesto: 20, Estado: "ACTIVO"},
				{IDCategoria: 37, DescripcionCategoria: "C", IDImpuesto: 20, Estado: "ACTIVO"},
			},
		}, mono, "Inscripto en monotributo (impuesto 20) (categoría 36 - B)."},
	} {
		t.Run(nombre, func(t *testing.T) {
			got, motivo, err := CondicionIVA(c.de)
			if c.want == 0 {
				if !errors.Is(err, ErrSinCondicionIVA) || !strings.HasSuffix(err.Error(), ": "+c.motivo) || got != 0 || motivo != "" {
					t.Errorf("CondicionIVA = %d, %q, %v", got, motivo, err)
				}
				return
			}
			if err != nil || got != c.want || motivo != c.motivo {
				t.Errorf("CondicionIVA = %d, %q, %v; se esperaba %d, %q", got, motivo, err, c.want, c.motivo)
			}
		})
	}
}
