package cdc

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

func TestContrato(t *testing.T) {
	xsdcontract.Run(t, []xsdcontract.Case{
		xsdcontract.Req[Comprobante]("CmpDatos"),
		xsdcontract.Resp[ComprobanteConstatado]("CmpDatos"),
		xsdcontract.Resp[Constatacion]("CmpResponse"),
		xsdcontract.Resp[modalidadesResp]("FacModTipoResponse"),
		xsdcontract.Resp[tiposComprobanteResp]("CbteTipoResponse"),
		xsdcontract.Resp[tiposDocumentoResp]("DocTipoResponse"),
		xsdcontract.Resp[tiposOpcionalResp]("OpcionalTipoResponse"),
		xsdcontract.Resp[eventosResp]("DocTipoResponse"),
	}, "../testdata/wsdl/wscdc.wsdl")
}
