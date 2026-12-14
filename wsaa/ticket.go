package wsaa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// isoLayout es el formato de Date.toISOString de JavaScript: UTC con
// milisegundos. Es el que usan los tickets guardados por el SDK de TypeScript.
const isoLayout = "2006-01-02T15:04:05.000Z"

// Ticket es un Ticket de Acceso (TA) de WSAA.
//
// Se serializa a JSON con el mismo formato que el SDK de TypeScript (fechas
// ISO-8601 en UTC), así un ticket guardado por uno lo lee el otro.
//
// Al imprimirlo con fmt o slog, el token y el sign no aparecen. Sí aparecen en
// su JSON, y con fmt si está en un campo no exportado de otro struct.
type Ticket struct {
	Token string
	Sign  string
	// ExpirationTime es el vencimiento, según el reloj de WSAA.
	ExpirationTime time.Time
	// GenerationTime es la emisión, según el reloj de WSAA (puede ser cero).
	GenerationTime time.Time
	// Service es el servicio para el que se emitió (ej: "wsfe").
	Service string
}

// usable dice si el ticket tiene token, sign y vencimiento.
func (t *Ticket) usable() bool {
	return t != nil && t.Token != "" && t.Sign != "" && !t.ExpirationTime.IsZero()
}

type ticketJSON struct {
	Token          string          `json:"token"`
	Sign           string          `json:"sign"`
	ExpirationTime json.RawMessage `json:"expirationTime"`
	GenerationTime json.RawMessage `json:"generationTime,omitempty"`
	Service        *string         `json:"service,omitempty"`
}

// MarshalJSON escribe el ticket como lo guarda el SDK de TypeScript.
func (t Ticket) MarshalJSON() ([]byte, error) {
	out := ticketJSON{Token: t.Token, Sign: t.Sign}
	out.ExpirationTime, _ = json.Marshal(t.ExpirationTime.UTC().Format(isoLayout))
	if !t.GenerationTime.IsZero() {
		out.GenerationTime, _ = json.Marshal(t.GenerationTime.UTC().Format(isoLayout))
	}
	if t.Service != "" {
		out.Service = &t.Service
	}
	return json.Marshal(out)
}

// errTicketJSON indica un ticket guardado que no es válido.
var errTicketJSON = errors.New("wsaa: ticket inválido (falta token, sign o expirationTime legible)")

// UnmarshalJSON lee un ticket guardado. Como normalizeAccessTicket del SDK de
// TypeScript, acepta las fechas como string ISO-8601 o como milisegundos desde
// 1970, y rechaza un ticket sin token, sin sign o con un vencimiento ilegible.
func (t *Ticket) UnmarshalJSON(data []byte) error {
	var in ticketJSON
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	exp, ok := jsonTime(in.ExpirationTime)
	if in.Token == "" || in.Sign == "" || !ok {
		return errTicketJSON
	}
	gen, _ := jsonTime(in.GenerationTime)
	*t = Ticket{Token: in.Token, Sign: in.Sign, ExpirationTime: exp, GenerationTime: gen}
	if in.Service != nil {
		t.Service = *in.Service
	}
	return nil
}

// jsonTime lee una fecha guardada: string ISO-8601 o milisegundos.
func jsonTime(raw json.RawMessage) (time.Time, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return time.Time{}, false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return parseTime(s)
	}
	var ms float64
	if json.Unmarshal(raw, &ms) != nil || math.IsNaN(ms) || math.Abs(ms) > 8.64e15 {
		return time.Time{}, false
	}
	return time.UnixMilli(int64(ms)).UTC(), true
}

// parseTime lee una fecha y hora ISO-8601. Sin zona horaria, es hora de
// Argentina (el SDK de TypeScript usa la zona del proceso).
func parseTime(s string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC(), true
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04:05.999999999", s, common.UbicacionAR()); err == nil {
		return t.UTC(), true
	}
	return time.Time{}, false
}

// String muestra el ticket sin token ni sign.
func (t Ticket) String() string {
	return fmt.Sprintf("wsaa.Ticket{Service: %q, ExpirationTime: %s, Token: [REDACTED], Sign: [REDACTED]}",
		t.Service, t.ExpirationTime.UTC().Format(isoLayout))
}

// Format hace que todos los verbos de fmt (%v, %+v, %#v, %s, %q) usen String.
func (t Ticket) Format(f fmt.State, verb rune) {
	formatRedacted(f, verb, t.String())
}

// LogValue muestra el ticket en slog sin token ni sign.
func (t Ticket) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("service", t.Service),
		slog.Time("expirationTime", t.ExpirationTime),
		slog.String("token", "[REDACTED]"),
		slog.String("sign", "[REDACTED]"),
	)
}
