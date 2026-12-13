package facturacion

import (
	"os"
	"reflect"
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

// Los structs de los requests y las respuestas contra los tipos del WSDL de
// producción.
func TestContratoWSFE(t *testing.T) {
	wsdl, err := os.ReadFile("../testdata/wsdl/wsfev1.wsdl")
	if err != nil {
		t.Fatal(err)
	}
	types, err := xsdcontract.Load(string(wsdl))
	if err != nil {
		t.Fatal(err)
	}
	const req, resp = xsdcontract.Request, xsdcontract.Response
	for _, c := range []struct {
		tipo   reflect.Type
		xsd    string
		dir    xsdcontract.Direction
		ignore []string
	}{
		// Auth lo arma el cliente aparte.
		{reflect.TypeFor[Detalle](), "FECAEDetRequest", req, nil},
		{reflect.TypeFor[DetalleCAEA](), "FECAEADetRequest", req, nil},
		{reflect.TypeFor[feCAEReq](), "FECAERequest", req, nil},
		{reflect.TypeFor[feCAEARegInfReq](), "FECAEARequest", req, nil},
		{reflect.TypeFor[ultimoReq](), "FECompUltimoAutorizado", req, nil},
		{reflect.TypeFor[consultarReq](), "FECompConsultar", req, nil},
		{reflect.TypeFor[caeaReq](), "FECAEASolicitar", req, nil},
		{reflect.TypeFor[caeaReq](), "FECAEAConsultar", req, nil},
		{reflect.TypeFor[sinMovInformarReq](), "FECAEASinMovimientoInformar", req, nil},
		{reflect.TypeFor[sinMovConsultarReq](), "FECAEASinMovimientoConsultar", req, nil},
		{reflect.TypeFor[cotizacionReq](), "FEParamGetCotizacion", req, nil},
		{reflect.TypeFor[condicionIvaReq](), "FEParamGetCondicionIvaReceptor", req, nil},

		{reflect.TypeFor[RespuestaCAE](), "FECAEResponse", resp, nil},
		{reflect.TypeFor[RespuestaCAEA](), "FECAEAResponse", resp, nil},
		{reflect.TypeFor[ultimoResp](), "FERecuperaLastCbteResponse", resp, nil},
		{reflect.TypeFor[consultarResp](), "FECompConsultaResponse", resp, nil},
		{reflect.TypeFor[regXReqResp](), "FERegXReqResponse", resp, nil},
		{reflect.TypeFor[caeaResp](), "FECAEAGetResponse", resp, nil},
		{reflect.TypeFor[sinMovConsResp](), "FECAEASinMovConsResponse", resp, nil},
		{reflect.TypeFor[RespuestaSinMovimiento](), "FECAEASinMovResponse", resp, nil},
		{reflect.TypeFor[cotizacionResp](), "FECotizacionResponse", resp, nil},
		{reflect.TypeFor[tiposCbteResp](), "CbteTipoResponse", resp, nil},
		{reflect.TypeFor[tiposConceptoResp](), "ConceptoTipoResponse", resp, nil},
		{reflect.TypeFor[tiposDocResp](), "DocTipoResponse", resp, nil},
		{reflect.TypeFor[tiposIvaResp](), "IvaTipoResponse", resp, nil},
		{reflect.TypeFor[tiposTributoResp](), "FETributoResponse", resp, nil},
		{reflect.TypeFor[tiposOpcionalResp](), "OpcionalTipoResponse", resp, nil},
		{reflect.TypeFor[monedasResp](), "MonedaResponse", resp, nil},
		{reflect.TypeFor[condicionesIvaResp](), "CondicionIvaReceptorResponse", resp, nil},
		{reflect.TypeFor[ptosVentaResp](), "FEPtoVentaResponse", resp, nil},
		{reflect.TypeFor[paisesResp](), "FEPaisResponse", resp, nil},
		{reflect.TypeFor[actividadesResp](), "FEActividadesResponse", resp, nil},
	} {
		for _, p := range types.Check(c.tipo, c.xsd, c.dir, c.ignore...) {
			t.Errorf("%s ↔ %s: %s", c.tipo.Name(), c.xsd, p)
		}
	}
}
