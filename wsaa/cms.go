package wsaa

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
)

// OIDs del CMS (RFC 5652) y de PKCS#9.
var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidData          = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	oidSHA256        = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}
	oidRSAEncryption = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
	oidContentType   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	oidSigningTime   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 5}
)

// Tags DER.
const (
	tagInteger     = 0x02
	tagOctetString = 0x04
	tagUTCTime     = 0x17
	tagGeneralized = 0x18
	tagSequence    = 0x30
	tagSet         = 0x31
	tagContext0    = 0xA0
)

// tlv codifica un elemento DER con largo definido mínimo.
func tlv(tag byte, content ...[]byte) []byte {
	n := 0
	for _, c := range content {
		n += len(c)
	}
	out := []byte{tag}
	switch {
	case n < 0x80:
		out = append(out, byte(n))
	default:
		var l []byte
		for x := n; x > 0; x >>= 8 {
			l = append([]byte{byte(x)}, l...)
		}
		out = append(out, 0x80|byte(len(l))) //nolint:gosec // l tiene a lo sumo 8 bytes
		out = append(out, l...)
	}
	for _, c := range content {
		out = append(out, c...)
	}
	return out
}

func oid(o asn1.ObjectIdentifier) []byte {
	b, _ := asn1.Marshal(o)
	return b
}

// algorithm es un AlgorithmIdentifier con parámetros NULL.
func algorithm(o asn1.ObjectIdentifier) []byte {
	return tlv(tagSequence, oid(o), []byte{0x05, 0x00})
}

// rawSerial devuelve el INTEGER del número de serie tal como está en el
// certificado (node-forge copia los bytes originales).
func rawSerial(tbs []byte) ([]byte, error) {
	var seq asn1.RawValue
	if _, err := asn1.Unmarshal(tbs, &seq); err != nil {
		return nil, err
	}
	rest := seq.Bytes
	for range 2 {
		var v asn1.RawValue
		var err error
		if rest, err = asn1.Unmarshal(rest, &v); err != nil {
			return nil, err
		}
		if v.Class == asn1.ClassContextSpecific && v.Tag == 0 {
			continue // [0] version
		}
		if v.Class != asn1.ClassUniversal || v.Tag != tagInteger {
			return nil, errors.New("el certificado no tiene número de serie")
		}
		return v.FullBytes, nil
	}
	return nil, errors.New("el certificado no tiene número de serie")
}

// signingTime codifica la hora como node-forge: UTCTime (AAMMDDhhmmssZ) entre
// 1950 y 2049, GeneralizedTime fuera de ese rango, sin fracción de segundo.
func signingTime(t time.Time) []byte {
	t = t.UTC()
	if y := t.Year(); y >= 1950 && y < 2050 {
		return tlv(tagUTCTime, []byte(t.Format("060102150405Z")))
	}
	return tlv(tagGeneralized, []byte(fmt.Sprintf("%d%s", t.Year(), t.Format("0102150405Z"))))
}

// signTRA firma el TRA con CMS SignedData (RFC 5652) y lo devuelve en base64:
// contenido adjunto, SHA-256 y RSA PKCS#1 v1.5, con los atributos firmados
// contentType, messageDigest y signingTime. El DER es el mismo que arma
// node-forge en el SDK de TypeScript, incluido el orden de los atributos (no
// se ordenan como pide DER para un SET OF): es el CMS que ARCA ya acepta.
func signTRA(creds *credentials, tra string, now time.Time) (string, error) {
	content := []byte(tra)
	digest := sha256.Sum256(content)

	attrs := [][]byte{
		tlv(tagSequence, oid(oidContentType), tlv(tagSet, oid(oidData))),
		tlv(tagSequence, oid(oidMessageDigest), tlv(tagSet, tlv(tagOctetString, digest[:]))),
		tlv(tagSequence, oid(oidSigningTime), tlv(tagSet, signingTime(now))),
	}
	// Se firman los atributos codificados como SET, no con el tag [0].
	attrsDigest := sha256.Sum256(tlv(tagSet, attrs...))
	sig, err := rsa.SignPKCS1v15(rand.Reader, creds.key, crypto.SHA256, attrsDigest[:])
	if err != nil {
		return "", fmt.Errorf("wsaa: no se pudo firmar el TRA: %w", err)
	}
	serial, err := rawSerial(creds.cert.RawTBSCertificate)
	if err != nil {
		return "", fmt.Errorf("wsaa: %w", err)
	}

	signerInfo := tlv(tagSequence,
		[]byte{tagInteger, 1, 1},
		tlv(tagSequence, creds.cert.RawIssuer, serial),
		algorithm(oidSHA256),
		tlv(tagContext0, attrs...),
		algorithm(oidRSAEncryption),
		tlv(tagOctetString, sig),
	)
	signedData := tlv(tagSequence,
		[]byte{tagInteger, 1, 1},
		tlv(tagSet, algorithm(oidSHA256)),
		tlv(tagSequence, oid(oidData), tlv(tagContext0, tlv(tagOctetString, content))),
		tlv(tagContext0, creds.cert.Raw),
		tlv(tagSet, signerInfo),
	)
	der := tlv(tagSequence, oid(oidSignedData), tlv(tagContext0, signedData))
	return base64.StdEncoding.EncodeToString(der), nil
}
