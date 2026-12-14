package sire

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// fechaRetencionMinima es la primera que admite SIRE (manual, 3.2.2).
const fechaRetencionMinima = "2019-12-01"

var (
	numeroPVRE = regexp.MustCompile(`^\d{5}-\d{8}$`)
	// alfanumericoRE: el manual dice "caracteres alfanuméricos". Se admiten
	// también los separadores habituales.
	alfanumericoRE  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9./-]*$`)
	coePrimariaRE   = regexp.MustCompile(`^330[12]\d{8}$`)
	coeSecundariaRE = regexp.MustCompile(`^(330[12]\d{8}|331\d{9})$`)
	caeRE           = regexp.MustCompile(`^\d{14}$`)
)

// problemas junta los errores de las reglas del manual que dependen de más de un
// campo. Un campo que el schema ya rechazó no se informa de nuevo.
type problemas struct {
	errs       *[]common.ValidationErrorDetail
	informados []string
}

func newProblemas(errs *[]common.ValidationErrorDetail) *problemas {
	p := &problemas{errs: errs}
	for _, e := range *errs {
		p.informados = append(p.informados, e.Field)
	}
	return p
}

func (p *problemas) add(campo string, valor any, format string, args ...any) {
	if !slices.Contains(p.informados, campo) {
		*p.errs = append(*p.errs, common.ValidationErrorDetail{Field: campo, Message: campo + ": " + fmt.Sprintf(format, args...), Value: valor})
	}
}

func (p *problemas) exigir(campo string, valor any, cuando string) {
	if reflect.ValueOf(valor).IsZero() {
		p.add(campo, nil, "es obligatorio %s", cuando)
	}
}

func (p *problemas) prohibir(campo string, valor any, cuando string) {
	if !reflect.ValueOf(valor).IsZero() {
		p.add(campo, valor, "no corresponde %s", cuando)
	}
}

// formato controla un texto, si se informó.
func (p *problemas) formato(campo, valor string, re *regexp.Regexp, format string, args ...any) {
	if valor != "" && !re.MatchString(valor) {
		p.add(campo, valor, format, args...)
	}
}

// tipo devuelve las reglas de un tipo de comprobante; ok es false si no existe.
func (p *problemas) tipo(t TipoComprobante) (r reglasTipo, ok bool) {
	if r, ok = tablaTipos[t]; !ok {
		p.add("tipoComprobante", t, "debe existir en la tabla TIPO_COMPROBANTE")
	}
	return r, ok
}

// numero controla el formato de un número de comprobante, si se informó.
func (p *problemas) numero(numero string, r reglasTipo, cuando string) {
	const campo = "numeroComprobante"
	switch {
	case r.largo == 0:
		p.formato(campo, numero, numeroPVRE, "formato esperado: 99999-99999999")
	case len(numero) > r.largo:
		p.add(campo, numero, "admite hasta %d caracteres %s", r.largo, cuando)
	default:
		p.formato(campo, numero, alfanumericoRE, "admite solo letras, dígitos y los separadores - / . %s", cuando)
	}
}

func paraTipo(t TipoComprobante) string { return fmt.Sprintf("para el tipoComprobante %d", t) }

// pedido valida el certificado y devuelve los elementos del pedido. El error es
// un *common.ValidationError con todos los problemas.
func (c Certificado) pedido() ([]*xmlutil.Element, error) {
	return schema.Encode(certificadoReq{newEncabezado(c.CodigoTrazabilidad), c}, "certificado", func(errs *[]common.ValidationErrorDetail) {
		c.reglas(newProblemas(errs))
	})
}

// reglas controla las del manual que combinan campos. Las fechas se comparan
// como fechas de Argentina: la hora no cuenta.
func (c Certificado) reglas(p *problemas) {
	if cond := CondicionesDeRegimen(c.Regimen); cond != nil {
		p.exigir("condicion", c.Condicion, fmt.Sprintf("para el régimen %d", c.Regimen))
		if c.Condicion != 0 && !slices.Contains(cond, c.Condicion) {
			p.add("condicion", c.Condicion, "el régimen %d admite las condiciones %s (tabla REGIMEN_CONDICION)",
				c.Regimen, strings.Trim(strings.ReplaceAll(fmt.Sprint(cond), " ", ", "), "[]"))
		}
	}
	if c.ImposibilidadRetencion {
		p.exigir("motivoNoRetencion", c.MotivoNoRetencion, "cuando imposibilidadRetencion es true")
	}
	if c.PorcentajeExclusion != 0 && c.PorcentajeExclusion != 50 && c.PorcentajeExclusion != 100 {
		p.add("porcentajeExclusion", c.PorcentajeExclusion, "debe ser 50 o 100")
	}
	if c.RegimenExclusion {
		const cuando = "cuando regimenExclusion es true"
		p.exigir("porcentajeExclusion", c.PorcentajeExclusion, cuando)
		p.exigir("fechaPublicacion", c.FechaPublicacion, cuando)
	}
	retencion := common.FechaDe(c.FechaRetencion)
	if retencion.ISO() < fechaRetencionMinima {
		p.add("fechaRetencion", c.FechaRetencion, "debe ser a partir del %s", fechaRetencionMinima)
	}

	r, ok := p.tipo(c.TipoComprobante)
	if !ok {
		return
	}
	cuando := paraTipo(c.TipoComprobante)
	c.reglasIdentificacion(p, r, cuando)

	if c.ImporteComprobante < 0 && !r.negativo {
		p.add("importeComprobante", c.ImporteComprobante,
			"no puede ser negativo %s (solo los tipos con valor negativo o de ajustes negativos)", cuando)
	}
	if !c.FechaRetencion.IsZero() {
		switch {
		case r.mismaFecha && c.FechaComprobante != retencion:
			p.add("fechaComprobante", c.FechaComprobante, "debe ser igual a fechaRetencion (%s) %s", retencion.ISO(), cuando)
		case c.FechaComprobante.After(retencion):
			p.add("fechaComprobante", c.FechaComprobante, "debe ser menor o igual a fechaRetencion (%s)", retencion.ISO())
		}
	}
	if c.TipoComprobante == NotaCredito {
		p.exigir("motivoEmisionNotaCredito", c.MotivoEmisionNotaCredito, "para una nota de crédito (tipo 3)")
	} else {
		p.prohibir("motivoEmisionNotaCredito", c.MotivoEmisionNotaCredito, cuando)
	}

	controlar := p.prohibir
	if r.original {
		controlar = p.exigir
	} else if c.TipoComprobante == LiquidacionPrimariaGranos {
		// Solo los lleva si es de ajuste, y van los tres.
		if c.NumeroCertificadoOriginal == "" && c.FechaRetencionCertificadoOriginal.IsZero() && c.ImporteCertificadoOriginal == nil {
			return
		}
		controlar, cuando = p.exigir, cuando+" de ajuste"
	}
	controlar("numeroCertificadoOriginal", c.NumeroCertificadoOriginal, cuando)
	controlar("fechaRetencionCertificadoOriginal", c.FechaRetencionCertificadoOriginal, cuando)
	controlar("importeCertificadoOriginal", c.ImporteCertificadoOriginal, cuando)
}

// reglasIdentificacion controla los datos que identifican al comprobante: el
// número o el COE, y el CAE.
func (c Certificado) reglasIdentificacion(p *problemas, r reglasTipo, cuando string) {
	if r.coe {
		p.prohibir("numeroComprobante", c.NumeroComprobante, cuando)
		p.exigir("coe", c.COE, cuando)
		re, prefijos := coePrimariaRE, "3301 o 3302"
		if c.TipoComprobante == LiquidacionSecundariaGranos {
			re, prefijos = coeSecundariaRE, "3301, 3302 o 331"
		}
		p.formato("coe", c.COE, re, "formato esperado %s: 12 dígitos que empiezan con %s", cuando, prefijos)
	} else {
		p.exigir("numeroComprobante", c.NumeroComprobante, cuando)
		p.numero(c.NumeroComprobante, r, cuando)
		p.prohibir("coe", c.COE, cuando)
	}

	if c.TipoComprobante == LiquidacionPrimariaGranosAjusteNegativo {
		p.exigir("coeOriginal", c.COEOriginal, cuando)
	}
	if c.TipoComprobante == LiquidacionPrimariaGranos || c.TipoComprobante == LiquidacionPrimariaGranosAjusteNegativo {
		p.formato("coeOriginal", c.COEOriginal, coePrimariaRE, "formato esperado: 12 dígitos que empiezan con 3301 o 3302")
	} else {
		p.prohibir("coeOriginal", c.COEOriginal, cuando)
	}

	if r.cae {
		p.exigir("cae", c.CAE, cuando)
		p.formato("cae", c.CAE, caeRE, "debe tener 14 dígitos")
	} else {
		p.prohibir("cae", c.CAE, cuando)
	}
}

func (a Anulacion) pedido() ([]*xmlutil.Element, error) {
	return schema.Encode(anulacionReq{newEncabezado(a.CodigoTrazabilidad), a}, "certificadoAnulacion", nil)
}

// pedido controla el número con el mismo formato que al emitir: uno mal escrito
// daría "no consta" aunque el certificado exista.
func (c ConsultaComprobante) pedido() ([]*xmlutil.Element, error) {
	return schema.Encode(c, "consultarCertificadoPorComprobante", func(errs *[]common.ValidationErrorDetail) {
		p := newProblemas(errs)
		if r, ok := p.tipo(c.TipoComprobante); ok && !r.coe {
			p.numero(c.NumeroComprobante, r, paraTipo(c.TipoComprobante))
		}
	})
}
