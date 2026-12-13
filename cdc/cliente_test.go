package cdc_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/cdc"
	"github.com/ramiidv/arca-sdks-go/common"
)

const (
	ns          = "http://servicios1.afip.gob.ar/wscdc/"
	opConstatar = "ComprobanteConstatar"
	opDocs      = "DocumentosTipoConsultar"

	cmpResp = "<CmpResp><CbteModo>CAE</CbteModo><CuitEmisor>30712345671</CuitEmisor><PtoVta>1</PtoVta><CbteTipo>1</CbteTipo>" +
		"<CbteNro>150</CbteNro><CbteFch>20260315</CbteFch><ImpTotal>12100.46</ImpTotal><CodAutorizacion>73429843294823</CodAutorizacion>" +
		"<DocTipoReceptor>80</DocTipoReceptor><DocNroReceptor>20123456786</DocNroReceptor></CmpResp>"
	proceso    = "<FchProceso>20261101120000</FchProceso>"
	sinEventos = "<Events><Evt><Code>0</Code></Evt></Events>"
)

func respuesta(method, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Response(method+"Response", "<"+method+"Result>"+inner+"</"+method+"Result>", ns))
}

func cliente(t *testing.T, replies ...arcatest.Reply) (*cdc.Client, *arcatest.Transport) {
	t.Helper()
	return clienteCon(t, nil, replies...)
}

