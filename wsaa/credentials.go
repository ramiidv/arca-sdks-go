package wsaa

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des" //nolint:gosec // 3DES y DES: claves encriptadas que el SDK de TypeScript acepta.
	"crypto/pbkdf2"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // PBKDF2 con HMAC-SHA1 y PKCS#12: formatos de clave que acepta el SDK de TypeScript.
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"hash"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/ramiidv/arca-sdks-go/common"
)

// credentials son el certificado y la clave ya leídos.
type credentials struct {
	cert *x509.Certificate
	key  *rsa.PrivateKey
}

func invalidCredential(field, message string, cause error) *common.ValidationError {
	prefix := "Clave privada inválida"
	if field == "cert" {
		prefix = "Certificado inválido"
	}
	return &common.ValidationError{
		Message: prefix + ": " + message,
		Field:   field,
		Details: []common.ValidationErrorDetail{{Field: field, Message: message}},
		Cause:   cause,
	}
}

func parseCertificate(certPEM string) (*x509.Certificate, error) {
	if !strings.Contains(certPEM, "-----BEGIN CERTIFICATE-----") {
		return nil, invalidCredential("cert", "se esperaba un certificado X.509 en formato PEM (-----BEGIN CERTIFICATE-----)", nil)
	}
	fail := func(err error) error {
		return invalidCredential("cert", "no se pudo leer el PEM (debe ser un certificado RSA): "+err.Error(), err)
	}
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, fail(errors.New("el primer bloque PEM no es un CERTIFICATE"))
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fail(err)
	}
	if _, ok := cert.PublicKey.(*rsa.PublicKey); !ok {
		return nil, fail(errors.New("la clave pública no es RSA"))
	}
	return cert, nil
}

var keyHeaderRE = regexp.MustCompile(`-----BEGIN (RSA |ENCRYPTED )?PRIVATE KEY-----`)

// errWrongPassphrase indica que la clave no se pudo desencriptar.
var errWrongPassphrase = errors.New("contraseña incorrecta")

func parsePrivateKey(keyPEM, passphrase string) (*rsa.PrivateKey, error) {
	if !keyHeaderRE.MatchString(keyPEM) {
		return nil, invalidCredential("key", "se esperaba una clave privada RSA en formato PEM (-----BEGIN PRIVATE KEY-----)", nil)
	}
	encrypted := strings.Contains(keyPEM, "ENCRYPTED")
	if encrypted && passphrase == "" {
		return nil, invalidCredential("key", "la clave está encriptada: indicá la contraseña en KeyPassphrase", nil)
	}
	key, err := decodePrivateKey(keyPEM, passphrase)
	if errors.Is(err, errWrongPassphrase) {
		return nil, invalidCredential("key", "no se pudo desencriptar (contraseña incorrecta)", err)
	}
	if err != nil {
		return nil, invalidCredential("key", "no se pudo leer el PEM (debe ser una clave RSA): "+err.Error(), err)
	}
	return key, nil
}

func decodePrivateKey(keyPEM, passphrase string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		return nil, errors.New("PEM ilegible")
	}
	der := block.Bytes
	switch block.Type {
	case "RSA PRIVATE KEY":
		//nolint:staticcheck // PEM legacy (Proc-Type: 4,ENCRYPTED): se mantiene porque el SDK de TypeScript lo acepta.
		if x509.IsEncryptedPEMBlock(block) {
			var err error
			//nolint:staticcheck // ídem: compatibilidad con las claves que acepta el SDK de TypeScript.
			if der, err = x509.DecryptPEMBlock(block, []byte(passphrase)); err != nil {
				return nil, errWrongPassphrase
			}
			key, err := x509.ParsePKCS1PrivateKey(der)
			if err != nil {
				return nil, errWrongPassphrase
			}
			return key, nil
		}
		return x509.ParsePKCS1PrivateKey(der)
	case "ENCRYPTED PRIVATE KEY":
		plain, err := decryptPKCS8(der, passphrase)
		if err != nil {
			return nil, err
		}
		key, err := x509.ParsePKCS8PrivateKey(plain)
		if err != nil {
			return nil, errWrongPassphrase
		}
		return rsaKey(key)
	case "PRIVATE KEY":
		key, err := x509.ParsePKCS8PrivateKey(der)
		if err != nil {
			return nil, err
		}
		return rsaKey(key)
	}
	return nil, fmt.Errorf("el tipo de PEM %q no es una clave privada", block.Type)
}

