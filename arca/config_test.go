package arca

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// Todas las opciones de wsaa.Config llegan desde Config: si se agrega un campo
// y falta en wsaaConfig, este test falla.
func TestWSAAConfigCompleta(t *testing.T) {
	retries, d := 3, func(n time.Duration) *time.Duration { return &n }
	cfg := Config{
		Production: true, Cert: "cert", Key: "key", KeyPassphrase: "pass", WSAAEndpoint: "https://x.test",
		TokenTTL: 1, Timeout: 2, Retries: &retries, RetryDelay: d(4), MaxResponseBytes: 5, HTTPClient: &http.Client{},
		Hooks: func(common.Event) {}, TicketStorage: &wsaa.MemoryTicketStorage{}, ClockOffset: 6, DisableAutoClockSkew: true,
		LoginErrorCooldown: d(7), PermanentErrorCooldown: d(8), AlreadyAuthenticatedCooldown: d(9),
	}
	from, to := reflect.ValueOf(cfg), reflect.ValueOf(cfg.wsaaConfig())
	for i := range to.NumField() {
		name := to.Type().Field(i).Name
		source := name
		if name == "Endpoint" {
			source = "WSAAEndpoint"
		}
		f := from.FieldByName(source)
		switch {
		case !f.IsValid():
			t.Errorf("falta %s en Config", source)
		case f.IsZero():
			t.Errorf("el test no da un valor a %s", source)
		case f.Kind() == reflect.Func:
			if to.Field(i).IsNil() {
				t.Errorf("%s no llega a wsaa.Config", name)
			}
		case !f.Equal(to.Field(i)):
			t.Errorf("%s: %v, se esperaba %v", name, to.Field(i), f)
		}
	}
}