func clienteCon(t *testing.T, cambio func(*cdc.Config), replies ...arcatest.Reply) (*cdc.Client, *arcatest.Transport) {
	t.Helper()
	tr := arcatest.NewTransport(replies...)
	cert, key := arcatest.TestCert()
	cfg := cdc.Config{Config: arca.Config{CUIT: "20-12345678-6", Cert: cert, Key: key, HTTPClient: tr.Client(),
		TicketStorage: arcatest.FakeTicketStorage{}, Retries: new(0)}}
	if cambio != nil {
		cambio(&cfg)
	}
	c, err := cdc.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

func cuerpo(r *arcatest.Request) string {
	lineas := strings.Split(r.Body, "\n")
	for i, l := range lineas {
		lineas[i] = strings.TrimSpace(l)
	}
	return strings.Join(lineas, "")
}

func fecha(t *testing.T, s string) common.Fecha {
	t.Helper()
	f, err := common.ParseFecha(s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func comprobante(t *testing.T) cdc.Comprobante {
	t.Helper()
	return cdc.Comprobante{
		CbteModo: cdc.ModoCAE, CUITEmisor: "30-71234567-1", PtoVta: 1, CbteTipo: 1, CbteNro: 150, CbteFch: fecha(t, "20260315"),
		ImpTotal: 12100.456, CodAutorizacion: "73429843294823", DocTipoReceptor: new(common.DocTipoCUIT), DocNroReceptor: "20123456786",
	}
}

func TestNew(t *testing.T) {
	cert, key := arcatest.TestCert()
	if _, err := cdc.New(cdc.Config{Config: arca.Config{CUIT: "20123456789", Cert: cert, Key: key}}); !errors.Is(err, common.ErrValidation) {
		t.Errorf("CUIT inválida: %v", err)
	}
	_, err := cdc.New(cdc.Config{Config: arca.Config{CUIT: "20123456786", Cert: cert, Key: key}, WSCDCEndpoint: "http://example.com"})
	if err == nil || !strings.Contains(err.Error(), "wscdcEndpoint") {
		t.Errorf("endpoint inválido: %v", err)
	}
}

func TestPedido(t *testing.T) {
	const datos = "<CbteModo>CAE</CbteModo><CuitEmisor>30712345671</CuitEmisor><PtoVta>1</PtoVta>"
	for nombre, x := range map[string]struct {
		cambio func(*cdc.Comprobante)
		want   string
	}{
		"con receptor": {func(*cdc.Comprobante) {}, datos + "<CbteTipo>1</CbteTipo><CbteNro>150</CbteNro><CbteFch>20260315</CbteFch><ImpTotal>12100.46</ImpTotal>" +
			"<CodAutorizacion>73429843294823</CodAutorizacion><DocTipoReceptor>80</DocTipoReceptor><DocNroReceptor>20123456786</DocNroReceptor>"},
		"sin receptor, con opcionales": {func(c *cdc.Comprobante) {
			c.CbteTipo, c.DocTipoReceptor, c.DocNroReceptor = 6, nil, ""
			c.Opcionales = []cdc.Opcional{{ID: "01", Valor: "uno"}, {ID: "2", Valor: "dos"}}
		}, datos + "<CbteTipo>6</CbteTipo><CbteNro>150</CbteNro><CbteFch>20260315</CbteFch><ImpTotal>12100.46</ImpTotal><CodAutorizacion>73429843294823</CodAutorizacion>" +
			"<Opcionales><Opcional><Id>01</Id><Valor>uno</Valor></Opcional><Opcional><Id>2</Id><Valor>dos</Valor></Opcional></Opcionales>"},
		"documento con ceros y tipo 0": {func(c *cdc.Comprobante) {
			c.CbteTipo, c.DocTipoReceptor, c.DocNroReceptor, c.ImpTotal = 6, new(common.DocTipoCIPoliciaFederal), " 0012345678 ", 9999999999999.99
		}, datos + "<CbteTipo>6</CbteTipo><CbteNro>150</CbteNro><CbteFch>20260315</CbteFch><ImpTotal>9999999999999.99</ImpTotal><CodAutorizacion>73429843294823</CodAutorizacion>" +
			"<DocTipoReceptor>0</DocTipoReceptor><DocNroReceptor>0012345678</DocNroReceptor>"},
	} {
		t.Run(nombre, func(t *testing.T) {
			c, tr := cliente(t, respuesta(opConstatar, "<Resultado>A</Resultado>"+proceso))
			cbte := comprobante(t)
			x.cambio(&cbte)
			if _, err := c.Constatar(t.Context(), cbte); err != nil {
				t.Fatal(err)
			}
			r := tr.Calls()[0]
			want := "<" + opConstatar + ` xmlns="` + ns + `"><Auth><Token>TOKEN</Token><Sign>SIGN</Sign><Cuit>20123456786</Cuit></Auth><CmpReq>` + x.want + "</CmpReq></" + opConstatar + ">"
			if r.URL != "https://wswhomo.afip.gov.ar/WSCDC/service.asmx" || r.SOAPAction != ns+opConstatar || !strings.Contains(cuerpo(r), want) {
				t.Errorf("%s %s\n%s\nse esperaba\n%s", r.URL, r.SOAPAction, cuerpo(r), want)
			}
		})
	}
}

func TestConstatar(t *testing.T) {
	datos := &cdc.ComprobanteConstatado{
		CbteModo: cdc.ModoCAE, CUITEmisor: "30712345671", PtoVta: 1, CbteTipo: 1, CbteNro: 150, CbteFch: "20260315", ImpTotal: 12100.46,
		CodAutorizacion: "73429843294823", DocTipoReceptor: "80", DocNroReceptor: "20123456786",
	}
	conCeros := *datos
	conCeros.CodAutorizacion, conCeros.DocTipoReceptor, conCeros.DocNroReceptor = "07342984329482", "96", "0012345678"
	conCeros.Opcionales = []cdc.Opcional{{ID: "01", Valor: "0099"}, {ID: "2"}}
	for nombre, x := range map[string]struct {
		inner string
		want  cdc.Constatacion
	}{
		"constatado, con observaciones y eventos": {
			cmpResp + "<Resultado>A</Resultado><Observaciones><Obs><Code>200</Code><Msg>Existe CAEA, no fue rendido.</Msg></Obs></Observaciones>" + proceso +
				"<Events><Evt><Code>1</Code><Msg>uno</Msg></Evt><Evt><Code>0</Code></Evt><Evt><Code>2</Code><Msg>dos</Msg></Evt></Events>",
			cdc.Constatacion{Resultado: "A", Observaciones: []cdc.Mensaje{{Code: 200, Msg: "Existe CAEA, no fue rendido."}},
				Eventos: []cdc.Mensaje{{Code: 1, Msg: "uno"}, {Code: 2, Msg: "dos"}}, Comprobante: datos},
		},
		"no constatado": {
			cmpResp + "<Resultado>R</Resultado><Observaciones><Obs><Code>100</Code><Msg>No existe</Msg></Obs><Obs><Code>110</Code><Msg>Importe</Msg></Obs></Observaciones>" + proceso + sinEventos,
			cdc.Constatacion{Resultado: "R", Observaciones: []cdc.Mensaje{{Code: 100, Msg: "No existe"}, {Code: 110, Msg: "Importe"}}, Comprobante: datos},
		},
		"no constatado, con los datos incompletos": {
			"<CmpResp><CuitEmisor>30712345671</CuitEmisor><ImpTotal>0</ImpTotal></CmpResp><Resultado>R</Resultado><Observaciones><Obs><Code>100</Code></Obs></Observaciones>" + proceso,
			cdc.Constatacion{Resultado: "R", Observaciones: []cdc.Mensaje{{Code: 100}}},
		},
		"elementos vacíos": {
			"<CmpResp/><Resultado>R</Resultado><Observaciones><Obs/><Obs><Code>100</Code><Msg/></Obs></Observaciones>" + proceso + "<Events><Evt/></Events>",
			cdc.Constatacion{Resultado: "R", Observaciones: []cdc.Mensaje{{Code: 100}}},
		},
		"no pierde los ceros": {
			strings.NewReplacer("73429843294823", "07342984329482", "<PtoVta>1<", "<PtoVta>00001<", ">80<", ">96<", "20123456786", "0012345678", "</CmpResp>",
				"<Opcionales><Opcional><Id>01</Id><Valor>0099</Valor></Opcional><Opcional><Id>2</Id></Opcional></Opcionales></CmpResp>").Replace(cmpResp) + "<Resultado>A</Resultado>" + proceso,
			cdc.Constatacion{Resultado: "A", Comprobante: &conCeros},
		},
		"errores con código 0": {
			cmpResp + "<Resultado>A</Resultado>" + proceso + "<Errors><Err><Code>0</Code><Msg>OK</Msg></Err></Errors>",
			cdc.Constatacion{Resultado: "A", Comprobante: datos},
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			c, _ := cliente(t, respuesta(opConstatar, x.inner))
			got, err := c.Constatar(t.Context(), comprobante(t))
			if err != nil {
				t.Fatal(err)
			}
			x.want.FchProceso = "20261101120000"
			if !reflect.DeepEqual(*got, x.want) || got.Constatado() != (x.want.Resultado == "A") {
				t.Errorf("Constatar = %+v\nse esperaba %+v", *got, x.want)
			}
		})
	}
}

func TestErroresDeARCA(t *testing.T) {
	for inner, codigos := range map[string][]int{
		// Así responde ARCA a un token inválido.
		cmpResp + "<Resultado>R</Resultado>" + sinEventos + "<Errors><Err><Code>600</Code><Msg>ValidacionDeToken</Msg></Err></Errors>":                    {600},
		"<Errors><Err><Code>2</Code><Msg>El campo CuitEmisor es invalido.</Msg></Err><Err><Code>10</Code><Msg>CodAutorizacion</Msg></Err></Errors>":       {2, 10},
		"<Resultado>R</Resultado><Errors><Err><Code>503</Code><Msg>Sin Resultados</Msg></Err></Errors>":                                                   {503},
		"<Resultado>R</Resultado><Errors><Err><Code>0</Code></Err><Err><Code>503</Code><Msg>No existen datos en nuestros registros.</Msg></Err></Errors>": {0, 503},
	} {
		c, _ := cliente(t, respuesta(opConstatar, inner))
		_, err := c.Constatar(t.Context(), comprobante(t))
		e, ok := errors.AsType[*common.ServiceError](err)
		if !ok || len(e.Errors) != len(codigos) || !strings.HasPrefix(e.Error(), "WSCDC ComprobanteConstatar: ") {
			t.Errorf("%s: %v", inner, err)
			continue
		}
		for i, d := range e.Errors {
			if d.Code != codigos[i] {
				t.Errorf("%s: códigos %+v", inner, e.Errors)
			}
		}
	}
}

func TestRespuestasInvalidas(t *testing.T) {
	for inner, ruta := range map[string]string{
		"":                                   "ComprobanteConstatar.resultado",
		"<FchProceso>20261101</FchProceso>":  "falta ComprobanteConstatar.resultado",
		"<Resultado>A</Resultado>":           "falta ComprobanteConstatar.fchProceso",
		"<Resultado>X</Resultado>" + proceso: `Resultado desconocido "X"`,
		"<CmpResp><CbteModo>CAE</CbteModo></CmpResp><Resultado>A</Resultado>" + proceso: "falta ComprobanteConstatar.CmpResp.cuitEmisor",
	} {
		c, _ := cliente(t, respuesta(opConstatar, inner))
		_, err := c.Constatar(t.Context(), comprobante(t))
		if e, ok := errors.AsType[*common.ResponseError](err); !ok || e.Uncertain || !strings.Contains(e.Error(), ruta) {
			t.Errorf("%q: %v", inner, err)
		}
	}
	c, _ := cliente(t, respuesta("ComprobantesTipoConsultar", "<ResultGet><CbteTipo><Id>X</Id></CbteTipo></ResultGet>"),
		respuesta(opDocs, "<ResultGet><DocTipo><Desc>CUIT</Desc></DocTipo></ResultGet>"),
		respuesta(opDocs, "<Events><Evt><Code>X</Code></Evt></Events>"))
	if _, err := c.TiposComprobante(t.Context()); !errors.Is(err, common.ErrResponse) || !strings.Contains(err.Error(), "ComprobantesTipoConsultar.resultGet[0].id no es numérico") {
		t.Errorf("id no numérico: %v", err)
	}
	if _, err := c.TiposDocumento(t.Context()); !errors.Is(err, common.ErrResponse) || !strings.Contains(err.Error(), "falta DocumentosTipoConsultar.resultGet[0].id") {
		t.Errorf("sin id: %v", err)
	}
	if _, err := c.TiposDocumento(t.Context()); !errors.Is(err, common.ErrResponse) {
		t.Errorf("evento inválido: %v", err)
	}
}

func TestTablas(t *testing.T) {
	const modalidades, tipos, opcionales = "ComprobantesModalidadConsultar", "ComprobantesTipoConsultar", "OpcionalesTipoConsultar"
	c, tr := cliente(t,
		respuesta(modalidades, "<ResultGet><FacModTipo><Cod>CAE</Cod><Desc>Por CAE</Desc><FchDesde/><FchHasta></FchHasta></FacModTipo><FacModTipo/>"+
			"<FacModTipo><Cod>CAEA</Cod><FchDesde>20130101</FchDesde><FchHasta>NULL</FchHasta></FacModTipo></ResultGet>"+sinEventos),
		respuesta(tipos, "<ResultGet><CbteTipo><Id>1</Id><Desc>Factura A</Desc></CbteTipo><CbteTipo><Id>6</Id><Desc>Factura B</Desc></CbteTipo></ResultGet>"+
			"<Events><Evt><Code>10</Code><Msg>Mantenimiento programado</Msg></Evt></Events>"),
		respuesta(opDocs, "<ResultGet><DocTipo><Id>080</Id><Desc>CUIT</Desc></DocTipo><DocTipo><Id>96</Id><Desc/></DocTipo></ResultGet><Errors><Err><Code>0</Code></Err></Errors>"),
		respuesta(opcionales, "<ResultGet><OpcionalTipo><Id>0012</Id><Desc>Doce</Desc></OpcionalTipo></ResultGet>"))
	ctx := t.Context()
	if l, err := c.Modalidades(ctx); err != nil || !reflect.DeepEqual(*l, cdc.Lista[cdc.Modalidad]{Items: []cdc.Modalidad{
		{Cod: cdc.ModoCAE, Desc: "Por CAE"}, {Cod: cdc.ModoCAEA, FchDesde: "20130101", FchHasta: "NULL"}}}) {
		t.Errorf("Modalidades = %+v, %v", l, err)
	}
	if l, err := c.TiposComprobante(ctx); err != nil || !reflect.DeepEqual(*l, cdc.Lista[cdc.TipoComprobante]{
		Items: []cdc.TipoComprobante{{ID: 1, Desc: "Factura A"}, {ID: 6, Desc: "Factura B"}}, Eventos: []cdc.Mensaje{{Code: 10, Msg: "Mantenimiento programado"}}}) {
		t.Errorf("TiposComprobante = %+v, %v", l, err)
	}
	if l, err := c.TiposDocumento(ctx); err != nil || !reflect.DeepEqual(l.Items, []cdc.Tipo{{ID: "080", Desc: "CUIT"}, {ID: "96"}}) {
		t.Errorf("TiposDocumento = %+v, %v", l, err)
	}
	if l, err := c.TiposOpcional(ctx); err != nil || !reflect.DeepEqual(l.Items, []cdc.Tipo{{ID: "0012", Desc: "Doce"}}) {
		t.Errorf("TiposOpcional = %+v, %v", l, err)
	}
	for i, op := range []string{modalidades, tipos, opDocs, opcionales} {
		r := tr.Calls()[i]
		want := "<" + op + ` xmlns="` + ns + `"><Auth><Token>TOKEN</Token><Sign>SIGN</Sign><Cuit>20123456786</Cuit></Auth></` + op + ">"
		if r.SOAPAction != ns+op || !strings.Contains(cuerpo(r), want) {
			t.Errorf("%s: %s\n%s", op, r.SOAPAction, cuerpo(r))
		}
	}
}

func TestTablaVacia(t *testing.T) {
	const aviso = "<Events><Evt><Code>10</Code><Msg>Aviso</Msg></Evt></Events>"
	for inner, eventos := range map[string][]cdc.Mensaje{
		"<ResultGet/>": nil,
		// Así responde ARCA en homologación.
		"<Errors><Err><Code>503</Code><Msg>Sin Resultados: - Metodo OpcionalesTipoConsultar</Msg></Err></Errors>" + sinEventos: nil,
		"<Errors><Err><Code>0</Code></Err><Err><Code>503</Code><Msg> SIN RESULTADOS</Msg></Err></Errors>" + aviso:              {{Code: 10, Msg: "Aviso"}},
	} {
		c, _ := cliente(t, respuesta(opDocs, inner))
		if l, err := c.TiposDocumento(t.Context()); err != nil || len(l.Items) != 0 || !reflect.DeepEqual(l.Eventos, eventos) {
			t.Errorf("%s: %+v, %v", inner, l, err)
		}
	}
	for _, errs := range []string{
		"<Err><Code>503</Code><Msg>No existen datos en nuestros registros.</Msg></Err>",
		"<Err><Code>503</Code><Msg>Sin Resultados</Msg></Err><Err><Code>600</Code><Msg>Token invalido</Msg></Err>",
		"<Err><Code>503</Code><Msg>Sin Resultados</Msg></Err><Err><Code>X1</Code><Msg>Otro</Msg></Err>",
		"<Err><Code>502</Code><Msg>Sin Resultados</Msg></Err>",
	} {
		c, _ := cliente(t, respuesta(opDocs, "<Errors>"+errs+"</Errors>"))
		if l, err := c.TiposDocumento(t.Context()); !errors.Is(err, common.ErrService) || l != nil {
			t.Errorf("%s: %+v, %v", errs, l, err)
		}
	}
}

func TestErroresDeRed(t *testing.T) {
	c, tr := clienteCon(t, func(cfg *cdc.Config) { cfg.Retries, cfg.RetryDelay = new(1), new(time.Duration(0)) },
		arcatest.StatusReply(503, "", nil), respuesta(opConstatar, "<Resultado>A</Resultado>"+proceso))
	if r, err := c.Constatar(t.Context(), comprobante(t)); err != nil || !r.Constatado() || len(tr.Calls()) != 2 {
		t.Errorf("una consulta se reintenta: %+v, %v (%d pedidos)", r, err, len(tr.Calls()))
	}
	c, _ = cliente(t, arcatest.StatusReply(500, "", nil), arcatest.StatusReply(500, "", nil))
	if _, err := c.Constatar(t.Context(), comprobante(t)); !errors.Is(err, common.ErrSoap) {
		t.Errorf("Constatar: %v", err)
	}
	if _, err := c.TiposOpcional(t.Context()); !errors.Is(err, common.ErrSoap) {
		t.Errorf("TiposOpcional: %v", err)
	}
	// Sin ticket no hay consulta.
	c, _ = clienteCon(t, func(cfg *cdc.Config) { cfg.TicketStorage = nil }, arcatest.FaultReply("ns1:coe.notAuthorized", "no autorizado"))
	if _, err := c.Constatar(t.Context(), comprobante(t)); !errors.Is(err, common.ErrAuth) {
		t.Errorf("sin ticket: %v", err)
	}
}

func TestStatus(t *testing.T) {
	const dummy = "ComprobanteDummy"
	c, tr := clienteCon(t, func(cfg *cdc.Config) { cfg.Production = true },
		respuesta(dummy, "<AppServer>OK</AppServer><DbServer>OK</DbServer><AuthServer>OK</AuthServer>"),
		respuesta(dummy, "<AppServer>OK</AppServer>"), arcatest.StatusReply(500, "", nil))
	if s := c.Status(t.Context()); !s.OK() {
		t.Errorf("Status = %+v", s)
	}
	r := tr.Calls()[0]
	if r.URL != "https://servicios1.afip.gov.ar/WSCDC/service.asmx" || r.SOAPAction != ns+dummy || strings.Contains(r.Body, "Auth") {
		t.Errorf("pedido: %+v", r)
	}
	if s := c.Status(t.Context()); s.OK() || !errors.Is(s.Err, common.ErrResponse) {
		t.Errorf("respuesta incompleta: %+v", s)
	}
	if s := c.Status(t.Context()); s.OK() || !errors.Is(s.Err, common.ErrSoap) {
		t.Errorf("caído: %+v", s)
	}
}

func TestValidacion(t *testing.T) {
	const dni = "12345678"
	receptor := func(tipo int, doc *common.DocTipo, nro string) func(*cdc.Comprobante) {
		return func(c *cdc.Comprobante) { c.CbteTipo, c.DocTipoReceptor, c.DocNroReceptor = tipo, doc, nro }
	}
	opcionales := func(l ...cdc.Opcional) func(*cdc.Comprobante) {
		return func(c *cdc.Comprobante) { c.Opcionales = l }
	}
	for _, x := range []struct {
		nombre string
		cambio func(*cdc.Comprobante)
		want   string // campo: parte del mensaje, uno por error
	}{
		{"válido", func(*cdc.Comprobante) {}, ""},
		{"CAI", func(c *cdc.Comprobante) { c.CbteModo = cdc.ModoCAI }, ""},
		{"CAEA, importe 0 y fecha mínima", func(c *cdc.Comprobante) {
			c.CbteModo, c.ImpTotal, c.CbteFch = cdc.ModoCAEA, 0, fecha(t, "20130101")
		}, ""},
		{"máximos", func(c *cdc.Comprobante) { c.PtoVta, c.CbteNro = 99998, 99999999 }, ""},
		{"modo", func(c *cdc.Comprobante) { c.CbteModo = "CAX" }, "cbteModo:"},
		{"emisor", func(c *cdc.Comprobante) { c.CUITEmisor = "30712345672" }, "cuitEmisor:"},
		{"punto de venta 0", func(c *cdc.Comprobante) { c.PtoVta = 0 }, "ptoVta:"},
		{"punto de venta 99999", func(c *cdc.Comprobante) { c.PtoVta = 99999 }, "ptoVta:"},
		{"tipo 0", func(c *cdc.Comprobante) { c.CbteTipo = 0 }, "cbteTipo:"},
		{"tipo 1000", func(c *cdc.Comprobante) { c.CbteTipo = 1000 }, "cbteTipo:"},
		{"número", func(c *cdc.Comprobante) { c.CbteNro = 100000000 }, "cbteNro:"},
		{"sin fecha", func(c *cdc.Comprobante) { c.CbteFch = common.Fecha{} }, "cbteFch:"},
		{"fecha de 2012", func(c *cdc.Comprobante) { c.CbteFch = fecha(t, "20121231") }, "cbteFch:(101)"},
		{"importe negativo", func(c *cdc.Comprobante) { c.ImpTotal = -1 }, "impTotal:"},
		{"importe que redondea al límite", func(c *cdc.Comprobante) { c.ImpTotal = 9999999999999.996 }, "impTotal:"},
		{"CAE corto", func(c *cdc.Comprobante) { c.CodAutorizacion = "12345" }, "codAutorizacion:14 dígitos"},
		{"CAE con letras", func(c *cdc.Comprobante) { c.CodAutorizacion = "7342984329482A" }, "codAutorizacion:14 dígitos"},
		{"varios", func(c *cdc.Comprobante) { c.ImpTotal, c.PtoVta, c.CbteNro = -1, 0, 0 }, "ptoVta: cbteNro: impTotal:"},

		{"B sin receptor", receptor(6, nil, ""), ""},
		{"B con DNI", receptor(6, new(common.DocTipoDNI), dni), ""},
		{"B sin número", receptor(6, new(common.DocTipoDNI), ""), "docNroReceptor:(117)"},
		{"B sin tipo", receptor(6, nil, dni), "docTipoReceptor:(117)"},
		{"A sin receptor", receptor(1, nil, ""), "docTipoReceptor:(113, 114)"},
		{"A sin tipo", receptor(1, nil, "20123456786"), "docTipoReceptor:(113, 114)"},
		{"A sin número", receptor(1, new(common.DocTipoCUIT), ""), "docNroReceptor:(114)"},
		{"A con leyenda, con DNI", receptor(51, new(common.DocTipoDNI), dni), "docTipoReceptor:(113, 114)"},
		{"A con documento 0", receptor(1, new(common.DocTipoCIPoliciaFederal), dni), "docTipoReceptor:(113, 114)"},
		{"A con documento 99", receptor(1, new(common.DocTipoSinIdentificar), dni), "docTipoReceptor:(113, 114)"},
		{"FCE sin receptor", receptor(211, nil, ""), "docTipoReceptor:(113)"},
		{"FCE sin número", receptor(201, new(common.DocTipoCUIT), ""), "docNroReceptor:(117)"},
		{"T con DNI", receptor(195, new(common.DocTipoDNI), dni), ""},
		{"T con CUIL", receptor(195, new(common.DocTipoCUIL), "20123456786"), "docTipoReceptor:(118)"},
		{"T sin receptor", receptor(197, nil, ""), ""},
		{"tipo de documento 100", receptor(1, new(common.DocTipo(100)), dni), "docTipoReceptor:"},
		{"tipo de documento negativo", receptor(195, new(common.DocTipo(-1)), dni), "docTipoReceptor:"},
		{"tipo de documento 99", receptor(6, new(common.DocTipoConsumidorFinal), "0"), ""},
		{"DNI con puntos", receptor(6, new(common.DocTipoDNI), "12.345.678"), "docNroReceptor:"},
		{"CUIT con letras", receptor(6, new(common.DocTipoCUIT), "2012345678a"), "docNroReceptor:entre 1 y 20"},
		{"CUIT de 21 dígitos", receptor(6, new(common.DocTipoCUIT), strings.Repeat("1", 21)), "docNroReceptor:entre 1 y 20"},
		{"CUIT de 20 dígitos", receptor(6, new(common.DocTipoCUIT), strings.Repeat("1", 20)), "docNroReceptor:11 dígitos"},
		{"CUIT con otro dígito verificador", receptor(6, new(common.DocTipoCUIT), "20123456789"), "docNroReceptor:"},

		{"opcional", opcionales(cdc.Opcional{ID: "1234", Valor: strings.Repeat("x", 250)}), ""},
		{"opcionales vacíos", opcionales([]cdc.Opcional{}...), "opcionales:al menos 1"},
		{"opcionales repetidos y sin valor", opcionales(cdc.Opcional{ID: "01", Valor: "x"}, cdc.Opcional{ID: "01", Valor: "y"}, cdc.Opcional{ID: "12345"}),
			"opcionales[2].id: opcionales[2].valor: opcionales[1].id:repetido"},
		{"opcionales sin ID", opcionales(cdc.Opcional{Valor: "x"}, cdc.Opcional{Valor: "y"}), "opcionales[0].id: opcionales[1].id:"},
	} {
		t.Run(x.nombre, func(t *testing.T) {
			c, tr := clienteCon(t, func(cfg *cdc.Config) {
				if x.want != "" {
					cfg.TicketStorage = nil // valida antes de pedir el ticket
				}
			}, respuesta(opConstatar, "<Resultado>A</Resultado>"+proceso))
			cbte := comprobante(t)
			x.cambio(&cbte)
			_, err := c.Constatar(t.Context(), cbte)
			if x.want == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			e, ok := errors.AsType[*common.ValidationError](err)
			if !ok || len(tr.Calls()) != 0 {
				t.Fatalf("%v (%d pedidos)", err, len(tr.Calls()))
			}
			resto := x.want
			for i, d := range e.Details {
				r, found := strings.CutPrefix(resto, d.Field+":")
				if !found || !strings.HasPrefix(d.Message, d.Field) {
					t.Fatalf("%+v, se esperaba %s", e.Details, x.want)
				}
				if i == len(e.Details)-1 {
					if !strings.Contains(d.Message, r) {
						t.Errorf("mensaje %q, se esperaba %q", d.Message, r)
					}
					resto = ""
				} else {
					resto = strings.TrimSpace(r)
				}
			}
			if resto != "" || e.Field != e.Details[0].Field || !strings.HasPrefix(e.Error(), "Validación de Comprobante fallida: ") {
				t.Errorf("%+v, se esperaba %s", e, x.want)
			}
		})
	}
}
