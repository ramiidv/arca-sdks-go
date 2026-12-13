package common

import (
	_ "embed"
	"fmt"
	"time"
)

// ZonaAR es el nombre de la zona horaria de ARCA: las fechas de los
// comprobantes son fechas calendario de Argentina.
const ZonaAR = "America/Argentina/Buenos_Aires"

// tzifAR es la zona de Buenos Aires de la tzdata 2026c (la que trae Go 1.27 en
// lib/time/zoneinfo.zip). Se embebe para no depender de la tzdata del sistema,
// que falta en Windows sin Go y en imágenes scratch o distroless.
//
//go:embed zoneinfo/Buenos_Aires
var tzifAR []byte

var ubicacionAR = func() *time.Location {
	loc, err := time.LoadLocationFromTZData(ZonaAR, tzifAR)
	if err != nil {
		panic("common: la zona embebida de Buenos Aires es inválida: " + err.Error())
	}
	return loc
}()

// UbicacionAR devuelve la zona horaria de Argentina. Viene embebida en el
// módulo: no depende de la tzdata del sistema.
func UbicacionAR() *time.Location { return ubicacionAR }

// Fecha es una fecha calendario (sin hora ni zona), como las que usa ARCA.
// El valor cero no es una fecha válida: [Fecha.IsZero] lo detecta.
type Fecha struct {
	anio int
	mes  time.Month
	dia  int
}

// NewFecha devuelve la fecha anio-mes-dia, o un [*ValidationError] si no
// existe (por ejemplo, el 30 de febrero) o el año es menor que 1.
func NewFecha(anio int, mes time.Month, dia int) (Fecha, error) {
	if !existe(anio, mes, dia) {
		return Fecha{}, errorFecha(fmt.Sprintf("%04d-%02d-%02d", anio, int(mes), dia), "fecha", "La fecha no existe.")
	}
	return Fecha{anio, mes, dia}, nil
}

func existe(anio int, mes time.Month, dia int) bool {
	if anio < 1 || mes < time.January || mes > time.December || dia < 1 {
		return false
	}
	t := time.Date(anio, mes, dia, 0, 0, 0, 0, time.UTC)
	return t.Year() == anio && t.Month() == mes && t.Day() == dia
}

// FechaDe devuelve la fecha calendario de t en Argentina.
func FechaDe(t time.Time) Fecha {
	a, m, d := t.In(ubicacionAR).Date()
	return Fecha{a, m, d}
}

// ParseFecha lee una fecha YYYYMMDD (el formato de ARCA) o YYYY-MM-DD, sin
// pasar por ninguna zona horaria. Devuelve un [*ValidationError] para el campo
// "fecha" si el formato no es exacto o la fecha no existe.
func ParseFecha(s string) (Fecha, error) {
	f, motivo := parseFecha(s)
	if motivo != "" {
		return Fecha{}, errorFecha(s, "fecha", motivo)
	}
	return f, nil
}

// ParseFechaField es como [ParseFecha], con otro nombre de campo en el error.
func ParseFechaField(s, field string) (Fecha, error) {
	f, motivo := parseFecha(s)
	if motivo != "" {
		return Fecha{}, errorFecha(s, field, "Formato esperado: YYYYMMDD o YYYY-MM-DD, con una fecha existente.")
	}
	return f, nil
}

// parseFecha devuelve la fecha o el motivo por el que no es válida.
func parseFecha(s string) (Fecha, string) {
	var a, m, d string
	switch {
	case len(s) == 8 && esDigitos(s, 8, 8):
		a, m, d = s[:4], s[4:6], s[6:]
	case len(s) == 10 && s[4] == '-' && s[7] == '-' &&
		esDigitos(s[:4], 4, 4) && esDigitos(s[5:7], 2, 2) && esDigitos(s[8:], 2, 2):
		a, m, d = s[:4], s[5:7], s[8:]
	default:
		return Fecha{}, "Formato esperado: YYYYMMDD o YYYY-MM-DD."
	}
	anio, mes, dia := atoi(a), time.Month(atoi(m)), atoi(d)
	if !existe(anio, mes, dia) {
		return Fecha{}, "La fecha no existe."
	}
	return Fecha{anio, mes, dia}, ""
}

