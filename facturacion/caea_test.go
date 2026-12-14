package facturacion_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
)

const codCAEA = "36123456789012"

func TestCAEA(t *testing.T) {
	inner := "<ResultGet><CAEA>" + codCAEA + "</CAEA><Periodo>202612</Periodo><Orden>1</Orden><FchVigDesde>20261201</FchVigDesde>" +
		"<FchVigHasta>20261215</FchVigHasta><FchTopeInf>20261223</FchTopeInf><FchProceso>20261128120000</FchProceso></ResultGet>"
	c, tr := cliente(t, respuestas{
		"FECAEASolicitar": {wsfe("FECAEASolicitar", inner)},
		"FECAEAConsultar": {wsfe("FECAEAConsultar", inner), errores("FECAEAConsultar", "15008:no existe"), wsfe("FECAEAConsultar", "")},
	})
	for _, f := range []func() (*facturacion.CAEA, error){
		func() (*facturacion.CAEA, error) { return c.SolicitarCAEA(t.Context(), "202612", 1) },
		func() (*facturacion.CAEA, error) { return c.ConsultarCAEA(t.Context(), "202612", 1) },
	} {
		r, err := f()
		if err != nil || r.CAEA != codCAEA || r.Orden != 1 || r.FchTopeInf != "20261223" {
			t.Errorf("CAEA = %+v, %v", r, err)
		}
	}
	for _, call := range tr.Calls() {
		if !strings.Contains(cuerpo(call), "</Auth><Periodo>202612</Periodo><Orden>1</Orden>") {
			t.Errorf("pedido: %s", cuerpo(call))
		}
	}
	if _, err := c.ConsultarCAEA(t.Context(), "202612", 1); !errors.Is(err, facturacion.ErrWSFE) {
		t.Errorf("con errores: %v", err)
	}
	if _, err := c.ConsultarCAEA(t.Context(), "202612", 1); !errors.Is(err, common.ErrResponse) {
		t.Errorf("sin ResultGet: %v", err)
	}
	for _, p := range []struct {
		periodo string
		orden   int
	}{{"2026-12", 1}, {"202600", 1}, {"202613", 1}, {"202612", 0}, {"202612", 3}} {
		if _, err := c.SolicitarCAEA(t.Context(), p.periodo, p.orden); !errors.Is(err, common.ErrValidation) {
			t.Errorf("%+v: %v", p, err)
		}
	}
	if len(tr.Calls()) != 4 {
		t.Error("los datos inválidos no usan la red")
	}
}

