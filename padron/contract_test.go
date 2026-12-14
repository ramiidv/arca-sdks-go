package padron

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

func TestContrato(t *testing.T) {
	for wsdl, casos := range map[string][]xsdcontract.Case{
		"a4": {xsdcontract.Resp[personaReturn[PersonaA4]]("personaReturn")},
		"a5": {
			xsdcontract.Resp[constanciaReturn]("personaReturn"),
			xsdcontract.Resp[constanciaResp]("persona"),
			xsdcontract.Resp[constanciaListReturn]("personaListReturn", "persona"),
		},
		"a10": {xsdcontract.Resp[personaReturn[PersonaA10]]("personaReturn")},
		"a13": {
			xsdcontract.Resp[personaReturn[PersonaA13]]("personaReturn"),
			xsdcontract.Resp[idPersonaListReturn]("idPersonaListReturn"),
		},
		"a100": {xsdcontract.Resp[parameterCollectionReturn]("parameterCollectionReturn")},
	} {
		t.Run(wsdl, func(t *testing.T) { xsdcontract.Run(t, casos, "../testdata/wsdl/"+wsdl+".wsdl") })
	}
}
