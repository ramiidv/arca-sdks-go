package agro_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
)

const (
	nsCPE  = "https://serviciosjava.afip.gob.ar/wscpe/"
	nroCTG = "010100012345"

	cabecera = "<cabecera><tipoCartaPorte>74</tipoCartaPorte><sucursal>1</sucursal><nroOrden>15</nroOrden><nroCTG>" + nroCTG + "</nroCTG>" +
		"<fechaEmision>2026-11-01T08:31:12-03:00</fechaEmision><estado>AC</estado></cabecera>"
	detalleAutomotor = cabecera +
		"<origen><cuit>" + cuit1 + "</cuit><codProvincia>1</codProvincia><codLocalidad>10270</codLocalidad></origen>" +
		"<correspondeRetiroProductor>false</correspondeRetiroProductor>" +
		"<datosCarga><codGrano>23</codGrano><cosecha>2526</cosecha><pesoBruto>42000</pesoBruto></datosCarga>" +
		"<transporte><cuitTransportista>" + cuit3 + "</cuitTransportista><dominio>AB123CD</dominio><kmRecorrer>250</kmRecorrer>" +
		"<cuitChofer>" + cuit5 + "</cuitChofer><tarifaReferencia>1400.00</tarifaReferencia><tarifa>1500.50</tarifa></transporte>" +
		"<pdf>JVBERi0xLjQ=</pdf><metadata><servidor>cpea-ws-1</servidor><fechaHora>2026-11-01T08:31:13</fechaHora></metadata>"
	intervinientes = "<retiroProductor><cuitRemitenteComercialProductor>" + cuit1 + "</cuitRemitenteComercialProductor></retiroProductor>" +
		"<intervinientes><cuitRemitenteComercialVentaPrimaria>" + cuit2 + "</cuitRemitenteComercialVentaPrimaria>" +
		"<cuitCorredorVentaPrimaria>" + cuit3 + "</cuitCorredorVentaPrimaria></intervinientes>"

	autWSCPE = "<auth><token>TOKEN</token><sign>SIGN</sign><cuitRepresentada>" + cuit1 + "</cuitRepresentada></auth>"
)

func respCPE(elemento, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Response(elemento, "<respuesta>"+inner+"</respuesta>", nsCPE))
}

// errorARCA es un error de negocio. codigo es el elemento completo.
func errorARCA(codigo, descripcion string) string {
	return "<error>" + codigo + "<descripcion>" + descripcion + "</descripcion></error>"
}

func errores(items ...string) string { return "<errores>" + strings.Join(items, "") + "</errores>" }

var (
	error1501 = errorARCA("<codigo>1501</codigo>", "El número de orden ya fue utilizado.")
	error550  = errorARCA("<codigo>550</codigo>", "Error al generar el archivo pdf.")
	error800  = errorARCA("<codigo>800</codigo>", "No existen solicitudes para los parámetros indicados.")

	detalle1501 = common.ServiceErrorDetail{Code: 1501, Msg: "El número de orden ya fue utilizado."}
	detalle550  = common.ServiceErrorDetail{Code: 550, Msg: "Error al generar el archivo pdf."}
)

var cartaPorte = agro.CartaPorteID{TipoCPE: agro.TipoCPEAutomotor, Sucursal: 1, NroOrden: 15}

func autorizarAutomotor() agro.AutorizarCPEAutomotorParams {
	return agro.AutorizarCPEAutomotorParams{
		Cabecera:           agro.CabeceraAutomotorCPE{TipoCP: agro.TipoCPEAutomotor, CUITSolicitante: "20-12345678-6", Sucursal: 1, NroOrden: 15},
		Origen:             agro.OrigenCPEAutomotor{Productor: &agro.OrigenProductorCPE{CodProvincia: 1, CodLocalidad: 10270}},
		EsSolicitanteCampo: true,
		DatosCarga:         agro.DatosCargaAutomotorCPE{CodGrano: 23, Cosecha: 2526, PesoBruto: 42000, PesoTara: 12000},
		Destino:            agro.DestinoCPE{CUIT: cuit4, CodProvincia: 12, CodLocalidad: 5244, Planta: 1938},
		Destinatario:       agro.DestinatarioCPE{CUIT: cuit4},
		Transporte: agro.TransporteAutomotorCPE{
			CUITTransportista: cuit3, Dominio: []string{"AB123CD", "AC456EF"}, FechaHoraPartida: time.Date(2026, 11, 1, 11, 30, 0, 0, time.UTC),
			KmRecorrer: 250, CUITChofer: cuit5, Tarifa: new(1500.499), CUITPagadorFlete: cuit2,
		},
		Observaciones: "Soja a puerto",
	}
}

func TestNew(t *testing.T) {
	cert, key := arcatest.TestCert()
	cfg := agro.Config{}
	cfg.CUIT, cfg.Cert, cfg.Key = "20123456789", cert, key
	if _, err := agro.New(cfg); !errors.Is(err, common.ErrValidation) {
		t.Errorf("CUIT inválida: %v", err)
	}
	cfg.CUIT, cfg.CPEEndpoint = cuit1, "http://example.com"
	if _, err := agro.New(cfg); err == nil || !strings.Contains(err.Error(), "cpeEndpoint") {
		t.Errorf("endpoint inválido: %v", err)
	}
	cfg.CPEEndpoint, cfg.LPGEndpoint = "", "http://example.com"
	if _, err := agro.New(cfg); err == nil || !strings.Contains(err.Error(), "lpgEndpoint") {
		t.Errorf("endpoint inválido: %v", err)
	}
}

