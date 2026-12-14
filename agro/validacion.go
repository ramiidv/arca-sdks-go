package agro

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
)

func validar(operacion string, pedido any) error {
	_, err := codificar(operacion, pedido)
	return err
}

func agregar(errs *[]common.ValidationErrorDetail, field, msg string, value any) {
	*errs = append(*errs, common.ValidationErrorDetail{Field: field, Message: msg, Value: value})
}

// Validar controla los datos sin llamar a ARCA. [CPE.AutorizarCPEAutomotor]
// también los controla antes de enviarlos.
func (p AutorizarCPEAutomotorParams) Validar() error { return validar("autorizarCPEAutomotor", p) }

// Validar controla los datos sin llamar a ARCA.
func (p AutorizarCPEFerroviariaParams) Validar() error { return validar("autorizarCPEFerroviaria", p) }

// Validar controla los datos sin llamar a ARCA.
func (p EditarCPEAutomotorParams) Validar() error {
	p.completar(&CPEAutomotorDetalle{})
	return validar("editarCPEAutomotor", p)
}

// Validar controla los datos sin llamar a ARCA.
func (p EditarCPEFerroviariaParams) Validar() error {
	p.completar(&CPEFerroviariaDetalle{})
	return validar("editarCPEFerroviaria", p)
}

// Validar controla los datos sin llamar a ARCA.
func (p EditarCPEConfirmadaParams) Validar() error {
	return p.validarComo("editarCPEConfirmada")
}

func (p EditarCPEConfirmadaParams) validarComo(operacion string) error {
	p.completar(IntervinientesConfirmadaCPE{})
	return validar(operacion, p)
}

// Validar controla los datos sin llamar a ARCA.
func (p ConfirmacionDefinitivaCPEAutomotorParams) Validar() error {
	return validar("confirmacionDefinitivaCPEAutomotor", p)
}

// Validar controla los datos sin llamar a ARCA.
func (p ConfirmacionDefinitivaCPEFerroviariaParams) Validar() error {
	return validar("confirmacionDefinitivaCPEFerroviaria", p)
}

// Validar controla los datos sin llamar a ARCA.
func (p AutorizarCPEAutomotorDGParams) Validar() error { return validar("autorizarCPEAutomotorDG", p) }

// Validar controla los datos sin llamar a ARCA.
func (p AutorizarCPEFerroviariaDGParams) Validar() error {
	return validar("autorizarCPEFerroviariaDG", p)
}

// Validar controla los datos sin llamar a ARCA.
func (p AutorizarCPEEmisionDestinoDGParams) Validar() error {
	return validar("autorizarCPEEmisionDestinoDG", p)
}

func (p AutorizarCPEAutomotorParams) reglas(errs *[]common.ValidationErrorDetail) {
	if p.Origen.Operador == nil && p.Origen.Productor == nil {
		agregar(errs, "origen", "origen: se debe informar operador o productor", p.Origen)
	}
}

func (p ConsultarCPEParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirCartaPorteOCTG(errs, p.CartaPorte, p.NroCTG)
}

func (p ConsultarCPEDGParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirCartaPorteOCTG(errs, p.CartaPorte, p.NroCTG)
}

func (p ConsultarCPEDuctosParams) reglas(errs *[]common.ValidationErrorDetail) {
	exigirCartaPorteOCTG(errs, p.CartaPorte, p.NroCTG)
}

func exigirCartaPorteOCTG(errs *[]common.ValidationErrorDetail, c *CartaPorteID, nroCTG string) {
	if c == nil && nroCTG == "" {
		agregar(errs, "cartaPorte", "se debe informar cartaPorte o nroCTG", nil)
	}
}

func (p InformarContingenciaParams) reglas(errs *[]common.ValidationErrorDetail) {
	controlarConcepto(errs, p.CartaPorte.TipoCPE, p.Contingencia.Concepto)
}

func (p InformarContingenciaEmisionDestinoDGParams) reglas(errs *[]common.ValidationErrorDetail) {
	controlarConcepto(errs, p.CartaPorte.TipoCPE, p.Contingencia.Concepto)
}