func rsaKey(key any) (*rsa.PrivateKey, error) {
	k, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("la clave no es RSA")
	}
	return k, nil
}

var (
	oidPBES2          = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 5, 13}
	oidPBKDF2         = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 5, 12}
	oidPBEWithSHA3DES = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 12, 1, 3}
	oidAES128CBC      = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 2}
	oidAES192CBC      = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 22}
	oidAES256CBC      = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 42}
	oidDESEDE3CBC     = asn1.ObjectIdentifier{1, 2, 840, 113549, 3, 7}
	oidDESCBC         = asn1.ObjectIdentifier{1, 3, 14, 3, 2, 7}
	hmacPRFs          = map[string]func() hash.Hash{
		"1.2.840.113549.2.7":  sha1.New,
		"1.2.840.113549.2.8":  sha256.New224,
		"1.2.840.113549.2.9":  sha256.New,
		"1.2.840.113549.2.10": sha512.New384,
		"1.2.840.113549.2.11": sha512.New,
	}
)

type encryptedPrivateKeyInfo struct {
	Algorithm pkix.AlgorithmIdentifier
	Data      []byte
}

type pbes2Params struct {
	KDF        pkix.AlgorithmIdentifier
	Encryption pkix.AlgorithmIdentifier
}

type pbkdf2Params struct {
	Salt       []byte
	Iterations int
	KeyLength  int                      `asn1:"optional"`
	PRF        pkix.AlgorithmIdentifier `asn1:"optional"`
}

type pbeParams struct {
	Salt       []byte
	Iterations int
}

// maxIterations acota el costo de una clave con un número de iteraciones absurdo.
const maxIterations = 10_000_000

// decryptPKCS8 desencripta un EncryptedPrivateKeyInfo (PKCS#8): PBES2 con
// PBKDF2 (HMAC-SHA1/224/256/384/512) y AES-CBC, 3DES o DES, o PBE de PKCS#12
// con SHA-1 y 3DES. Son los que acepta node-forge en el SDK de TypeScript,
// salvo RC2.
func decryptPKCS8(der []byte, passphrase string) ([]byte, error) {
	var info encryptedPrivateKeyInfo
	if _, err := asn1.Unmarshal(der, &info); err != nil {
		return nil, fmt.Errorf("EncryptedPrivateKeyInfo ilegible: %w", err)
	}
	switch {
	case info.Algorithm.Algorithm.Equal(oidPBES2):
		return decryptPBES2(info, passphrase)
	case info.Algorithm.Algorithm.Equal(oidPBEWithSHA3DES):
		var p pbeParams
		if _, err := asn1.Unmarshal(info.Algorithm.Parameters.FullBytes, &p); err != nil {
			return nil, fmt.Errorf("parámetros PBE ilegibles: %w", err)
		}
		if p.Iterations < 1 || p.Iterations > maxIterations {
			return nil, fmt.Errorf("cantidad de iteraciones inválida: %d", p.Iterations)
		}
		key := pkcs12KDF(passphrase, p.Salt, 1, p.Iterations, 24)
		iv := pkcs12KDF(passphrase, p.Salt, 2, p.Iterations, 8)
		block, err := des.NewTripleDESCipher(key) //nolint:gosec // lo define PKCS#12; se usa solo para leer claves que ya están encriptadas así
		if err != nil {
			return nil, err
		}
		return decryptCBC(block, iv, info.Data)
	}
	return nil, fmt.Errorf("algoritmo de encriptación no soportado: %s", info.Algorithm.Algorithm)
}

