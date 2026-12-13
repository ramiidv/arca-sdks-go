package js

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
)

type referencia struct {
	Number []struct {
		S string `json:"s"`
		N any    `json:"n"`
	} `json:"number"`
	String []struct {
		Bits string `json:"bits"`
		S    string `json:"s"`
	} `json:"string"`
	Len16 []struct {
		S string `json:"s"`
		N int    `json:"n"`
		Q string `json:"q"`
	} `json:"len16"`
	ToFixed []struct {
		Bits string `json:"bits"`
		D    int    `json:"d"`
		S    string `json:"s"`
	} `json:"toFixed"`
}

func cargar(t *testing.T) referencia {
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

func TestNumberParidad(t *testing.T) {
	r := cargar(t)
	if len(r.Number) < 3000 {
		t.Fatalf("referencia con %d casos", len(r.Number))
	}
	for _, c := range r.Number {
		got := Number(c.S)
		var want float64
		switch x := c.N.(type) {
		case float64:
			want = x
		case string:
			switch x {
			case "NaN":
				want = math.NaN()
			case "Infinity":
				want = math.Inf(1)
			case "-Infinity":
				want = math.Inf(-1)
			case "-0":
				want = math.Copysign(0, -1)
			}
		}
		if math.IsNaN(want) {
			if !math.IsNaN(got) {
				t.Errorf("Number(%q) = %v, TS da NaN", c.S, got)
			}
			continue
		}
		if got != want || math.Signbit(got) != math.Signbit(want) {
			t.Errorf("Number(%q) = %v, TS da %v", c.S, got, want)
		}
	}
}

func TestFormatNumberParidad(t *testing.T) {
	r := cargar(t)
	for _, c := range r.String {
		bits, err := strconv.ParseUint(c.Bits, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		v := math.Float64frombits(bits)
		if got := FormatNumber(v); got != c.S {
			t.Errorf("FormatNumber(%v) = %q, TS da %q", v, got, c.S)
		}
	}
}

func TestLen16YQuoteParidad(t *testing.T) {
	r := cargar(t)
	for _, c := range r.Len16 {
		if got := Len16(c.S); got != c.N {
			t.Errorf("Len16(%q) = %d, TS da %d", c.S, got, c.N)
		}
		if got := Quote(c.S); got != c.Q {
			t.Errorf("Quote(%q) = %s, TS da %s", c.S, got, c.Q)
		}
	}
}

func TestToFixedParidad(t *testing.T) {
	r := cargar(t)
	if len(r.ToFixed) == 0 {
		t.Fatal("la referencia no tiene casos de toFixed")
	}
	for _, c := range r.ToFixed {
		bits, err := strconv.ParseUint(c.Bits, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		v := math.Float64frombits(bits)
		if got := ToFixed(v, c.D); got != c.S {
			t.Errorf("ToFixed(%v, %d) = %s, TS da %s", v, c.D, got, c.S)
		}
	}
}

func TestEspacios(t *testing.T) {
	for _, s := range []string{"\u00a0", "\u3000", "\ufeff", "\u2028", "\u200a", "\v"} {
		if HasNonSpace(s) || Trim("x"+s) != "x" {
			t.Errorf("%q tendría que ser un espacio de JS", s)
		}
	}
	for _, s := range []string{"\u200b", "\u180e", "x"} {
		if !HasNonSpace(s) {
			t.Errorf("%q no es un espacio de JS", s)
		}
	}
	if Len16("\xff") != 1 {
		t.Error("un byte inválido cuenta 1, como un surrogate suelto")
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), math.Copysign(0, -1)} {
		var want string
		switch {
		case math.IsNaN(v):
			want = "NaN"
		case math.IsInf(v, 1):
			want = "Infinity"
		case math.IsInf(v, -1):
			want = "-Infinity"
		default:
			want = "0"
		}
		if got := FormatNumber(v); got != want {
			t.Errorf("FormatNumber(%v) = %q, quiero %q", v, got, want)
		}
	}
}

func FuzzNumber(f *testing.F) {
	for _, s := range []string{"0x10", "1e5", " 7 ", "-.5e-3", "Infinity", "0b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n := Number(s)
		if !math.IsNaN(n) && !math.IsInf(n, 0) {
			if back := Number(FormatNumber(n)); back != n {
				t.Errorf("FormatNumber(%v) = %q no vuelve al mismo número (%v)", n, FormatNumber(n), back)
			}
		}
	})
}
