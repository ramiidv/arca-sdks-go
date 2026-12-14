package common_test

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Los casos de testdata/referencia-ts.json salen de arca-sdks (TypeScript),
// con testdata/generar-referencia.mjs: Go tiene que dar exactamente lo mismo.

// resultadoTS es el resultado de una función de TS: el valor o el error.
type resultadoTS struct {
	OK      json.RawMessage `json:"ok"`
	Error   string          `json:"error"`
	Field   string          `json:"field"`
	Details []string        `json:"details"`
}

type referencia struct {
	Redondeo    [][4]float64         `json:"redondeo"`
	Fechas      [][4]json.RawMessage `json:"fechas"`
	Dias        [][3]json.RawMessage `json:"dias"`
	FechasTexto [][3]json.RawMessage `json:"fechasTexto"`
	CUIT        [][2]json.RawMessage `json:"cuit"`
	CBU         [][2]json.RawMessage `json:"cbu"`
	QR          [][3]json.RawMessage `json:"qr"`
	Alcanza     [][4]json.RawMessage `json:"alcanza"`
	Sumar       [][4]json.RawMessage `json:"sumar"`
}

func cargarReferencia(t *testing.T) referencia {
	t.Helper()
	data, err := os.ReadFile("testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	var r referencia
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func leer[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return v
}

// compararError controla que err sea el error de TS: mismo mensaje, campo y
// mensajes de detalle.
func compararError(t *testing.T, caso string, err error, ts resultadoTS) {
	t.Helper()
	var v *common.ValidationError
	if !errors.As(err, &v) {
		t.Errorf("%s: se esperaba el error de TS %q y Go dio %v", caso, ts.Error, err)
		return
	}
	var detalles []string
	for _, d := range v.Details {
		detalles = append(detalles, d.Message)
	}
	if v.Message != ts.Error || v.Field != ts.Field || !slices.Equal(detalles, ts.Details) {
		t.Errorf("%s:\n Go: %q %q %q\n TS: %q %q %q", caso, v.Message, v.Field, detalles, ts.Error, ts.Field, ts.Details)
	}
}

func TestParidadRedondeo(t *testing.T) {
	for _, c := range cargarReferencia(t).Redondeo {
		v, d := c[0], int(c[1])
		if got := common.RoundHalfUp(v, d); got != c[2] {
			t.Errorf("RoundHalfUp(%v, %d) = %v; TS %v", v, d, got, c[2])
		}
		if got := common.RoundHalfEven(v, d); got != c[3] {
			t.Errorf("RoundHalfEven(%v, %d) = %v; TS %v", v, d, got, c[3])
		}
	}
}

func TestParidadFechas(t *testing.T) {
	r := cargarReferencia(t)
	for _, c := range r.Fechas {
		ms := leer[int64](t, c[0])
		tm := time.UnixMilli(ms)
		if got, want := common.FechaDe(tm).String(), leer[string](t, c[1]); got != want {
			t.Errorf("FechaDe(%d) = %s; TS %s", ms, got, want)
		}
		if got, want := common.FormatDateTimeAR(tm, false), leer[string](t, c[2]); got != want {
			t.Errorf("FormatDateTimeAR(%d) = %s; TS %s", ms, got, want)
		}
		if got, want := common.FormatDateTimeAR(tm, true), leer[string](t, c[3]); got != want {
			t.Errorf("FormatDateTimeAR(%d, millis) = %s; TS %s", ms, got, want)
		}
	}
	for _, c := range r.Dias {
		a, _ := common.ParseFecha(leer[string](t, c[0]))
		b, _ := common.ParseFecha(leer[string](t, c[1]))
		got, err := common.DiasEntre(a, b)
		if want := leer[int](t, c[2]); err != nil || got != want {
			t.Errorf("DiasEntre(%s, %s) = %d, %v; TS %d", a, b, got, err, want)
		}
	}
	for _, c := range r.FechasTexto {
		s := leer[string](t, c[0])
		formato, parse := leer[resultadoTS](t, c[1]), leer[resultadoTS](t, c[2])
		f, err := common.ParseFecha(s)
		if formato.Error != "" {
			compararError(t, "ParseFecha("+s+")", err, formato)
			continue
		}
		if err != nil {
			t.Errorf("ParseFecha(%q): %v; TS la acepta", s, err)
			continue
		}
		if got, want := f.String(), leer[string](t, formato.OK); got != want {
			t.Errorf("ParseFecha(%q).String() = %s; TS %s", s, got, want)
		}
		if got, want := f.Time().UTC().Format("2006-01-02T15:04:05.000Z"), leer[string](t, parse.OK); got != want {
			t.Errorf("ParseFecha(%q).Time() = %s; TS %s", s, got, want)
		}
	}
}

func TestParidadCUITyCBU(t *testing.T) {
	r := cargarReferencia(t)
	casos := []struct {
		nombre string
		lista  [][2]json.RawMessage
		fn     func(string) (string, error)
	}{
		{"ValidateCUIT", r.CUIT, common.ValidateCUIT},
		{"ValidateCBU", r.CBU, common.ValidateCBU},
	}
	for _, c := range casos {
		for _, caso := range c.lista {
			s, ts := leer[string](t, caso[0]), leer[resultadoTS](t, caso[1])
			got, err := c.fn(s)
			nombre := c.nombre + "(" + s + ")"
			if ts.Error != "" {
				compararError(t, nombre, err, ts)
				continue
			}
			if want := leer[string](t, ts.OK); err != nil || got != want {
				t.Errorf("%s = %q, %v; TS %q", nombre, got, err, want)
			}
		}
	}
}

// entradaQR es QRInput de TS tal como quedó en la referencia.
type entradaQR struct {
	Fecha      string  `json:"fecha"`
	CUIT       string  `json:"cuit"`
	PtoVta     int     `json:"ptoVta"`
	TipoCmp    int     `json:"tipoCmp"`
	NroCmp     int64   `json:"nroCmp"`
	Importe    float64 `json:"importe"`
	Moneda     string  `json:"moneda"`
	Ctz        float64 `json:"ctz"`
	TipoDocRec *int    `json:"tipoDocRec"`
	NroDocRec  string  `json:"nroDocRec"`
	TipoCodAut string  `json:"tipoCodAut"`
	CodAut     string  `json:"codAut"`
}

func TestParidadQR(t *testing.T) {
	for _, c := range cargarReferencia(t).QR {
		in := leer[entradaQR](t, c[0])
		base, ts := leer[string](t, c[1]), leer[resultadoTS](t, c[2])
		fecha, err := common.ParseFecha(in.Fecha)
		if err != nil {
			t.Fatal(err)
		}
		got, err := common.GenerarURLQR(common.QRInput{
			Fecha: fecha, CUIT: in.CUIT, PtoVta: in.PtoVta, TipoCmp: in.TipoCmp, NroCmp: in.NroCmp,
			Importe: in.Importe, Moneda: in.Moneda, Ctz: in.Ctz, TipoDocRec: in.TipoDocRec,
			NroDocRec: in.NroDocRec, TipoCodAut: in.TipoCodAut, CodAut: in.CodAut,
		}, &common.QROptions{BaseURL: base})
		nombre := "GenerarURLQR(" + string(c[0]) + ")"
		if ts.Error != "" {
			compararError(t, nombre, err, ts)
			continue
		}
		if want := leer[string](t, ts.OK); err != nil || got != want {
			t.Errorf("%s:\n Go: %s %v\n TS: %s", nombre, got, err, want)
		}
	}
}

type tributoTS struct {
	Codigo  *int    `json:"codigo"`
	Importe float64 `json:"importe"`
}

func TestParidadNormativa(t *testing.T) {
	r := cargarReferencia(t)
	for _, c := range r.Alcanza {
		total, cotiz, tope := leer[float64](t, c[0]), leer[float64](t, c[1]), leer[float64](t, c[2])
		if got, want := common.AlcanzaMontoIdentificacion(total, cotiz, tope), leer[bool](t, c[3]); got != want {
			t.Errorf("AlcanzaMontoIdentificacion(%v, %v, %v) = %v; TS %v", total, cotiz, tope, got, want)
		}
	}
	for _, c := range r.Sumar {
		ivas := leer[[]float64](t, c[0])
		var tributos []common.TributoImporte
		for _, tr := range leer[[]tributoTS](t, c[1]) {
			tributos = append(tributos, common.TributoImporte{Codigo: tr.Codigo, Importe: tr.Importe})
		}
		codigos := leer[[]int](t, c[2]) // null queda nil: los códigos por defecto
		if string(c[2]) != "null" && codigos == nil {
			codigos = []int{}
		}
		want := leer[struct {
			IVA   float64 `json:"ivaContenido"`
			Otros float64 `json:"otrosImpuestosNacionalesIndirectos"`
		}](t, c[3])
		got := common.SumarTransparenciaFiscal(ivas, tributos, codigos)
		if got.IVAContenido != want.IVA || got.OtrosImpuestosNacionalesIndirectos != want.Otros {
			t.Errorf("SumarTransparenciaFiscal(%s, %s, %s) = %+v; TS %+v", c[0], c[1], c[2], got, want)
		}
	}
}
