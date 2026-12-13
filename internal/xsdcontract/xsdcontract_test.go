package xsdcontract_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/xsdcontract"
)

const wsdl = `<?xml version="1.0"?>
<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:tns="urn:t">
  <wsdl:types>
    <xs:schema targetNamespace="urn:t">
      <xs:element name="autorizar">
        <xs:complexType><xs:sequence>
          <xs:element name="auth" type="tns:Auth"/>
          <xs:element name="comprobante" type="tns:Comprobante"/>
        </xs:sequence></xs:complexType>
      </xs:element>
      <xs:complexType name="Auth"><xs:sequence>
        <xs:element name="token" type="xs:string"/>
        <xs:element name="sign" type="xs:string"/>
      </xs:sequence></xs:complexType>
      <xs:complexType name="Base"><xs:sequence>
        <xs:element name="ptoVta" type="xs:int"/>
      </xs:sequence></xs:complexType>
      <xs:complexType name="Comprobante"><xs:complexContent><xs:extension base="tns:Base"><xs:sequence>
        <xs:element name="importe" type="xs:decimal"/>
        <xs:element name="obs" type="xs:string" minOccurs="0"/>
        <xs:element name="items" type="tns:ArrayItems" minOccurs="0"/>
        <xs:element name="tributo" type="tns:Tributo" minOccurs="0" maxOccurs="unbounded"/>
      </xs:sequence></xs:extension></xs:complexContent></xs:complexType>
      <xs:complexType name="ArrayItems"><xs:sequence>
        <xs:element name="item" type="tns:Item" maxOccurs="unbounded"/>
      </xs:sequence></xs:complexType>
      <xs:complexType name="Item"><xs:sequence>
        <xs:element name="codigo" type="xs:string"/>
      </xs:sequence></xs:complexType>
      <xs:complexType name="Tributo"><xs:choice>
        <xs:element name="a" type="xs:string"/>
        <xs:element name="b" type="xs:string"/>
      </xs:choice></xs:complexType>
      <xs:complexType name="SinOrden"><xs:all>
        <xs:element name="x" type="xs:string"/>
        <xs:element name="y" type="xs:string"/>
      </xs:all></xs:complexType>
      <xs:complexType name="Grupos"><xs:sequence>
        <xs:sequence minOccurs="0"><xs:element name="p" type="xs:string"/></xs:sequence>
        <xs:element name="q" type="xs:string" maxOccurs="3"/>
      </xs:sequence></xs:complexType>
      <xs:complexType name="Nodo"><xs:sequence>
        <xs:element name="hijo" type="tns:Nodo" minOccurs="0" maxOccurs="unbounded"/>
      </xs:sequence></xs:complexType>
    </xs:schema>
  </wsdl:types>
</wsdl:definitions>`

type (
	auth struct {
		Token string `xml:"token"`
		Sign  string `xml:"sign"`
	}
	soloToken struct {
		Token string `xml:"token"`
	}
	item struct {
		Codigo string `xml:"codigo"`
	}
	tributo struct {
		A string `xml:"a" arca:"opt"`
		B string `xml:"b" arca:"opt"`
	}
	comprobante struct {
		PtoVta   int       `xml:"ptoVta"`
		Importe  float64   `xml:"importe" arca:"dec=2"`
		Obs      string    `xml:"obs" arca:"opt"`
		Items    []item    `xml:"items>item" arca:"opt"`
		Tributos []tributo `xml:"tributo" arca:"opt,choice"`
	}
	autorizar struct {
		Auth        auth        `xml:"auth"`
		Comprobante comprobante `xml:"comprobante"`
	}
	nodo struct {
		Hijos []nodo `xml:"hijo" arca:"opt"`
	}
)

func load(t *testing.T, docs ...string) *xsdcontract.Types {
	t.Helper()
	types, err := xsdcontract.Load(docs...)
	if err != nil {
		t.Fatal(err)
	}
	return types
}

