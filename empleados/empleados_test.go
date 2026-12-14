package empleados

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

const cuil = "20-12345678-6"

func fecha(t *testing.T, s string) common.Fecha {
	t.Helper()
	f, err := common.ParseFecha(s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// alta devuelve un alta válida, sin el movimiento.
func alta(t *testing.T, cuil string) Registro {
	return Registro{CUIL: cuil, FechaInicio: fecha(t, "2025-11-02"), ModalidadContrato: "8", ObraSocial: "126205", Sucursal: "1"}
}

// detalles devuelve los de un *common.ValidationError.
func detalles(t *testing.T, err error) []common.ValidationErrorDetail {
	t.Helper()
	e, ok := errors.AsType[*common.ValidationError](err)
	if !ok {
		t.Fatalf("no es un *common.ValidationError: %v", err)
	}
	if len(e.Details) == 0 || e.Field != e.Details[0].Field {
		t.Errorf("Field %q no es el del primer detalle: %+v", e.Field, e.Details)
	}
	return e.Details
}

func campos(t *testing.T, err error) []string {
	t.Helper()
	var out []string
	for _, d := range detalles(t, err) {
		out = append(out, d.Field)
	}
	return out
}

// extraer devuelve un campo de una línea según el diseño de registro.
func extraer(t *testing.T, linea, nombre string) string {
	t.Helper()
	i := slices.IndexFunc(diseno, func(c Campo) bool { return c.Nombre == nombre })
	if i < 0 {
		t.Fatalf("el campo %s no existe", nombre)
	}
	return string([]rune(linea)[diseno[i].Desde-1 : diseno[i].Hasta])
}

func TestDiseno(t *testing.T) {
	pos := 1
	for _, c := range Diseno() {
		if c.Desde != pos {
			t.Errorf("%s empieza en %d, no en %d", c.Nombre, c.Desde, pos)
		}
		pos += c.Longitud()
	}
	if pos != 131 || len(diseno) != 22 || len(Registro{}.valores()) != 22 {
		t.Errorf("%d posiciones, %d campos", pos-1, len(diseno))
	}
	Diseno()[0].Nombre = "otro"
	if diseno[0].Nombre != "tipoRegistro" {
		t.Error("Diseno no devuelve una copia")
	}
}

// TestLinea tiene las líneas completas de los tests de arca-sdks.
func TestLinea(t *testing.T) {
	esp, ceros := strings.Repeat(" ", 10), strings.Repeat("0", 10)
	for _, c := range []struct {
		nombre string
		r      Registro
		want   string
	}{
		{"alta", Registro{
			Movimiento: MovimientoAlta, CUIL: cuil, TrabajadorAgropecuario: "S", ModalidadContrato: "8",
			FechaInicio: fecha(t, "2026-11-02"), ObraSocial: "126205", SituacionRevista: "1", Retribucion: new(1500.0),
			ModalidadLiquidacion: "3", Sucursal: "1", Actividad: "620100", Puesto: "2512", CCT: "130/75", CategoriaProfesional: "123",
		}, "01AT20123456786S0082026/11/02" + esp + "12620501" + esp + "000000000150000" + "3" + "00001" + "620100" + "2512" +
			"00" + "130/75    " + "000123" + "000" + esp + ceros + "0"},
		{"baja", Registro{
			Movimiento: MovimientoBaja, CUIL: "27111111117", FechaInicio: fecha(t, "2025-03-01"),
			FechaFin: fecha(t, "2026-10-31"), FechaTelegramaRenuncia: fecha(t, "20261015"),
		}, "01BT27111111117 0002025/03/012026/10/31000000002026/10/15" + "000000000000000" + "0" + "00000" + "000000" + "    " +
			"00" + esp + "000000" + "000" + esp + ceros + "0"},
		{"modificación", Registro{
			Movimiento: MovimientoModificacion, CUIL: "20345678906", Retribucion: new(2345678.9), Rectificacion: "2",
			TipoServicio: "7", FechaSuspensionServiciosTemporarios: fecha(t, "2026-11-05"), NumeroFormularioAgropecuario: "42", MarcaCovidTipoContratoCCG: "3",
		}, "01MR20345678906 000" + esp + esp + "00000000" + esp + "000000234567890" + "0" + "00000" + "000000" + "    " +
			"02" + esp + "000000" + "007" + "2026/11/05" + "0000000042" + "3"},
	} {
		if got, err := c.r.Linea(Formato{}); err != nil || got != c.want || len(got) != 130 {
			t.Errorf("%s: %v\n got %q\nwant %q", c.nombre, err, got, c.want)
		}
	}
}

func TestNumericosEnBlanco(t *testing.T) {
	linea, err := Registro{Movimiento: MovimientoModificacion, CUIL: cuil}.Linea(Formato{NumericosEnBlanco: true})
	if err != nil {
		t.Fatal(err)
	}
	for campo, want := range map[string]string{
		"obraSocial": "      ", "retribucion": strings.Repeat(" ", 15), campoRectificacion: "00", campoMarca: "0",
	} {
		if got := extraer(t, linea, campo); got != want {
			t.Errorf("%s = %q, no %q", campo, got, want)
		}
	}
	linea, err = Registro{Movimiento: MovimientoModificacion, CUIL: cuil, Retribucion: new(0.0)}.Linea(Formato{NumericosEnBlanco: true})
	if got := extraer(t, linea, "retribucion"); err != nil || got != strings.Repeat("0", 15) {
		t.Errorf("una retribución de 0 se escribe %q, %v", got, err)
	}
}

// suma acumula el error de punto flotante, que una expresión constante no tiene.
func suma(v ...float64) (total float64) {
	for _, n := range v {
		total += n
	}
	return total
}

// TestCampos prueba cada campo en los límites de su ancho. Si want está vacío,
// error es parte del mensaje.
func TestCampos(t *testing.T) {
	translit := Formato{Transliterar: true}
	asciiTranslit := Formato{ASCII: true, Transliterar: true}
	tilde, agudo := string(rune(0x303)), string(rune(0x301)) // combinantes
	for _, c := range []struct {
		campo       string
		r           Registro
		f           Formato
		want, error string
	}{
		{campo: "obraSocial", r: Registro{ObraSocial: "208"}, want: "000208"},
		{campo: "obraSocial", r: Registro{ObraSocial: "999999"}, want: "999999"},
		{campo: "obraSocial", r: Registro{ObraSocial: "1262050"}, error: `"1262050" tiene 7 dígitos y el campo admite 6`},
		{campo: "obraSocial", r: Registro{ObraSocial: " 12"}, error: "solo dígitos"},
		{campo: "modalidadContrato", r: Registro{ModalidadContrato: "-1"}, error: "solo dígitos"},
		{campo: "situacionRevista", r: Registro{SituacionRevista: "1.5"}, error: "solo dígitos"},
		{campo: "actividad", r: Registro{Actividad: "62A100"}, error: "solo dígitos"},
		{campo: campoMarca, r: Registro{MarcaCovidTipoContratoCCG: "10"}, error: "admite 1"},

		{campo: "puesto", r: Registro{Puesto: "12"}, want: "12  "},
		{campo: "puesto", r: Registro{Puesto: "9999"}, want: "9999"},
		{campo: "puesto", r: Registro{Puesto: "12345"}, error: `"12345" tiene 5 caracteres y el campo admite 4`},
		{campo: "cct", r: Registro{CCT: "1234567890"}, want: "1234567890"},
		{campo: "cct", r: Registro{CCT: "12345678901"}, error: "admite 10"},
		{campo: "trabajadorAgropecuario", r: Registro{}, want: " "},
		{campo: "trabajadorAgropecuario", r: Registro{TrabajadorAgropecuario: "SI"}, error: "admite 1"},

		{campo: "retribucion", r: Registro{Retribucion: new(0.0)}, want: "000000000000000"},
		{campo: "retribucion", r: Registro{Retribucion: new(math.Copysign(0, -1))}, want: "000000000000000"},
		{campo: "retribucion", r: Registro{Retribucion: new(0.01)}, want: "000000000000001"},
		{campo: "retribucion", r: Registro{Retribucion: new(1234.56)}, want: "000000000123456"},
		{campo: "retribucion", r: Registro{Retribucion: new(9999999999999.99)}, want: "999999999999999"},
		{campo: "retribucion", r: Registro{Retribucion: new(1e13)}, error: "10000000000000 ocupa 16 posiciones (2 decimales implícitos) y el campo admite 15"},
		{campo: "retribucion", r: Registro{Retribucion: new(90071992547409.92)}, error: "demasiado grande"}, // 2^53 centavos
		{campo: "retribucion", r: Registro{Retribucion: new(1e307)}, error: "demasiado grande"},
		{campo: "retribucion", r: Registro{Retribucion: new(1.234)}, error: "máximo 2 decimales"},
		{campo: "retribucion", r: Registro{Retribucion: new(0.005)}, error: "máximo 2 decimales"},
		{campo: "retribucion", r: Registro{Retribucion: new(-1.0)}, error: "no negativo (se recibió -1)"},
		{campo: "retribucion", r: Registro{Retribucion: new(math.NaN())}, error: "finito"},
		{campo: "retribucion", r: Registro{Retribucion: new(math.Inf(1))}, error: "finito"},
		{campo: "retribucion", r: Registro{Retribucion: new(5000.005)}, error: "máximo 2 decimales (se recibió 5000.005)"},
		{campo: "retribucion", r: Registro{Retribucion: new(850000.555)}, error: "máximo 2 decimales"},
		{campo: "retribucion", r: Registro{Retribucion: new(25000000.001)}, error: "máximo 2 decimales"},
		{campo: "retribucion", r: Registro{Retribucion: new(9999999999.995)}, error: "máximo 2 decimales"},
		// El error de una cuenta con float64 no son decimales de más.
		{campo: "retribucion", r: Registro{Retribucion: new(suma(850000.1, 0.2, 0.1))}, want: "000000085000040"},
		{campo: "retribucion", r: Registro{Retribucion: new(math.Nextafter(25000000.07, 0))}, want: "000002500000007"},

		{campo: campoFechaFin, r: Registro{FechaFin: common.FechaDe(time.Date(2026, 11, 2, 1, 0, 0, 0, time.UTC))}, want: "2026/11/01"},
		{campo: campoFechaFin, r: Registro{FechaFin: fecha(t, "0001-01-01")}, want: "0001/01/01"},
		{campo: campoFechaFin, r: Registro{FechaFin: fecha(t, "9999-12-31")}, want: "9999/12/31"},
		{campo: campoFechaFin, r: Registro{FechaFin: common.FechaDe(time.Date(10000, 1, 2, 0, 0, 0, 0, time.UTC))}, error: "el año 10000"},
		{campo: campoFechaFin, r: Registro{FechaFin: common.FechaDe(time.Time{})}, error: "el año 0"},

		{campo: "cct", r: Registro{CCT: "ÑANDÚ"}, want: "ÑANDÚ     "},
		{campo: "puesto", r: Registro{Puesto: "ÿÿÿÿ"}, want: "ÿÿÿÿ"},
		{campo: "cct", r: Registro{CCT: "A€"}, error: `el caracter "€" no es representable en ISO-8859-1`},
		{campo: "cct", r: Registro{CCT: "😀"}, error: `el caracter "😀" no es representable`},
		{campo: "cct", r: Registro{CCT: "A\xff"}, error: "no es representable"}, // UTF-8 inválido
		{campo: "cct", r: Registro{CCT: "ÑANDÚ"}, f: Formato{ASCII: true}, error: "en ASCII"},
		{campo: "cct", r: Registro{CCT: "ÑANDÚ"}, f: asciiTranslit, want: "NANDU     "},
		{campo: "cct", r: Registro{CCT: "😀"}, f: asciiTranslit, error: "no es representable en ASCII"},
		{campo: "cct", r: Registro{CCT: "Ñandú ő"}, f: translit, want: "Ñandú o   "},
		{campo: "cct", r: Registro{CCT: "Ñ€"}, f: translit, error: `"€"`},
		// Descompuestos: se componen antes de medir.
		{campo: "trabajadorAgropecuario", r: Registro{TrabajadorAgropecuario: "n" + tilde}, want: "ñ"},
		{campo: "puesto", r: Registro{Puesto: "N" + tilde + "n" + tilde + "ab"}, want: "Ññab"},
		{campo: "cct", r: Registro{CCT: "N" + tilde + "andu" + agudo + " o" + string(rune(0x30b))}, f: translit, want: "Ñandú o   "},
		{campo: "cct", r: Registro{CCT: "x" + tilde}, error: "no es representable"}, // no hay x con tilde compuesta
		{campo: "cct", r: Registro{CCT: "x" + tilde}, f: translit, want: "x         "},
		{campo: "cct", r: Registro{CCT: "x" + string(rune(0x300)) + string(rune(0x36f))}, f: translit, want: "x         "},
		{campo: "cct", r: Registro{CCT: "x" + string(rune(0x483))}, f: translit, error: "no es representable"},

		{campo: "cct", r: Registro{CCT: "A\r\nB"}, error: "caracteres de control"},
		{campo: "puesto", r: Registro{Puesto: "\t"}, error: "caracteres de control"},
		{campo: "puesto", r: Registro{Puesto: string(rune(0x85))}, error: "caracteres de control"},

		{campo: campoCUIL, r: Registro{CUIL: "20.12345678.6"}, want: "20123456786"},
		{campo: campoCUIL, r: Registro{CUIL: "2012345678"}, error: "11 dígitos"},
		{campo: campoCUIL, r: Registro{CUIL: "2012345678A"}, error: "11 dígitos"},
		{campo: campoCUIL, r: Registro{CUIL: ""}, error: "es obligatorio"},
		{campo: "movimiento", r: Registro{Movimiento: "at"}, error: `debe ser uno de AT, BT, MR, NA, NB (se recibió "at")`},
	} {
		if c.r.Movimiento == "" {
			c.r.Movimiento = MovimientoModificacion
		}
		if c.r.CUIL == "" && c.campo != campoCUIL {
			c.r.CUIL = cuil
		}
		linea, err := c.r.Linea(c.f)
		if c.error == "" {
			if err != nil || len([]rune(linea)) != 130 || extraer(t, linea, c.campo) != c.want {
				t.Errorf("%s %+v: %v, %q", c.campo, c.r, err, linea)
			}
			continue
		}
		if e, ok := errors.AsType[*SerializationError](err); !ok || e.Field != c.campo || !strings.Contains(e.Message, c.error) || linea != "" {
			t.Errorf("%s %+v: %v, se esperaba %q", c.campo, c.r, err, c.error)
		}
	}
}

func TestSerializationError(t *testing.T) {
	_, err := Registro{Movimiento: MovimientoBaja, CUIL: cuil, ObraSocial: "1234567"}.Linea(Formato{})
	e, ok := errors.AsType[*SerializationError](err)
	if !ok || e.Desde != 40 || e.Hasta != 45 || e.Value != "1234567" || e.Code() != "ARCA_SERIALIZATION_ERROR" {
		t.Fatalf("%+v", err)
	}
	if want := `Campo "obraSocial" (posiciones 40-45, Código obra social): "1234567" tiene 7 dígitos y el campo admite 6.`; e.Error() != want {
		t.Errorf("mensaje %q", e.Error())
	}
	if !errors.Is(err, ErrSerialization) || !errors.Is(err, common.ErrArca) || errors.Is(err, common.ErrValidation) {
		t.Error("centinelas")
	}
}

func TestValidarCUIL(t *testing.T) {
	for in, want := range map[string]string{cuil: "20123456786", "27111111117": "27111111117", "23987654325": "23987654325"} {
		if got, err := ValidarCUIL(in); err != nil || got != want {
			t.Errorf("%s: %q, %v", in, got, err)
		}
	}
	for in, want := range map[string][2]string{
		"30-71234567-1": {"CUIL inválido: \"30-71234567-1\". El prefijo 30 no corresponde a una persona física (20, 23, 24 o 27).", "Prefijo 30 no es de persona física"},
		"20123456787": {"CUIL inválido: \"20123456787\". Dígito verificador incorrecto (esperado: 6, recibido: 7).",
			"Dígito verificador incorrecto (esperado: 6, recibido: 7)"},
		"1": {"CUIL inválido: \"1\". Debe tener 11 dígitos.", "El CUIL debe tener 11 dígitos numéricos"},
	} {
		got, err := ValidarCUIL(in)
		d := detalles(t, err)
		if got != "" || err.Error() != want[0] || len(d) != 1 || d[0] != (common.ValidationErrorDetail{Field: "cuil", Message: want[1], Value: in}) {
			t.Errorf("%s: %v %+v", in, err, d)
		}
	}
}

func TestValidar(t *testing.T) {
	hoy := fecha(t, "2026-11-01")
	enero := fecha(t, "2025-01-02")
	conInicio := func(m Movimiento, s string) Registro {
		r := alta(t, cuil)
		r.Movimiento, r.FechaInicio = m, fecha(t, s)
		return r
	}
	conFin := func(s string) Registro {
		r := conInicio(MovimientoAlta, "2026-11-02")
		r.FechaFin = fecha(t, s)
		return r
	}
	varios := conInicio(MovimientoAlta, "2026-11-02")
	varios.CUIL, varios.ObraSocial, varios.Retribucion, varios.Rectificacion = "20123456787", "1234567", new(math.NaN()), "6"

	for _, c := range []struct {
		nombre string
		r      Registro
		campos []string
		error  string
	}{
		{"alta sin datos", Registro{Movimiento: MovimientoAlta, CUIL: cuil}, []string{"fechaInicio", "modalidadContrato", "obraSocial", "sucursal"},
			`El campo "fechaInicio" es obligatorio para el movimiento AT`},
		{"baja sin datos", Registro{Movimiento: MovimientoBaja, CUIL: cuil}, []string{"fechaInicio", "fechaFin"}, ""},
		{"MR sin datos", Registro{Movimiento: MovimientoModificacion, CUIL: cuil}, []string{"fechaInicio"}, ""},
		{"NA sin datos", Registro{Movimiento: MovimientoNA, CUIL: cuil}, []string{"fechaInicio"}, ""},
		{"NB sin datos", Registro{Movimiento: MovimientoNB, CUIL: cuil}, []string{"fechaInicio"}, ""},
		{"sin CUIL", Registro{Movimiento: MovimientoNB, FechaInicio: enero}, []string{"cuil", "cuil"}, ""},
		{"baja", Registro{Movimiento: MovimientoBaja, CUIL: cuil, FechaInicio: enero, FechaFin: hoy}, nil, ""},
		{"MR", Registro{Movimiento: MovimientoModificacion, CUIL: cuil, FechaInicio: enero, Rectificacion: "5", MarcaCovidTipoContratoCCG: "9"}, nil, ""},
		{"rectificación 00", Registro{Movimiento: MovimientoNA, CUIL: cuil, FechaInicio: enero, Rectificacion: "00"}, nil, ""},
		{"rectificación 06", Registro{Movimiento: MovimientoNA, CUIL: cuil, FechaInicio: enero, Rectificacion: "06"}, []string{"rectificacion"},
			`"rectificacion" debe ser uno de 0, 1, 2, 3, 4, 5`},
		{"rectificación negativa", Registro{Movimiento: MovimientoNA, CUIL: cuil, FechaInicio: enero, Rectificacion: "-1"}, []string{"rectificacion", "rectificacion"}, ""},
		{"movimiento inválido", Registro{Movimiento: "toString", CUIL: cuil}, []string{"movimiento"}, `(se recibió "toString")`},
		{"formato y reglas juntos", varios, []string{"obraSocial", "retribucion", "cuil", "rectificacion"}, ""},
		{"a 90 días", conInicio(MovimientoAlta, "2027-01-30"), nil, ""},
		{"a 91 días", conInicio(MovimientoAlta, "2027-01-31"), []string{"fechaInicio"},
			"fechaInicio (2027/01/31) supera los 90 días de anticipación permitidos para el alta (límite 2027/01/30, referencia 2026/11/01)"},
		{"alta vieja", conInicio(MovimientoAlta, "2000-01-01"), nil, ""},
		{"los 90 días son solo del alta", conInicio(MovimientoModificacion, "2030-01-01"), nil, ""},
		{"fin el mismo día", conFin("2026-11-02"), nil, ""},
		{"fin anterior", conFin("2026-11-01"), []string{"fechaFin"}, "fechaFin (2026/11/01) es anterior a fechaInicio (2026/11/02)"},
	} {
		err := c.r.Validar(Formato{}, hoy)
		if c.campos == nil {
			if err != nil {
				t.Errorf("%s: %v", c.nombre, err)
			}
			continue
		}
		if got := campos(t, err); !slices.Equal(got, c.campos) || !strings.Contains(err.Error(), c.error) || !strings.HasPrefix(err.Error(), "Registro "+string(c.r.Movimiento)+" inválido: ") {
			t.Errorf("%s: %v %v", c.nombre, got, err)
		}
	}
	if CamposObligatorios("ZZ") != nil {
		t.Error("CamposObligatorios de un movimiento inválido")
	}
}

// El reloj de synctest empieza el 1/1/2000 a las 00:00 UTC: en Argentina todavía
// es 31/12/1999, y el límite de 90 días es el 30/3/2000.
func TestHoyEsLaFechaDeArgentina(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := New(Config{})
		r := alta(t, cuil)
		r.FechaInicio = fecha(t, "2000-03-30")
		if err := a.Alta(r); err != nil {
			t.Error(err)
		}
		r.FechaInicio = fecha(t, "2000-03-31")
		if err := a.Alta(r); err == nil || !strings.Contains(err.Error(), "referencia 1999/12/31") {
			t.Error(err)
		}
	})
}