func TestStatus(t *testing.T) {
	const ok = "<appserver>Ok</appserver><authserver>Ok</authserver><dbserver>Ok</dbserver>"
	responder := func(r *arcatest.Request) (*http.Response, error) {
		if strings.Contains(r.URL, "wscpe") {
			return respCPE("DummyResp", ok)(r)
		}
		return respLPG("dummyResp", "return", ok)(r)
	}
	for _, x := range []struct {
		cambio   func(*agro.Config)
		cpe, lpg string
	}{
		{nil, "https://cpea-ws-qaext.afip.gob.ar/wscpe/services/soap", "https://fwshomo.afip.gov.ar/wslpg/LpgService"},
		{
			func(c *agro.Config) { c.Production = true },
			"https://cpea-ws.afip.gob.ar/wscpe/services/soap", "https://serviciosjava.afip.gob.ar/wslpg/LpgService",
		},
		{
			func(c *agro.Config) {
				c.CPEEndpoint, c.LPGEndpoint = "https://proxy.local/wscpe", "https://proxy.local/wslpg"
			},
			"https://proxy.local/wscpe", "https://proxy.local/wslpg",
		},
	} {
		c, tr := clienteCon(t, x.cambio, arcatest.NewTransportFunc(responder))
		if s := c.Status(t.Context()); !s.CPE.OK() || !s.LPG.OK() {
			t.Errorf("%s: %v, %v", x.cpe, s.CPE.Err, s.LPG.Err)
		}
		pedidos := map[string]string{}
		for _, r := range tr.Calls() {
			pedidos[r.URL] = r.SOAPAction
			if r.Method != "" || strings.Contains(r.Body, "auth") {
				t.Errorf("%+v", r)
			}
		}
		if want := map[string]string{x.cpe: nsCPE + "dummy", x.lpg: nsLPG + "dummy"}; !reflect.DeepEqual(pedidos, want) {
			t.Errorf("%v", pedidos)
		}
	}

	// Un servicio caído no afecta al otro.
	c, _ := clienteCon(t, nil, arcatest.NewTransportFunc(func(r *arcatest.Request) (*http.Response, error) {
		if strings.Contains(r.URL, "wslpg") {
			return arcatest.StatusReply(503, "", nil)(r)
		}
		return responder(r)
	}))
	if s := c.Status(t.Context()); !s.CPE.OK() || s.LPG.OK() || s.LPG.Err == nil {
		t.Errorf("%+v", s)
	}
}

// Todas las operaciones, con datos en todos los campos: el elemento del pedido,
// el SOAPAction y el elemento de la respuesta son los del WSDL.
func TestOperacionesCPE(t *testing.T) {
	ops := leerWSDL(t, "../testdata/wsdl/wscpe.wsdl")
	llamadas := map[string]bool{"dummy": true, "autorizarCPEDuctosDG": true} // Status y la discontinuada
	// El detalle de una CPE existente, o un resultado cualquiera.
	const inner = cabecera + "<nroOrden>15</nroOrden>"

	for _, m := range metodos(t, &agro.CPE{}) {
		if m.nombre == "SiguienteNroOrden" {
			continue
		}
		t.Run(m.operacion, func(t *testing.T) {
			op, ok := ops[m.operacion]
			if !ok {
				t.Fatal("no está en el WSDL")
			}
			llamadas[m.operacion] = true
			autorizacion := strings.HasPrefix(m.operacion, "autorizar")
			consulta := strings.HasPrefix(m.operacion, "consulta")
			llamar := func(replies ...arcatest.Reply) (any, []*arcatest.Request, error) {
				c, tr := cliente(t, replies...)
				r, err := m.llamar(t.Context(), c.CPE)
				return r, tr.Calls(), err
			}

			r, calls, err := llamar(respCPE(op.respuesta, inner))
			if err != nil || len(calls) != 1 {
				t.Fatalf("%v (%d pedidos)", err, len(calls))
			}
			if c := calls[0]; c.Method != op.pedido || c.SOAPAction != op.soapAction || !strings.Contains(cuerpo(c), "<ser:"+op.pedido+" xmlns:ser=\""+nsCPE+"\">"+autWSCPE) {
				t.Errorf("pedido %s, SOAPAction %s\n%s", c.Method, c.SOAPAction, c.Body)
			}
			if !consulta && nroDe(r) != nroCTG {
				t.Errorf("respuesta: %+v", r)
			}

			// Error de negocio. La cabecera dice que la CPE existe: en una
			// autorización puede ser la que se acaba de crear.
			for _, cab := range []string{"", cabecera} {
				_, calls, err = llamar(respCPE(op.respuesta, cab+errores(error1501, errorARCA("<codigo>2104</codigo>", "Otro."))))
				e, ok := errors.AsType[*agro.ServiceError](err)
				if !ok || len(e.Errors) != 2 || e.Errors[0] != detalle1501 || e.Servicio != "WSCPE" || e.Operacion != m.operacion || len(calls) != 1 {
					t.Fatalf("%+v (%d pedidos)", err, len(calls))
				}
				if incierto := autorizacion && cab != ""; e.Uncertain != incierto || agro.EsIncierto(err) != incierto {
					t.Errorf("con la cabecera %q, Uncertain = %v", cab, e.Uncertain)
				}
			}

			// Las consultas se reintentan; las emisiones, nunca.
			pedidos := 1
			if consulta {
				pedidos = 3
			}
			_, calls, err = llamar(slices.Repeat([]arcatest.Reply{arcatest.StatusReply(503, "", nil)}, 3)...)
			if !errors.Is(err, common.ErrSoap) || len(calls) != pedidos || (!consulta && !agro.EsIncierto(err)) {
				t.Errorf("con un 503: %v (%d pedidos)", err, len(calls))
			}
		})
	}
	for op := range ops {
		if !llamadas[op] {
			t.Errorf("falta la operación %s", op)
		}
	}
}

// nroDe es el CTG del detalle o el resultado de una CPE.
func nroDe(r any) string { return campoDe(r, "Cabecera").FieldByName("NroCTG").String() }

func campoDe(r any, nombre string) reflect.Value {
	return reflect.ValueOf(r).Elem().FieldByName(nombre)
}