// check compara las diferencias con want. Un want que termina en "…" es un
// prefijo.
func check(t *testing.T, types *xsdcontract.Types, v any, name string, dir xsdcontract.Direction, ignore []string, want ...string) {
	t.Helper()
	got := types.Check(reflect.TypeOf(v), name, dir, ignore...)
	ok := len(got) == len(want)
	for i := 0; ok && i < len(want); i++ {
		prefix, partial := strings.CutSuffix(want[i], "…")
		ok = got[i] == want[i] || partial && strings.HasPrefix(got[i], prefix)
	}
	if !ok {
		t.Errorf("%s:\n%s\nse esperaba:\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestCheck(t *testing.T) {
	const req, resp = xsdcontract.Request, xsdcontract.Response
	types := load(t, wsdl)

	// Herencia, contenedor, choice y nombres de campo distintos al del XML.
	check(t, types, autorizar{}, "autorizar", req, nil)
	check(t, types, nodo{}, "Nodo", req, nil)

	// Reordenado y renombrado.
	check(t, types, struct {
		Sign  string `xml:"sign"`
		Token string `xml:"token"`
		Firma string `xml:"firma" arca:"opt"`
	}{}, "Auth", req, nil,
		"Auth.token: en el XSD va antes que sign",
		"Auth.firma: no existe en el XSD (elementos: token, sign)")

	// Faltante, salvo que se omita a propósito.
	falta := "Auth.sign: obligatorio en el XSD (minOccurs=1) y no está en el struct"
	check(t, types, soloToken{}, "Auth", req, nil, falta)
	check(t, types, soloToken{}, "Auth", req, []string{"sign"})
	check(t, types, soloToken{}, "Auth", resp, nil)
	anidado := struct {
		Auth        soloToken   `xml:"auth"`
		Comprobante comprobante `xml:"comprobante"`
	}{}
	check(t, types, anidado, "autorizar", req, []string{"auth.sign"})
	check(t, types, anidado, "autorizar", req, []string{"sign"}, "autorizar."+strings.Replace(falta, "Auth", "auth", 1))

	// Un obligatorio no puede ser opcional en un request. En una respuesta se
	// puede exigir uno que el XSD no exige.
	check(t, types, struct {
		Token string `xml:"token" arca:"opt"`
		Sign  string `xml:"sign"`
	}{}, "Auth", req, nil, "Auth.token: obligatorio en el XSD pero opcional en el struct")
	check(t, types, struct {
		Obs string `xml:"obs" arca:"req"`
	}{}, "Comprobante", resp, nil)

	// Cardinalidad.
	check(t, types, struct {
		PtoVta  []int    `xml:"ptoVta"`
		Importe float64  `xml:"importe" arca:"dec=2"`
		Tributo *tributo `xml:"tributo" arca:"choice"`
	}{}, "Comprobante", resp, nil,
		"Comprobante.ptoVta: es una lista en el struct pero no se repite en el XSD (maxOccurs=1)",
		"Comprobante.tributo: se repite en el XSD (maxOccurs=unbounded) pero no es una lista en el struct")
	check(t, types, struct {
		Q string `xml:"q"`
	}{}, "Grupos", req, nil, "Grupos.q: se repite en el XSD (maxOccurs=3) pero no es una lista en el struct")

	// xsd:all no exige orden, pero sí los obligatorios.
	// Un grupo con minOccurs=0 no tiene obligatorios.
	check(t, types, struct {
		Q []string `xml:"q"`
	}{}, "Grupos", req, nil)
	check(t, types, struct {
		Y string `xml:"y"`
		X string `xml:"x"`
	}{}, "SinOrden", req, nil)
	check(t, types, struct {
		Y string `xml:"y"`
	}{}, "SinOrden", req, nil, "SinOrden.x: obligatorio en el XSD (minOccurs=1) y no está en el struct")

	// choice.
	check(t, types, struct {
		Tributo []struct {
			A string `xml:"a" arca:"opt"`
		} `xml:"tributo"`
	}{}, "Comprobante", resp, nil, "Comprobante.tributo: es un xsd:choice en el XSD; usar la opción choice")
	check(t, types, struct {
		Items []struct {
			Codigo string `xml:"codigo" arca:"opt"`
		} `xml:"items>item" arca:"choice"`
	}{}, "Comprobante", resp, nil, "Comprobante.items: tiene la opción choice pero no es un xsd:choice en el XSD")

	// Contenedores y tipos.
	check(t, types, struct {
		Auth []string `xml:"auth>token"`
	}{}, "autorizar", resp, nil, "autorizar.auth.token: es una lista en el struct pero no se repite en el XSD")
	check(t, types, struct {
		Items []item `xml:"items>detalle"`
	}{}, "Comprobante", resp, nil, "Comprobante.items: el contenedor no tiene el elemento detalle en el XSD")
	check(t, types, struct {
		Auth string `xml:"auth"`
	}{}, "autorizar", resp, nil, "autorizar.auth: es un tipo complejo en el XSD pero un escalar en el struct")
	check(t, types, struct {
		Token item `xml:"token"`
	}{}, "Auth", resp, nil, "Auth.token: es un struct pero en el XSD es un tipo simple")

	check(t, types, struct{}{}, "NoExiste", req, nil, "NoExiste: no existe en el XSD")
	check(t, types, struct {
		F float64 `xml:"f"`
	}{}, "Auth", req, nil, "schema: …")
}

func TestHerenciaEnTiposAnonimos(t *testing.T) {
	types := load(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:tns="urn:t">
      <xs:element name="consultar"><xs:complexType><xs:sequence>
        <xs:element name="filtro"><xs:complexType><xs:complexContent><xs:extension base="tns:Base"><xs:sequence>
          <xs:element name="nro" type="xs:long"/>
        </xs:sequence></xs:extension></xs:complexContent></xs:complexType></xs:element>
      </xs:sequence></xs:complexType></xs:element>
    </xs:schema>`, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
      <xs:complexType name="Base"><xs:sequence><xs:element name="ptoVta" type="xs:int"/></xs:sequence></xs:complexType>
    </xs:schema>`)
	check(t, types, struct {
		Filtro struct {
			PtoVta int `xml:"ptoVta"`
			Nro    int `xml:"nro"`
		} `xml:"filtro"`
	}{}, "consultar", xsdcontract.Request, nil)
}

func TestRef(t *testing.T) {
	types := load(t, `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:tns="urn:r" targetNamespace="urn:r">
  <xs:element name="item">
    <xs:complexType><xs:sequence><xs:element name="codigo" type="xs:string"/></xs:sequence></xs:complexType>
  </xs:element>
  <xs:complexType name="Pedido"><xs:sequence>
    <xs:element name="numero" type="xs:int"/>
    <xs:element ref="tns:item" maxOccurs="unbounded"/>
  </xs:sequence></xs:complexType>
</xs:schema>`)
	check(t, types, struct {
		Numero int    `xml:"numero"`
		Item   []item `xml:"item"`
	}{}, "Pedido", xsdcontract.Request, nil)
	check(t, types, struct {
		Numero int `xml:"numero"`
		Item   []struct {
			Code string `xml:"code"`
		} `xml:"item"`
	}{}, "Pedido", xsdcontract.Request, nil,
		"Pedido.item.code: no existe en el XSD…",
		"Pedido.item.codigo: obligatorio en el XSD (minOccurs=1) y no está en el struct")
}

func TestLoadInvalido(t *testing.T) {
	for _, doc := range []string{
		"<a/>", "no es xml",
		`<xs:schema xmlns:xs="x"><xs:complexType name="T"><xs:sequence><xs:element name="a" maxOccurs="x"/></xs:sequence></xs:complexType></xs:schema>`,
	} {
		if _, err := xsdcontract.Load(doc); err == nil {
			t.Errorf("sin error: %s", doc)
		}
	}
}