func TestFacturarCAEA(t *testing.T) {
	// 01:30 UTC del 11 es 22:30 del 10 en Argentina.
	generado := time.Date(2026, 12, 11, 1, 30, 5, 0, time.UTC)
	sinFecha := facturaB(5)
	sinFecha.Fecha = common.Fecha{}

	c, tr := cliente(t, respuestas{opCAEA: {detalleResp(opCAEA, 6, 5, "A", "<CAEA>"+codCAEA+"</CAEA>"), detalleResp(opCAEA, 6, 5, "A", "")}})
	for range 2 {
		f, err := c.FacturarCAEA(t.Context(), codCAEA, sinFecha, generado)
		if err != nil || f.CAE != codCAEA || f.TipoCodAut != "A" || !f.CAEVencimiento.IsZero() || f.Fecha != fecha("20261210") {
			t.Errorf("FacturarCAEA = %+v, %v", f, err)
		}
	}
	body := cuerpo(tr.Calls()[0])
	for _, s := range []string{
		"<FeCAEARegInfReq><FeCabReq>", "<FeDetReq><FECAEADetRequest><Concepto>1</Concepto>", "<CbteFch>20261210</CbteFch>",
		"<CAEA>" + codCAEA + "</CAEA><CbteFchHsGen>20261210223005</CbteFchHsGen></FECAEADetRequest>",
	} {
		if !strings.Contains(body, s) {
			t.Errorf("falta %s en %s", s, body)
		}
	}

	// Sin número, el siguiente al último. La fecha indicada se respeta.
	c, tr = cliente(t, respuestas{"FECompUltimoAutorizado": {ultimo(4)}, opCAEA: {detalleResp(opCAEA, 6, 5, "A", "")}})
	if _, err := c.FacturarCAEA(t.Context(), codCAEA, facturaB(0), generado); err != nil ||
		!strings.Contains(cuerpo(tr.Calls()[1]), "<CbteDesde>5</CbteDesde><CbteHasta>5</CbteHasta><CbteFch>20261213</CbteFch>") {
		t.Errorf("sin número: %v", err)
	}

	for campo, f := range map[string]func() error{
		"caea":     func() error { _, err := c.FacturarCAEA(t.Context(), "123", facturaB(5), generado); return err },
		"generado": func() error { _, err := c.FacturarCAEA(t.Context(), codCAEA, facturaB(5), time.Time{}); return err },
		"ptoVta": func() error {
			_, err := c.FacturarCAEA(t.Context(), codCAEA, facturacion.Comprobante{}, generado)
			return err
		},
	} {
		if e := como[*common.ValidationError](t, f()); e.Field != campo {
			t.Errorf("campo %q, se esperaba %q", e.Field, campo)
		}
	}

	facturar := func(r arcatest.Reply) error {
		c, tr := cliente(t, respuestas{opCAEA: {r}})
		_, err := c.FacturarCAEA(t.Context(), codCAEA, facturaB(5), generado)
		if len(tr.Calls()) != 1 {
			t.Errorf("%d pedidos: no se reintenta", len(tr.Calls()))
		}
		return err
	}
	err := facturar(rechazado(opCAEA, "703:ya informado"))
	if e := como[*common.RechazoError](t, err); e.Operacion != opCAEA || !facturacion.RequiereRecuperacion(err) {
		t.Errorf("rechazo: %+v", e)
	}
	if err = facturar(errores(opCAEA, "703:ya informado")); !errors.Is(err, facturacion.ErrWSFE) || !facturacion.RequiereRecuperacion(err) {
		t.Errorf("703 en Errors: %v", err)
	}
	for _, r := range []arcatest.Reply{arcatest.StatusReply(503, "", nil), wsfe(opCAEA, ""), detalleResp(opCAEA, 6, 5, "X", "")} {
		if e := como[*facturacion.ResultadoIncierto](t, facturar(r)); e.Operacion != opCAEA || e.Intento.CbteNro != 5 {
			t.Errorf("incierto: %+v", e)
		}
	}
}

// Un comprobante de contingencia ya existe: hay que poder informarlo aunque el
// total alcance el tope de identificación del consumidor final.
func TestCAEANoControlaElTope(t *testing.T) {
	generado := time.Date(2026, 12, 11, 1, 30, 5, 0, time.UTC)
	cbte := facturacion.Comprobante{PtoVta: 1, CbteTipo: facturacion.FacturaB, CbteNro: 5,
		Items: []facturacion.Item{{Total: common.MontoIdentificacionConsumidorFinal, IVA: facturacion.Iva21}}}
	c, tr := cliente(t, respuestas{opCAEA: {detalleResp(opCAEA, 6, 5, "A", ""), detalleResp(opCAEA, 6, 5, "A", "")}})
	if _, err := c.FacturarCAEA(t.Context(), codCAEA, cbte, generado); err != nil {
		t.Errorf("FacturarCAEA: %v", err)
	}

	// Con CAE se sigue controlando, sin usar la red.
	if _, err := c.Facturar(t.Context(), cbte); !errors.Is(err, common.ErrValidation) {
		t.Errorf("Facturar: %v", err)
	}
	if _, err := c.Armar(cbte); !errors.Is(err, common.ErrValidation) {
		t.Errorf("Armar: %v", err)
	}

	sinTope, _ := cliente(t, nil, func(cfg *facturacion.Config) { cfg.MontoIdentificacionConsumidorFinal = math.Inf(1) })
	a, err := sinTope.Armar(cbte)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegistrarCAEA(t.Context(), facturacion.SolicitudCAEA{PtoVta: 1, CbteTipo: facturacion.FacturaB, Detalles: []facturacion.DetalleCAEA{
		{Detalle: a.Detalle, CAEA: codCAEA, CbteFchHsGen: "20261210223005"},
	}}); err != nil {
		t.Errorf("RegistrarCAEA: %v", err)
	}
	if _, err := c.SolicitarCAE(t.Context(), facturacion.SolicitudCAE{PtoVta: 1, CbteTipo: facturacion.FacturaB, Detalles: []facturacion.Detalle{a.Detalle}}); !errors.Is(err, common.ErrValidation) {
		t.Errorf("SolicitarCAE: %v", err)
	}
	if n := len(tr.Calls()); n != 2 {
		t.Errorf("%d pedidos", n)
	}
}

