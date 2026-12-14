package padron_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/padron"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

const (
	cuit     = "20111111112"
	metadata = "<metadata><fechaHora>2026-02-26T15:52:37.653-03:00</fechaHora><servidor>qa</servidor></metadata>"
)

var meta = &padron.Metadata{FechaHora: "2026-02-26T15:52:37.653-03:00", Servidor: "qa"}

// respuesta arma la de un método: el elemento y su contenido van sin namespace.
func respuesta(method, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.Envelope("<ns2:" + method + `Response xmlns:ns2="http://padron/">` + inner + "</ns2:" + method + "Response>"))
}

func cliente(t *testing.T, replies ...arcatest.Reply) (*padron.Client, *arcatest.Transport) {
	t.Helper()
	tr := arcatest.NewTransport(replies...)
	c, err := padron.New(padron.Config{Config: config(tr)})
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

func config(tr *arcatest.Transport) arca.Config {
	cert, key := arcatest.TestCert()
	return arca.Config{CUIT: "20-12345678-6", Cert: cert, Key: key, HTTPClient: tr.Client(), TicketStorage: arcatest.FakeTicketStorage{}, Retries: new(0)}
}

func cuerpo(r *arcatest.Request) string {
	lineas := strings.Split(r.Body, "\n")
	for i, l := range lineas {
		lineas[i] = strings.TrimSpace(l)
	}
	return strings.Join(lineas, "")
}

// tickets anota las claves de los tickets pedidos.
type tickets struct {
	arcatest.FakeTicketStorage
	claves []string
}

func (s *tickets) Get(ctx context.Context, key string, f func(error)) (*wsaa.Ticket, error) {
	s.claves = append(s.claves, key)
	return s.FakeTicketStorage.Get(ctx, key, f)
}

func provincia(p common.Provincia) *common.Provincia { return &p }

func TestPedidos(t *testing.T) {
	const homo, prod = "https://awshomo.afip.gov.ar/", "https://aws.afip.gov.ar/"
	for _, c := range []struct {
		method, ticket, ruta, ns, arg string
		llamar                        func(context.Context, *padron.Client) error
	}{
		{"getPersona_v2", "ws_sr_constancia_inscripcion", "sr-padron/webservices/personaServiceA5", "http://a5.soap.ws.server.puc.sr/", "<idPersona>" + cuit + "</idPersona>",
			func(ctx context.Context, c *padron.Client) error {
				_, err := c.Constancia(ctx, "20-11111111-2")
				return err
			}},
		{"getPersonaList_v2", "ws_sr_constancia_inscripcion", "sr-padron/webservices/personaServiceA5", "http://a5.soap.ws.server.puc.sr/",
			"<idPersona>" + cuit + "</idPersona><idPersona>20224107030</idPersona>",
			func(ctx context.Context, c *padron.Client) error {
				_, err := c.Constancias(ctx, []string{cuit, "20224107030"})
				return err
			}},
		{"getPersona", "ws_sr_padron_a4", "sr-padron/webservices/personaServiceA4", "http://a4.soap.ws.server.puc.sr/", "<idPersona>" + cuit + "</idPersona>",
			func(ctx context.Context, c *padron.Client) error { _, err := c.PersonaA4(ctx, cuit); return err }},
		{"getPersona", "ws_sr_padron_a10", "sr-padron/webservices/personaServiceA10", "http://a10.soap.ws.server.puc.sr/", "<idPersona>" + cuit + "</idPersona>",
			func(ctx context.Context, c *padron.Client) error { _, err := c.PersonaA10(ctx, cuit); return err }},
		{"getPersonaV2", "ws_sr_padron_a13", "sr-padron/webservices/personaServiceA13", "http://a13.soap.ws.server.puc.sr/", "<idPersona>" + cuit + "</idPersona>",
			func(ctx context.Context, c *padron.Client) error { _, err := c.PersonaA13(ctx, cuit); return err }},
		{"getPersona", "ws_sr_padron_a13", "sr-padron/webservices/personaServiceA13", "http://a13.soap.ws.server.puc.sr/", "<idPersona>" + cuit + "</idPersona>",
			func(ctx context.Context, c *padron.Client) error { _, err := c.PersonaActivaA13(ctx, cuit); return err }},
		{"getIdPersonaListByDocumento", "ws_sr_padron_a13", "sr-padron/webservices/personaServiceA13", "http://a13.soap.ws.server.puc.sr/", "<documento>11709676</documento>",
			func(ctx context.Context, c *padron.Client) error {
				_, err := c.CUITsPorDocumento(ctx, " 11.709-676")
				return err
			}},
		{"getParameterCollectionByName", "ws_sr_padron_a100", "sr-parametros/webservices/parameterServiceA100", "http://a100.soap.ws.server.pucParam.sr/",
			"<collectionName>SUPA.E_PROVINCIA</collectionName>",
			func(ctx context.Context, c *padron.Client) error {
				_, err := c.Parametros(ctx, padron.ColeccionProvincia)
				return err
			}},
	} {
		for _, produccion := range []bool{false, true} {
			tr := arcatest.NewTransport(respuesta(c.method, ""))
			cfg := config(tr)
			cfg.Production = produccion
			var tk tickets
			cfg.TicketStorage = &tk
			cl, err := padron.New(padron.Config{Config: cfg})
			if err != nil {
				t.Fatal(err)
			}
			// La respuesta no importa; en las listas, vacía es válida.
			if err := c.llamar(t.Context(), cl); err != nil && !errors.Is(err, common.ErrResponse) {
				t.Errorf("%s: %v", c.method, err)
			}
			if len(tk.claves) != 1 || !strings.Contains(tk.claves[0], c.ticket+":") && !strings.HasSuffix(tk.claves[0], c.ticket) {
				t.Errorf("%s: tickets %q, se esperaba el de %s", c.method, tk.claves, c.ticket)
			}
			url := homo
			if produccion {
				url = prod
			}
			r := tr.Calls()[0]
			want := "<ser:" + c.method + ` xmlns:ser="` + c.ns + `"><token>TOKEN</token><sign>SIGN</sign><cuitRepresentada>20123456786</cuitRepresentada>` +
				c.arg + "</ser:" + c.method + ">"
			if r.URL != url+c.ruta || r.SOAPAction != "" || !strings.Contains(cuerpo(r), want) {
				t.Errorf("%s: %s %q\n%s\nse esperaba\n%s", c.method, r.URL, r.SOAPAction, cuerpo(r), want)
			}
		}
	}
}

func TestNew(t *testing.T) {
	tr := arcatest.NewTransport()
	for campo, f := range map[string]func(*padron.Config){
		"cuit":         func(c *padron.Config) { c.CUIT = "20123456780" },
		"a5Endpoint":   func(c *padron.Config) { c.ConstanciaEndpoint = "http://example.com" },
		"a4Endpoint":   func(c *padron.Config) { c.A4Endpoint = "http://example.com" },
		"a10Endpoint":  func(c *padron.Config) { c.A10Endpoint = "http://example.com" },
		"a13Endpoint":  func(c *padron.Config) { c.A13Endpoint = "http://example.com" },
		"a100Endpoint": func(c *padron.Config) { c.A100Endpoint = "http://example.com" },
	} {
		cfg := padron.Config{Config: config(tr)}
		f(&cfg)
		_, err := padron.New(cfg)
		if e, ok := errors.AsType[*common.ValidationError](err); !ok || e.Field != campo {
			t.Errorf("%s: %v", campo, err)
		}
	}
}

func TestEndpointPropio(t *testing.T) {
	tr := arcatest.NewTransport(respuesta("getPersona", ""))
	c, err := padron.New(padron.Config{Config: config(tr), A4Endpoint: "https://proxy.local/a4"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = c.PersonaA4(t.Context(), cuit)
	_, _ = c.PersonaA10(t.Context(), cuit)
	if calls := tr.Calls(); calls[0].URL != "https://proxy.local/a4" || !strings.HasSuffix(calls[1].URL, "personaServiceA10") {
		t.Errorf("URLs: %s, %s", calls[0].URL, calls[1].URL)
	}
}

func TestDatosInvalidos(t *testing.T) {
	c, tr := cliente(t)
	ctx := t.Context()
	errores := map[string]error{}
	_, errores["Constancia"] = c.Constancia(ctx, "20111111113")
	_, errores["Constancias sin CUIT"] = c.Constancias(ctx, nil)
	_, errores["Constancias de más"] = c.Constancias(ctx, slices.Repeat([]string{cuit}, padron.MaxConstancias+1))
	_, errores["PersonaA4"] = c.PersonaA4(ctx, "abc")
	_, errores["PersonaA10"] = c.PersonaA10(ctx, "")
	_, errores["PersonaA13"] = c.PersonaA13(ctx, "1")
	for _, doc := range []string{"", "123456789012", "12a", ". -", "٣"} {
		_, errores["documento "+doc] = c.CUITsPorDocumento(ctx, doc)
	}
	_, errores["Parametros"] = c.Parametros(ctx, "  ")
	for nombre, err := range errores {
		if !errors.Is(err, common.ErrValidation) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if n := len(tr.Calls()); n != 0 {
		t.Errorf("%d pedidos con datos inválidos", n)
	}
}

func TestFaults(t *testing.T) {
	for msg, motivo := range map[string]error{
		"La Clave (CUIT/CUIL) consultada es inexistente":                           padron.ErrInexistente,
		"No existe persona con ese Id":                                             padron.ErrInexistente,
		"La clave (CUIT/CUIL) consultada se encuentra INACTIVA":                    padron.ErrInactiva,
		"El Id de la persona no es valido":                                         padron.ErrIDInvalido,
		"El Id de la persona no es válido":                                         padron.ErrIDInvalido,
		"Debe enviar la CUIT representada":                                         padron.ErrNoAutorizado,
		"Este token no le permite actuar en representacion de la CUIT 20123456786": padron.ErrNoAutorizado,
		"Falta token y/o sign.":                                                    padron.ErrNoAutorizado,
		"No autorizado, par token/sign invalido.":                                  padron.ErrNoAutorizado,
	} {
		c, tr := cliente(t, arcatest.FaultReply("soap:Server", msg))
		_, err := c.PersonaA13(t.Context(), cuit)
		e, ok := errors.AsType[*padron.ServiceError](err)
		if !ok {
			t.Errorf("%s: %v", msg, err)
			continue
		}
		if !errors.Is(err, motivo) || !errors.Is(err, padron.ErrServicio) || !errors.Is(err, common.ErrService) || !errors.Is(err, common.ErrArca) ||
			e.Code() != "ARCA_PADRON_SERVICE_ERROR" || e.Error() != "getPersonaV2: "+msg {
			t.Errorf("%s: %+v", msg, e)
		}
		for _, otro := range []error{padron.ErrInexistente, padron.ErrInactiva, padron.ErrIDInvalido, padron.ErrNoAutorizado} {
			if otro != motivo && errors.Is(err, otro) { //nolint:errorlint // se comparan centinelas
				t.Errorf("%s también es %v", msg, otro)
			}
		}
		s, _ := errors.AsType[*common.ServiceError](err)
		if !reflect.DeepEqual(s.Errors, []common.ServiceErrorDetail{{Msg: msg, RawCode: "soap:Server"}}) {
			t.Errorf("Errors = %+v", s.Errors)
		}
		if _, ok := errors.AsType[*common.SoapError](err); !ok {
			t.Errorf("%s: sin el SoapError como causa", msg)
		}
		if _, ok := errors.AsType[*common.RechazoError](err); ok {
			t.Errorf("%s: no es un rechazo de una emisión", msg)
		}
		if len(tr.Calls()) != 1 {
			t.Errorf("%s: se reintentó", msg)
		}
	}

	c, _ := cliente(t, arcatest.FaultReply("soap:Server", "java.lang.NullPointerException"))
	if _, err := c.PersonaA4(t.Context(), cuit); errors.Is(err, padron.ErrServicio) || !errors.Is(err, common.ErrSoap) {
		t.Errorf("un Fault desconocido: %v", err)
	}
}

func TestRespuestasInvalidas(t *testing.T) {
	persona := func(inner string) string { return "<personaReturn><persona>" + inner + "</persona></personaReturn>" }
	for nombre, x := range map[string]struct{ inner, ruta string }{
		"sin persona":   {"<personaReturn>" + metadata + "</personaReturn>", "falta getPersona.personaReturn.persona"},
		"sin contenido": {"<personaReturn/>", ""},
		"sin CUIT":      {persona("<idPersona></idPersona><tipoPersona>FISICA</tipoPersona>"), "getPersona.personaReturn.persona.idPersona"},
		"número inválido": {persona("<idPersona>" + cuit + "</idPersona><mesCierre>doce</mesCierre><tipoPersona>FISICA</tipoPersona>"),
			"getPersona.personaReturn.persona.mesCierre"},
	} {
		c, _ := cliente(t, respuesta("getPersona", x.inner))
		_, err := c.PersonaA4(t.Context(), cuit)
		if e, ok := errors.AsType[*common.ResponseError](err); !ok || e.Uncertain || !strings.Contains(err.Error(), x.ruta) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	c, _ := cliente(t, respuesta("getPersona", "<personaReturn>"+metadata+"</personaReturn>"))
	if _, err := c.PersonaA10(t.Context(), cuit); !errors.Is(err, common.ErrResponse) {
		t.Errorf("A10: %v", err)
	}
	c, _ = cliente(t, respuesta("getPersona", "<personaReturn>"+metadata+"</personaReturn>"))
	if _, err := c.PersonaActivaA13(t.Context(), cuit); !errors.Is(err, common.ErrResponse) {
		t.Errorf("A13: %v", err)
	}
	for _, inner := range []string{"", "<personaReturn>" + metadata + "</personaReturn>", "<personaReturn><datosGenerales><nombre>X</nombre></datosGenerales></personaReturn>"} {
		c, _ := cliente(t, respuesta("getPersona_v2", inner))
		if _, err := c.Constancia(t.Context(), cuit); !errors.Is(err, common.ErrResponse) || !strings.HasPrefix(err.Error(), "Respuesta inválida de ARCA:") {
			t.Errorf("constancia %q: %v", inner, err)
		}
	}
	for _, inner := range []string{
		"<parameterCollectionReturn>" + metadata + "</parameterCollectionReturn>",
		"<parameterCollectionReturn><parameterCollection><parameterList><id></id></parameterList></parameterCollection></parameterCollectionReturn>",
	} {
		c, _ := cliente(t, respuesta("getParameterCollectionByName", inner))
		if _, err := c.Parametros(t.Context(), "X"); !errors.Is(err, common.ErrResponse) {
			t.Errorf("A100 %q: %v", inner, err)
		}
	}
}

func TestConstancia(t *testing.T) {
	const inner = `<personaReturn>
  <datosGenerales>
    <apellido>SKIOGEK OGIUPE</apellido>
    <caracterizacion><descripcionCaracterizacion>IVA ANUAL AGROPECUARIO</descripcionCaracterizacion>
      <fechaSolicitud>20030316</fechaSolicitud><idCaracterizacion>17</idCaracterizacion><periodo>19010101</periodo></caracterizacion>
    <caracterizacion xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>
    <dependencia><codPostal>7000</codPostal><descripcionDependencia>AGENCIA TANDIL</descripcionDependencia>
      <descripcionProvincia>BUENOS AIRES</descripcionProvincia><direccion>PINTO 500</direccion><idDependencia>45</idDependencia>
      <idProvincia>1</idProvincia><localidad>TANDIL</localidad></dependencia>
    <domicilioFiscal><codPostal>0700</codPostal><datoAdicional>10.50</datoAdicional><descripcionProvincia>CIUDAD AUTONOMA BUENOS AIRES</descripcionProvincia>
      <direccion>SAN MANUEL 9</direccion><idProvincia>0</idProvincia><tipoDomicilio>FISCAL</tipoDomicilio></domicilioFiscal>
    <esSucesion>NO</esSucesion><estadoClave>ACTIVO</estadoClave><idPersona>20111111112</idPersona><mesCierre>12</mesCierre>
    <nombre>OGIEK</nombre><tipoClave>CUIT</tipoClave><tipoPersona>FISICA</tipoPersona>
  </datosGenerales>
  <datosMonotributo>
    <actividadMonotributista><idActividad>8</idActividad><nomenclador>1</nomenclador><orden>0</orden><periodo>201803</periodo></actividadMonotributista>
    <categoriaMonotributo><descripcionCategoria>B LOCACIONES DE SERVICIO</descripcionCategoria>
      <idCategoria>36</idCategoria><idImpuesto>20</idImpuesto><periodo>201804</periodo></categoriaMonotributo>
    <componenteDeSociedad><apellidoPersonaAsociada>PEREZ</apellidoPersonaAsociada><ffRelacion>2018-03-01T00:00:00-03:00</ffRelacion>
      <idPersonaAsociada>20224107030</idPersonaAsociada><tipoComponente>SOCIO</tipoComponente></componenteDeSociedad>
    <impuesto><descripcionImpuesto>MONOTRIBUTO</descripcionImpuesto><estadoImpuesto>AC</estadoImpuesto>
      <idImpuesto>20</idImpuesto><motivo>Recategorización</motivo><periodo>201803</periodo></impuesto>
  </datosMonotributo>
  <datosRegimenGeneral>
    <actividad><descripcionActividad>CULTIVO DE CEREALES</descripcionActividad><idActividad>011119</idActividad>
      <nomenclador>883</nomenclador><orden>1</orden><periodo>201311</periodo></actividad>
    <categoriaAutonomo><descripcionCategoria>T3 CAT II</descripcionCategoria><idCategoria>302</idCategoria><idImpuesto>308</idImpuesto></categoriaAutonomo>
    <impuesto><estadoImpuesto>AC</estadoImpuesto><idImpuesto>30</idImpuesto></impuesto>
    <regimen><descripcionRegimen>RETENCIONES</descripcionRegimen><idImpuesto>30</idImpuesto><idRegimen>214</idRegimen><tipoRegimen>RETENCION</tipoRegimen></regimen>
  </datosRegimenGeneral>
  <errorMonotributo><error>e1</error><error>e2</error><mensaje>m</mensaje></errorMonotributo>` + metadata + `</personaReturn>`
	c, _ := cliente(t, respuesta("getPersona_v2", inner))
	got, err := c.Constancia(t.Context(), cuit)
	if err != nil {
		t.Fatal(err)
	}
	want := &padron.Constancia{
		IDPersona: cuit, TipoPersona: padron.TipoPersonaFisica, TipoClave: "CUIT", EstadoClave: padron.EstadoClaveActivo,
		Nombre: "OGIEK", Apellido: "SKIOGEK OGIUPE", MesCierre: 12, EsSucesion: "NO",
		DomicilioFiscal: &padron.Domicilio{
			CodPostal: "0700", DatoAdicional: "10.50", DescripcionProvincia: "CIUDAD AUTONOMA BUENOS AIRES", Direccion: "SAN MANUEL 9",
			IDProvincia: provincia(common.ProvinciaCiudadAutonomaDeBuenosAires), TipoDomicilio: padron.DomicilioFiscal,
		},
		Dependencia: &padron.DependenciaConstancia{
			CodPostal: "7000", DescripcionDependencia: "AGENCIA TANDIL", DescripcionProvincia: "BUENOS AIRES", Direccion: "PINTO 500",
			IDDependencia: 45, IDProvincia: provincia(common.ProvinciaBuenosAires), Localidad: "TANDIL",
		},
		Caracterizacion: []padron.Caracterizacion{{DescripcionCaracterizacion: "IVA ANUAL AGROPECUARIO", FechaSolicitud: 20030316, IDCaracterizacion: 17, Periodo: 19010101}},
		RegimenGeneral: &padron.RegimenGeneral{
			Actividades:       []padron.Actividad{{DescripcionActividad: "CULTIVO DE CEREALES", IDActividad: "011119", Nomenclador: 883, Orden: 1, Periodo: 201311}},
			CategoriaAutonomo: &padron.Categoria{DescripcionCategoria: "T3 CAT II", IDCategoria: 302, IDImpuesto: padron.ImpuestoAutonomos},
			Impuestos:         []padron.Impuesto{{EstadoImpuesto: "AC", IDImpuesto: padron.ImpuestoIVA}},
			Regimenes:         []padron.Regimen{{DescripcionRegimen: "RETENCIONES", IDImpuesto: 30, IDRegimen: 214, TipoRegimen: "RETENCION"}},
		},
		Monotributo: &padron.Monotributo{
			ActividadMonotributista: &padron.Actividad{IDActividad: "8", Nomenclador: 1, Periodo: 201803},
			Categoria:               &padron.Categoria{DescripcionCategoria: "B LOCACIONES DE SERVICIO", IDCategoria: 36, IDImpuesto: 20, Periodo: 201804},
			ComponentesDeSociedad: []padron.ComponenteSociedad{{
				ApellidoPersonaAsociada: "PEREZ", FfRelacion: "2018-03-01T00:00:00-03:00", IDPersonaAsociada: "20224107030", TipoComponente: "SOCIO",
			}},
			Impuestos: []padron.Impuesto{{DescripcionImpuesto: "MONOTRIBUTO", EstadoImpuesto: "AC", IDImpuesto: 20, Motivo: "Recategorización", Periodo: 201803}},
		},
		ErrorMonotributo: &padron.ErrorRegimen{Errores: []string{"e1", "e2"}, Mensaje: "m"},
		Metadata:         meta,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Constancia =\n%+v\nse esperaba\n%+v", got, want)
	}
	var ids []padron.ImpuestoID
	for _, i := range got.Impuestos() {
		ids = append(ids, i.IDImpuesto)
	}
	if !slices.Equal(ids, []padron.ImpuestoID{30, 20}) {
		t.Errorf("Impuestos = %v", ids)
	}
}

func TestErrorConstancia(t *testing.T) {
	// Sin datos generales, los de la persona salen del error.
	c, _ := cliente(t, respuesta("getPersona_v2", "<personaReturn><errorConstancia><apellido>PEREZ</apellido><error>Tu Constancia se encuentra bloqueada.</error>"+
		"<idPersona>"+cuit+"</idPersona><nombre>JUAN</nombre></errorConstancia></personaReturn>"))
	p, err := c.Constancia(t.Context(), cuit)
	if err != nil || p.IDPersona != cuit || p.Nombre != "JUAN" || p.Apellido != "PEREZ" || p.Metadata != nil ||
		!slices.Equal(p.ErrorConstancia.Errores, []string{"Tu Constancia se encuentra bloqueada."}) {
		t.Errorf("Constancia = %+v, %v", p, err)
	}

	inexistente := "<errorConstancia><error>otro</error><error>No existe persona con ese Id</error><idPersona>" + cuit + "</idPersona></errorConstancia>"
	c, _ = cliente(t, respuesta("getPersona_v2", "<personaReturn>"+inexistente+"</personaReturn>"))
	if _, err = c.Constancia(t.Context(), cuit); !errors.Is(err, padron.ErrInexistente) || err.Error() != "getPersona_v2: No existe persona con ese Id" {
		t.Errorf("inexistente: %v", err)
	}
	// Con datos generales, la persona existe.
	c, _ = cliente(t, respuesta("getPersona_v2", "<personaReturn><datosGenerales><idPersona>"+cuit+"</idPersona></datosGenerales>"+inexistente+"</personaReturn>"))
	if p, err := c.Constancia(t.Context(), cuit); err != nil || p.ErrorConstancia == nil {
		t.Errorf("con datos generales: %+v, %v", p, err)
	}
}

func TestConstancias(t *testing.T) {
	const method = "getPersonaList_v2"
	const otra, tercera = "20224107030", "27111111117"
	persona := func(cuit string) string {
		return "<persona><datosGenerales><idPersona>" + cuit + "</idPersona><tipoPersona>FISICA</tipoPersona></datosGenerales></persona>"
	}
	lista := func(t *testing.T, inner string, cuits ...string) (*padron.Lista[padron.Constancia], *arcatest.Transport) {
		t.Helper()
		c, tr := cliente(t, respuesta(method, "<personaListReturn>"+inner+"</personaListReturn>"))
		l, err := c.Constancias(t.Context(), cuits)
		if err != nil {
			t.Fatal(err)
		}
		return l, tr
	}
	// resumen es "CUIT" o "CUIT: error" de cada constancia.
	resumen := func(l *padron.Lista[padron.Constancia]) []string {
		var out []string
		for _, p := range l.Items {
			s := p.IDPersona
			if p.ErrorConstancia != nil {
				s += ": " + strings.Join(p.ErrorConstancia.Errores, "|")
			}
			out = append(out, s)
		}
		return out
	}
	const sinDatos = ": ARCA no devolvió datos para esta CUIT."

	t.Run("una por CUIT, en orden", func(t *testing.T) {
		l, tr := lista(t, metadata+persona(otra)+persona(cuit), cuit, "20-11111111-3", "abc", "20-22410703-0", cuit)
		got := resumen(l)
		if len(got) != 5 || got[0] != cuit || got[3] != otra || got[4] != cuit {
			t.Errorf("constancias: %q", got)
		}
		for i, id := range map[int]string{1: "20-11111111-3", 2: "abc"} {
			if !strings.HasPrefix(got[i], id+": ") || !strings.HasSuffix(got[i], "No se consultó a ARCA.") {
				t.Errorf("CUIT inválida: %q", got[i])
			}
		}
		if !reflect.DeepEqual(l.Metadata, meta) || l.Items[0].TipoPersona != "FISICA" {
			t.Errorf("Metadata = %+v", l.Metadata)
		}
		if b := cuerpo(tr.Calls()[0]); !strings.Contains(b, "</cuitRepresentada><idPersona>"+cuit+"</idPersona><idPersona>"+otra+"</idPersona></ser:") {
			t.Errorf("las repetidas se consultan una vez: %s", b)
		}
	})
	t.Run("todas inválidas", func(t *testing.T) {
		if l, tr := lista(t, "", "20111111113"); len(l.Items) != 1 || len(tr.Calls()) != 0 {
			t.Errorf("constancias: %q, %d pedidos", resumen(l), len(tr.Calls()))
		}
	})
	t.Run("el máximo", func(t *testing.T) {
		if l, _ := lista(t, persona(cuit), slices.Repeat([]string{cuit}, padron.MaxConstancias)...); l.Items[249].ErrorConstancia != nil {
			t.Error("con 250 CUIT")
		}
	})
	t.Run("inválidas, nil y sin CUIT", func(t *testing.T) {
		l, _ := lista(t, "<persona><datosGenerales><idPersona> "+otra+" </idPersona></datosGenerales><datosRegimenGeneral><impuesto><descripcionImpuesto>IVA</descripcionImpuesto></impuesto></datosRegimenGeneral></persona>"+
			"<persona><datosGenerales><tipoPersona>FISICA</tipoPersona></datosGenerales></persona>"+
			`<persona xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>`+persona(tercera), otra, cuit, tercera)
		want := []string{
			otra + ": Respuesta inválida de ARCA: falta getPersonaList_v2.personaListReturn.persona[0].datosRegimenGeneral.impuesto[0].idImpuesto",
			cuit + sinDatos, tercera,
		}
		if got := resumen(l); !slices.Equal(got, want) {
			t.Errorf("constancias: %q", got)
		}
	})
	t.Run("inexistente", func(t *testing.T) {
		l, _ := lista(t, "<persona><errorConstancia><error>No existe persona con ese Id</error><idPersona>"+cuit+"</idPersona></errorConstancia></persona>", cuit)
		if got := resumen(l); !slices.Equal(got, []string{cuit + ": No existe persona con ese Id"}) {
			t.Errorf("constancias: %q", got)
		}
	})
	t.Run("lo que no se pidió va al final", func(t *testing.T) {
		l, _ := lista(t, persona(tercera)+persona(cuit)+persona(cuit), cuit)
		if got := resumen(l); !slices.Equal(got, []string{cuit, tercera, cuit}) {
			t.Errorf("constancias: %q", got)
		}
	})
}

func TestPersonas(t *testing.T) {
	respuesta := func(method, inner string) arcatest.Reply {
		return respuesta(method, "<personaReturn>"+metadata+"<persona>"+inner+"</persona></personaReturn>")
	}
	c, _ := cliente(t, respuesta("getPersona", "<actividad><idActividad>561011</idActividad></actividad><categoria><estado>ACTIVO</estado><idCategoria>36</idCategoria><idImpuesto>20</idImpuesto></categoria>"+
		"<claveInactivaAsociada>20000000516</claveInactivaAsociada><domicilio><codPostal>05000</codPostal><datoAdicional>1E3</datoAdicional><idProvincia>3</idProvincia><orden>2</orden></domicilio>"+
		"<email><direccion>a@b.c</direccion></email><idPersona>"+cuit+"</idPersona><impuesto><estado>ACTIVO</estado><idImpuesto>30</idImpuesto></impuesto>"+
		"<numeroInscripcion>007</numeroInscripcion><porcentajeCapitalNacional>0</porcentajeCapitalNacional><regimen><idRegimen>214</idRegimen></regimen>"+
		"<relacion><idPersona>"+cuit+"</idPersona><idPersonaAsociada>20224107030</idPersonaAsociada></relacion><telefono><numero>0351155</numero></telefono><tipoPersona>FISICA</tipoPersona>"))
	a4, err := c.PersonaA4(t.Context(), cuit)
	if want := (&padron.PersonaA4{
		Actividades: []padron.Actividad{{IDActividad: "561011"}}, Categorias: []padron.CategoriaA4{{Estado: "ACTIVO", IDCategoria: 36, IDImpuesto: 20}},
		ClavesInactivasAsociadas: []string{"20000000516"},
		Domicilios:               []padron.DomicilioA4{{CodPostal: "05000", DatoAdicional: "1E3", IDProvincia: provincia(common.ProvinciaCordoba), Orden: 2}},
		Emails:                   []padron.EmailA4{{Direccion: "a@b.c"}}, IDPersona: cuit, Impuestos: []padron.ImpuestoA4{{Estado: "ACTIVO", IDImpuesto: 30}},
		NumeroInscripcion: "007", PorcentajeCapitalNacional: new(0.0), Regimenes: []padron.RegimenA4{{IDRegimen: 214}},
		Relaciones: []padron.RelacionA4{{IDPersona: cuit, IDPersonaAsociada: "20224107030"}}, Telefonos: []padron.TelefonoA4{{Numero: "0351155"}},
		TipoPersona: "FISICA", Metadata: meta,
	}); err != nil || !reflect.DeepEqual(a4, want) {
		t.Errorf("PersonaA4 = %+v, %v", a4, err)
	}

	c, _ = cliente(t, respuesta("getPersona", "<dependencia><descripcionDependencia>AGENCIA</descripcionDependencia><idDependencia>45</idDependencia></dependencia>"+
		"<domicilio><codPostal>1414</codPostal></domicilio><idActividadPrincipal>011119</idActividadPrincipal><idPersona>"+cuit+"</idPersona><tipoPersona>FISICA</tipoPersona>"))
	a10, err := c.PersonaA10(t.Context(), cuit)
	if want := (&padron.PersonaA10{
		Dependencia: &padron.Dependencia{DescripcionDependencia: "AGENCIA", IDDependencia: 45}, Domicilios: []padron.Domicilio{{CodPostal: "1414"}},
		IDActividadPrincipal: "011119", IDPersona: cuit, TipoPersona: "FISICA", Metadata: meta,
	}); err != nil || !reflect.DeepEqual(a10, want) {
		t.Errorf("PersonaA10 = %+v, %v", a10, err)
	}

	c, _ = cliente(t, respuesta("getPersonaV2", "<domicilio><direccion>AV SCALABRINI ORTIZ 500</direccion><idProvincia>0</idProvincia><numero>500</numero><piso>1.50</piso></domicilio>"+
		"<estadoClave>INACTIVO</estadoClave><idPersona>"+cuit+"</idPersona><mesCierre>6</mesCierre><tipoPersona>JURIDICA</tipoPersona>"))
	a13, err := c.PersonaA13(t.Context(), cuit)
	if want := (&padron.PersonaA13{
		Domicilios:  []padron.DomicilioA13{{Direccion: "AV SCALABRINI ORTIZ 500", IDProvincia: provincia(0), Numero: 500, Piso: "1.50"}},
		EstadoClave: padron.EstadoClaveInactivo, IDPersona: cuit, MesCierre: 6, TipoPersona: padron.TipoPersonaJuridica, Metadata: meta,
	}); err != nil || !reflect.DeepEqual(a13, want) {
		t.Errorf("PersonaA13 = %+v, %v", a13, err)
	}
}

func TestCUITsPorDocumento(t *testing.T) {
	const method = "getIdPersonaListByDocumento"
	c, _ := cliente(t, respuesta(method, "<idPersonaListReturn><idPersona>"+cuit+"</idPersona><idPersona>27111111117</idPersona>"+metadata+"</idPersonaListReturn>"),
		respuesta(method, "<idPersonaListReturn/>"))
	if l, err := c.CUITsPorDocumento(t.Context(), "11111111"); err != nil || !slices.Equal(l.Items, []string{cuit, "27111111117"}) || !reflect.DeepEqual(l.Metadata, meta) {
		t.Errorf("CUITsPorDocumento = %+v, %v", l, err)
	}
	if l, err := c.CUITsPorDocumento(t.Context(), "12345678901"); err != nil || len(l.Items) != 0 || l.Metadata != nil {
		t.Errorf("sin claves = %+v, %v", l, err)
	}
}

func TestParametros(t *testing.T) {
	const method = "getParameterCollectionByName"
	c, _ := cliente(t, respuesta(method, "<parameterCollectionReturn>"+metadata+"<parameterCollection><name>SUPA.X</name>"+
		"<parameterList><attributeList><name>ALICUOTA</name><value>10.50</value></attributeList><attributeList><name>VACIO</name><value/></attributeList>"+
		"<description>UNO</description><id>1E3</id></parameterList><parameterList><description/><id>007</id></parameterList></parameterCollection></parameterCollectionReturn>"),
		respuesta(method, "<parameterCollectionReturn><parameterCollection><name>SUPA.X</name></parameterCollection></parameterCollectionReturn>"))
	l, err := c.Parametros(t.Context(), " SUPA.X ")
	if want := []padron.Parametro{
		{ID: "1E3", Descripcion: "UNO", Atributos: []padron.Atributo{{Nombre: "ALICUOTA", Valor: "10.50"}, {Nombre: "VACIO"}}}, {ID: "007"},
	}; err != nil || !reflect.DeepEqual(l.Items, want) || !reflect.DeepEqual(l.Metadata, meta) {
		t.Errorf("Parametros = %+v, %v", l, err)
	}
	if l, err := c.Parametros(t.Context(), "SUPA.X"); err != nil || len(l.Items) != 0 {
		t.Errorf("vacía = %+v, %v", l, err)
	}
}

func TestStatus(t *testing.T) {
	tr := arcatest.NewTransportFunc(func(r *arcatest.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(r.URL, "A10"):
			return arcatest.StatusReply(503, "", nil)(r)
		case strings.Contains(r.Body, "token"):
			t.Error("dummy no lleva autenticación")
		}
		db := "OK"
		if strings.HasSuffix(r.URL, "A13") {
			db = "ERROR"
		}
		return respuesta("dummy", fmt.Sprintf("<return><appserver>OK</appserver><authserver>OK</authserver><dbserver>%s</dbserver></return>", db))(r)
	})
	c, err := padron.New(padron.Config{Config: config(tr)})
	if err != nil {
		t.Fatal(err)
	}
	s := c.Status(t.Context())
	if !s.Constancia.OK() || !s.A4.OK() || s.A10.OK() || s.A13.OK() || !s.A100.OK() {
		t.Errorf("Status = %+v", s)
	}
	if !errors.Is(s.A10.Err, common.ErrSoap) || s.A13.Server.DBServer != "ERROR" || s.A13.Err == nil {
		t.Errorf("servicios caídos: %+v, %+v", s.A10, s.A13)
	}
}

func TestContextoCancelado(t *testing.T) {
	c, tr := cliente(t, respuesta("getPersona", ""))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.PersonaA4(ctx, cuit); !errors.Is(err, context.Canceled) || len(tr.Calls()) != 0 {
		t.Errorf("contexto cancelado: %v", err)
	}
}
