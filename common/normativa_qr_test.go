package common_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

func TestRedondeo(t *testing.T) {
	for _, c := range []struct {
		v        float64
		d        int
		up, even float64
	}{
		{8.575, 2, 8.58, 8.58},
		{8.565, 2, 8.57, 8.56},
		{2.675, 2, 2.68, 2.68},
		{1.005, 2, 1.01, 1},
		{-8.565, 2, -8.57, -8.56},
		{-0.001, 2, 0, 0},
		{0.5, 0, 1, 0},
		{1.5, 0, 2, 2},
		{2.5, 0, 3, 2},
		{math.Inf(1), 2, math.Inf(1), math.Inf(1)},
	} {
		if got := common.RoundHalfUp(c.v, c.d); got != c.up {
			t.Errorf("RoundHalfUp(%v, %d) = %v; se esperaba %v", c.v, c.d, got, c.up)
		}
		if got := common.RoundHalfEven(c.v, c.d); got != c.even {
			t.Errorf("RoundHalfEven(%v, %d) = %v; se esperaba %v", c.v, c.d, got, c.even)
		}
	}
	if math.Signbit(common.RoundHalfEven(-0.001, 2)) || math.Signbit(common.RoundHalfUp(-0.001, 2)) {
		t.Error("el resultado 0 no lleva signo")
	}
	if !math.IsNaN(common.RoundHalfEven(math.NaN(), 2)) {
		t.Error("NaN")
	}
}

func TestMontoIdentificacion(t *testing.T) {
	tope := float64(common.MontoIdentificacionConsumidorFinal)
	for _, c := range []struct {
		total, cotiz, tope float64
		want               bool
	}{
		{10_000_000, 1, tope, true},
		{9_999_999.99, 1, tope, false},
		{9999.99, 1000.000999, 10_000_000, false}, // 9_999_999.98999…: no alcanza aunque redondeado sí
		{0.1, 3, 0.3, true},                       // en coma flotante 0.1 × 3 es 0.30000000000000004
		{10_000, 999.999999, 10_000_000, false},
		{10_000, 1000, 10_000_000, true},
		{1e12, 1, math.Inf(1), false},
		{math.NaN(), 1, 1, false},
		{1, math.NaN(), 1, false},
	} {
		if got := common.AlcanzaMontoIdentificacion(c.total, c.cotiz, c.tope); got != c.want {
			t.Errorf("AlcanzaMontoIdentificacion(%v, %v, %v) = %v", c.total, c.cotiz, c.tope, got)
		}
	}
	if common.ErrorMontoIdentificacion(1) != nil || common.ErrorMontoIdentificacion(math.Inf(1)) != nil {
		t.Error("topes válidos")
	}
	for _, v := range []float64{0, -1, math.NaN()} {
		if d := common.ErrorMontoIdentificacion(v); d == nil || d.Field != "montoIdentificacionConsumidorFinal" {
			t.Errorf("tope %v: %+v", v, d)
		}
	}
}

func TestTransparenciaFiscal(t *testing.T) {
	if got := common.TributosTransparenciaFiscal(); len(got) != 2 || got[0] != 1 || got[1] != 4 {
		t.Error(got)
	}
	cod := func(n int) *int { return &n }
	r := common.SumarTransparenciaFiscal(
		[]float64{0.1, 0.2, 1.005},
		[]common.TributoImporte{{Codigo: cod(1), Importe: 10.015}, {Codigo: cod(2), Importe: 99}, {Codigo: cod(4), Importe: 0.1}, {Importe: 50}},
		nil,
	)
	if r.IVAContenido != 1.3 || r.OtrosImpuestosNacionalesIndirectos != 10.12 {
		t.Errorf("%+v", r)
	}
	tributos := []common.TributoImporte{{Codigo: cod(1), Importe: 5}, {Codigo: cod(7), Importe: 3}}
	if got := common.SumarTransparenciaFiscal(nil, tributos, []int{7}).OtrosImpuestosNacionalesIndirectos; got != 3 {
		t.Error(got)
	}
	if got := common.SumarTransparenciaFiscal(nil, tributos, []int{}).OtrosImpuestosNacionalesIndirectos; got != 0 {
		t.Error("lista vacía:", got)
	}
}