// El 550 indica que ARCA no pudo generar el PDF: la operación quedó hecha.
func TestAdvertenciasCPE(t *testing.T) {
	ops := leerWSDL(t, "../testdata/wsdl/wscpe.wsdl")
	for _, m := range metodos(t, &agro.CPE{}) {
		c, _ := cliente(t, respCPE(ops[m.operacion].respuesta, cabecera+errores(error550)))
		r, err := m.llamar(t.Context(), c.CPE)
		if v := reflect.ValueOf(r); v.Kind() != reflect.Pointer {
			continue // una lista o un número
		}
		if err != nil {
			t.Errorf("%s: %v", m.nombre, err)
		} else if got := campoDe(r, "Advertencias").Interface(); !reflect.DeepEqual(got, []common.ServiceErrorDetail{detalle550}) {
			t.Errorf("%s: %+v", m.nombre, got)
		}
	}

	c, _ := cliente(t, respCPE("AutorizarCPEAutomotorResp", cabecera+errores(error550, error1501)))
	_, err := c.CPE.AutorizarCPEAutomotor(t.Context(), autorizarAutomotor())
	e, ok := errors.AsType[*agro.ServiceError](err)
	if !ok || !e.Uncertain || e.ID != nroCTG || !e.TieneCodigo(1501) || !e.TieneCodigo(550) || e.TieneCodigo(1) {
		t.Errorf("550 con otro error: %+v", err)
	}
	if !strings.HasPrefix(err.Error(), "WSCPE autorizarCPEAutomotor: ") || !strings.HasSuffix(err.Error(), "(la respuesta trae el resultado: verificá el estado antes de reintentar)") {
		t.Error(err)
	}
}

func TestAutorizarCPEAutomotor(t *testing.T) {
	c, tr := cliente(t, respCPE("AutorizarCPEAutomotorResp", detalleAutomotor))
	r, err := c.CPE.AutorizarCPEAutomotor(t.Context(), autorizarAutomotor())
	if err != nil {
		t.Fatal(err)
	}
	const want = "<solicitud><cabecera><tipoCP>74</tipoCP><cuitSolicitante>" + cuit1 + "</cuitSolicitante><sucursal>1</sucursal><nroOrden>15</nroOrden></cabecera>" +
		"<origen><productor><codProvincia>1</codProvincia><codLocalidad>10270</codLocalidad></productor></origen>" +
		"<correspondeRetiroProductor>false</correspondeRetiroProductor><esSolicitanteCampo>true</esSolicitanteCampo>" +
		"<datosCarga><codGrano>23</codGrano><cosecha>2526</cosecha><pesoBruto>42000</pesoBruto><pesoTara>12000</pesoTara></datosCarga>" +
		"<destino><cuit>" + cuit4 + "</cuit><esDestinoCampo>false</esDestinoCampo><codProvincia>12</codProvincia><codLocalidad>5244</codLocalidad><planta>1938</planta></destino>" +
		"<destinatario><cuit>" + cuit4 + "</cuit></destinatario>" +
		"<transporte><cuitTransportista>" + cuit3 + "</cuitTransportista><dominio>AB123CD</dominio><dominio>AC456EF</dominio>" +
		"<fechaHoraPartida>2026-11-01T08:30:00-03:00</fechaHoraPartida><kmRecorrer>250</kmRecorrer><cuitChofer>" + cuit5 + "</cuitChofer>" +
		"<tarifa>1500.50</tarifa><cuitPagadorFlete>" + cuit2 + "</cuitPagadorFlete><mercaderiaFumigada>false</mercaderiaFumigada></transporte>" +
		"<observaciones>Soja a puerto</observaciones></solicitud>"
	if got := cuerpo(tr.Calls()[0]); !strings.Contains(got, autWSCPE+want) {
		t.Errorf("pedido:\n%s", got)
	}
	esperada := &agro.CPEAutomotorDetalle{
		Cabecera: agro.CabeceraCPE{
			TipoCartaPorte: agro.TipoCPEAutomotor, Sucursal: 1, NroOrden: 15, NroCTG: nroCTG, FechaEmision: "2026-11-01T08:31:12-03:00", Estado: agro.EstadoActiva,
		},
		Origen:     &agro.OrigenAutomotorCPERespuesta{CUIT: cuit1, CodProvincia: new(1), CodLocalidad: 10270},
		DatosCarga: &agro.DatosCargaAutomotorCPERespuesta{CodGrano: 23, Cosecha: 2526, PesoBruto: 42000},
		Transporte: r.Transporte,
		PDF:        "JVBERi0xLjQ=",
		Metadata:   &agro.MetadataCPE{Servidor: "cpea-ws-1", FechaHora: "2026-11-01T08:31:13"},
	}
	if !reflect.DeepEqual(r, esperada) {
		t.Errorf("respuesta: %+v", r)
	}
	if tp := r.Transporte; !slices.Equal(tp.Dominio, []string{"AB123CD"}) || tp.KmRecorrer != 250 || tp.CUITChofer != cuit5 {
		t.Errorf("transporte: %+v", tp)
	}
}

func TestResultadoInciertoCPE(t *testing.T) {
	autorizar := func(replies ...arcatest.Reply) (int, error) {
		c, tr := clienteCon(t, func(cfg *agro.Config) { cfg.Timeout = 50 * time.Millisecond }, arcatest.NewTransport(replies...))
		_, err := c.CPE.AutorizarCPEAutomotor(t.Context(), autorizarAutomotor())
		return len(tr.Calls()), err
	}
	for nombre, reply := range map[string]arcatest.Reply{
		"no responde":         arcatest.HangReply(),
		"sin nroCTG":          respCPE("AutorizarCPEAutomotorResp", "<cabecera><estado>AC</estado></cabecera>"),
		"sin cabecera":        respCPE("AutorizarCPEAutomotorResp", ""),
		"sin respuesta":       arcatest.XMLReply(arcatest.Response("AutorizarCPEAutomotorResp", "", nsCPE)),
		"respuesta con texto": respCPE("AutorizarCPEAutomotorResp", "OK"),
		"dos respuestas":      arcatest.XMLReply(arcatest.Response("AutorizarCPEAutomotorResp", "<respuesta/><respuesta/>", nsCPE)),
		// Aunque la cabecera no traiga el CTG, el estado dice que la CPE existe.
		"error y estado": respCPE("AutorizarCPEAutomotorResp", "<cabecera><estado>AC</estado></cabecera>"+errores(error1501)),
	} {
		if n, err := autorizar(reply); !agro.EsIncierto(err) || n != 1 {
			t.Errorf("%s: %v (%d pedidos)", nombre, err, n)
		}
	}
	for nombre, reply := range map[string]arcatest.Reply{
		"rechazo":            respCPE("AutorizarCPEAutomotorResp", errores(error1501)),
		"sin resultados":     respCPE("AutorizarCPEAutomotorResp", errores(error800)),
		"conexión rechazada": arcatest.RefusedReply(),
	} {
		if n, err := autorizar(reply); err == nil || agro.EsIncierto(err) || n != 1 {
			t.Errorf("%s: %v (%d pedidos)", nombre, err, n)
		}
	}
	if agro.EsIncierto(nil) || agro.EsIncierto(errors.New("otro")) {
		t.Error("un error ajeno no es incierto")
	}

	// No se pidió el ticket: la operación no se hizo.
	c, _ := clienteCon(t, func(cfg *agro.Config) { cfg.TicketStorage, cfg.Retries = nil, new(0) }, arcatest.NewTransport(arcatest.StatusReply(503, "", nil)))
	if _, err := c.CPE.AutorizarCPEAutomotor(t.Context(), autorizarAutomotor()); err == nil || agro.EsIncierto(err) {
		t.Errorf("sin ticket: %v", err)
	}
}

