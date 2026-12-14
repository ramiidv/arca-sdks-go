package empleados

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Los casos de testdata/referencia-ts.json son resultados del SDK de
// TypeScript, que es la referencia (ver generar-referencia.mjs).

type referencia struct {
	Hoy          common.Fecha
	Diseno       []Campo
	Obligatorios map[Movimiento][]string
	Lineas       []struct {
		R            Registro
		F            Formato
		Linea        string
		Field, Error string
		Desde, Hasta int
	}
	Validaciones []struct {
		R       Registro
		F       Formato
		Error   string
		Details [][2]string
	}
	Archivos []struct {
		Registros   []Registro
		F           Formato
		SoloFormato bool
		Base64      []byte
	}
}

func cargarReferencia(t *testing.T) referencia {
	t.Helper()
	b, err := os.ReadFile("testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields() // un campo mal leído no puede pasar inadvertido
	var ref referencia
	if err := d.Decode(&ref); err != nil {
		t.Fatal(err)
	}
	return ref
}

// redondeadoPorTS dice si r tiene una retribución con decimales de más que TS
// redondea al centavo. En Go es un error: es una diferencia buscada. Devuelve el
// registro con el importe ya redondeado, para comparar el resto con TS.
func redondeadoPorTS(r Registro) (Registro, bool) {
	if r.Retribucion == nil || *r.Retribucion < 0 {
		return r, false
	}
	v := *r.Retribucion
	centavos := math.Round(v * 100)
	if math.Abs(v*100-centavos) > 1e-6*max(1, v*100) || v == centavos/100 {
		return r, false
	}
	r.Retribucion = new(centavos / 100)
	return r, true
}

func importe(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func TestParidadDiseno(t *testing.T) {
	ref := cargarReferencia(t)
	if got := Diseno(); !slices.Equal(got, ref.Diseno) {
		t.Errorf("Diseno:\n  Go %v\n  TS %v", got, ref.Diseno)
	}
	for m, want := range ref.Obligatorios {
		if got := CamposObligatorios(m); !slices.Equal(got, want) {
			t.Errorf("CamposObligatorios(%s) = %v, TS %v", m, got, want)
		}
	}
	if len(ref.Obligatorios) != 5 {
		t.Errorf("%d movimientos", len(ref.Obligatorios))
	}
}

func TestParidadLineas(t *testing.T) {
	ok, redondeados := 0, 0
	for i, c := range cargarReferencia(t).Lineas {
		r, redondeado := redondeadoPorTS(c.R)
		if redondeado {
			redondeados++
			if _, err := c.R.Linea(c.F); err == nil {
				t.Errorf("caso %d: una retribución de %v no es un error", i, *c.R.Retribucion)
			}
			c.Error = strings.Replace(c.Error, importe(*c.R.Retribucion)+" ocupa", importe(*r.Retribucion)+" ocupa", 1)
		}
		got, err := r.Linea(c.F)
		if c.Error == "" {
			ok++
			if err != nil || got != c.Linea {
				t.Errorf("caso %d: %v\n  Go %q\n  TS %q", i, err, got, c.Linea)
			}
			continue
		}
		e, isSerial := errors.AsType[*SerializationError](err)
		if !isSerial || e.Field != c.Field || e.Message != c.Error || e.Desde != c.Desde || e.Hasta != c.Hasta {
			t.Errorf("caso %d:\n  Go %v\n  TS %s", i, err, c.Error)
		}
	}
	if ok < 300 || redondeados < 30 {
		t.Errorf("solo %d casos válidos y %d redondeados", ok, redondeados)
	}
}

func TestParidadValidaciones(t *testing.T) {
	ref := cargarReferencia(t)
	ok := 0
	for i, c := range ref.Validaciones {
		r, redondeado := redondeadoPorTS(c.R)
		if redondeado {
			if c.R.Validar(c.F, ref.Hoy) == nil {
				t.Errorf("caso %d: una retribución de %v no es un error", i, *c.R.Retribucion)
			}
			antes, despues := importe(*c.R.Retribucion)+" ocupa", importe(*r.Retribucion)+" ocupa"
			c.Error = strings.Replace(c.Error, antes, despues, 1)
			for k := range c.Details {
				c.Details[k][1] = strings.Replace(c.Details[k][1], antes, despues, 1)
			}
		}
		err := r.Validar(c.F, ref.Hoy)
		if c.Error == "" {
			ok++
			if err != nil {
				t.Errorf("caso %d: %v", i, err)
			}
			continue
		}
		var got [][2]string
		for _, d := range detalles(t, err) {
			got = append(got, [2]string{d.Field, d.Message})
		}
		if err.Error() != c.Error || !slices.Equal(got, c.Details) {
			t.Errorf("caso %d:\n  Go %v\n  TS %v", i, err, c.Error)
		}
	}
	if ok < 30 {
		t.Errorf("solo %d casos válidos", ok)
	}
}

func TestParidadArchivos(t *testing.T) {
	ref := cargarReferencia(t)
	for i, c := range ref.Archivos {
		a := New(Config{SoloFormato: c.SoloFormato, FechaReferencia: ref.Hoy, Formato: c.F})
		for k, r := range c.Registros {
			c.Registros[k], _ = redondeadoPorTS(r)
		}
		if err := a.Novedades(c.Registros); err != nil {
			t.Errorf("caso %d: %v", i, err)
			continue
		}
		if got, err := a.Generar(); err != nil || !bytes.Equal(got, c.Base64) {
			t.Errorf("caso %d: %v\n  Go %q\n  TS %q", i, err, got, c.Base64)
		}
	}
	if len(ref.Archivos) < 50 {
		t.Errorf("solo %d archivos", len(ref.Archivos))
	}
}
