package common_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

func TestValidateCUIT(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"20123456786", "20123456786"},
		{"20-12345678-6", "20123456786"},
		{"30710158246", "30710158246"},
		{"27123456780", "27123456780"},
		{"20.123.456.78-6", "20123456786"},
		{"50100000005", "50100000005"},
		{"51100000001", "51100000001"},
		{"55100000007", "55100000007"},
	} {
		if got, err := common.ValidateCUIT(c.in); err != nil || got != c.want {
			t.Errorf("ValidateCUIT(%q) = %q, %v", c.in, got, err)
		}
	}
	for _, c := range []struct{ in, error string }{
		{"2012345", "11 dígitos"},
		{"201234567861", "11 dígitos"},
		{"2012345678a", "11 dígitos"},
		{"10123456789", "Prefijo 10"},
		{"52100000004", "Prefijo 52"},
		{"20123456789", "incorrecto"},
		{"00000000000", "Prefijo 0"},
	} {
		_, err := common.ValidateCUIT(c.in)
		var v *common.ValidationError
		if !errors.As(err, &v) || !strings.Contains(v.Message, c.error) || v.Field != "cuit" || len(v.Details) != 1 || v.Details[0].Field != "cuit" {
			t.Errorf("ValidateCUIT(%q): %v", c.in, err)
		}
	}
	_, err := common.ValidateCUITField("123", "cuitEmisor")
	if v := (*common.ValidationError)(nil); !errors.As(err, &v) || v.Field != "cuitEmisor" || v.Details[0].Field != "cuitEmisor" {
		t.Errorf("ValidateCUITField: %v", err)
	}
	if !common.IsValidCUIT("20123456786") || common.IsValidCUIT("123") {
		t.Error("IsValidCUIT")
	}
}

