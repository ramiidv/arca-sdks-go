package wsaa

import (
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
)

const (
	// Namespace es el namespace de los mensajes de WSAA.
	Namespace = "http://wsaa.view.sua.dvadac.desein.afip.gov"
	// EndpointTesting es la URL de WSAA de homologación.
	EndpointTesting = "https://wsaahomo.afip.gov.ar/ws/services/LoginCms"
	// EndpointProduction es la URL de WSAA de producción.
	EndpointProduction = "https://wsaa.afip.gov.ar/ws/services/LoginCms"
)

const (
	// DefaultLoginErrorCooldown es el valor por defecto de
	// Config.LoginErrorCooldown.
	DefaultLoginErrorCooldown = time.Minute
	// Forever es una espera que no termina sola. En
	// Config.PermanentErrorCooldown, dura hasta que se llame a
	// ResetLoginCooldown, ClearTicket o ClearAllTickets.
	Forever time.Duration = math.MaxInt64

	// Lapso en el que WSAA rechaza un pedido repetido
	// (coe.alreadyAuthenticated), según el manual del desarrollador (§10.6).
	alreadyAuthenticatedProduction = 2 * time.Minute
	alreadyAuthenticatedTesting    = 10 * time.Minute

	// maxClockOffset es el desfase de reloj máximo que se acepta o se aplica:
	// uno mayor indica un header Date absurdo.
	maxClockOffset = 24 * time.Hour
)

// Config es la configuración de [New]. Solo Cert y Key son obligatorios; en el
// resto, el valor cero usa el valor por defecto.
//
// Al imprimirla con fmt o slog, la clave y su contraseña no aparecen. Esa
// protección no alcanza a una Config guardada en un campo no exportado de otro
// struct, porque ahí fmt no usa sus métodos: no la conserves después de crear el
// cliente.
type Config struct {
	// Cert es el certificado X.509 en formato PEM.
	Cert string
	// Key es la clave privada RSA en formato PEM (PKCS#1 o PKCS#8, encriptada
	// o no). Tiene que corresponder a Cert.
	Key string
	// KeyPassphrase es la contraseña de Key, si está encriptada.
	KeyPassphrase string
	// Production usa WSAA de producción. Por defecto, homologación.
	Production bool
	// Endpoint es la URL de WSAA. Si se indica, Production no elige la URL.
	// Tiene que ser https:// (http:// solo en loopback: localhost,
	// 127.0.0.0/8, ::1), sin usuario ni contraseña.
	Endpoint string
	// TokenTTL es la vigencia del pedido de ticket (TRA), entre 1 minuto y
	// [MaxTokenTTL]. Por defecto, [DefaultTokenTTL]. No es la vida del ticket
	// de acceso: WSAA emite cada uno por 12 horas.
	TokenTTL time.Duration
	// Timeout de cada intento de login. Por defecto, 30 segundos. También es
	// el plazo de cada operación del TicketStorage durante un login.
	Timeout time.Duration
	// Retries es la cantidad de reintentos del login ante errores de red en
	// los que es seguro que el pedido no se envió (DNS, conexión rechazada).
	// nil: 1. Un timeout o un 5xx no se reintentan: WSAA pudo haber emitido
	// el ticket.
	Retries *int
	// RetryDelay es la espera base entre reintentos, que se duplica en cada
	// uno. nil: 1 segundo.
	RetryDelay *time.Duration
	// MaxResponseBytes es el tamaño máximo de una respuesta. Por defecto, 50 MB.
	MaxResponseBytes int64
	// HTTPClient es el cliente HTTP para llamar a WSAA. Se usa una copia que
	// no sigue redirecciones. nil: uno con el transporte de la librería estándar.
	HTTPClient *http.Client
	// Hooks recibe los eventos (auth:* y request:*). Los de un login se emiten
	// desde otra goroutine, porque varias llamadas pueden compartir el login:
	// tiene que ser seguro para uso concurrente.
	Hooks common.EventHandler
	// TicketStorage guarda los tickets fuera del proceso. Sin storage, un
	// reinicio pierde el ticket y WSAA rechaza el login siguiente durante un
	// lapso de retención (ver [common.TicketVigenteError]). Recomendado en
	// producción.
	TicketStorage TicketStorage
	// ClockOffset es la diferencia entre el reloj de ARCA y el local (reloj de
	// ARCA menos reloj local), de hasta 24 horas. Se aplica al armar el TRA y
	// al evaluar el vencimiento de los tickets.
	ClockOffset time.Duration
	// DisableAutoClockSkew desactiva la corrección automática del reloj. Por
	// defecto, si WSAA rechaza el login porque el reloj local está desfasado,
	// el cliente calcula la diferencia con el header Date de la respuesta,
	// reintenta una vez y emite un [common.ClockSkewEvent]. Una diferencia de
	// más de 24 horas no se aplica.
	DisableAutoClockSkew bool
	// LoginErrorCooldown es cuánto tiempo, tras un login fallido por un error
	// transitorio (WSAA no disponible, timeout, HTTP 5xx, respuesta ilegible),
	// AccessTicket devuelve el error enseguida sin llamar a WSAA, como pide la
	// especificación. nil: [DefaultLoginErrorCooldown]; 0 lo desactiva. No
	// aplica si el pedido no llegó a enviarse.
	LoginErrorCooldown *time.Duration
	// PermanentErrorCooldown es como LoginErrorCooldown, para los errores que
	// no se resuelven reintentando (certificado vencido o no confiable,
	// servicio no autorizado, etc.): la especificación pide no solicitar
	// nuevos tickets hasta corregir el problema. nil: [Forever]; 0 lo desactiva.
	PermanentErrorCooldown *time.Duration
	// AlreadyAuthenticatedCooldown es cuánto tiempo AccessTicket devuelve un
	// [*common.TicketVigenteError] sin llamar a WSAA, después de que WSAA
	// rechazó un login porque ya hay un ticket vigente. nil: el lapso del
	// manual de WSAA, 2 minutos en producción y 10 en homologación; 0 lo
	// desactiva.
	AlreadyAuthenticatedCooldown *time.Duration
}

