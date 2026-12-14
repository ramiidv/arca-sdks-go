package agro

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Validar controla los datos sin llamar a ARCA.
func (p LiquidacionAutorizarParams) Validar() error { return validar("liquidacionAutorizar", p) }

// Validar controla los datos sin llamar a ARCA.
func (p AjusteUnificadoParams) Validar() error { return validar("liquidacionAjustarUnificado", p) }

// Validar controla los datos sin llamar a ARCA.
func (p AjusteContratoParams) Validar() error { return validar("liquidacionAjustarContrato", p) }

// Validar controla los datos sin llamar a ARCA.
func (p AutorizarAnticipoParams) Validar() error { return validar("lpgAutorizarAnticipo", p) }

// Validar controla los datos sin llamar a ARCA.
func (p LSGAutorizarParams) Validar() error { return validar("lsgAutorizar", p) }

// Validar controla los datos sin llamar a ARCA.
func (p LSGAjustarXCOEParams) Validar() error { return validar("lsgAjustarXCoe", p) }

// Validar controla los datos sin llamar a ARCA.
func (p LSGAjustarXContratoParams) Validar() error { return validar("lsgAjustarXContrato", p) }

// Validar controla los datos sin llamar a ARCA.
func (p CGAutorizarParams) Validar() error { return validar("cgAutorizar", p) }

// Validar controla los datos sin llamar a ARCA.
func (p CGInformarCalidadParams) Validar() error { return validar("cgInformarCalidad", p) }

func exigirAjuste(errs *[]common.ValidationErrorDetail, credito, debito bool) {
	if !credito && !debito {
		agregar(errs, "ajusteCredito", "se debe informar ajusteCredito y/o ajusteDebito", nil)
	}
}

func (p AjusteUnificadoParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirAjuste(errs, p.AjusteCredito != nil, p.AjusteDebito != nil)
}

func (p AjusteContratoParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirAjuste(errs, p.AjusteCredito != nil, p.AjusteDebito != nil)
}

func (p LSGAjustarXCOEParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirAjuste(errs, p.AjusteCredito != nil, p.AjusteDebito != nil)
}

func (p LSGAjustarXContratoParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirAjuste(errs, p.AjusteCredito != nil, p.AjusteDebito != nil)
}

// reglas controla que vaya solo el bloque del tipo de certificado (manual de
// WSLPG §2.4.36.1).
func (p CGAutorizarParams) reglas(errs *[]common.ValidationErrorDetail) {
	var propios []string
	switch p.Cabecera.TipoCertificado {
	case CertificadoPrimaria:
		propios = []string{"primaria"}
	case CertificadoRetiro, CertificadoTransferencia:
		propios = []string{"retiroTransferencia"}
	case CertificadoPreexistente:
		propios = []string{"preexistente", "preexistenteFusion"}
	default:
		return // un tipo inválido ya lo informa el esquema
	}
	var informados []string
	for _, b := range []struct {
		campo string
		va    bool
		valor any
	}{
		{"primaria", p.Primaria != nil, p.Primaria},
		{"retiroTransferencia", p.RetiroTransferencia != nil, p.RetiroTransferencia},
		{"preexistente", p.Preexistente != nil, p.Preexistente},
		{"preexistenteFusion", p.PreexistenteFusion != nil, p.PreexistenteFusion},
	} {
		switch {
		case !b.va:
		case slices.Contains(propios, b.campo):
			informados = append(informados, b.campo)
		default:
			agregar(errs, b.campo, fmt.Sprintf("%s: no corresponde a un certificado tipo %s", b.campo, p.Cabecera.TipoCertificado), b.valor)
		}
	}
	nombres := strings.Join(propios, " o ")
	if len(informados) == 0 {
		agregar(errs, propios[0], fmt.Sprintf("se debe informar %s (certificado tipo %s)", nombres, p.Cabecera.TipoCertificado), nil)
	}
	if len(informados) > 1 {
		agregar(errs, informados[1], "se debe informar solo uno de "+nombres, nil)
	}
}

// reglas controla los datos que el manual de WSLPG (§2.4.44.3) pide "solo si".
func (p CGInformarCalidadParams) reglas(errs *[]common.ValidationErrorDetail) {
	c := p.Calidad
	if c.CodGrado == "" && c.ValorFactor == 0 {
		agregar(errs, "calidad.codGrado", "calidad: se debe informar codGrado y/o valorFactor (error 3018)", nil)
	}
	if c.ValorGrado != 0 && c.CodGrado == "" {
		agregar(errs, "calidad.valorGrado", "calidad.valorGrado: requiere codGrado (error 3017)", nil)
	}
	switch c.CodGrado {
	case GradoG1, GradoG2, GradoG3:
		if c.ValorGrado != 0 {
			agregar(errs, "calidad.valorGrado", fmt.Sprintf("calidad.valorGrado: no se informa con el grado %s (error 3014)", c.CodGrado), nil)
		}
	case GradoFG, GradoF1, GradoF2, GradoF3:
		if c.ValorGrado == 0 {
			agregar(errs, "calidad.valorGrado", fmt.Sprintf("calidad.valorGrado: obligatorio con el grado %s (error 3015)", c.CodGrado), nil)
		}
	}
}

// reglas controla los datos que el manual de WSLPG (§2.4.2.3) pide "solo si".
func (p LiquidacionAutorizarParams) reglas(errs *[]common.ValidationErrorDetail) {
	l := p.Liquidacion
	agregar := func(campo, msg string) { agregar(errs, "liquidacion."+campo, msg, nil) }
	if l.LiquidaCorredor == No {
		// El tipo de operación es un texto: "1" y "01" son compraventa.
		if strings.TrimLeft(strings.TrimSpace(l.CodTipoOperacion), "0") == "1" && l.EsLiquidacionPropia == "" {
			agregar("esLiquidacionPropia", "liquidacion.esLiquidacionPropia: obligatorio si liquida el comprador una compraventa (error 1609)")
		}
		if l.EsLiquidacionPropia == No && l.ActuaCorredor == "" {
			agregar("actuaCorredor", "liquidacion.actuaCorredor: obligatorio si no es liquidación propia (error 1617)")
		}
	}
	if l.CodGradoEnt == "" && l.FactorEnt == 0 {
		agregar("codGradoEnt", "liquidacion: se debe informar codGradoEnt y/o factorEnt (error 1631)")
	}
	if l.ValGradoEnt != 0 && l.CodGradoEnt == "" {
		agregar("valGradoEnt", "liquidacion.valGradoEnt: requiere codGradoEnt (error 1634)")
	}
	const (
		localidad = "codLocalidadProcedenciaSinCertificado"
		provincia = "codProvProcedenciaSinCertificado"
	)
	conLocalidad, conProvincia := l.CodLocalidadProcedenciaSinCertificado != 0, l.CodProvProcedenciaSinCertificado != nil
	if len(l.Certificados) > 0 {
		if l.PesoNetoSinCertificado != 0 {
			agregar("pesoNetoSinCertificado", "liquidacion.pesoNetoSinCertificado: no se informa con certificados (error 1644)")
		}
		if conLocalidad {
			agregar(localidad, "liquidacion."+localidad+": no se informa con certificados (error 1646)")
		}
		if conProvincia {
			agregar(provincia, "liquidacion."+provincia+": no se informa con certificados (error 1646)")
		}
	} else if l.PesoNetoSinCertificado != 0 && !conLocalidad && !conProvincia {
		agregar(localidad, "liquidacion: sin certificados, pesoNetoSinCertificado va con "+localidad+" y "+provincia+" (error 1646)")
	}
}
