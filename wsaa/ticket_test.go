package wsaa_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// TestTicketJSON: el formato es el del SDK de TypeScript, y se leen los que
// guardaron storages con fechas en milisegundos.
func TestTicketJSON(t *testing.T) {
	ticket := wsaa.Ticket{
		Token: "T<&>", Sign: "S", Service: "wsfe",
		ExpirationTime: time.Date(2026, 3, 1, 9, 30, 0, 123e6, time.FixedZone("", -3*3600)),
		GenerationTime: time.Date(2026, 3, 1, 0, 30, 0, 0, time.UTC),
	}
	data, err := json.Marshal(ticket)
	if err != nil {
		t.Fatal(err)
	}
	var campos map[string]any
	if err := json.Unmarshal(data, &campos); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"token": "T<&>", "sign": "S", "service": "wsfe",
		"expirationTime": "2026-03-01T12:30:00.123Z", "generationTime": "2026-03-01T00:30:00.000Z",
	} {
		if campos[k] != want {
			t.Errorf("%s = %v; se esperaba %s", k, campos[k], want)
		}
	}
	if data, _ := json.Marshal(wsaa.Ticket{Token: "T", Sign: "S", ExpirationTime: ticket.ExpirationTime}); strings.Contains(string(data), "generationTime") ||
		strings.Contains(string(data), "service") {
		t.Errorf("los campos vacíos no se escriben: %s", data)
	}

	want := time.Date(2026, 3, 1, 12, 30, 0, 0, time.UTC)
	for _, exp := range []string{`"2026-03-01T12:30:00.000Z"`, `"2026-03-01T09:30:00-03:00"`, `"2026-03-01T09:30:00"`, `1772368200000`} {
		var got wsaa.Ticket
		if err := json.Unmarshal([]byte(`{"token":"T","sign":"S","expirationTime":`+exp+`}`), &got); err != nil || !got.ExpirationTime.Equal(want) {
			t.Errorf("%s: %s, %v", exp, got.ExpirationTime, err)
		}
	}
	for _, malo := range []string{
		`{"sign":"S","expirationTime":1772368200000}`,
		`{"token":"T","expirationTime":1772368200000}`,
		`{"token":"T","sign":"S"}`,
		`{"token":"T","sign":"S","expirationTime":null}`,
		`{"token":"T","sign":"S","expirationTime":"mañana"}`,
		`{"token":"T","sign":"S","expirationTime":1e300}`,
		`{"token":1,"sign":"S","expirationTime":1772368200000}`,
		`[]`,
	} {
		var got wsaa.Ticket
		if err := json.Unmarshal([]byte(malo), &got); err == nil {
			t.Errorf("%s: se esperaba un error", malo)
		}
	}
}
