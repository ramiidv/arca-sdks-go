package sire

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

const (
	archivoWSDL = "../testdata/wsdl/sire-c2005.wsdl"
	archivoXSD  = "../testdata/wsdl/sire-c2005.C2005_schema.xsd"
)

func TestContrato(t *testing.T) {
	const porNumero, porComprobante = "consultarCertificadoPorNumero", "consultarCertificadoPorComprobante"
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[certificadoReq]("certificado"),
		xsdcontract.Req[anulacionReq]("certificadoAnulacion"),
		xsdcontract.Resp[CertificadoEmitido]("emitirResponse"),
		xsdcontract.Resp[CertificadoEmitido]("anularResponse"),
		xsdcontract.Req[numeroReq](porNumero, "token", "sign", "cuitAgente"),
		xsdcontract.Req[ConsultaComprobante](porComprobante, "token", "sign", "cuitAgente"),
	}, archivoWSDL, archivoXSD)
}

// El certificado de las consultas tiene los campos del XSD más los que el manual
// muestra en la respuesta (3.4.2).
func TestContratoConsultado(t *testing.T) {
	var docs []string
	for _, f := range []string{archivoWSDL, archivoXSD} {
		b, err := os.ReadFile(f) //nolint:gosec // rutas fijas del test
		if err != nil {
			t.Fatal(err)
		}
		docs = append(docs, string(b))
	}
	types, err := xsdcontract.Load(docs...)
	if err != nil {
		t.Fatal(err)
	}
	var campos []string
	for _, p := range types.Check(reflect.TypeFor[CertificadoConsultado](), "certificado", xsdcontract.Response) {
		campo, motivo, _ := strings.Cut(p, ": ")
		if !strings.HasPrefix(motivo, "no existe en el XSD") {
			t.Error(p)
		}
		campos = append(campos, strings.TrimPrefix(campo, "certificado."))
	}
	if got := strings.Join(campos, " "); got != "numeroCertificado formulario cuitAgenteRetencion estado fechaConsulta" {
		t.Errorf("campos fuera del XSD: %s", got)
	}
}