func TestRegistrarCAEA(t *testing.T) {
	c, tr := cliente(t, nil)
	a, err := c.Armar(facturaB(5))
	if err != nil {
		t.Fatal(err)
	}
	for campo, d := range map[string]facturacion.DetalleCAEA{
		"detalles[0].caea":         {Detalle: a.Detalle, CbteFchHsGen: "20261210223005"},
		"detalles[0].cbteFchHsGen": {Detalle: a.Detalle, CAEA: codCAEA},
		"detalles[0].cbteDesde":    {CAEA: codCAEA, CbteFchHsGen: "20261210223005"},
	} {
		_, err := c.RegistrarCAEA(t.Context(), facturacion.SolicitudCAEA{PtoVta: 1, CbteTipo: facturacion.FacturaB, Detalles: []facturacion.DetalleCAEA{d}})
		if e := como[*common.ValidationError](t, err); e.Field != campo {
			t.Errorf("campo %q, se esperaba %q (%v)", e.Field, campo, err)
		}
	}
	for _, h := range []string{"20261210", "20261310223005", "20261210243005", "20261210226005", "20261210223060", "2026-12-10 2230"} {
		d := facturacion.DetalleCAEA{Detalle: a.Detalle, CAEA: codCAEA, CbteFchHsGen: h}
		if _, err := c.RegistrarCAEA(t.Context(), facturacion.SolicitudCAEA{PtoVta: 1, CbteTipo: facturacion.FacturaB, Detalles: []facturacion.DetalleCAEA{d}}); !errors.Is(err, common.ErrValidation) {
			t.Errorf("cbteFchHsGen %q: %v", h, err)
		}
	}
	if _, err := c.RegistrarCAEA(t.Context(), facturacion.SolicitudCAEA{}); !errors.Is(err, common.ErrValidation) || len(tr.Calls()) != 0 {
		t.Errorf("solicitud vacía: %v", err)
	}

	// Una respuesta con la cabecera pero sin detalles no dice si se informó.
	const reg = "FECAEARegInformativo"
	c, _ = cliente(t, respuestas{reg: {wsfe(reg, "<FeCabResp><Cuit>20123456786</Cuit><PtoVta>1</PtoVta><CbteTipo>6</CbteTipo><FchProceso>20261213223005</FchProceso><CantReg>1</CantReg><Resultado>A</Resultado></FeCabResp>")}})
	d := facturacion.DetalleCAEA{Detalle: a.Detalle, CAEA: codCAEA, CbteFchHsGen: "20261210223005"}
	_, err = c.RegistrarCAEA(t.Context(), facturacion.SolicitudCAEA{PtoVta: 1, CbteTipo: facturacion.FacturaB, Detalles: []facturacion.DetalleCAEA{d}})
	if e := como[*facturacion.ResultadoIncierto](t, err); len(e.Intentos) != 1 {
		t.Errorf("respuesta sin detalles: %+v", e)
	}
}

