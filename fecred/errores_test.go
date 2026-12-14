package fecred_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/fecred"
)

type detalles = []common.ServiceErrorDetail

func TestErroresDeARCA(t *testing.T) {
	ctx := t.Context()
	aceptar := func(c *fecred.Client) error { _, err := c.AceptarFECred(ctx, aceptacion()); return err }
	rechazarNota := func(c *fecred.Client) error { _, err := c.RechazarNotaDC(ctx, idFactura, motivos); return err }
	consultar := func(c *fecred.Client) error {
		_, err := c.ConsultarMontoObligadoRecepcion(ctx, "30712345671", fecha("20261101"))
		return err
	}
	const rechazada = "<resultado>R</resultado><idCtaCte><codCtaCte>1</codCtaCte></idCtaCte>"
	obs7 := detalles{{Code: 7, Msg: "Obs 7"}}
	for _, x := range []struct {
		op, inner string
		llamar    func(*fecred.Client) error
		msg       string
		errs, obs detalles // obs: las del RechazoError
		rechazo   bool
	}{
		{opAceptar, rechazada + obs("arrayObservaciones", "7") + errores("2004", "Saldo"), aceptar,
			"operación rechazada (resultado R): [2004] Saldo, [7] Obs 7", detalles{{Code: 2004, Msg: "Saldo"}}, obs7, true},
		{opAceptar, rechazada + obs("arrayObservacion", "7"), aceptar, "operación rechazada (resultado R): [7] Obs 7", nil, obs7, true},
		{opAceptar, rechazada, aceptar, "operación rechazada (resultado R)", nil, nil, true},
		{opAceptar, "<resultado>R</resultado>" + obs("arrayObservaciones", "X"), aceptar, "operación rechazada (resultado R)", nil, nil, true}, // ilegibles
		{"rechazarNotaDC", rechazada + errores("3002", "Motivo"), rechazarNota,
			"operación rechazada (resultado R): [3002] Motivo", detalles{{Code: 3002, Msg: "Motivo"}}, nil, true},
		{"rechazarNotaDC", errores("3005", "Nota inexistente"), rechazarNota, "[3005] Nota inexistente", detalles{{Code: 3005, Msg: "Nota inexistente"}}, nil, false},
		{"consultarMontoObligadoRecepcion", obs("arrayObservacion", "7") + errores("1", "Err"), consultar, "[1] Err, [7] Obs 7",
			detalles{{Code: 1, Msg: "Err"}, {Code: 7, Msg: "Obs 7"}}, nil, false},
		{"consultarMontoObligadoRecepcion", "<resultado>R</resultado>" + errores("1", "Err"), consultar, "[1] Err", detalles{{Code: 1, Msg: "Err"}}, nil, false},
		{"consultarMontoObligadoRecepcion", "<arrayErroresFormato><codigoDescripcionString><codigo>FMT01</codigo><descripcion>Formato</descripcion></codigoDescripcionString></arrayErroresFormato>",
			consultar, "[FMT01] Formato", detalles{{RawCode: "FMT01", Msg: "Formato"}}, nil, false},
	} {
		c, _ := cliente(t, respuesta(x.op, x.inner))
		err := x.llamar(c)
		e, ok := errors.AsType[*common.ServiceError](err)
		if !ok || err.Error() != "WSFECRED "+x.op+": "+x.msg || !reflect.DeepEqual(e.Errors, x.errs) || fecred.EsIncierto(err) {
			t.Errorf("%s: %v %+v", x.inner, err, e)
		}
		r, ok := errors.AsType[*common.RechazoError](err)
		if ok != x.rechazo || ok && (r.Operacion != x.op || !reflect.DeepEqual(r.Observaciones, x.obs)) {
			t.Errorf("%s: rechazo %+v", x.inner, r)
		}
	}
	// Un error con código 0 no es un error.
	c, _ := cliente(t, respuesta("consultarMontoObligadoRecepcion", "<obligado>N</obligado>"+errores("0", "OK")))
	if err := consultar(c); err != nil {
		t.Errorf("código 0: %v", err)
	}
}

// Una operación aprobada que también trae errores pudo haberse registrado.
func TestAprobadaConErroresEsIncierta(t *testing.T) {
	for _, resultado := range []string{"A", "O", "X"} {
		c, tr := cliente(t, respuesta(opAceptar, "<resultado>"+resultado+"</resultado>"+errores("1103", "reinténtelo más tarde")))
		_, err := c.AceptarFECred(t.Context(), aceptacion())
		if !fecred.EsIncierto(err) || fecred.Reintentable(err) || errors.Is(err, common.ErrService) || len(tr.Calls()) != 1 {
			t.Errorf("%s: %v", resultado, err)
		}
		if err == nil || !strings.Contains(err.Error(), "resultado "+resultado) || !strings.Contains(err.Error(), "[1103]") {
			t.Errorf("%s: mensaje %v", resultado, err)
		}
	}
	// Sin resultado, ARCA no la procesó.
	for _, inner := range []string{"", "<resultado></resultado>"} {
		c, _ := cliente(t, respuesta(opAceptar, inner+errores("1103", "reinténtelo más tarde")))
		if _, err := c.AceptarFECred(t.Context(), aceptacion()); fecred.EsIncierto(err) || !fecred.Reintentable(err) {
			t.Errorf("%q: %v", inner, err)
		}
	}
}

func TestReintentable(t *testing.T) {
	for inner, want := range map[string]bool{errores("1103", "reinténtelo más tarde"): true, errores("1104", "otro"): false} {
		c, _ := cliente(t, respuesta("consultarTiposRetenciones", inner))
		if _, err := c.ConsultarTiposRetenciones(t.Context()); !errors.Is(err, common.ErrService) || fecred.Reintentable(err) != want {
			t.Errorf("%s: %v", inner, err)
		}
	}
	if fecred.Reintentable(nil) || fecred.EsIncierto(nil) {
		t.Error("nil no es un error")
	}
}

