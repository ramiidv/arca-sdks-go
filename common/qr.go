package common

import (
	"encoding/base64"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// QRURL es la URL base del QR según la especificación vigente
// ("Especificaciones del QR incluido en las facturas electrónicas", versión 1:
// https://www.arca.gob.ar/fe/qr/documentos/QRespecificaciones.pdf).
const QRURL = "https://www.arca.gob.ar/fe/qr/"

// QRInput son los datos del QR de un comprobante (ver [GenerarURLQR]).
type QRInput struct {
	// Fecha del comprobante (se envía como YYYY-MM-DD).
	Fecha Fecha
	// CUIT del emisor, con o sin separadores.
	CUIT string
	// PtoVta es el punto de venta (hasta 5 dígitos).
	PtoVta int
	// TipoCmp es el tipo de comprobante (hasta 3 dígitos).
	TipoCmp int
	// NroCmp es el número de comprobante (hasta 8 dígitos).
	NroCmp int64
	// Importe total (hasta 13 enteros; se redondea a 2 decimales).
	Importe float64
	// Moneda es el código de moneda (3 caracteres).
	Moneda string
	// Ctz es la cotización (mayor que 0, hasta 13 enteros; se redondea a 6 decimales).
	Ctz float64
	// TipoDocRec es el tipo de documento del receptor (de corresponder, hasta
	// 2 dígitos); nil si no corresponde.
	TipoDocRec *int
	// NroDocRec es el número de documento del receptor (de corresponder, hasta
	// 20 dígitos); vacío si no corresponde.
	NroDocRec string
	// TipoCodAut es "E" (CAE, si está vacío) o "A" (CAEA).
	TipoCodAut string
	// CodAut es el código de autorización (CAE o CAEA, 14 dígitos).
	CodAut string
}

// QROptions son las opciones de [GenerarURLQR].
type QROptions struct {
	// BaseURL es la URL base del QR; si está vacía, [QRURL].
	BaseURL string
}

var maxDigitosQR = map[string]int{"ptoVta": 5, "tipoCmp": 3, "nroCmp": 8, "tipoDocRec": 2, "nroDocRec": 20}

// maxEnterosQR: importe y ctz tienen hasta 13 dígitos enteros.
const maxEnterosQR = 13

func errorQR(field, msg string, value any) *ValidationError {
	return &ValidationError{
		Message: "Validación: " + msg,
		Field:   field,
		Details: []ValidationErrorDetail{{Field: field, Message: msg, Value: value}},
	}
}

// GenerarURLQR genera la URL del QR de un comprobante según la especificación
// de ARCA, versión 1: {URL}?p={JSON en Base64}.
//
//   - La fecha se envía como YYYY-MM-DD.
//   - CodAut se envía como número de 14 dígitos (acepta el string que devuelve ARCA).
//   - Importe se redondea a 2 decimales y Ctz a 6, mitad al par (como WSFE).
//   - TipoDocRec y NroDocRec son "de corresponder": si no vienen, no se incluyen.
//   - La URL base es [QRURL], salvo opts.BaseURL. opts puede ser nil.
//
// Devuelve un [*ValidationError] si algún dato no es válido.
func GenerarURLQR(in QRInput, opts *QROptions) (string, error) {
	if in.Fecha.IsZero() {
		return "", errorQR("fecha", "fecha debe ser un Date o una fecha existente YYYYMMDD / YYYY-MM-DD", in.Fecha)
	}
	cuit, err := ValidateCUIT(in.CUIT)
	if err != nil {
		return "", errorQR("cuit", "cuit no es un CUIT válido", in.CUIT)
	}
	codAut := trimJS(in.CodAut)
	if !esDigitos(codAut, 14, 14) {
		return "", errorQR("codAut", "codAut debe ser el CAE/CAEA de 14 dígitos", in.CodAut)
	}
	enteros := []struct {
		campo string
		valor int64
	}{{"ptoVta", int64(in.PtoVta)}, {"tipoCmp", int64(in.TipoCmp)}, {"nroCmp", in.NroCmp}}
	for _, e := range enteros {
		if e.valor < 1 {
			return "", errorQR(e.campo, e.campo+" debe ser un entero >= 1", e.valor)
		}
		if maxDig := maxDigitosQR[e.campo]; float64(e.valor) >= math.Pow10(maxDig) {
			return "", errorQR(e.campo, fmt.Sprintf("%s debe tener como máximo %d dígitos", e.campo, maxDig), e.valor)
		}
	}
	if math.IsNaN(in.Importe) || math.IsInf(in.Importe, 0) {
		return "", errorQR("importe", "importe debe ser un número", in.Importe)
	}
	importe := RoundHalfEven(in.Importe, 2)
	if math.Abs(importe) >= math.Pow10(maxEnterosQR) {
		return "", errorQR("importe", fmt.Sprintf("importe debe tener como máximo %d enteros", maxEnterosQR), in.Importe)
	}
	if math.IsNaN(in.Ctz) || math.IsInf(in.Ctz, 0) || in.Ctz <= 0 {
		return "", errorQR("ctz", "ctz debe ser un número > 0", in.Ctz)
	}
	ctz := RoundHalfEven(in.Ctz, 6)
	if ctz <= 0 {
		return "", errorQR("ctz", "ctz debe ser un número > 0", in.Ctz)
	}
	if ctz >= math.Pow10(maxEnterosQR) {
		return "", errorQR("ctz", fmt.Sprintf("ctz debe tener como máximo %d enteros", maxEnterosQR), in.Ctz)
	}
	if !utf8.ValidString(in.Moneda) || largoUTF16(in.Moneda) != 3 {
		return "", errorQR("moneda", "moneda debe ser el código de 3 caracteres", in.Moneda)
	}
	tipoCodAut := in.TipoCodAut
	if tipoCodAut == "" {
		tipoCodAut = "E"
	}
	if tipoCodAut != "E" && tipoCodAut != "A" {
		return "", errorQR("tipoCodAut", `tipoCodAut debe ser "E" (CAE) o "A" (CAEA)`, tipoCodAut)
	}

	// El JSON se arma a mano para que salga igual que JSON.stringify en
	// arca-sdks: mismo orden de claves, mismos números y mismos escapes.
	var b strings.Builder
	campo := func(nombre, valor string) {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"` + nombre + `":` + valor)
	}
	campo("ver", "1")
	campo("fecha", stringJSON(in.Fecha.ISO()))
	campo("cuit", strings.TrimLeft(cuit, "0"))
	campo("ptoVta", strconv.Itoa(in.PtoVta))
	campo("tipoCmp", strconv.Itoa(in.TipoCmp))
	campo("nroCmp", strconv.FormatInt(in.NroCmp, 10))
	campo("importe", numeroJS(importe))
	campo("moneda", stringJSON(in.Moneda))
	campo("ctz", numeroJS(ctz))
	if in.TipoDocRec != nil {
		maxDig := maxDigitosQR["tipoDocRec"]
		if t := *in.TipoDocRec; t < 0 || float64(t) >= math.Pow10(maxDig) {
			return "", errorQR("tipoDocRec", fmt.Sprintf("tipoDocRec debe ser un entero de hasta %d dígitos", maxDig), t)
		}
		campo("tipoDocRec", strconv.Itoa(*in.TipoDocRec))
	}
	// Hasta 20 dígitos: se escribe como número JSON a partir de los dígitos.
	if nro := trimJS(in.NroDocRec); nro != "" {
		if !esDigitos(nro, 1, maxDigitosQR["nroDocRec"]) {
			return "", errorQR("nroDocRec",
				fmt.Sprintf("nroDocRec debe ser un número entero de hasta %d dígitos", maxDigitosQR["nroDocRec"]), in.NroDocRec)
		}
		if sinCeros := strings.TrimLeft(nro, "0"); sinCeros != "" {
			nro = sinCeros
		} else {
			nro = "0"
		}
		campo("nroDocRec", nro)
	}
	campo("tipoCodAut", stringJSON(tipoCodAut))
	codAutNum, _ := strconv.ParseInt(codAut, 10, 64) // 14 dígitos: entra en un int64.
	campo("codAut", strconv.FormatInt(codAutNum, 10))

	base := QRURL
	if opts != nil && opts.BaseURL != "" {
		base = opts.BaseURL
	}
	return base + "?p=" + base64.StdEncoding.EncodeToString([]byte("{"+b.String()+"}")), nil
}

// largoUTF16 es el largo de s como String.prototype.length de JavaScript.
func largoUTF16(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// numeroJS escribe v como lo escribe JavaScript (String(v) o JSON.stringify),
// para los valores entre 1e-7 y 1e21, que son los que puede tener el QR.
func numeroJS(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// stringJSON escribe s como un string JSON igual que JSON.stringify: escapa
// las comillas, la barra invertida y los caracteres de control, y deja el
// resto tal cual (incluidos <, > y &, que encoding/json escapa).
func stringJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
