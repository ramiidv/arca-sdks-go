package wsaa

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type referencia struct {
	Casos []struct {
		Now      time.Time `json:"now"`
		UniqueID uint32    `json:"uniqueId"`
		TRA      string    `json:"tra"`
		CMS      string    `json:"cms"`
	} `json:"casos"`
	TicketKeys []struct {
		Endpoint string `json:"endpoint"`
		Key      string `json:"key"`
	} `json:"ticketKeys"`
	Info []struct {
		Subject, Issuer     string
		NotBefore, NotAfter time.Time
		CUIT                string
	} `json:"info"`
}

func cargarReferencia(t *testing.T) referencia {
	t.Helper()
	var r referencia
	if err := json.Unmarshal([]byte(leer(t, "referencia-ts.json")), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// El TRA y el CMS son idénticos byte a byte a los de TS con el mismo reloj,
// el mismo uniqueId y la misma clave (RSA PKCS#1 v1.5 es determinista).
func TestTRAyCMSParidad(t *testing.T) {
	r := cargarReferencia(t)
	creds := map[int]*credentials{}
	var err error
	if creds[0], err = parseCredentials(leer(t, "cert.pem"), leer(t, "key.pem"), ""); err != nil {
		t.Fatal(err)
	}
	if creds[1], err = parseCredentials(leer(t, "arca-cert.pem"), leer(t, "arca-key.pem"), ""); err != nil {
		t.Fatal(err)
	}
	for i, c := range r.Casos {
		tra, err := createTRA("wsfe", c.Now, c.UniqueID, DefaultTokenTTL)
		if err != nil {
			t.Fatal(err)
		}
		if tra != c.TRA {
			t.Errorf("caso %d: TRA\n%q\nTS:\n%q", i, tra, c.TRA)
		}
		cms, err := signTRA(creds[i%2], tra, c.Now)
		if err != nil {
			t.Fatal(err)
		}
		if cms != c.CMS {
			t.Errorf("caso %d: el CMS difiere del de TS", i)
		}
	}
}

// El CMS pasa la verificación de openssl (si está instalado).
func TestCMSOpenSSL(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl no está instalado")
	}
	creds, err := parseCredentials(leer(t, "cert.pem"), leer(t, "key.pem"), "")
	if err != nil {
		t.Fatal(err)
	}
	tra, _ := createTRA("wsfe", time.Now(), 1, DefaultTokenTTL)
	cms, err := signTRA(creds, tra, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	der, _ := base64.StdEncoding.DecodeString(cms)
	path := filepath.Join(t.TempDir(), "tra.cms")
	if err := os.WriteFile(path, der, 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // la ruta es un temporal del test
	out, err := exec.CommandContext(t.Context(), "openssl", "cms", "-verify", "-noverify", "-inform", "DER", "-in", path).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "<service>wsfe</service>") {
		t.Fatalf("openssl: %v\n%s", err, out)
	}
}
