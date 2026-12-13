package arca_test

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

func config() arca.Config {
	cert, key := arcatest.TestCert()
	return arca.Config{CUIT: "20-12345678-6", Cert: cert, Key: key}
}

func clienteWSAA(t *testing.T, cfg wsaa.Config) *wsaa.Client {
	t.Helper()
	cfg.Cert, cfg.Key = arcatest.TestCert()
	c, err := wsaa.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// campoInvalido controla que New devuelva un ValidationError de ese campo y
// devuelve el mensaje.
func campoInvalido(t *testing.T, cfg arca.Config, field string) string {
	t.Helper()
	_, err := arca.New(cfg, "ws_demo")
	var ve *common.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error %v, se esperaba un ValidationError de %s", err, field)
	}
	if ve.Field != field {
		t.Errorf("Field %q, se esperaba %q", ve.Field, field)
	}
	return ve.Message
}

func TestNew(t *testing.T) {
	b, err := arca.New(config(), "ws_demo")
	if err != nil {
		t.Fatal(err)
	}
	if b.CUIT() != "20123456786" || b.Production() || b.WSAA().Endpoint() != wsaa.EndpointTesting {
		t.Errorf("CUIT %q, Production %t, endpoint %q", b.CUIT(), b.Production(), b.WSAA().Endpoint())
	}
	prod := config()
	prod.Production = true
	if b, err = arca.New(prod); err != nil || !b.Production() || b.WSAA().Endpoint() != wsaa.EndpointProduction {
		t.Errorf("producción: %v, %v", b, err)
	}

	mala := config()
	mala.CUIT = "20123456789"
	if _, err := arca.New(mala); !errors.Is(err, common.ErrValidation) {
		t.Errorf("CUIT con el dígito verificador mal: %v", err)
	}
	sinClave := config()
	sinClave.Key = ""
	if _, err := arca.New(sinClave); err == nil {
		t.Error("sin clave y sin WSAA compartido tiene que fallar")
	}
}

// Las opciones de transporte se validan también con un WSAA compartido, que no
// las usa, porque las usa el servicio.
func TestTransporteInvalido(t *testing.T) {
	negativo, demora := -1, -time.Second
	compartido := clienteWSAA(t, wsaa.Config{})
	for field, cambiar := range map[string]func(*arca.Config){
		"timeout":          func(c *arca.Config) { c.Timeout = -1 },
		"retries":          func(c *arca.Config) { c.Retries = &negativo },
		"retryDelay":       func(c *arca.Config) { c.RetryDelay = &demora },
		"maxResponseBytes": func(c *arca.Config) { c.MaxResponseBytes = math.MinInt64 },
		"wsaaEndpoint":     func(c *arca.Config) { c.WSAAEndpoint = "http://ejemplo.test/wsaa" },
	} {
		t.Run(field, func(t *testing.T) {
			cfg := config()
			cambiar(&cfg)
			campoInvalido(t, cfg, field)
			cfg.WSAA = compartido
			campoInvalido(t, cfg, field)
		})
	}
}

func TestWSAACompartidoDeOtroEntorno(t *testing.T) {
	homo, prod := clienteWSAA(t, wsaa.Config{}), clienteWSAA(t, wsaa.Config{Production: true})

	cfg := arca.Config{CUIT: "20123456786", WSAA: prod}
	msg := campoInvalido(t, cfg, "wsaa")
	if !strings.Contains(msg, "es de producción pero el SDK está configurado para homologación") {
		t.Errorf("mensaje: %s", msg)
	}
	cfg.Production = true
	if b, err := arca.New(cfg); err != nil || b.WSAA() != prod {
		t.Errorf("mismo entorno: %v", err)
	}
	cfg.WSAA = homo
	campoInvalido(t, cfg, "wsaa")

	// Con un endpoint propio no se sabe de qué entorno es. Con el oficial
	// escrito a mano, sí.
	propio := clienteWSAA(t, wsaa.Config{Production: true, Endpoint: "https://proxy.test/wsaa"})
	if b, err := arca.New(arca.Config{CUIT: "20123456786", WSAA: propio}); err != nil || b.WSAA() != propio {
		t.Errorf("endpoint propio: %v", err)
	}
	oficial := clienteWSAA(t, wsaa.Config{Endpoint: wsaa.EndpointProduction})
	campoInvalido(t, arca.Config{CUIT: "20123456786", WSAA: oficial}, "wsaa")
}