func baseQR(t *testing.T) common.QRInput {
	tipo := 99
	return common.QRInput{
		Fecha: fecha(t, "2026-03-28"), CUIT: "20123456786", PtoVta: 1, TipoCmp: 6, NroCmp: 150,
		Importe: 121, Moneda: "PES", Ctz: 1, TipoDocRec: &tipo, NroDocRec: "0", CodAut: "74512345678901",
	}
}

func jsonQR(t *testing.T, url string) string {
	t.Helper()
	_, p, ok := strings.Cut(url, "?p=")
	if !ok {
		t.Fatal(url)
	}
	b, err := base64.StdEncoding.DecodeString(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGenerarURLQR(t *testing.T) {
	url, err := common.GenerarURLQR(baseQR(t), nil)
	if err != nil || !strings.HasPrefix(url, common.QRURL+"?p=") {
		t.Fatal(url, err)
	}
	want := `{"ver":1,"fecha":"2026-03-28","cuit":20123456786,"ptoVta":1,"tipoCmp":6,"nroCmp":150,"importe":121,"moneda":"PES","ctz":1,"tipoDocRec":99,"nroDocRec":0,"tipoCodAut":"E","codAut":74512345678901}`
	if got := jsonQR(t, url); got != want {
		t.Errorf("\n%s\n%s", got, want)
	}
	if !json.Valid([]byte(want)) {
		t.Error("JSON inválido")
	}
}

func TestGenerarURLQREjemploDeLaEspecificacion(t *testing.T) {
	tipo := 80
	url, err := common.GenerarURLQR(common.QRInput{
		Fecha: fecha(t, "20201013"), CUIT: "30-00000000-7", PtoVta: 10, TipoCmp: 1, NroCmp: 94,
		Importe: 12100, Moneda: "DOL", Ctz: 65, TipoDocRec: &tipo, NroDocRec: "20000000001", CodAut: "70417054367476",
	}, &common.QROptions{BaseURL: "https://www.afip.gob.ar/fe/qr/"})
	// Texto codificado del ejemplo oficial (sin los saltos de línea del PDF).
	want := "https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjEsImZlY2hhIjoiMjAyMC0xMC0xMyIsImN1aXQiOjMwMDAwMDAwMDA3LCJwdG9WdGEiOjEwLCJ0aXBvQ21wIjoxLCJucm9DbXAiOjk0LCJpbXBvcnRlIjoxMjEwMCwibW9uZWRhIjoiRE9MIiwiY3R6Ijo2NSwidGlwb0RvY1JlYyI6ODAsIm5yb0RvY1JlYyI6MjAwMDAwMDAwMDEsInRpcG9Db2RBdXQiOiJFIiwiY29kQXV0Ijo3MDQxNzA1NDM2NzQ3Nn0="
	if err != nil || url != want {
		t.Errorf("%s %v", url, err)
	}
}

func TestGenerarURLQRCasos(t *testing.T) {
	sin := baseQR(t)
	sin.TipoDocRec, sin.NroDocRec = nil, "   "
	url, _ := common.GenerarURLQR(sin, nil)
	if j := jsonQR(t, url); strings.Contains(j, "DocRec") {
		t.Error("sin receptor:", j)
	}
	c := baseQR(t)
	c.TipoCodAut, c.CodAut, c.Importe, c.Ctz = "A", "04512345678901", 1.005, 1234.5678905
	url, _ = common.GenerarURLQR(c, nil)
	j := jsonQR(t, url)
	for _, parte := range []string{`"tipoCodAut":"A"`, `"codAut":4512345678901`, `"importe":1,`, `"ctz":1234.56789,`} {
		if !strings.Contains(j, parte) {
			t.Errorf("falta %s en %s", parte, j)
		}
	}
	c = baseQR(t)
	c.NroDocRec = "12345678901234567890"
	url, _ = common.GenerarURLQR(c, nil)
	if j := jsonQR(t, url); !strings.Contains(j, `"nroDocRec":12345678901234567890,`) {
		t.Error(j)
	}
	c.NroDocRec = "0020"
	url, _ = common.GenerarURLQR(c, nil)
	if j := jsonQR(t, url); !strings.Contains(j, `"nroDocRec":20,`) {
		t.Error(j)
	}
}

func TestGenerarURLQRErrores(t *testing.T) {
	mal := map[string]func(*common.QRInput){
		"fecha":      func(q *common.QRInput) { q.Fecha = common.Fecha{} },
		"codAut":     func(q *common.QRInput) { q.CodAut = "123" },
		"cuit":       func(q *common.QRInput) { q.CUIT = "20123456789" },
		"ptoVta":     func(q *common.QRInput) { q.PtoVta = 100000 },
		"tipoCmp":    func(q *common.QRInput) { q.TipoCmp = 1000 },
		"nroCmp":     func(q *common.QRInput) { q.NroCmp = 100000000 },
		"moneda":     func(q *common.QRInput) { q.Moneda = "DOLAR" },
		"tipoCodAut": func(q *common.QRInput) { q.TipoCodAut = "X" },
		"nroDocRec":  func(q *common.QRInput) { q.NroDocRec = "1e5" },
		"tipoDocRec": func(q *common.QRInput) { v := 100; q.TipoDocRec = &v },
		"importe":    func(q *common.QRInput) { q.Importe = 1e13 },
		"ctz":        func(q *common.QRInput) { q.Ctz = 0.0000001 },
	}
	for campo, cambiar := range mal {
		in := baseQR(t)
		cambiar(&in)
		_, err := common.GenerarURLQR(in, nil)
		var v *common.ValidationError
		if !errors.As(err, &v) || v.Field != campo {
			t.Errorf("%s: %v", campo, err)
		}
	}
}

func TestEventos(t *testing.T) {
	var recibidos []string
	h := func(e common.Event) { recibidos = append(recibidos, e.Type()) }
	for _, e := range []common.Event{
		common.LoginEvent{}, common.CacheHitEvent{}, common.ClockSkewEvent{}, common.StorageErrorEvent{},
		common.RequestStartEvent{}, common.RequestEndEvent{}, common.RequestRetryEvent{}, common.RequestErrorEvent{},
	} {
		common.Emit(h, e)
	}
	want := "auth:login auth:cache-hit auth:clock-skew auth:storage-error request:start request:end request:retry request:error"
	if got := strings.Join(recibidos, " "); got != want {
		t.Error(got)
	}
	common.Emit(nil, common.LoginEvent{})
	common.Emit(func(common.Event) { panic("handler con errores") }, common.LoginEvent{}) // no corta nada
}

func TestQREscapaComoJSONStringify(t *testing.T) {
	for moneda, want := range map[string]string{
		"a\"b":    `"moneda":"a\"b"`,
		"a\\b":    `"moneda":"a\\b"`,
		"\b\f\r":  `"moneda":"\b\f\r"`,
		"\t\x01x": `"moneda":"\t\u0001x"`,
		"<&>":     `"moneda":"<&>"`,
		"€ab":     `"moneda":"€ab"`,
		"\x7fab":  "\"moneda\":\"\x7fab\"",
	} {
		in := baseQR(t)
		in.Moneda = moneda
		url, err := common.GenerarURLQR(in, nil)
		if err != nil {
			t.Fatalf("%q: %v", moneda, err)
		}
		if j := jsonQR(t, url); !strings.Contains(j, want) {
			t.Errorf("%q: %s", moneda, j)
		}
	}
	in := baseQR(t)
	in.Moneda = "a\xffb"
	if _, err := common.GenerarURLQR(in, nil); err == nil {
		t.Error("UTF-8 inválido en moneda")
	}
}

func TestServiceEndpointsYCentinelas(t *testing.T) {
	e := common.ServiceEndpoints{Testing: "https://homo", Production: "https://prod"}
	if e.URL(true) != "https://prod" || e.URL(false) != "https://homo" {
		t.Error("ServiceEndpoints.URL")
	}
	if common.ErrAuth.Error() != "ARCA_AUTH_ERROR" || common.ErrArca.Error() != "ARCA_ERROR" {
		t.Error("texto de los centinelas")
	}
}