func TestServiceError(t *testing.T) {
	c, _ := cliente(t, respCPE("ConsultarCPEAutomotorResp", cabecera+errores(error1501)))
	_, err := c.CPE.ConsultarCPEAutomotor(t.Context(), agro.ConsultarCPEParams{NroCTG: nroCTG})
	e, ok := errors.AsType[*common.ServiceError](err)
	if !ok || !reflect.DeepEqual(e.Errors, []common.ServiceErrorDetail{detalle1501}) {
		t.Errorf("%+v", err)
	}
	if !errors.Is(err, agro.ErrServicio) || !errors.Is(err, common.ErrService) || !errors.Is(err, common.ErrArca) || errors.Is(err, common.ErrRechazo) {
		t.Errorf("centinelas de %v", err)
	}
	if _, ok := errors.AsType[*common.RechazoError](err); ok {
		t.Error("no es un RechazoError")
	}
	if s, _ := errors.AsType[*agro.ServiceError](err); s.Code() != agro.ErrServicio.Error() || s.ID != nroCTG || s.Uncertain {
		t.Errorf("%+v", s)
	}
}

// Las formas en que ARCA manda los errores.
func TestErroresCPE(t *testing.T) {
	const sin = "Falla sin código"
	for _, x := range []struct {
		inner string
		want  []common.ServiceErrorDetail
	}{
		{errores(errorARCA("", sin)), []common.ServiceErrorDetail{{Msg: sin}}},
		{errores(errorARCA("<codigo/>", sin)), []common.ServiceErrorDetail{{Msg: sin}}},
		{errores(errorARCA("<codigo>0</codigo>", "OK")), nil},
		{errores(errorARCA("<codigo>E-12</codigo>", sin)), []common.ServiceErrorDetail{{RawCode: "E-12", Msg: sin}}},
		{errores(errorARCA("<codigo>+7</codigo>", sin)), []common.ServiceErrorDetail{{RawCode: "+7", Msg: sin}}},
		{errores(errorARCA("<codigo> -7 </codigo>", sin)), []common.ServiceErrorDetail{{Code: -7, Msg: sin}}},
		{errores("<error><codigo>9</codigo></error>"), []common.ServiceErrorDetail{{Code: 9, Msg: "Error desconocido"}}},
		{errores("<error>texto</error>"), []common.ServiceErrorDetail{{Msg: "texto"}}},
		{"<errores>texto</errores>", []common.ServiceErrorDetail{{Msg: "texto"}}},
		{"<errores/><erroresFormato/>", nil},
		{errores("<error/>"), nil},
		{"<erroresFormato>" + errorARCA("<codigo>3</codigo>", sin) + "</erroresFormato>" + errores(error1501), []common.ServiceErrorDetail{detalle1501, {Code: 3, Msg: sin}}},
	} {
		c, _ := cliente(t, respCPE("ConsultarProvinciasResp", x.inner))
		got, err := c.CPE.ConsultarProvincias(t.Context())
		e, _ := errors.AsType[*agro.ServiceError](err)
		if x.want == nil {
			if err != nil || len(got) != 0 {
				t.Errorf("%s: %+v, %v", x.inner, got, err)
			}
		} else if e == nil || !reflect.DeepEqual(e.Errors, x.want) {
			t.Errorf("%s: %+v", x.inner, err)
		}
	}
}

// El 800 es una consulta sin resultados.
func TestSinResultadosCPE(t *testing.T) {
	ops := leerWSDL(t, "../testdata/wsdl/wscpe.wsdl")
	listas := 0
	for _, m := range metodos(t, &agro.CPE{}) {
		c, _ := cliente(t, respCPE(ops[m.operacion].respuesta, errores(error800)))
		r, err := m.llamar(t.Context(), c.CPE)
		if v := reflect.ValueOf(r); v.Kind() == reflect.Slice {
			listas++
			if err != nil || v.Len() != 0 {
				t.Errorf("%s: %+v, %v", m.nombre, r, err)
			}
		} else if err == nil {
			t.Errorf("%s: %+v", m.nombre, r)
		}
	}
	if listas != 17 {
		t.Errorf("%d listas", listas)
	}

	for inner, want := range map[string]int{
		errores(error800, error550):                                        0,
		errores(error800, errorARCA("<codigo>2001</codigo>", "Planta")):    2,
		errores(error800, errorARCA("<codigo>X</codigo>", "Sin sentido.")): 2,
		errores(errorARCA("<codigo>X</codigo>", "Sin sentido.")):           1,
	} {
		c, _ := cliente(t, respCPE("ConsultarPlantasResp", inner))
		_, err := c.CPE.ConsultarPlantas(t.Context(), cuit1)
		e, _ := errors.AsType[*agro.ServiceError](err)
		if (want == 0) != (err == nil) || (want > 0 && (e == nil || len(e.Errors) != want)) {
			t.Errorf("%s: %v", inner, err)
		}
	}
}

