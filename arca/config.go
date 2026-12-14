package arca

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// Config es la configuración común de los SDK. CUIT es obligatoria, y también
// Cert y Key salvo que se indique WSAA; en el resto, el valor cero usa el valor
// por defecto.
//
// Al imprimirla con fmt o slog, la clave y su contraseña no aparecen. Esa
// protección no alcanza a una Config guardada en un campo no exportado de otro
// struct, porque ahí fmt no usa sus métodos: no la conserves después de crear el
// cliente.
type Config struct {
	// CUIT es la del contribuyente representado, con o sin guiones.
	CUIT string
	// Production usa el entorno de producción. Por defecto, homologación.
	Production bool

	// WSAA es un cliente de WSAA compartido con otros SDK que usan el mismo
	// certificado. Si se indica, se ignoran los campos de más abajo, desde Cert
	// hasta AlreadyAuthenticatedCooldown, y los eventos auth:* los recibe el
	// Hooks con el que se creó. Tiene que ser del mismo entorno que Production.
	WSAA *wsaa.Client

	// Timeout de cada pedido HTTP. Por defecto, 30 segundos.
	Timeout time.Duration
	// Retries es la cantidad de reintentos de las consultas ante errores
	// transitorios. nil: 1. Las emisiones nunca se reintentan.
	Retries *int
	// RetryDelay es la espera antes del primer reintento, que se duplica en
	// cada uno. nil: 1 segundo.
	RetryDelay *time.Duration
	// MaxResponseBytes es el tamaño máximo de una respuesta. Por defecto, 50 MB.
	MaxResponseBytes int64
	// HTTPClient es el cliente HTTP de todos los pedidos (proxy, mTLS, tests).
	// Se usa una copia que no sigue redirecciones. nil: uno con el transporte
	// de la librería estándar.
	HTTPClient *http.Client
	// Hooks recibe los eventos (auth:* y request:*). Tiene que ser seguro para
	// uso concurrente.
	Hooks common.EventHandler

	// Cert es el certificado X.509 en formato PEM.
	Cert string
	// Key es la clave privada RSA de Cert en formato PEM, encriptada o no.
	Key string
	// KeyPassphrase es la contraseña de Key, si está encriptada.
	KeyPassphrase string
	// TicketStorage guarda los tickets de acceso fuera del proceso.
	// Recomendado en producción (ver [wsaa.TicketStorage]).
	TicketStorage wsaa.TicketStorage
	// WSAAEndpoint es una URL propia de WSAA (proxy, mock). Tiene que ser
	// https:// (http:// solo en loopback), sin usuario ni contraseña.
	WSAAEndpoint string
	// TokenTTL es la vigencia del pedido de ticket (ver wsaa.Config).
	TokenTTL time.Duration
	// ClockOffset es el reloj de ARCA menos el local (ver wsaa.Config).
	ClockOffset time.Duration
	// DisableAutoClockSkew desactiva la corrección automática del reloj (ver
	// wsaa.Config).
	DisableAutoClockSkew bool
	// LoginErrorCooldown, PermanentErrorCooldown y AlreadyAuthenticatedCooldown
	// son las esperas tras un login fallido (ver wsaa.Config).
	LoginErrorCooldown           *time.Duration
	PermanentErrorCooldown       *time.Duration
	AlreadyAuthenticatedCooldown *time.Duration
}

// wsaaConfig es la parte de la configuración que usa el cliente de WSAA.
func (c Config) wsaaConfig() wsaa.Config {
	return wsaa.Config{
		Cert:                         c.Cert,
		Key:                          c.Key,
		KeyPassphrase:                c.KeyPassphrase,
		Production:                   c.Production,
		Endpoint:                     c.WSAAEndpoint,
		TokenTTL:                     c.TokenTTL,
		Timeout:                      c.Timeout,
		Retries:                      c.Retries,
		RetryDelay:                   c.RetryDelay,
		MaxResponseBytes:             c.MaxResponseBytes,
		HTTPClient:                   c.HTTPClient,
		Hooks:                        c.Hooks,
		TicketStorage:                c.TicketStorage,
		ClockOffset:                  c.ClockOffset,
		DisableAutoClockSkew:         c.DisableAutoClockSkew,
		LoginErrorCooldown:           c.LoginErrorCooldown,
		PermanentErrorCooldown:       c.PermanentErrorCooldown,
		AlreadyAuthenticatedCooldown: c.AlreadyAuthenticatedCooldown,
	}
}

// String muestra la configuración sin el certificado, la clave ni su contraseña.
func (c Config) String() string {
	return fmt.Sprintf("arca.Config{CUIT: %q, Production: %t, Cert: [REDACTED], Key: [REDACTED], KeyPassphrase: [REDACTED]}",
		c.CUIT, c.Production)
}

// Format hace que todos los verbos de fmt usen String.
func (c Config) Format(f fmt.State, verb rune) {
	if verb == 'q' {
		_, _ = fmt.Fprintf(f, "%q", c.String())
		return
	}
	_, _ = f.Write([]byte(c.String()))
}

// LogValue muestra la configuración en slog sin la clave.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