// atoi convierte dígitos ASCII ya validados.
func atoi(s string) int {
	n := 0
	for i := range len(s) {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

func errorFecha(valor any, field, motivo string) *ValidationError {
	return &ValidationError{
		Message: fmt.Sprintf("Fecha inválida en campo \"%s\": \"%v\". %s", field, valor, motivo),
		Field:   field,
		Details: []ValidationErrorDetail{{Field: field, Message: motivo, Value: valor}},
	}
}

// Year devuelve el año.
func (f Fecha) Year() int { return f.anio }

// Month devuelve el mes.
func (f Fecha) Month() time.Month { return f.mes }

// Day devuelve el día del mes.
func (f Fecha) Day() int { return f.dia }

// IsZero dice si f es el valor cero, que no es una fecha válida.
func (f Fecha) IsZero() bool { return f == Fecha{} }

// String devuelve la fecha en el formato de ARCA, YYYYMMDD.
func (f Fecha) String() string { return fmt.Sprintf("%04d%02d%02d", f.anio, int(f.mes), f.dia) }

// ISO devuelve la fecha como YYYY-MM-DD.
func (f Fecha) ISO() string { return fmt.Sprintf("%04d-%02d-%02d", f.anio, int(f.mes), f.dia) }

// MarshalText devuelve la fecha como YYYYMMDD, o un texto vacío si es el valor
// cero. Con esto una Fecha se puede guardar en JSON.
func (f Fecha) MarshalText() ([]byte, error) {
	if f.IsZero() {
		return nil, nil
	}
	return []byte(f.String()), nil
}

// UnmarshalText lee una fecha YYYYMMDD o YYYY-MM-DD; un texto vacío es el
// valor cero.
func (f *Fecha) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*f = Fecha{}
		return nil
	}
	g, err := ParseFecha(string(text))
	if err != nil {
		return err
	}
	*f = g
	return nil
}

// Time devuelve el mediodía de Argentina (15:00 UTC) de f, en la zona de
// Argentina: FechaDe(f.Time()) == f.
func (f Fecha) Time() time.Time {
	return time.Date(f.anio, f.mes, f.dia, 15, 0, 0, 0, time.UTC).In(ubicacionAR)
}

// Compare devuelve -1, 0 o +1 si f es anterior, igual o posterior a g.
func (f Fecha) Compare(g Fecha) int {
	switch {
	case f.anio != g.anio:
		return cmp(f.anio, g.anio)
	case f.mes != g.mes:
		return cmp(int(f.mes), int(g.mes))
	default:
		return cmp(f.dia, g.dia)
	}
}

func cmp(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// Before dice si f es anterior a g.
func (f Fecha) Before(g Fecha) bool { return f.Compare(g) < 0 }

// After dice si f es posterior a g.
func (f Fecha) After(g Fecha) bool { return f.Compare(g) > 0 }

func (f Fecha) diaUTC() time.Time { return time.Date(f.anio, f.mes, f.dia, 0, 0, 0, 0, time.UTC) }

// DiasEntre devuelve los días de calendario entre desde y hasta (hasta - desde;
// negativo si hasta es anterior). Devuelve un [*ValidationError] si alguna es
// el valor cero.
func DiasEntre(desde, hasta Fecha) (int, error) {
	if desde.IsZero() {
		return 0, errorFechaInvalida("desde")
	}
	if hasta.IsZero() {
		return 0, errorFechaInvalida("hasta")
	}
	// Por Unix y no por Sub: Duration no alcanza para más de 292 años.
	return int((hasta.diaUTC().Unix() - desde.diaUTC().Unix()) / 86400), nil
}

func errorFechaInvalida(field string) *ValidationError {
	return &ValidationError{
		Message: fmt.Sprintf("Fecha inválida en campo \"%s\".", field),
		Field:   field,
		Details: []ValidationErrorDetail{{Field: field, Message: "La fecha no es válida"}},
	}
}

// ValidateFechaRango controla que fin no sea anterior a inicio (pueden ser
// iguales: WSFE acepta FchServDesde == FchServHasta). Si fin es el valor cero,
// no hay rango que controlar. Devuelve un [*ValidationError] si inicio es el
// valor cero o fin es anterior a inicio.
func ValidateFechaRango(inicio, fin Fecha) error {
	if fin.IsZero() {
		return nil
	}
	if inicio.IsZero() {
		return errorFechaInvalida("fechaInicio")
	}
	if fin.Before(inicio) {
		iso := func(f Fecha) string { return f.Time().UTC().Format("2006-01-02T15:04:05.000Z") }
		return &ValidationError{
			Message: "La fecha de fin no puede ser anterior a la fecha de inicio.",
			Field:   "fechaFin",
			Details: []ValidationErrorDetail{{
				Field:   "fechaFin",
				Message: fmt.Sprintf("fechaFin (%s) no puede ser anterior a fechaInicio (%s)", iso(fin), iso(inicio)),
				Value:   map[string]Fecha{"fechaInicio": inicio, "fechaFin": fin},
			}},
		}
	}
	return nil
}

// FormatDateTimeAR formatea t como xsd:dateTime en la hora de Argentina:
// AAAA-MM-DDTHH:mm:ss-03:00, o AAAA-MM-DDTHH:mm:ss.SSS-03:00 si millis es true.
//
// El offset es siempre -03:00, como en arca-sdks: Argentina no tiene horario
// de verano desde 2009. Para fechas con horario de verano (2007-2009 y
// anteriores), la hora es la de Argentina en ese momento pero el offset no
// corresponde.
func FormatDateTimeAR(t time.Time, millis bool) string {
	ar := t.In(ubicacionAR)
	ms := ""
	if millis {
		ms = fmt.Sprintf(".%03d", t.Nanosecond()/int(time.Millisecond))
	}
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d%s-03:00",
		ar.Year(), int(ar.Month()), ar.Day(), ar.Hour(), ar.Minute(), ar.Second(), ms)
}