func TestConsultarCPE(t *testing.T) {
	c, tr := cliente(t, respCPE("ConsultarCPEAutomotorResp", detalleAutomotor), respCPE("ConsultarCPEFerroviariaResp", cabecera))
	if _, err := c.CPE.ConsultarCPEAutomotor(t.Context(), agro.ConsultarCPEParams{CUITSolicitante: cuit1, CartaPorte: &cartaPorte}); err != nil {
		t.Error(err)
	}
	if _, err := c.CPE.ConsultarCPEFerroviaria(t.Context(), agro.ConsultarCPEParams{NroCTG: nroCTG}); err != nil {
		t.Error(err)
	}
	for i, want := range []string{
		"<solicitud><cuitSolicitante>" + cuit1 + "</cuitSolicitante><cartaPorte><tipoCPE>74</tipoCPE><sucursal>1</sucursal><nroOrden>15</nroOrden></cartaPorte></solicitud>",
		"<solicitud><nroCTG>" + nroCTG + "</nroCTG></solicitud>",
	} {
		if got := cuerpo(tr.Calls()[i]); !strings.Contains(got, want) {
			t.Errorf("pedido %d: %s", i, got)
		}
	}
	// Sin CTG en la respuesta, una consulta no es incierta.
	c, _ = cliente(t, respCPE("ConsultarCPEAutomotorResp", ""))
	_, err := c.CPE.ConsultarCPEAutomotor(t.Context(), agro.ConsultarCPEParams{NroCTG: nroCTG})
	if !errors.Is(err, common.ErrResponse) || agro.EsIncierto(err) || err.Error() != "WSCPE consultarCPEAutomotor: la respuesta no tiene cabecera.nroCTG" {
		t.Error(err)
	}
}

func TestNroOrden(t *testing.T) {
	ult := func(n string) arcatest.Reply {
		return respCPE("ConsultarUltNroOrdenResp", "<nroOrden>"+n+"</nroOrden>")
	}
	c, tr := cliente(t, ult("41"), ult("41"), ult("0"), respCPE("ConsultarUltNroOrdenResp", ""))
	if n, err := c.CPE.ConsultarUltNroOrden(t.Context(), 0, agro.TipoCPEAutomotor); n != 41 || err != nil {
		t.Error(n, err)
	}
	if got := cuerpo(tr.Calls()[0]); !strings.Contains(got, "<solicitud><sucursal>0</sucursal><tipoCPE>74</tipoCPE></solicitud>") {
		t.Error(got)
	}
	if n, err := c.CPE.SiguienteNroOrden(t.Context(), 1, agro.TipoCPEAutomotor); n != 42 || err != nil {
		t.Error(n, err)
	}
	if n, err := c.CPE.SiguienteNroOrden(t.Context(), 1, agro.TipoCPEAutomotor); n != 1 || err != nil {
		t.Error(n, err)
	}
	// Sin el número no se puede suponer que es 0.
	if n, err := c.CPE.SiguienteNroOrden(t.Context(), 1, agro.TipoCPEAutomotor); n != 0 || !errors.Is(err, common.ErrResponse) {
		t.Error(n, err)
	}
}

func TestListasCPE(t *testing.T) {
	nombre := func(codigo, descripcion string) string {
		return "<codigo>" + codigo + "</codigo><descripcion>" + descripcion + "</descripcion>"
	}
	for _, x := range []struct {
		elemento, inner, pedido string
		consulta                func(context.Context, *agro.CPE) (any, error)
		want                    any
	}{
		{
			"ConsultarProvinciasResp", "<provincia>" + nombre("01", "Buenos Aires") + `</provincia><provincia xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>`, autWSCPE + "</ser:",
			func(ctx context.Context, c *agro.CPE) (any, error) { return c.ConsultarProvincias(ctx) },
			[]agro.CodigoDescripcion{{Codigo: "01", Descripcion: "Buenos Aires"}},
		},
		{
			"ConsultarRenspaRes", "<renspa><nroRenspa>01.001.0.00001/00</nroRenspa><descripcion>Campo</descripcion></renspa>",
			autWSCPE + "<cuit>" + cuit1 + "</cuit><codProvincia>1</codProvincia></ser:",
			func(ctx context.Context, c *agro.CPE) (any, error) {
				return c.ConsultarRenspa(ctx, "20-12345678-6", 1)
			},
			[]agro.RenspaCPE{{NroRenspa: "01.001.0.00001/00", Descripcion: "Campo"}},
		},
		{
			"ConsultarDomiciliosPorCUITResp", "<domicilio><tipo>1</tipo><orden>2</orden><descripcion>Ruta 9</descripcion></domicilio>",
			autWSCPE + "<cuit>" + cuit2 + "</cuit></ser:",
			func(ctx context.Context, c *agro.CPE) (any, error) { return c.ConsultarDomiciliosPorCUIT(ctx, cuit2) },
			[]agro.DomicilioCPE{{Tipo: 1, Orden: 2, Descripcion: "Ruta 9"}},
		},
		{
			"ConsultarTiposEmbalajeResp",
			"<tipoEmbalaje>" + nombre("1", "Granel") + "<unidadMedida>" + nombre("1", "Kg") + "</unidadMedida></tipoEmbalaje><tipoEmbalaje>" + nombre("2", "Bolsa") + "</tipoEmbalaje>",
			autWSCPE + "</ser:",
			func(ctx context.Context, c *agro.CPE) (any, error) { return c.ConsultarTiposEmbalaje(ctx) },
			[]agro.TipoEmbalajeCPE{
				{Codigo: "1", Descripcion: "Granel", UnidadMedida: []agro.CodigoDescripcion{{Codigo: "1", Descripcion: "Kg"}}},
				{Codigo: "2", Descripcion: "Bolsa"},
			},
		},
		{
			"ConsultarVariedadesSemillasResp", "", autWSCPE + "</ser:",
			func(ctx context.Context, c *agro.CPE) (any, error) { return c.ConsultarVariedadesSemillas(ctx, 0) },
			[]agro.VariedadSemillaCPE(nil),
		},
		{
			"ConsultarCPEPorDestinoResp", "",
			"<solicitud><planta>1</planta><fechaPartidaDesde>2026-11-01</fechaPartidaDesde><fechaPartidaHasta>2026-11-04</fechaPartidaHasta></solicitud>",
			func(ctx context.Context, c *agro.CPE) (any, error) {
				return c.ConsultarCPEPorDestino(ctx, agro.ConsultarCPEPorDestinoParams{Planta: 1, FechaPartidaDesde: fecha(t, "2026-11-01"), FechaPartidaHasta: fecha(t, "2026-11-04")})
			},
			[]agro.CPEResumen(nil),
		},
	} {
		c, tr := cliente(t, respCPE(x.elemento, x.inner))
		got, err := x.consulta(t.Context(), c.CPE)
		if err != nil || !reflect.DeepEqual(got, x.want) {
			t.Errorf("%s: %+v, %v", x.elemento, got, err)
		}
		if b := cuerpo(tr.Calls()[0]); !strings.Contains(b, x.pedido) {
			t.Errorf("%s:\n%s", x.elemento, b)
		}
	}
	c, _ := cliente(t, respCPE("ConsultarProvinciasResp", "<provincia>"+nombre("1", "A")+"</provincia><provincia><codigo>2</codigo></provincia>"))
	if _, err := c.CPE.ConsultarProvincias(t.Context()); !errors.Is(err, common.ErrResponse) || !strings.Contains(err.Error(), "consultarProvincias.respuesta.provincia[1].descripcion") {
		t.Error(err)
	}
}