// controlarConcepto controla el motivo de una contingencia según el tipo de CPE
// (manual de WSCPE §4.2). Un tipo ausente o un concepto que no existe ya lo
// informa el esquema.
func controlarConcepto(errs *[]common.ValidationErrorDetail, tipo TipoCPE, concepto string) {
	todos := []string{"A", "B", "C", "D", "E", "F", "G"}
	if tipo == 0 || !slices.Contains(todos, concepto) {
		return
	}
	admitidos := todos[:6]
	switch tipo {
	case TipoCPEFerroviaria, TipoCPEFerroviariaDG:
		admitidos = todos
	case TipoCPEDuctosDG:
		admitidos = []string{"A", "C", "D", "E", "F"}
	}
	if !slices.Contains(admitidos, concepto) {
		agregar(errs, "contingencia.concepto", fmt.Sprintf("contingencia.concepto: %s no corresponde a una CPE tipo %d (admite %s)",
			concepto, tipo, strings.Join(admitidos, ", ")), concepto)
	}
}

func (p AutorizarCPEAutomotorDGParams) reglas(errs *[]common.ValidationErrorDetail) {
	controlarTitular(errs, p.Origen.EsUsuarioIndustria, p.Origen.CUITTitularPlanta)
	p.DatosCarga.reglas(errs)
}

func (p AutorizarCPEEmisionDestinoDGParams) reglas(errs *[]common.ValidationErrorDetail) {
	p.DatosCarga.reglas(errs)
}

func (p AutorizarCPEFerroviariaDGParams) reglas(errs *[]common.ValidationErrorDetail) {
	controlarTitular(errs, p.Origen.EsUsuarioIndustria, p.Origen.CUITTitularPlanta)
	c := p.DatosCarga
	DatosCargaCPEDG{
		TipoEmbalaje: c.TipoEmbalaje, CantidadUnidades: c.CantidadUnidades, KgLitroM3: c.KgLitroM3, Lote: c.Lote, FechaLote: c.FechaLote,
	}.reglas(errs)
}

func controlarTitular(errs *[]common.ValidationErrorDetail, esUsuarioIndustria bool, cuit string) {
	if cuit != "" && !esUsuarioIndustria {
		agregar(errs, "origen.cuitTitularPlanta", "origen.cuitTitularPlanta: solo corresponde con esUsuarioIndustria = true", cuit)
	}
}

// reglas controla los datos que el manual de WSCPE (§3.2) pide "solo si".
func (c DatosCargaCPEDG) reglas(errs *[]common.ValidationErrorDetail) {
	const granel = 1
	if c.TipoEmbalaje == granel {
		noVa := func(campo string, valor int) {
			if valor != 0 {
				agregar(errs, "datosCarga."+campo, "datosCarga."+campo+": no corresponde con tipoEmbalaje 1 (a granel)", valor)
			}
		}
		noVa("cantidadUnidades", c.CantidadUnidades)
		noVa("kgLitroM3", c.KgLitroM3)
	}
	if !c.FechaLote.IsZero() && c.Lote == "" {
		agregar(errs, "datosCarga.fechaLote", "datosCarga.fechaLote: solo corresponde si se informa lote", c.FechaLote)
	}
}

// ARCA acepta del 01 al 04 y rechaza del 01 al 05. Un rango invertido no lo
// rechaza: responde que no hay resultados.
func (p ConsultarCPEPorDestinoParams) reglas(errs *[]common.ValidationErrorDetail) {
	dias, err := common.DiasEntre(p.FechaPartidaDesde, p.FechaPartidaHasta)
	if err != nil {
		return // las fechas inválidas ya las informa el esquema
	}
	if dias < 0 || dias > 3 {
		agregar(errs, "fechaPartidaHasta",
			"fechaPartidaHasta: debe estar entre fechaPartidaDesde y 3 días después (error 2152)", p.FechaPartidaHasta)
	}
}
