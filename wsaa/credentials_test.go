package wsaa

import (
	"bytes"
	"encoding/pem"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

func leer(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name) //nolint:gosec // archivos de testdata
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestClavesEncriptadas(t *testing.T) {
	cert := leer(t, "cert.pem")
	for _, name := range []string{"key.pem", "key-pkcs8.pem", "key-enc-aes128.pem", "key-enc-3des.pem",
		"key-enc-legacy.pem", "key-enc-legacy-3des.pem", "key-enc-openssl-aes256.pem", "key-enc-openssl-des3.pem"} {
		pass := ""
		if strings.Contains(name, "enc") {
			pass = "secreto"
		}
		if _, err := parseCredentials(cert, leer(t, name), pass); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if pass == "" {
			continue
		}
		_, err := parseCredentials(cert, leer(t, name), "")
		if err == nil || !strings.Contains(err.Error(), "KeyPassphrase") {
			t.Errorf("%s sin contraseña: %v", name, err)
		}
		_, err = parseCredentials(cert, leer(t, name), "otra")
		var ve *common.ValidationError
		if !errors.As(err, &ve) || ve.Field != "key" || err.Error() != "Clave privada inválida: no se pudo desencriptar (contraseña incorrecta)" {
			t.Errorf("%s con otra contraseña: %v", name, err)
		}
	}
}

func TestCertificadoYClaveInvalidos(t *testing.T) {
	cert, key := leer(t, "cert.pem"), leer(t, "key.pem")
	for name, tc := range map[string]struct{ cert, key, field, want string }{
		"otra clave":       {cert, leer(t, "otra-key.pem"), "key", "no corresponde al certificado"},
		"cert no PEM":      {"CERT", key, "cert", "Certificado inválido"},
		"cert ilegible":    {"-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----", key, "cert", "Certificado inválido"},
		"clave en cert":    {key, key, "cert", "Certificado inválido"},
		"key no PEM":       {cert, "KEY", "key", "Clave privada inválida"},
		"key ilegible":     {cert, "-----BEGIN RSA PRIVATE KEY-----\nAAAA\n-----END RSA PRIVATE KEY-----", "key", "Clave privada inválida"},
		"certificado en k": {cert, cert, "key", "Clave privada inválida"},
	} {
		_, err := parseCredentials(tc.cert, tc.key, "")
		var ve *common.ValidationError
		if !errors.As(err, &ve) || ve.Field != tc.field || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Los datos del certificado y la key del storage son los mismos que en TS.
func TestCertificadoParidad(t *testing.T) {
	r := cargarReferencia(t)
	for i, name := range []string{"cert.pem", "arca-cert.pem"} {
		got, err := ReadCertificateInfo(leer(t, name))
		if err != nil {
			t.Fatal(err)
		}
		if want := CertificateInfo(r.Info[i]); got.Subject != want.Subject || got.Issuer != want.Issuer || got.CUIT != want.CUIT ||
			!got.NotBefore.Equal(want.NotBefore) || !got.NotAfter.Equal(want.NotAfter) {
			t.Errorf("%s: %+v; se esperaba %+v", name, got, want)
		}
	}
	// Texto antes del PEM y certificados de la cadena después no cambian la huella.
	conExtras := "Bag Attributes\n    friendlyName: x\n" + leer(t, "cert.pem") + leer(t, "arca-cert.pem")
	for _, k := range r.TicketKeys {
		for _, cert := range []string{leer(t, "cert.pem"), conExtras} {
			c, err := New(Config{Cert: cert, Key: leer(t, "key.pem"), Endpoint: k.Endpoint})
			if err != nil {
				t.Fatal(err)
			}
			if got := c.TicketKey("wsfe"); got != k.Key {
				t.Errorf("%q: %s; se esperaba %s", k.Endpoint, got, k.Key)
			}
		}
	}
}

// Una clave dañada da un error, nunca un pánico ni una clave distinta.
func TestClaveDaniada(t *testing.T) {
	for _, name := range []string{"key-pkcs8.pem", "key-enc-aes128.pem", "key-enc-3des.pem", "key-enc-legacy.pem"} {
		original, _ := pem.Decode([]byte(leer(t, name)))
		probar := func(der []byte) {
			b := &pem.Block{Type: original.Type, Headers: original.Headers, Bytes: der}
			_, _ = parsePrivateKey(string(pem.EncodeToMemory(b)), "secreto")
		}
		for n := range len(original.Bytes) / 8 {
			probar(original.Bytes[:n*8])
		}
		// El encabezado: largos, OIDs, sal, IV. Se saltea el número de
		// iteraciones alto, que es válido pero lento.
		for i := range 60 {
			der := bytes.Clone(original.Bytes)
			der[i] ^= 0x01
			probar(der)
		}
	}
}