func decryptPBES2(info encryptedPrivateKeyInfo, passphrase string) ([]byte, error) {
	var params pbes2Params
	if _, err := asn1.Unmarshal(info.Algorithm.Parameters.FullBytes, &params); err != nil {
		return nil, fmt.Errorf("parámetros PBES2 ilegibles: %w", err)
	}
	if !params.KDF.Algorithm.Equal(oidPBKDF2) {
		return nil, fmt.Errorf("derivación de clave no soportada: %s", params.KDF.Algorithm)
	}
	var kdf pbkdf2Params
	if _, err := asn1.Unmarshal(params.KDF.Parameters.FullBytes, &kdf); err != nil {
		return nil, fmt.Errorf("parámetros PBKDF2 ilegibles: %w", err)
	}
	if kdf.Iterations < 1 || kdf.Iterations > maxIterations {
		return nil, fmt.Errorf("cantidad de iteraciones inválida: %d", kdf.Iterations)
	}
	prf := sha1.New
	if len(kdf.PRF.Algorithm) > 0 {
		var ok bool
		if prf, ok = hmacPRFs[kdf.PRF.Algorithm.String()]; !ok {
			return nil, fmt.Errorf("PRF no soportada: %s", kdf.PRF.Algorithm)
		}
	}
	var iv []byte
	if _, err := asn1.Unmarshal(params.Encryption.Parameters.FullBytes, &iv); err != nil {
		return nil, fmt.Errorf("IV ilegible: %w", err)
	}
	enc := params.Encryption.Algorithm
	var keyLen int
	var newCipher func([]byte) (cipher.Block, error)
	switch {
	case enc.Equal(oidAES128CBC):
		keyLen, newCipher = 16, aes.NewCipher
	case enc.Equal(oidAES192CBC):
		keyLen, newCipher = 24, aes.NewCipher
	case enc.Equal(oidAES256CBC):
		keyLen, newCipher = 32, aes.NewCipher
	case enc.Equal(oidDESEDE3CBC):
		keyLen, newCipher = 24, des.NewTripleDESCipher
	case enc.Equal(oidDESCBC):
		keyLen, newCipher = 8, des.NewCipher
	default:
		return nil, fmt.Errorf("cifrado no soportado: %s", enc)
	}
	if kdf.KeyLength != 0 && kdf.KeyLength != keyLen {
		return nil, fmt.Errorf("largo de clave %d inválido para %s", kdf.KeyLength, enc)
	}
	key, err := pbkdf2.Key(prf, passphrase, kdf.Salt, kdf.Iterations, keyLen)
	if err != nil {
		return nil, err
	}
	block, err := newCipher(key)
	if err != nil {
		return nil, err
	}
	return decryptCBC(block, iv, info.Data)
}

// decryptCBC desencripta y quita el padding PKCS#7. Un padding inválido es
// casi siempre una contraseña incorrecta.
func decryptCBC(block cipher.Block, iv, data []byte) ([]byte, error) {
	bs := block.BlockSize()
	if len(iv) != bs || len(data) == 0 || len(data)%bs != 0 {
		return nil, errors.New("datos encriptados con un largo inválido")
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, data)
	last := out[len(out)-1]
	pad := int(last)
	if pad == 0 || pad > bs || !bytes.Equal(out[len(out)-pad:], bytes.Repeat([]byte{last}, pad)) {
		return nil, errWrongPassphrase
	}
	return out[:len(out)-pad], nil
}

// pkcs12KDF es la derivación de PKCS#12 (RFC 7292, apéndice B.2) con SHA-1.
// id es 1 para la clave y 2 para el IV.
func pkcs12KDF(passphrase string, salt []byte, id byte, iterations, size int) []byte {
	const u, v = 20, 64
	// La contraseña va en BMPString (UTF-16BE) con dos ceros al final.
	units := utf16.Encode([]rune(passphrase))
	pass := make([]byte, 0, 2*len(units)+2)
	for _, c := range units {
		pass = append(pass, byte(c>>8), byte(c)) //nolint:gosec // UTF-16 big-endian
	}
	pass = append(pass, 0, 0)

	fill := func(src []byte) []byte {
		if len(src) == 0 {
			return nil
		}
		n := v * ((len(src) + v - 1) / v)
		out := make([]byte, n)
		for i := range out {
			out[i] = src[i%len(src)]
		}
		return out
	}
	d := bytes.Repeat([]byte{id}, v)
	i := append(fill(salt), fill(pass)...)
	var out []byte
	for len(out) < size {
		h := sha1.New() //nolint:gosec // lo define PKCS#12; se usa solo para leer claves que ya están encriptadas así
		h.Write(d)
		h.Write(i)
		a := h.Sum(nil)
		for range iterations - 1 {
			s := sha1.Sum(a) //nolint:gosec // lo define PKCS#12; se usa solo para leer claves que ya están encriptadas así
			a = s[:]
		}
		out = append(out, a...)
		// I_j = (I_j + B + 1) mod 2^(v*8), con B = A repetido hasta v bytes.
		b := fill(a)[:v]
		for j := 0; j < len(i); j += v {
			carry := 1
			for k := v - 1; k >= 0; k-- {
				sum := int(i[j+k]) + int(b[k]) + carry
				i[j+k] = byte(sum) //nolint:gosec // suma módulo 256, con acarreo
				carry = sum >> 8
			}
		}
	}
	return out[:size]
}

