package homologacion

import (
	"net/http"
	"strings"
	"testing"
)

func TestPermitido(t *testing.T) {
	for addr, ok := range map[string]bool{
		"wswhomo.afip.gov.ar:443":             true,
		"WSAAHOMO.afip.gov.ar.:443":           true,
		"wswhomo.afip.gov.ar:80":              false,
		"awshomo.afip.gov.ar:443":             true,
		"aws.afip.gov.ar:443":                 false,
		"servicios1.afip.gov.ar:443":          false,
		"wsaa.afip.gov.ar:443":                false,
		"wswhomo.afip.gov.ar.example.com:443": false,
		"[::1]:443":                           false,
		"sin-puerto":                          false,
	} {
		if err := permitido(addr); (err == nil) != ok {
			t.Errorf("permitido(%q) = %v", addr, err)
		}
	}
}

func TestClienteHTTPBloquea(t *testing.T) {
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://servicios1.afip.gov.ar/", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := clienteHTTP().Do(req)
	if err == nil {
		_ = res.Body.Close()
		t.Fatal("se conectó a producción")
	}
	if !strings.Contains(err.Error(), "bloqueada") {
		t.Errorf("error: %v", err)
	}
}
