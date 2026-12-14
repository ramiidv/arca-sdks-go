package endpoint_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/endpoint"
)

func TestAceptaHTTPSYHTTPSoloEnLoopback(t *testing.T) {
	for _, u := range []string{
		"https://wsaa.afip.gov.ar/ws/services/LoginCms",
		"https://proxy.interno:8443/ws",
		"http://localhost:8080/ws",
		"http://127.0.0.1/ws",
		"http://127.10.0.3:9000/ws",
		"http://[::1]:3000/ws",
		"http://LOCALHOST/ws",
	} {
		if _, err := endpoint.Validate(u, "endpoint"); err != nil {
			t.Errorf("%s: %v", u, err)
		}
	}
}

func TestRechaza(t *testing.T) {
	for _, u := range []string{
		"http://wsaa.afip.gov.ar/ws",
		"http://localhost.evil.test/ws",
		"http://127.0.0.1.evil.test/ws",
		"http://127.999.1.1/ws",
		"http://127.0.0.01/ws",
		"ftp://example.test/ws",
		"file:///etc/passwd",
		"no es una url",
		"",
		"https://user:clave@example.test/ws",
		"https://user@example.test/ws",
		"https:///sin-host",
		"mailto:a@b.c",
	} {
		if _, err := endpoint.Validate(u, "endpoint"); !errors.Is(err, common.ErrValidation) {
			t.Errorf("%q: %v", u, err)
		}
	}
}

func TestElErrorNoMuestraCredencialesRutaNiQuery(t *testing.T) {
	_, err := endpoint.Validate("https://user:clave@example.test/ruta?token=x", "endpoints.wsfe")
	var v *common.ValidationError
	if !errors.As(err, &v) || v.Field != "endpoints.wsfe" {
		t.Fatal(err)
	}
	todo, _ := json.Marshal([]any{v.Message, v.Details})
	for _, secreto := range []string{"clave", "ruta", "token"} {
		if strings.Contains(string(todo), secreto) {
			t.Errorf("el error incluye %q: %s", secreto, todo)
		}
	}
}

// TestParidad compara con arca-sdks los mismos casos (ver
// common/testdata/generar-referencia.mjs): mismo resultado y mismo error.
func TestParidad(t *testing.T) {
	data, err := os.ReadFile("../../common/testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	var ref struct {
		Endpoints [][2]json.RawMessage `json:"endpoints"`
	}
	if err := json.Unmarshal(data, &ref); err != nil {
		t.Fatal(err)
	}
	for _, c := range ref.Endpoints {
		var u string
		var ts struct {
			OK      *string  `json:"ok"`
			Error   string   `json:"error"`
			Field   string   `json:"field"`
			Details []string `json:"details"`
		}
		if json.Unmarshal(c[0], &u) != nil || json.Unmarshal(c[1], &ts) != nil {
			t.Fatal(string(c[0]))
		}
		_, err := endpoint.Validate(u, "endpoint")
		if ts.OK != nil {
			if err != nil {
				t.Errorf("%q: TS lo acepta y Go no: %v", u, err)
			}
			continue
		}
		var v *common.ValidationError
		if !errors.As(err, &v) {
			t.Errorf("%q: TS lo rechaza (%s) y Go no", u, ts.Error)
			continue
		}
		var det []string
		for _, d := range v.Details {
			det = append(det, d.Message)
		}
		if v.Message != ts.Error || v.Field != ts.Field || !slices.Equal(det, ts.Details) {
			t.Errorf("%q:\n Go: %q %q\n TS: %q %q", u, v.Message, det, ts.Error, ts.Details)
		}
	}
}

func TestOrigin(t *testing.T) {
	for in, want := range map[string]string{
		"https://Example.TEST:443/x?y":      "https://example.test",
		"http://example.test:8080/x":        "http://example.test:8080",
		"http://example.test:80/x":          "http://example.test",
		"http://[::1]:3000/":                "http://[::1]:3000",
		"https://user:clave@example.test/r": "https://example.test",
	} {
		u, err := url.Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := endpoint.Origin(u); got != want {
			t.Errorf("Origin(%s) = %s; se esperaba %s", in, got, want)
		}
	}
}