// parseCredentials lee el certificado y la clave y verifica que se
// correspondan.
func parseCredentials(certPEM, keyPEM, passphrase string) (*credentials, error) {
	cert, err := parseCertificate(certPEM)
	if err != nil {
		return nil, err
	}
	key, err := parsePrivateKey(keyPEM, passphrase)
	if err != nil {
		return nil, err
	}
	pub := cert.PublicKey.(*rsa.PublicKey)
	if pub.N.Cmp(key.N) != 0 || pub.E != key.E {
		return nil, invalidCredential("key", "no corresponde al certificado (la clave pública del certificado es otra)", nil)
	}
	return &credentials{cert: cert, key: key}, nil
}

// CertificateInfo son los datos de un certificado X.509.
type CertificateInfo struct {
	// Subject es el sujeto (ej: "CN=miapp, SERIALNUMBER=CUIT 20123456786").
	Subject string
	// Issuer es el emisor (ej: "CN=Computadores, O=AFIP, C=AR, SERIALNUMBER=CUIT 33693450239").
	Issuer    string
	NotBefore time.Time
	NotAfter  time.Time
	// CUIT es la del titular, del atributo serialNumber del sujeto
	// ("CUIT 20123456786"); vacía si no la tiene.
	CUIT string
}

// Nombres de los atributos como los muestra node-forge: la sigla si la tiene
// y, si no, el nombre en mayúsculas.
var attrNames = map[string]string{
	"2.5.4.3": "CN", "2.5.4.6": "C", "2.5.4.7": "L", "2.5.4.8": "ST", "2.5.4.10": "O", "2.5.4.11": "OU",
	"1.2.840.113549.1.9.1": "E", "2.5.4.4": "SURNAME", "2.5.4.5": "SERIALNUMBER", "2.5.4.9": "STREETADDRESS",
	"2.5.4.12": "TITLE", "2.5.4.13": "DESCRIPTION", "2.5.4.15": "BUSINESSCATEGORY", "2.5.4.17": "POSTALCODE",
	"2.5.4.42": "GIVENNAME", "2.5.4.65": "PSEUDONYM",
	"1.3.6.1.4.1.311.60.2.1.2": "JURISDICTIONOFINCORPORATIONSTATEORPROVINCENAME",
	"1.3.6.1.4.1.311.60.2.1.3": "JURISDICTIONOFINCORPORATIONCOUNTRYNAME",
}

func nameString(names []pkix.AttributeTypeAndValue) string {
	parts := make([]string, len(names))
	for i, n := range names {
		label, ok := attrNames[n.Type.String()]
		if !ok {
			label = n.Type.String()
		}
		parts[i] = label + "=" + fmt.Sprint(n.Value)
	}
	return strings.Join(parts, ", ")
}

var cuitRE = regexp.MustCompile(`(?i)CUIT\s*(\d{11})`)

// ReadCertificateInfo devuelve el sujeto, el emisor, la vigencia y la CUIT del
// titular de un certificado X.509 en PEM. Los certificados de ARCA llevan la
// CUIT en el serialNumber del sujeto ("CUIT 20123456786"). Si el PEM no es un
// certificado válido devuelve un [*common.ValidationError].
func ReadCertificateInfo(certPEM string) (CertificateInfo, error) {
	cert, err := parseCertificate(certPEM)
	if err != nil {
		return CertificateInfo{}, err
	}
	info := CertificateInfo{
		Subject:   nameString(cert.Subject.Names),
		Issuer:    nameString(cert.Issuer.Names),
		NotBefore: cert.NotBefore,
		NotAfter:  cert.NotAfter,
	}
	for _, n := range cert.Subject.Names {
		if n.Type.String() == "2.5.4.5" {
			if m := cuitRE.FindStringSubmatch(fmt.Sprint(n.Value)); m != nil {
				info.CUIT = m[1]
			}
			break
		}
	}
	return info, nil
}