// soapOptions son las opciones de transporte de la configuración.
func (c Config) soapOptions() soap.Options {
	return soap.Options{
		Timeout:          c.Timeout,
		Retries:          c.Retries,
		RetryDelay:       c.RetryDelay,
		MaxResponseBytes: c.MaxResponseBytes,
		HTTPClient:       c.HTTPClient,
		Hooks:            c.Hooks,
		MethodName:       "loginCms",
	}
}

func (c Config) tokenTTL() time.Duration {
	if c.TokenTTL == 0 {
		return DefaultTokenTTL
	}
	return c.TokenTTL
}

// validate controla los valores numéricos de la configuración.
func (c Config) validate() error {
	if ttl := c.tokenTTL(); ttl < time.Minute || ttl > MaxTokenTTL {
		return invalidConfig("tokenTTL", c.TokenTTL,
			"una duración entre 1m y 24h (es la vigencia del TRA; WSAA rechaza más de 24 horas)")
	}
	if err := c.soapOptions().Validate(); err != nil {
		return err
	}
	if c.ClockOffset > maxClockOffset || c.ClockOffset < -maxClockOffset {
		return invalidConfig("clockOffset", c.ClockOffset, "una duración entre -24h y 24h")
	}
	for _, w := range []struct {
		field string
		value *time.Duration
	}{
		{"loginErrorCooldown", c.LoginErrorCooldown},
		{"permanentErrorCooldown", c.PermanentErrorCooldown},
		{"alreadyAuthenticatedCooldown", c.AlreadyAuthenticatedCooldown},
	} {
		if w.value != nil && *w.value < 0 {
			return invalidConfig(w.field, *w.value, "una duración mayor o igual que 0")
		}
	}
	return nil
}

func invalidConfig(field string, value any, rule string) *common.ValidationError {
	return &common.ValidationError{
		Message: fmt.Sprintf("%s inválido: %v. Tiene que ser %s.", field, value, rule),
		Field:   field,
		Details: []common.ValidationErrorDetail{{Field: field, Message: "debe ser " + rule, Value: value}},
	}
}

// String muestra la configuración sin el certificado, la clave ni su contraseña.
func (c Config) String() string {
	return fmt.Sprintf("wsaa.Config{Production: %t, Endpoint: %q, Cert: [REDACTED], Key: [REDACTED], KeyPassphrase: [REDACTED]}",
		c.Production, c.Endpoint)
}

// Format hace que todos los verbos de fmt usen String.
func (c Config) Format(f fmt.State, verb rune) { formatRedacted(f, verb, c.String()) }

// LogValue muestra la configuración en slog sin la clave.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// formatRedacted escribe s para cualquier verbo de fmt.
func formatRedacted(f fmt.State, verb rune, s string) {
	if verb == 'q' {
		_, _ = fmt.Fprintf(f, "%q", s)
		return
	}
	_, _ = f.Write([]byte(s))
}