func TestArchivo(t *testing.T) {
	enero := fecha(t, "2025-01-02")
	a := New(Config{})
	if _, err := a.Generar(); !slices.Equal(campos(t, err), []string{"registros"}) {
		t.Errorf("sin registros: %v", err)
	}
	for _, err := range []error{
		a.Alta(alta(t, cuil)),
		a.Baja(Registro{CUIL: "27111111117", FechaInicio: enero, FechaFin: fecha(t, "2026-10-31")}),
		a.Modificacion(Registro{CUIL: "20345678906", FechaInicio: enero, Retribucion: new(2000.5), CCT: "ÑU"}),
		a.Novedad(Registro{Movimiento: MovimientoNA, CUIL: "23987654325", FechaInicio: enero}),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	lineas := a.Lineas()
	var movs []string
	for _, l := range lineas {
		movs = append(movs, extraer(t, l, "movimiento"))
	}
	if !slices.Equal(movs, []string{"AT", "BT", "MR", "NA"}) {
		t.Errorf("movimientos %v", movs)
	}
	if want := (map[Movimiento]int{"AT": 1, "BT": 1, "MR": 1, "NA": 1}); !reflect.DeepEqual(a.Resumen(), want) {
		t.Errorf("Resumen = %v", a.Resumen())
	}
	b, err := a.Generar()
	if err != nil || len(b) != 4*132 {
		t.Fatalf("%d bytes, %v", len(b), err)
	}
	if b[2*132+90] != 0xd1 {
		t.Errorf("la Ñ no está en ISO-8859-1: %x", b[2*132+90])
	}
	if want := strings.ReplaceAll(strings.Join(lineas, "\r\n")+"\r\n", "Ñ", "\xd1"); string(b) != want {
		t.Errorf("contenido %q", b)
	}

	a.Limpiar()
	if len(a.Registros()) != 0 || len(a.Lineas()) != 0 {
		t.Error("Limpiar no quitó los registros")
	}
}

func TestFinDeLinea(t *testing.T) {
	for f, want := range map[Formato]string{
		{}:                                   "%\r\n%\r\n",
		{LF: true}:                           "%\n%\n",
		{SinFinDeLineaFinal: true}:           "%\r\n%",
		{LF: true, SinFinDeLineaFinal: true}: "%\n%",
	} {
		a := New(Config{Formato: f})
		if err := a.Altas([]Registro{alta(t, cuil), alta(t, cuil)}); err != nil {
			t.Fatal(err)
		}
		b, err := a.Generar()
		if got := strings.ReplaceAll(string(b), a.Lineas()[0], "%"); err != nil || got != want {
			t.Errorf("%+v: %q, %v", f, got, err)
		}
	}
}

func TestMovimientoInvalido(t *testing.T) {
	baja := alta(t, cuil)
	baja.Movimiento, baja.FechaFin = MovimientoBaja, baja.FechaInicio
	for _, solo := range []bool{false, true} {
		a := New(Config{SoloFormato: solo})
		for want, err := range map[string]error{
			`El registro trae movimiento "BT" pero se agregó como AT.`:                         a.Alta(baja),
			`Código de movimiento inválido: "ZZ". Valores: AT, BT, MR, NA, NB.`:                a.Novedad(Registro{Movimiento: "ZZ", CUIL: cuil}),
			`Código de movimiento inválido: "". Valores: AT, BT, MR, NA, NB.`:                  a.Novedad(alta(t, cuil)),
			`1 de 1 registros inválidos; no se agregó ninguno. [0].movimiento: Se esperaba AT`: a.Altas([]Registro{baja}),
		} {
			if err == nil || err.Error() != want || !strings.HasSuffix(campos(t, err)[0], "movimiento") {
				t.Errorf("%v, no %q", err, want)
			}
		}
		if err := a.Baja(baja); err != nil { // el mismo movimiento no es un error
			t.Error(err)
		}
	}
}

func TestSoloFormato(t *testing.T) {
	sinVerificador := Registro{CUIL: "20123456787"}
	if err := New(Config{}).Alta(sinVerificador); err == nil {
		t.Error("por defecto se aplican las reglas")
	}
	a := New(Config{SoloFormato: true})
	if err := a.Alta(sinVerificador); err != nil {
		t.Error(err)
	}
	err := a.Alta(Registro{CUIL: cuil, ObraSocial: "1234567"})
	if e, ok := errors.AsType[*SerializationError](err); !ok || e.Field != "obraSocial" {
		t.Errorf("%v", err)
	}
	if len(a.Registros()) != 1 {
		t.Error("se agregó un registro inválido")
	}
	err = a.Novedades([]Registro{{Movimiento: MovimientoModificacion, CUIL: "1"}})
	if got := campos(t, err); !slices.Equal(got, []string{"[0].cuil"}) || !errors.Is(err, ErrSerialization) {
		t.Errorf("%v %v", got, err)
	}
}

func TestVariosSonTodosONinguno(t *testing.T) {
	enero := fecha(t, "2025-01-02")
	a := New(Config{FechaReferencia: fecha(t, "2026-11-01")})
	mal := alta(t, "20345678906")
	mal.ObraSocial = "abc"
	err := a.Altas([]Registro{alta(t, "27111111117"), alta(t, "20123456787"), mal})
	if got := campos(t, err); !slices.Equal(got, []string{"[1].cuil", "[2].obraSocial"}) {
		t.Errorf("campos %v", got)
	}
	if !strings.HasPrefix(err.Error(), "2 de 3 registros inválidos; no se agregó ninguno. [1].cuil: Dígito verificador") {
		t.Error(err)
	}
	if causas, ok := errors.Unwrap(err).(interface{ Unwrap() []error }); !ok || len(causas.Unwrap()) != 2 {
		t.Errorf("causa %v", errors.Unwrap(err))
	}
	if len(a.Registros()) != 0 {
		t.Error("se agregaron registros")
	}

	for _, err := range []error{
		a.Altas([]Registro{alta(t, "27111111117"), alta(t, "20345678906")}),
		a.Bajas([]Registro{{CUIL: "23987654325", FechaInicio: enero, FechaFin: enero}}),
		a.Modificaciones([]Registro{{CUIL: "23987654325", FechaInicio: enero, Puesto: "12"}}),
		a.Novedades([]Registro{{Movimiento: MovimientoNB, CUIL: "23987654325", FechaInicio: enero}}),
		a.Altas(nil),
	} {
		if err != nil {
			t.Error(err)
		}
	}
	if want := (map[Movimiento]int{"AT": 2, "BT": 1, "MR": 1, "NB": 1}); !reflect.DeepEqual(a.Resumen(), want) {
		t.Errorf("Resumen = %v", a.Resumen())
	}
}

func TestFechaReferencia(t *testing.T) {
	a := New(Config{FechaReferencia: fecha(t, "2026-11-01")})
	r := alta(t, cuil)
	r.FechaInicio = fecha(t, "2027-01-31")
	if err := a.Alta(r); err == nil || !strings.Contains(err.Error(), "límite 2027/01/30") {
		t.Error(err)
	}
	r.FechaInicio = fecha(t, "2027-01-30")
	if err := a.Alta(r); err != nil {
		t.Error(err)
	}
}

func TestRegistrosEsUnaCopia(t *testing.T) {
	r := alta(t, cuil)
	r.Retribucion = new(1000.0)
	a := New(Config{})
	if err := a.Alta(r); err != nil {
		t.Fatal(err)
	}
	*r.Retribucion = 1
	rs := a.Registros()
	if *rs[0].Retribucion != 1000 || rs[0].Movimiento != MovimientoAlta {
		t.Errorf("%+v", rs[0])
	}
	*rs[0].Retribucion, rs[0].ObraSocial = 2, "1"
	if got := a.Registros()[0]; *got.Retribucion != 1000 || got.ObraSocial != "126205" {
		t.Errorf("%+v", got)
	}
}