func TestSinMovimiento(t *testing.T) {
	const inf, cons = facturacion.OperacionSinMovimiento, "FECAEASinMovimientoConsultar"
	informar := func(r arcatest.Reply) (*facturacion.RespuestaSinMovimiento, string, error) {
		c, tr := cliente(t, respuestas{inf: {r}})
		res, err := c.InformarSinMovimientoCAEA(t.Context(), codCAEA, 2)
		if len(tr.Calls()) != 1 {
			t.Errorf("%d pedidos: no se reintenta", len(tr.Calls()))
		}
		return res, cuerpo(tr.Calls()[0]), err
	}
	datos := "<CAEA>" + codCAEA + "</CAEA><FchProceso>20261213</FchProceso><PtoVta>2</PtoVta>"
	r, body, err := informar(wsfe(inf, datos+"<Resultado>A</Resultado>"))
	if err != nil || r.Resultado != "A" || r.CAEA != codCAEA || !strings.Contains(body, "</Auth><PtoVta>2</PtoVta><CAEA>"+codCAEA+"</CAEA>") {
		t.Errorf("informar = %+v, %v\n%s", r, err, body)
	}
	_, _, err = informar(wsfe(inf, datos+"<Resultado>R</Resultado><Events><Evt><Code>7</Code><Msg>motivo</Msg></Evt></Events>"))
	if e := como[*common.RechazoError](t, err); e.Operacion != inf || len(e.Observaciones) != 1 || !strings.Contains(e.Error(), "motivo") {
		t.Errorf("rechazo: %+v", e)
	}
	_, _, err = informar(wsfe(inf, datos+"<Resultado>R</Resultado>"))
	if e := como[*common.RechazoError](t, err); len(e.Observaciones) != 0 || strings.HasSuffix(e.Error(), ": ") {
		t.Errorf("rechazo sin avisos: %+v", e)
	}
	if _, _, err = informar(errores(inf, "15000:x")); !errors.Is(err, facturacion.ErrWSFE) {
		t.Errorf("con errores: %v", err)
	}
	for nombre, rep := range map[string]arcatest.Reply{"503": arcatest.StatusReply(503, "", nil), "501": errores(inf, "501:interno")} {
		_, _, err = informar(rep)
		if e := como[*common.SoapError](t, err); !e.Uncertain || errors.Is(err, facturacion.ErrWSFE) {
			t.Errorf("%s: %+v", nombre, e)
		}
	}
	for _, x := range []string{"", datos, datos + "<Resultado>Z</Resultado>"} {
		_, _, err = informar(wsfe(inf, x))
		if e := como[*common.ResponseError](t, err); !e.Uncertain {
			t.Errorf("respuesta %q: %+v", x, e)
		}
	}

	item := "<FECAEASinMov>" + datos + "</FECAEASinMov>"
	c, tr := cliente(t, respuestas{cons: {wsfe(cons, "<ResultGet>"+item+item+"</ResultGet>"), errores(cons, "10102:x"), errores(cons, "602:x"), errores(cons, "15000:x")}})
	if l, err := c.ConsultarSinMovimientoCAEA(t.Context(), codCAEA, 2); err != nil || len(l) != 2 || l[0].PtoVta != 2 {
		t.Errorf("consultar = %+v, %v", l, err)
	}
	if !strings.Contains(cuerpo(tr.Calls()[0]), "</Auth><CAEA>"+codCAEA+"</CAEA><PtoVta>2</PtoVta>") {
		t.Errorf("pedido: %s", cuerpo(tr.Calls()[0]))
	}
	for range 2 {
		if l, err := c.ConsultarSinMovimientoCAEA(t.Context(), codCAEA, 2); err != nil || l != nil {
			t.Errorf("sin informes = %+v, %v", l, err)
		}
	}
	if _, err := c.ConsultarSinMovimientoCAEA(t.Context(), codCAEA, 2); !errors.Is(err, facturacion.ErrWSFE) {
		t.Errorf("con otro error: %v", err)
	}
	if _, err := c.ConsultarSinMovimientoCAEA(t.Context(), "", 2); !errors.Is(err, common.ErrValidation) {
		t.Errorf("consultar sin CAEA: %v", err)
	}
	if _, err := c.InformarSinMovimientoCAEA(t.Context(), "", 2); !errors.Is(err, common.ErrValidation) {
		t.Errorf("informar sin CAEA: %v", err)
	}
}