func TestNormalizeYFormatCUIT(t *testing.T) {
	for in, want := range map[string]string{
		"20-12345678-6":   "20123456786",
		" 20.12345678.6 ": "20123456786",
		"20 12345678 6":   "20123456786",
		"20123456786":     "20123456786",
	} {
		if got := common.NormalizeCUIT(in); got != want {
			t.Errorf("NormalizeCUIT(%q) = %q", in, got)
		}
	}
	for _, in := range []string{"20123456786", "20-12345678-6"} {
		if got, err := common.FormatCUIT(in); err != nil || got != "20-12345678-6" {
			t.Errorf("FormatCUIT(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"2012345678", "20-12345678-6x", "123"} {
		if _, err := common.FormatCUIT(in); !errors.Is(err, common.ErrValidation) {
			t.Errorf("FormatCUIT(%q): %v", in, err)
		}
	}
}

func TestValidateCBU(t *testing.T) {
	const valido = "0110599500000041817221"
	for _, in := range []string{valido, " 0110599-5 00000041817221 ", "01105995-00000041817221"} {
		if got, err := common.ValidateCBU(in); err != nil || got != valido {
			t.Errorf("ValidateCBU(%q) = %q, %v", in, got, err)
		}
	}
	for _, c := range []struct{ in, error string }{
		{"01105999400000418172", "22 dígitos"},
		{"011059914000004181722199", "22 dígitos"},
		{"011059994000004181722a", "22 dígitos"},
		{"0110599600000041817221", "bloque 1"},
		{"0110599500000041817222", "bloque 2"},
	} {
		if _, err := common.ValidateCBU(c.in); err == nil || !strings.Contains(err.Error(), c.error) {
			t.Errorf("ValidateCBU(%q): %v", c.in, err)
		}
	}
	if !common.IsValidCBU(valido) || common.IsValidCBU("1234567890123456789012") || common.IsValidCBU("short") {
		t.Error("IsValidCBU")
	}
}

func fecha(t *testing.T, s string) common.Fecha {
	t.Helper()
	f, err := common.ParseFecha(s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestParseFecha(t *testing.T) {
	for in, want := range map[string]string{"20260315": "20260315", "2026-03-15": "20260315", "20240229": "20240229"} {
		f, err := common.ParseFecha(in)
		if err != nil || f.String() != want {
			t.Errorf("ParseFecha(%q) = %s, %v", in, f, err)
		}
	}
	f := fecha(t, "20260315")
	if f.Year() != 2026 || f.Month() != time.March || f.Day() != 15 || f.ISO() != "2026-03-15" {
		t.Errorf("partes: %d %d %d %s", f.Year(), f.Month(), f.Day(), f.ISO())
	}
	for _, mal := range []string{
		"20230230", "20231301", "00000000", "2023-02-29", "2024-00-10", "20240132",
		"2026-0315", "202603-15", "2026/03/15", " 20260315", "2026-03-15T10:00:00Z", "",
		"20-26-03-15", "2026--03-15", "15/03/2026", "abc", "２０２６０３１５",
	} {
		if _, err := common.ParseFecha(mal); !errors.Is(err, common.ErrValidation) {
			t.Errorf("ParseFecha(%q): %v", mal, err)
		}
	}
	_, err := common.ParseFechaField("20230230", "fechaX")
	if v := (*common.ValidationError)(nil); !errors.As(err, &v) || v.Field != "fechaX" {
		t.Errorf("ParseFechaField: %v", err)
	}
}

func TestFechaDeUsaLaFechaDeArgentina(t *testing.T) {
	// 02:30 UTC del 15 es 23:30 del 14 en Argentina, sin importar la zona del time.Time.
	tm := time.Date(2026, 3, 15, 2, 30, 0, 0, time.UTC)
	for _, loc := range []string{"UTC", "Asia/Tokyo", "America/Los_Angeles", "Pacific/Kiritimati"} {
		l, err := time.LoadLocation(loc)
		if err != nil {
			t.Logf("sin tzdata del sistema para %s: %v", loc, err)
			continue
		}
		if got := common.FechaDe(tm.In(l)).String(); got != "20260314" {
			t.Errorf("%s: %s", loc, got)
		}
	}
	if got := common.FechaDe(time.Date(2026, 3, 15, 3, 0, 0, 0, time.UTC)).String(); got != "20260315" {
		t.Error(got)
	}
	// FechaDe(f.Time()) == f
	for _, s := range []string{"20260315", "20240229", "20261231", "20260101", "00010101", "20080115"} {
		f := fecha(t, s)
		if got := common.FechaDe(f.Time()); got != f {
			t.Errorf("FechaDe(%s.Time()) = %s", s, got)
		}
		if h := f.Time().UTC().Hour(); h != 15 {
			t.Errorf("%s.Time() es a las %d UTC", s, h)
		}
	}
}

func TestZonaARConHorarioDeVerano(t *testing.T) {
	// Argentina tuvo horario de verano (-02:00) en el verano 2007-2008 y 2008-2009.
	loc := common.UbicacionAR()
	if loc.String() != common.ZonaAR {
		t.Errorf("nombre de la zona: %s", loc)
	}
	for _, c := range []struct {
		t      time.Time
		offset int
	}{
		{time.Date(2008, 1, 15, 12, 0, 0, 0, time.UTC), -2 * 3600},
		{time.Date(2009, 1, 15, 12, 0, 0, 0, time.UTC), -2 * 3600},
		{time.Date(2010, 1, 15, 12, 0, 0, 0, time.UTC), -3 * 3600},
		{time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC), -3 * 3600},
	} {
		if _, off := c.t.In(loc).Zone(); off != c.offset {
			t.Errorf("%s: offset %d", c.t, off)
		}
	}
	// 2008-01-15 01:30 UTC es el 14 a las 23:30 con -02:00; con -03:00 fijo sería otro día.
	if got := common.FechaDe(time.Date(2008, 1, 15, 2, 30, 0, 0, time.UTC)).String(); got != "20080115" {
		t.Errorf("con horario de verano: %s", got)
	}
}

func TestFormatDateTimeAR(t *testing.T) {
	tm := time.Date(2026, 3, 15, 2, 30, 5, 123_456_789, time.UTC)
	if got := common.FormatDateTimeAR(tm, false); got != "2026-03-14T23:30:05-03:00" {
		t.Error(got)
	}
	if got := common.FormatDateTimeAR(tm, true); got != "2026-03-14T23:30:05.123-03:00" {
		t.Error(got)
	}
}

func TestValidateFechaRango(t *testing.T) {
	if err := common.ValidateFechaRango(fecha(t, "20260101"), fecha(t, "20261231")); err != nil {
		t.Error(err)
	}
	if err := common.ValidateFechaRango(fecha(t, "20260601"), fecha(t, "2026-06-01")); err != nil {
		t.Error("fechas iguales:", err)
	}
	if err := common.ValidateFechaRango(fecha(t, "20260601"), common.Fecha{}); err != nil {
		t.Error("sin fin:", err)
	}
	err := common.ValidateFechaRango(fecha(t, "20260602"), fecha(t, "20260601"))
	var v *common.ValidationError
	if !errors.As(err, &v) || v.Field != "fechaFin" || !strings.Contains(v.Message, "no puede ser anterior") ||
		v.Details[0].Message != "fechaFin (2026-06-01T15:00:00.000Z) no puede ser anterior a fechaInicio (2026-06-02T15:00:00.000Z)" {
		t.Errorf("%v %+v", err, v)
	}
	if err := common.ValidateFechaRango(common.Fecha{}, fecha(t, "20260601")); !errors.Is(err, common.ErrValidation) {
		t.Error("inicio cero:", err)
	}
}

func TestDiasEntre(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"2026-11-01", "20261104", 3},
		{"2026-02-27", "2026-03-01", 2},
		{"2026-11-04", "2026-11-01", -3},
		{"2024-02-28", "2024-03-01", 2},
		{"0050-01-01", "0051-01-01", 365},
		{"2025-12-31", "2026-12-31", 365},
		{"0001-01-01", "9999-12-31", 3652058},
	} {
		if got, err := common.DiasEntre(fecha(t, c.a), fecha(t, c.b)); err != nil || got != c.want {
			t.Errorf("DiasEntre(%s, %s) = %d, %v", c.a, c.b, got, err)
		}
	}
	// 02:30 UTC del 2 es 23:30 del 1 en Argentina.
	if got, _ := common.DiasEntre(common.FechaDe(time.Date(2026, 11, 2, 2, 30, 0, 0, time.UTC)), fecha(t, "2026-11-01")); got != 0 {
		t.Error(got)
	}
	_, err := common.DiasEntre(fecha(t, "20261101"), common.Fecha{})
	if v := (*common.ValidationError)(nil); !errors.As(err, &v) || v.Field != "hasta" {
		t.Errorf("hasta inválida: %v", err)
	}
	if _, err := common.DiasEntre(common.Fecha{}, fecha(t, "20261101")); err == nil || !strings.Contains(err.Error(), "desde") {
		t.Errorf("desde inválida: %v", err)
	}
}

func TestNewFechaYComparaciones(t *testing.T) {
	if _, err := common.NewFecha(2023, time.February, 30); err == nil {
		t.Error("30 de febrero")
	}
	if _, err := common.NewFecha(0, time.January, 1); err == nil {
		t.Error("año 0")
	}
	a, _ := common.NewFecha(2026, time.March, 15)
	b := fecha(t, "20260316")
	if !a.Before(b) || !b.After(a) || a.Compare(fecha(t, "20260315")) != 0 || a.IsZero() || !(common.Fecha{}).IsZero() {
		t.Error("comparaciones")
	}
}

func FuzzValidateCUIT(f *testing.F) {
	for _, s := range []string{"20123456786", "20-12345678-6", "", "1", "２０"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, err := common.ValidateCUIT(s)
		if err == nil {
			if len(got) != 11 || !common.IsValidCUIT(got) {
				t.Fatalf("ValidateCUIT(%q) = %q", s, got)
			}
		} else if !errors.Is(err, common.ErrValidation) {
			t.Fatalf("error que no es de validación: %v", err)
		}
	})
}

func FuzzParseFecha(f *testing.F) {
	for _, s := range []string{"20260315", "2026-03-15", "20230230", "", "0000-00-00"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, err := common.ParseFecha(s)
		if err != nil {
			if !errors.Is(err, common.ErrValidation) {
				t.Fatalf("error que no es de validación: %v", err)
			}
			return
		}
		otra, err := common.ParseFecha(got.String())
		if err != nil || otra != got || common.FechaDe(got.Time()) != got {
			t.Fatalf("ParseFecha(%q) = %s, no vuelve igual: %s %v", s, got, otra, err)
		}
	})
}