// Dos SDKs con el mismo cliente de WSAA comparten el ticket: un solo login,
// aunque lo pidan a la vez.
func TestWSAACompartidoHaceUnSoloLogin(t *testing.T) {
	tr := arcatest.NewTransport(arcatest.XMLReply(arcatest.LoginResponse("T1", time.Now().Add(12*time.Hour))))
	compartido := clienteWSAA(t, wsaa.Config{HTTPClient: tr.Client()})
	var wg sync.WaitGroup
	for _, cuit := range []string{"20123456786", "20-12345678-6"} {
		b, err := arca.New(arca.Config{CUIT: cuit, WSAA: compartido}, "wsfe")
		if err != nil {
			t.Fatal(err)
		}
		for range 5 {
			wg.Go(func() {
				tk, err := b.WSAA().AccessTicket(t.Context(), "wsfe")
				if err != nil || tk.Token != "T1" {
					t.Errorf("ticket %v, %v", tk, err)
				}
			})
		}
	}
	wg.Wait()
	if n := len(tr.Calls()); n != 1 {
		t.Errorf("%d logins, se esperaba 1", n)
	}
}

// El cliente de WSAA propio recibe las opciones de la configuración.
func TestOpcionesDeWSAA(t *testing.T) {
	var mu sync.Mutex
	var eventos []string
	login := arcatest.XMLReply(arcatest.LoginResponse("T1", time.Now().Add(12*time.Hour)))
	tr := arcatest.NewTransport(login, login)
	storage := &wsaa.MemoryTicketStorage{}
	cfg := config()
	cfg.HTTPClient = tr.Client()
	cfg.WSAAEndpoint = "https://proxy.test/wsaa"
	cfg.TicketStorage = storage
	cfg.Hooks = func(e common.Event) {
		mu.Lock()
		defer mu.Unlock()
		eventos = append(eventos, e.Type())
	}
	b, err := arca.New(cfg, "wsfe", "wsfex")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"wsfe", "otro"} {
		if _, err := b.WSAA().AccessTicket(t.Context(), s); err != nil {
			t.Fatal(err)
		}
	}
	if got := tr.Calls()[0].URL; got != cfg.WSAAEndpoint {
		t.Errorf("URL %q", got)
	}
	if !strings.Contains(strings.Join(eventos, " "), "auth:login") {
		t.Errorf("eventos %v", eventos)
	}

	// ClearAuthCache borra solo los tickets de los servicios del SDK.
	b.ClearAuthCache(t.Context())
	for s, queda := range map[string]bool{"wsfe": false, "otro": true} {
		tk, err := storage.Get(t.Context(), b.WSAA().TicketKey(s), func(error) {})
		if err != nil || (tk != nil) != queda {
			t.Errorf("%s después de ClearAuthCache: %v, %v", s, tk, err)
		}
	}
}

func TestConfigNoMuestraSecretos(t *testing.T) {
	cfg := config()
	cfg.KeyPassphrase = "la-contraseña"
	var log strings.Builder
	slog.New(slog.NewTextHandler(&log, nil)).Info("x", "cfg", cfg)
	anidada := struct{ C arca.Config }{cfg}
	for _, s := range []string{
		fmt.Sprint(cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg), fmt.Sprintf("%q", cfg), fmt.Sprintf("%x", cfg),
		fmt.Sprintf("%+v", &cfg), fmt.Sprintf("%+v", anidada), log.String(),
	} {
		if strings.Contains(s, "PRIVATE KEY") || strings.Contains(s, "BEGIN") || strings.Contains(s, cfg.KeyPassphrase) {
			t.Errorf("muestra un secreto: %s", s)
		}
		if !strings.Contains(s, "REDACTED") {
			t.Errorf("no usa el formato sin secretos: %s", s)
		}
	}
}

func TestServerStatusOK(t *testing.T) {
	for _, c := range []struct {
		s    arca.ServerStatus
		want bool
	}{
		{arca.ServerStatus{AppServer: "OK", DBServer: "OK", AuthServer: "OK"}, true},
		{arca.ServerStatus{AppServer: "ok", DBServer: "Ok", AuthServer: " ok "}, true},
		{arca.ServerStatus{AppServer: "NO", DBServer: "OK", AuthServer: "OK"}, false},
		{arca.ServerStatus{AppServer: "OK", DBServer: "NO", AuthServer: "OK"}, false},
		{arca.ServerStatus{AppServer: "OK", DBServer: "OK"}, false},
		{arca.ServerStatus{}, false},
	} {
		if got := c.s.OK(); got != c.want {
			t.Errorf("%+v: %t", c.s, got)
		}
	}
}