func TestFaults(t *testing.T) {
	for _, x := range []struct {
		code, str string
		auth      string // mensaje del AuthError, o "" si no lo es
		incierto  bool
	}{
		{"soap:Server", "wscommon_005: Token inválido", "WSFECRED: wscommon_005: Token inválido", false},
		{"soap:Client", " WSCOMMON_005: Token inválido", "WSFECRED: WSCOMMON_005: Token inválido", false},
		{"ns1:wscommon_003", "Token vencido", "WSFECRED: Token vencido", false},
		{"wscommon_003", "", "WSFECRED: wscommon_003", false},
		{"soap:Server", "Error al procesar la operación (ver wscommon_1 en el log)", "", true},
		{"soap:Server", "java.lang.IllegalStateException: wscommon_005", "", true},
		{"soap:Server", "Error interno.wscommon_1", "", true},
		{"soap:Server", "wscommon_1x", "", true},
		{"ns1:wscommon_1.otro", "Error", "", true},
		{"soap:Client", "La CUIT no está habilitada (código wscommon_1)", "", false},
		{"soap:Server", "java.lang.NullPointerException", "", true},
	} {
		c, tr := clienteCon(t, conReintentos, arcatest.FaultReply(x.code, x.str), arcatest.FaultReply(x.code, x.str))
		_, err := c.AceptarFECred(t.Context(), aceptacion())
		soap, ok := errors.AsType[*common.SoapError](err)
		if !ok || soap.FaultCode != x.code || fecred.EsIncierto(err) != x.incierto || len(tr.Calls()) != 1 {
			t.Errorf("%s %s: %v (%d pedidos)", x.code, x.str, err, len(tr.Calls()))
		}
		_, errConsulta := c.ConsultarCtaCte(t.Context(), porCodigo)
		for _, err := range []error{err, errConsulta} {
			e, ok := errors.AsType[*common.AuthError](err)
			if ok != (x.auth != "") || ok && (e.Error() != x.auth || e.Retryable || e.FaultCode != x.code) {
				t.Errorf("%s %s: %v", x.code, x.str, err)
			}
		}
	}
	// Sin ticket no hay operación, aunque el pedido a WSAA haya quedado a medias.
	c, tr := clienteCon(t, func(cfg *fecred.Config) { cfg.TicketStorage = nil }, arcatest.StatusReply(500, "", nil))
	if _, err := c.AceptarFECred(t.Context(), aceptacion()); !errors.Is(err, common.ErrAuth) || fecred.EsIncierto(err) || len(tr.Calls()) != 1 {
		t.Errorf("sin ticket: %v", err)
	}
}

func TestRespuestasInvalidas(t *testing.T) {
	ctx := t.Context()
	for _, x := range []struct {
		op, inner, want string
		incierto        bool
		llamar          func(*fecred.Client) error
	}{
		{opAceptar, "<idCtaCte><codCtaCte>1</codCtaCte></idCtaCte>", "falta aceptarFECred.resultado", true,
			func(c *fecred.Client) error { _, err := c.AceptarFECred(ctx, aceptacion()); return err }},
		{opAceptar, "<resultado>X</resultado><idCtaCte><codCtaCte>1</codCtaCte></idCtaCte>", "resultado tiene un valor inesperado (X)", true,
			func(c *fecred.Client) error { _, err := c.AceptarFECred(ctx, aceptacion()); return err }},
		{"rechazarNotaDC", "<resultado>A</resultado>", "falta rechazarNotaDC.idComprobante", true,
			func(c *fecred.Client) error { _, err := c.RechazarNotaDC(ctx, idFactura, motivos); return err }},
		{opCtas, "<hayMas>X</hayMas>", "hayMas no es S/N (X)", false, func(c *fecred.Client) error {
			_, err := c.ConsultarCtasCtes(ctx, fecred.FiltroCtasCtes{Rol: fecred.RolEmisor})
			return err
		}},
		{opCmp, "<arrayComprobantes><comprobante>" + strings.Split(comprobanteXML, "<estado>")[0] + "</comprobante></arrayComprobantes>", "falta consultarComprobantes.comprobantes[0].estado", false,
			func(c *fecred.Client) error {
				_, err := c.ConsultarComprobantes(ctx, fecred.FiltroComprobantes{Rol: fecred.RolEmisor})
				return err
			}},
		{opCmp, "<arrayComprobantes><comprobante>" + comprobanteXML + "<infoTransferencia></infoTransferencia></comprobante></arrayComprobantes>", "infoAgtDptoCltv|infoSCA", false,
			func(c *fecred.Client) error {
				_, err := c.ConsultarComprobantes(ctx, fecred.FiltroComprobantes{Rol: fecred.RolEmisor})
				return err
			}},
		{"consultarHistorialEstadosCtaCte", "<idCtaCte><codCtaCte>5</codCtaCte></idCtaCte>", "falta consultarHistorialEstadosCtaCte.estados", false,
			func(c *fecred.Client) error { _, err := c.ConsultarHistorialEstadosCtaCte(ctx, porCodigo); return err }},
	} {
		c, _ := cliente(t, respuesta(x.op, x.inner))
		err := x.llamar(c)
		e, ok := errors.AsType[*common.ResponseError](err)
		if !ok || e.Uncertain != x.incierto || fecred.EsIncierto(err) != x.incierto || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s %s: %v", x.op, x.inner, err)
		}
	}
}
