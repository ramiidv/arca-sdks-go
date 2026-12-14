package cdc

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/schema"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Tipos de comprobante de cada regla del manual de WSCDC.
var (
	// tiposA son los comprobantes A y los "A con leyenda operación sujeta a
	// retención" (antes M): el receptor es obligatorio, con CUIT (validaciones
	// 113 y 114).
	tiposA = []int{1, 2, 3, 4, 5, 34, 39, 51, 52, 53, 54, 60, 63}
	// tiposFCE son los MiPyME (validación 113).
	tiposFCE = []int{201, 202, 203, 206, 207, 208, 211, 212, 213}
	// tiposT son los de turismo, con sus documentos (validación 118).
	tiposT = []int{195, 196, 197}
	docsT  = []common.DocTipo{common.DocTipoCUIT, common.DocTipoCIExtranjera, common.DocTipoPasaporte, common.DocTipoDNI}
)

// fechaMinima es la del comprobante más antiguo que se puede constatar
// (validación 101).
const fechaMinima = "20130101"

// pedido valida el comprobante y devuelve los elementos de CmpReq. El error es un
// *common.ValidationError con todos los problemas.
func (c Comprobante) pedido() ([]*xmlutil.Element, error) {
	c.DocNroReceptor = strings.TrimSpace(c.DocNroReceptor)
	return schema.Encode(c, "Comprobante", c.reglas)
}

// reglas controla las del manual que no son del tipo de cada campo. Las 115 y 116
// dependen de un importe que fija ARCA, y las controla ARCA.
func (c Comprobante) reglas(errs *[]common.ValidationErrorDetail) {
	add := func(field string, value any, format string, args ...any) {
		*errs = append(*errs, common.ValidationErrorDetail{Field: field, Message: field + ": " + fmt.Sprintf(format, args...), Value: value})
	}
	if !c.CbteFch.IsZero() && c.CbteFch.String() < fechaMinima {
		add("cbteFch", c.CbteFch, "no puede ser anterior al 01/01/2013 (101)")
	}

	const campoTipo, campoNro = "docTipoReceptor", "docNroReceptor"
	esA := slices.Contains(tiposA, c.CbteTipo)
	exigeCUIT := esA || slices.Contains(tiposFCE, c.CbteTipo)
	doc := c.DocTipoReceptor
	esCUIT := doc != nil && *doc == common.DocTipoCUIT
	fueraDeRango := doc != nil && (*doc < 0 || *doc > 99) // ya lo informa el schema
	switch {
	case fueraDeRango:
	case exigeCUIT && !esCUIT:
		codigos := "113"
		if esA {
			codigos = "113, 114"
		}
		var valor any
		if doc != nil {
			valor = *doc
		}
		add(campoTipo, valor, "en el tipo %d el receptor es obligatorio y con CUIT (80) (%s)", c.CbteTipo, codigos)
	case doc == nil && c.DocNroReceptor != "":
		add(campoTipo, nil, "docTipoReceptor y docNroReceptor se informan juntos (117)")
	case doc != nil && slices.Contains(tiposT, c.CbteTipo) && !slices.Contains(docsT, *doc):
		add(campoTipo, *doc, "en los comprobantes T solo se admiten 80, 91, 94 o 96 (118)")
	}
	switch {
	case doc != nil && c.DocNroReceptor == "":
		codigo := 117
		if esA {
			codigo = 114
		}
		add(campoNro, nil, "docTipoReceptor y docNroReceptor se informan juntos (%d)", codigo)
	case esCUIT && strings.Trim(c.DocNroReceptor, "0123456789") == "" && len(c.DocNroReceptor) <= 20:
		_, err := common.ValidateCUIT(c.DocNroReceptor)
		if e, ok := errors.AsType[*common.ValidationError](err); ok {
			add(campoNro, c.DocNroReceptor, "%s", e.Details[0].Message)
		}
	}

	for i, o := range c.Opcionales {
		if o.ID != "" && slices.ContainsFunc(c.Opcionales[:i], func(p Opcional) bool { return p.ID == o.ID }) {
			add(fmt.Sprintf("opcionales[%d].id", i), o.ID, "id %q repetido", o.ID)
		}
	}
}