// En una emisión, que ya está hecha, un dato secundario inválido se omite.
func TestDatosInvalidosCPE(t *testing.T) {
	malo := strings.NewReplacer("<kmRecorrer>250<", "<kmRecorrer>abc<", "<sucursal>1<", "<sucursal>x<").Replace(detalleAutomotor)
	c, _ := cliente(t, respCPE("AutorizarCPEAutomotorResp", malo), respCPE("AnularCPEResp", malo), respCPE("ConsultarCPEAutomotorResp", malo))
	r, err := c.CPE.AutorizarCPEAutomotor(t.Context(), autorizarAutomotor())
	if err != nil || r.Cabecera.NroCTG != nroCTG || r.Cabecera.Sucursal != 0 || r.Cabecera.Estado != agro.EstadoActiva || r.Transporte.KmRecorrer != 0 || r.Transporte.CUITChofer != cuit5 {
		t.Errorf("%+v, %v", r, err)
	}
	a, err := c.CPE.AnularCPE(t.Context(), agro.AnularCPEParams{CartaPorte: cartaPorte})
	if err != nil || a.Cabecera.NroCTG != nroCTG || a.Cabecera.Sucursal != 0 || a.Cabecera.NroOrden != 15 {
		t.Errorf("%+v, %v", a, err)
	}
	if _, err := c.CPE.ConsultarCPEAutomotor(t.Context(), agro.ConsultarCPEParams{NroCTG: nroCTG}); !errors.Is(err, common.ErrResponse) || agro.EsIncierto(err) {
		t.Errorf("consulta: %v", err)
	}
}

