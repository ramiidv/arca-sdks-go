package arcatest

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// FakeTicketStorage es un [wsaa.TicketStorage] que siempre tiene un ticket
// vigente, así los SDK no llaman a WSAA. Los campos de Ticket que no se indican
// son Token "TOKEN", Sign "SIGN" y un vencimiento dentro de una hora. El valor
// cero está listo para usar.
type FakeTicketStorage struct{ Ticket wsaa.Ticket }

// Get devuelve el ticket.
func (s FakeTicketStorage) Get(context.Context, string, func(error)) (*wsaa.Ticket, error) {
	t := s.Ticket
	if t.Token == "" {
		t.Token = "TOKEN"
	}
	if t.Sign == "" {
		t.Sign = "SIGN"
	}
	if t.ExpirationTime.IsZero() {
		t.ExpirationTime = time.Now().Add(time.Hour)
	}
	return &t, nil
}

// Set no hace nada.
func (FakeTicketStorage) Set(context.Context, string, wsaa.Ticket) error { return nil }

// Delete no hace nada.
func (FakeTicketStorage) Delete(context.Context, string) error { return nil }

var testCert = sync.OnceValues(func() (cert, key string) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(fmt.Sprintf("arcatest: no se pudo generar la clave de prueba: %v", err))
	}
	name := pkix.Name{CommonName: "test"}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      name,
		Issuer:       name,
		NotBefore:    time.Now().Add(-24 * time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &k.PublicKey, k)
	if err != nil {
		panic(fmt.Sprintf("arcatest: no se pudo generar el certificado de prueba: %v", err))
	}
	cert = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	key = string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
	return cert, key
})

// TestCert devuelve un certificado autofirmado y su clave privada, en PEM, para
// firmar pedidos en los tests. Se genera una vez por proceso. ARCA no lo acepta.
func TestCert() (cert, key string) { return testCert() }