func TestPreservarIntervinientes(t *testing.T) {
	const ferroviaria = cabecera + intervinientes + "<destinatario><cuit>" + cuit4 + "</cuit></destinatario><transporte><cuitTransportista>" + cuit3 + "</cuitTransportista></transporte>"
	replies := func(automotor string) func() *arcatest.Transport {
		return func() *arcatest.Transport {
			tr := map[string][]arcatest.Reply{
				"ConsultarCPEAutomotorReq":   {respCPE("ConsultarCPEAutomotorResp", automotor)},
				"ConsultarCPEFerroviariaReq": {respCPE("ConsultarCPEFerroviariaResp", ferroviaria)},
			}
			for _, op := range []string{"EditarCPEAutomotor", "EditarCPEFerroviaria", "EditarCPEConfirmadaAutomotor", "EditarCPEConfirmadaFerroviaria"} {
				tr[op+"Req"] = []arcatest.Reply{respCPE(op+"Resp", cabecera)}
			}
			return arcatest.NewTransportByMethod(tr)
		}
	}
	vigentes, sinIntervinientes := replies(detalleAutomotor+intervinientes), replies(detalleAutomotor)

	edicion := agro.EditarCPEAutomotorParams{
		NroCTG: nroCTG, CUITDestinatario: cuit4, CUITChofer: cuit5, CUITTransportista: cuit3,
		Destino: agro.DestinoCPE{CUIT: cuit4, CodProvincia: 12, CodLocalidad: 5244}, PesoBruto: 41000, CodGrano: 23,
	}
	automotor := func(p agro.EditarCPEAutomotorParams) func(*agro.CPE) (*agro.CPEResultado, error) {
		return func(c *agro.CPE) (*agro.CPEResultado, error) { return c.EditarCPEAutomotor(t.Context(), p) }
	}
	preservar := edicion
	preservar.PreservarIntervinientes = true
	sinCorredor := preservar
	sinCorredor.CUITCorredorVentaPrimaria = agro.AnularCUIT
	anularSinConsultar := edicion
	anularSinConsultar.CUITCorredorVentaPrimaria = agro.AnularCUIT

	const fijosAutomotor = "cuitDestinatario cuitChofer cuitTransportista destino pesoBruto codGrano"
	for _, x := range []struct {
		nombre     string
		transporte func() *arcatest.Transport
		editar     func(*agro.CPE) (*agro.CPEResultado, error)
		pedidos    string // sin "Req"
		padre      string
		campos     string
		contiene   string
	}{
		{"sin la opción", vigentes, automotor(edicion), "EditarCPEAutomotor", "solicitud", "nroCTG " + fijosAutomotor, ""},
		{"anular sin la opción", vigentes, automotor(anularSinConsultar), "EditarCPEAutomotor", "solicitud", "nroCTG " + fijosAutomotor, ""},
		{
			"automotor", vigentes, automotor(preservar), "ConsultarCPEAutomotor EditarCPEAutomotor", "solicitud",
			"nroCTG cuitRemitenteComercialVentaPrimaria cuitCorredorVentaPrimaria " + fijosAutomotor,
			"<cuitRemitenteComercialVentaPrimaria>" + cuit2 + "</cuitRemitenteComercialVentaPrimaria><cuitCorredorVentaPrimaria>" + cuit3 + "<",
		},
		{
			"automotor, anulando uno", vigentes, automotor(sinCorredor), "ConsultarCPEAutomotor EditarCPEAutomotor", "solicitud",
			"nroCTG cuitRemitenteComercialVentaPrimaria " + fijosAutomotor, "",
		},
		{"sin intervinientes vigentes", sinIntervinientes, automotor(preservar), "ConsultarCPEAutomotor EditarCPEAutomotor", "solicitud", "nroCTG " + fijosAutomotor, ""},
		{
			"automotor confirmada", vigentes, func(c *agro.CPE) (*agro.CPEResultado, error) {
				return c.EditarCPEConfirmadaAutomotor(t.Context(), agro.EditarCPEConfirmadaParams{
					NroCTG: nroCTG, Intervinientes: agro.IntervinientesConfirmadaCPE{CUITCorredorVentaSecundaria: cuit5}, PreservarIntervinientes: true,
				})
			},
			"ConsultarCPEAutomotor EditarCPEConfirmadaAutomotor", "intervinientes",
			"cuitCorredorVentaPrimaria cuitCorredorVentaSecundaria cuitRemitenteComercialVentaPrimaria cuitRemitenteComercialProductor",
			"<cuitCorredorVentaPrimaria>" + cuit3 + "</cuitCorredorVentaPrimaria><cuitCorredorVentaSecundaria>" + cuit5 + "</cuitCorredorVentaSecundaria>" +
				"<cuitRemitenteComercialVentaPrimaria>" + cuit2 + "</cuitRemitenteComercialVentaPrimaria><cuitRemitenteComercialProductor>" + cuit1 + "<",
		},
		{
			"ferroviaria", vigentes, func(c *agro.CPE) (*agro.CPEResultado, error) {
				return c.EditarCPEFerroviaria(t.Context(), agro.EditarCPEFerroviariaParams{
					NroCTG: nroCTG, PesoBruto: 80000, CodGrano: 23, CUITRemitenteComercialVentaPrimaria: cuit5, PreservarIntervinientes: true,
				})
			},
			"ConsultarCPEFerroviaria EditarCPEFerroviaria", "solicitud",
			"nroCTG cuitDestinatario cuitRemitenteComercialVentaPrimaria cuitCorredorVentaPrimaria cuitTransportista pesoBruto codGrano",
			"<cuitDestinatario>" + cuit4 + "</cuitDestinatario><cuitRemitenteComercialVentaPrimaria>" + cuit5 + "<",
		},
		{
			"ferroviaria confirmada", vigentes, func(c *agro.CPE) (*agro.CPEResultado, error) {
				return c.EditarCPEConfirmadaFerroviaria(t.Context(), agro.EditarCPEConfirmadaParams{NroCTG: nroCTG, PreservarIntervinientes: true})
			},
			"ConsultarCPEFerroviaria EditarCPEConfirmadaFerroviaria", "intervinientes",
			"cuitCorredorVentaPrimaria cuitRemitenteComercialVentaPrimaria cuitRemitenteComercialProductor", "",
		},
	} {
		t.Run(x.nombre, func(t *testing.T) {
			c, tr := clienteCon(t, nil, x.transporte())
			if _, err := x.editar(c.CPE); err != nil {
				t.Fatal(err)
			}
			calls := tr.Calls()
			var pedidos []string
			for _, r := range calls {
				pedidos = append(pedidos, strings.TrimSuffix(r.Method, "Req"))
			}
			if got := strings.Join(pedidos, " "); got != x.pedidos {
				t.Fatalf("pedidos: %s", got)
			}
			if len(calls) > 1 && !strings.Contains(cuerpo(calls[0]), "<solicitud><nroCTG>"+nroCTG+"</nroCTG></solicitud>") {
				t.Errorf("consulta: %s", cuerpo(calls[0]))
			}
			ultimo := calls[len(calls)-1]
			if got, err := arcatest.ChildOrder(ultimo.Body, x.padre); err != nil || strings.Join(got, " ") != x.campos {
				t.Errorf("campos: %v, %v", got, err)
			}
			if !strings.Contains(cuerpo(ultimo), x.contiene) {
				t.Errorf("pedido: %s", cuerpo(ultimo))
			}
		})
	}
}

// Las cinco CUIT opcionales de cada edición se completan con la propia.
func TestPreservarTodosLosIntervinientes(t *testing.T) {
	cuits := map[string]string{
		"cuitRemitenteComercialVentaPrimaria": cuit1, "cuitRemitenteComercialVentaSecundaria": cuit2, "cuitRemitenteComercialVentaSecundaria2": cuit3,
		"cuitCorredorVentaPrimaria": cuit4, "cuitCorredorVentaSecundaria": cuit5,
	}
	var xml strings.Builder
	for campo, cuit := range cuits {
		xml.WriteString("<" + campo + ">" + cuit + "</" + campo + ">")
	}
	for tipo, editar := range map[string]func(*agro.CPE, bool) error{
		"Automotor": func(c *agro.CPE, confirmada bool) error {
			if confirmada {
				_, err := c.EditarCPEConfirmadaAutomotor(t.Context(), agro.EditarCPEConfirmadaParams{NroCTG: nroCTG, PreservarIntervinientes: true})
				return err
			}
			_, err := c.EditarCPEAutomotor(t.Context(), agro.EditarCPEAutomotorParams{
				NroCTG: nroCTG, CUITDestinatario: cuit4, CUITChofer: cuit5, CUITTransportista: cuit3, Destino: agro.DestinoCPE{CUIT: cuit4},
				PesoBruto: 41000, CodGrano: 23, PreservarIntervinientes: true,
			})
			return err
		},
		"Ferroviaria": func(c *agro.CPE, confirmada bool) error {
			if confirmada {
				_, err := c.EditarCPEConfirmadaFerroviaria(t.Context(), agro.EditarCPEConfirmadaParams{NroCTG: nroCTG, PreservarIntervinientes: true})
				return err
			}
			_, err := c.EditarCPEFerroviaria(t.Context(), agro.EditarCPEFerroviariaParams{NroCTG: nroCTG, PesoBruto: 1, PreservarIntervinientes: true})
			return err
		},
	} {
		for _, confirmada := range []bool{false, true} {
			op := "EditarCPE" + tipo
			if confirmada {
				op = "EditarCPEConfirmada" + tipo
			}
			c, tr := cliente(t, respCPE("ConsultarCPE"+tipo+"Resp", cabecera+"<intervinientes>"+xml.String()+"</intervinientes>"), respCPE(op+"Resp", cabecera))
			if err := editar(c.CPE, confirmada); err != nil {
				t.Fatalf("%s: %v", op, err)
			}
			got := cuerpo(tr.Calls()[1])
			for campo, cuit := range cuits {
				va := !confirmada || campo != "cuitRemitenteComercialVentaSecundaria2" // no está en las confirmadas
				if strings.Contains(got, "<"+campo+">"+cuit+"<") != va {
					t.Errorf("%s: %s = %s\n%s", op, campo, cuit, got)
				}
			}
		}
	}
}

// Si los datos son inválidos o la consulta falla, la edición no se envía.
func TestPreservarIntervinientesFalla(t *testing.T) {
	ediciones := map[string]func(c *agro.CPE, ctg string) error{
		"consultarCPEAutomotor": func(c *agro.CPE, ctg string) error {
			_, err := c.EditarCPEConfirmadaAutomotor(t.Context(), agro.EditarCPEConfirmadaParams{NroCTG: ctg, PreservarIntervinientes: true})
			return err
		},
		"consultarCPEAutomotor ": func(c *agro.CPE, ctg string) error {
			_, err := c.EditarCPEAutomotor(t.Context(), agro.EditarCPEAutomotorParams{
				NroCTG: ctg, CUITDestinatario: cuit4, CUITChofer: cuit5, CUITTransportista: cuit3, Destino: agro.DestinoCPE{CUIT: cuit4}, PesoBruto: 1, PreservarIntervinientes: true,
			})
			return err
		},
		"consultarCPEFerroviaria": func(c *agro.CPE, ctg string) error {
			_, err := c.EditarCPEFerroviaria(t.Context(), agro.EditarCPEFerroviariaParams{NroCTG: ctg, PesoBruto: 1, PreservarIntervinientes: true})
			return err
		},
		"consultarCPEFerroviaria ": func(c *agro.CPE, ctg string) error {
			_, err := c.EditarCPEConfirmadaFerroviaria(t.Context(), agro.EditarCPEConfirmadaParams{NroCTG: ctg, PreservarIntervinientes: true})
			return err
		},
	}
	for consulta, editar := range ediciones {
		consulta = strings.TrimSpace(consulta)
		respuesta := strings.ToUpper(consulta[:1]) + consulta[1:] + "Resp"
		c, tr := cliente(t, respCPE(respuesta, errores(error1501)))
		if err := editar(c.CPE, "x"); !errors.Is(err, common.ErrValidation) || len(tr.Calls()) != 0 {
			t.Errorf("%s: %v (%d pedidos)", consulta, err, len(tr.Calls()))
		}
		e, ok := errors.AsType[*agro.ServiceError](editar(c.CPE, nroCTG))
		if !ok || e.Operacion != consulta || len(tr.Calls()) != 1 {
			t.Errorf("%s: %+v (%d pedidos)", consulta, e, len(tr.Calls()))
		}
	}
}

func TestFaultDe(t *testing.T) {
	fault := strings.Replace(arcatest.Fault("S:Server", "Error de negocio"), "</faultstring>", "</faultstring><detail><ns2:Exception xmlns:ns2=\""+nsCPE+"\">"+
		"<uuid>abc-123</uuid><timestamp>2026-11-01T08:00:00-03:00</timestamp><businessErrorId>CPE-0042</businessErrorId>"+
		"<exceptionDetails>detalle</exceptionDetails><serverName>cpea-1</serverName></ns2:Exception></detail>", 1)
	c, _ := clienteCon(t, func(cfg *agro.Config) { cfg.Retries = new(0) }, arcatest.NewTransport(arcatest.StatusReply(500, fault, nil)))
	_, err := c.CPE.ConsultarProvincias(t.Context())
	want := &agro.FaultCPE{UUID: "abc-123", Timestamp: "2026-11-01T08:00:00-03:00", BusinessErrorID: "CPE-0042", ExceptionDetails: "detalle", ServerName: "cpea-1"}
	if got := agro.FaultDe(err); !errors.Is(err, common.ErrSoap) || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, %v", got, err)
	}

	type m = map[string]any
	for _, x := range []struct {
		detalle any
		want    *agro.FaultCPE
	}{
		{m{"ns2:Exception": m{"uuid": "u-1", "businessErrorId": 7.0}}, &agro.FaultCPE{UUID: "u-1", BusinessErrorID: "7"}},
		{m{"Exception": m{"uuid": m{"#text": "u-1"}, "timestamp": nil, "exceptionDetails": "detalle", "serverName": []any{"a"}, "extra": "no"}}, &agro.FaultCPE{ExceptionDetails: "detalle"}},
		{nil, nil},
		{"texto", nil},
		{m{}, nil},
		{m{"Otro": m{"uuid": "x"}}, nil},
		{m{"MiException": m{"uuid": "x"}}, nil},
		{m{"Exception": []any{m{"uuid": "a"}, m{"uuid": "b"}}}, nil},
		{m{"Exception": "texto"}, nil},
	} {
		if got := agro.FaultDe(&common.SoapError{FaultDetail: x.detalle}); !reflect.DeepEqual(got, x.want) {
			t.Errorf("%v: %+v", x.detalle, got)
		}
	}
	if agro.FaultDe(errors.New("x")) != nil || agro.FaultDe(nil) != nil {
		t.Error("un error ajeno no tiene detalle")
	}
}

func TestEstadoCPE(t *testing.T) {
	if got := agro.EstadoActiva.Descripcion(); got == "AC" || agro.EstadoCPE("ZZ").Descripcion() != "ZZ" {
		t.Error(got, agro.EstadoCPE("ZZ").Descripcion())
	}
}
