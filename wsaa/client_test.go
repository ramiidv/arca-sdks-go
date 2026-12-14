package wsaa_test

import (
	"bytes"
	"context"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

// Los tests corren en una burbuja de synctest: el reloj es simulado, así las
// esperas y los vencimientos son exactos y no demoran.

func ptr[T any](v T) *T { return &v }

// entorno es un cliente con su transporte simulado y los eventos que emitió.
type entorno struct {
	*wsaa.Client
	tr *arcatest.Transport

	mu      sync.Mutex
	eventos []common.Event
}

func (e *entorno) evento(ev common.Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.eventos = append(e.eventos, ev)
}

// tipos devuelve cuántos eventos hubo de cada tipo.
func (e *entorno) tipos() map[string]int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := map[string]int{}
	for _, ev := range e.eventos {
		n[ev.Type()]++
	}
	return n
}

func nuevo(t *testing.T, cfg wsaa.Config, replies ...arcatest.Reply) *entorno {
	t.Helper()
	return conTransporte(t, cfg, arcatest.NewTransport(replies...))
}

func conTransporte(t *testing.T, cfg wsaa.Config, tr *arcatest.Transport) *entorno {
	t.Helper()
	e := &entorno{tr: tr}
	cfg.Cert, cfg.Key = arcatest.TestCert()
	cfg.HTTPClient = tr.Client()
	if cfg.Retries == nil {
		cfg.Retries = ptr(0)
	}
	if cfg.Hooks == nil {
		cfg.Hooks = e.evento
	}
	c, err := wsaa.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	e.Client = c
	return e
}

func (e *entorno) token(t *testing.T, service, want string) wsaa.Ticket {
	t.Helper()
	got, err := e.AccessTicket(t.Context(), service)
	if err != nil {
		t.Fatalf("AccessTicket(%s): %v", service, err)
	}
	if got.Token != want {
		t.Fatalf("AccessTicket(%s) = %s; se esperaba %s", service, got.Token, want)
	}
	return got
}

// falla pide un ticket que tiene que fallar con un AuthError.
func (e *entorno) falla(t *testing.T, service string) *common.AuthError {
	t.Helper()
	_, err := e.AccessTicket(t.Context(), service)
	var ae *common.AuthError
	if !errors.As(err, &ae) {
		t.Fatalf("AccessTicket(%s): %v; se esperaba un AuthError", service, err)
	}
	return ae
}

func (e *entorno) vigente(t *testing.T) *common.TicketVigenteError {
	t.Helper()
	_, err := e.AccessTicket(t.Context(), "wsfe")
	var ve *common.TicketVigenteError
	if !errors.As(err, &ve) {
		t.Fatalf("%v; se esperaba un TicketVigenteError", err)
	}
	return ve
}

func (e *entorno) logins(t *testing.T, want int) {
	t.Helper()
	if n := len(e.tr.Calls()); n != want {
		t.Fatalf("hubo %d pedidos a WSAA; se esperaban %d", n, want)
	}
}

// ok responde con un ticket de 12 horas, emitido al momento de responder.
func ok(token string) arcatest.Reply {
	return func(r *arcatest.Request) (*http.Response, error) {
		return arcatest.XMLReply(arcatest.LoginResponse(token, time.Now().Add(12*time.Hour)))(r)
	}
}

func fault(code string) arcatest.Reply { return arcatest.FaultReply("ns1:"+code, "error") }

func vigenteReply() arcatest.Reply {
	return arcatest.FaultReply("ns1:coe.alreadyAuthenticated", "El CEE ya posee un TA valido para el acceso al WSN solicitado")
}

// faultReloj rechaza el TRA por el reloj, con el header Date desfasado en d.
func faultReloj(code string, d time.Duration) arcatest.Reply {
	return faultRelojTexto(code, "error", d)
}

func faultRelojTexto(code, texto string, d time.Duration) arcatest.Reply {
	return func(r *arcatest.Request) (*http.Response, error) {
		h := http.Header{"Date": {time.Now().Add(d).UTC().Format(http.TimeFormat)}}
		return arcatest.StatusReply(500, arcatest.Fault("ns1:"+code, texto), h)(r)
	}
}

func guardar(t *testing.T, s wsaa.TicketStorage, key, token string, vence time.Duration) {
	t.Helper()
	if err := s.Set(t.Context(), key, wsaa.Ticket{Token: token, Sign: "s", ExpirationTime: time.Now().Add(vence)}); err != nil {
		t.Fatal(err)
	}
}

func guardado(t *testing.T, s wsaa.TicketStorage, key string) *wsaa.Ticket {
	t.Helper()
	got, err := s.Get(t.Context(), key, nil)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

var in0RE = regexp.MustCompile(`<in0>([^<]+)</in0>`)

// traDe devuelve el TRA que viaja en el CMS de un login.
func traDe(t *testing.T, r *arcatest.Request) string {
	t.Helper()
	m := in0RE.FindStringSubmatch(r.Body)
	if m == nil {
		t.Fatalf("el pedido no tiene in0: %s", r.Body)
	}
	der, err := base64.StdEncoding.DecodeString(m[1])
	if err != nil {
		t.Fatal(err)
	}
	var cms struct {
		Type    asn1.ObjectIdentifier
		Content struct {
			Version int
			Digests asn1.RawValue
			Encap   struct {
				Type    asn1.ObjectIdentifier
				Content []byte `asn1:"explicit,tag:0"`
			}
			Certs   asn1.RawValue
			Signers asn1.RawValue
		} `asn1:"explicit,tag:0"`
	}
	if _, err := asn1.Unmarshal(der, &cms); err != nil {
		t.Fatal(err)
	}
	return string(cms.Content.Encap.Content)
}

func campo(t *testing.T, xml, tag string) string {
	t.Helper()
	m := regexp.MustCompile("<" + tag + ">([^<]+)<").FindStringSubmatch(xml)
	if m == nil {
		t.Fatalf("falta %s en %s", tag, xml)
	}
	return m[1]
}

func fecha(t *testing.T, xml, tag string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, campo(t, xml, tag))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLoginYCache(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		storage := &wsaa.MemoryTicketStorage{}
		e := nuevo(t, wsaa.Config{TicketStorage: storage}, ok("T1"), ok("T2"))
		ticket := e.token(t, "wsfe", "T1")
		if ticket.Sign != "sign-T1" || ticket.Service != "wsfe" || !ticket.ExpirationTime.Equal(time.Now().Add(12*time.Hour)) ||
			!ticket.GenerationTime.Equal(time.Now()) {
			t.Errorf("ticket inesperado: %v", ticket)
		}
		if got := guardado(t, storage, e.TicketKey("wsfe")); got == nil || *got != ticket {
			t.Errorf("guardado %v; se esperaba %v", got, ticket)
		}
		call := e.tr.Calls()[0]
		if call.URL != wsaa.EndpointTesting || call.Method != "loginCms" || call.Header.Get("SOAPAction") != `""` {
			t.Errorf("pedido inesperado: %s %s %q", call.URL, call.Method, call.Header.Get("SOAPAction"))
		}

		e.token(t, "wsfe", "T1")
		e.logins(t, 1)
		if got := e.tipos(); got["auth:login"] != 1 || got["auth:cache-hit"] != 1 {
			t.Errorf("eventos %v", got)
		}

		// Un proceso nuevo usa el del storage.
		otro := nuevo(t, wsaa.Config{TicketStorage: storage})
		otro.token(t, "wsfe", "T1")
		if got := otro.eventos; len(got) != 1 || got[0] != (common.CacheHitEvent{Service: "wsfe", Source: common.TicketSourceStorage}) {
			t.Errorf("eventos %v", got)
		}

		// A dos minutos del vencimiento se renueva.
		time.Sleep(12*time.Hour - 2*time.Minute)
		e.token(t, "wsfe", "T2")
		e.logins(t, 2)
	})
}

func TestStorage(t *testing.T) {
	t.Run("ignora un ticket vencido", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s}, ok("NUEVO"))
			guardar(t, s, e.TicketKey("wsfe"), "VIEJO", -time.Hour)
			e.token(t, "wsfe", "NUEVO")
		})
	})
	t.Run("descarta uno que vence a más de 24 horas", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s}, ok("NUEVO"))
			guardar(t, s, e.TicketKey("wsfe"), "PLANTADO", 30*24*time.Hour)
			e.token(t, "wsfe", "NUEVO")
			guardar(t, s, e.TicketKey("wsfex"), "VIGENTE", 23*time.Hour)
			e.token(t, "wsfex", "VIGENTE")
			e.logins(t, 1)
		})
	})
	t.Run("el desfase de reloj cuenta para el vencimiento", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s, ClockOffset: 2 * time.Hour},
				arcatest.XMLReply(arcatest.LoginResponse("NUEVO", time.Now().Add(14*time.Hour))))
			guardar(t, s, e.TicketKey("wsfe"), "T", time.Hour)
			e.token(t, "wsfe", "NUEVO")
		})
	})
	t.Run("un error del storage no impide loguearse", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{TicketStorage: storageRoto{}}, ok("T1"))
			e.token(t, "wsfe", "T1")
			e.ClearTicket(t.Context(), "wsfe")
			var ops []common.StorageOp
			for _, ev := range e.eventos {
				if se, ok := ev.(common.StorageErrorEvent); ok {
					ops = append(ops, se.Operation)
				}
			}
			if fmt.Sprint(ops) != "[get set delete]" {
				t.Errorf("operaciones %v", ops)
			}
		})
	})
	t.Run("un storage que no responde no traba el login", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{TicketStorage: storageColgado{}, Timeout: time.Second}, ok("T1"))
			e.token(t, "wsfe", "T1")
		})
	})
	t.Run("ignora un ticket incompleto", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := storageFijo{&wsaa.Ticket{Token: "T", ExpirationTime: time.Now().Add(time.Hour)}}
			nuevo(t, wsaa.Config{TicketStorage: s}, ok("T1")).token(t, "wsfe", "T1")
		})
	})
	t.Run("ClearTicket y ClearAllTickets borran también del storage", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s}, ok("A"), ok("B"), ok("C"))
			e.token(t, "wsfe", "A")
			e.token(t, "wscdc", "B")
			e.ClearTicket(t.Context(), "wsfe")
			if guardado(t, s, e.TicketKey("wsfe")) != nil || guardado(t, s, e.TicketKey("wscdc")) == nil {
				t.Error("ClearTicket tiene que borrar solo wsfe")
			}
			e.token(t, "wsfe", "C")
			e.ClearAllTickets(t.Context())
			if guardado(t, s, e.TicketKey("wsfe")) != nil || guardado(t, s, e.TicketKey("wscdc")) != nil {
				t.Error("ClearAllTickets tiene que borrar los dos")
			}
		})
	})
}

type storageRoto struct{}

var errDB = errors.New("db caída")

func (storageRoto) Get(context.Context, string, func(error)) (*wsaa.Ticket, error) { return nil, errDB }
func (storageRoto) Set(context.Context, string, wsaa.Ticket) error                 { return errDB }
func (storageRoto) Delete(context.Context, string) error                           { return errDB }

type storageColgado struct{}

func (storageColgado) Get(ctx context.Context, _ string, _ func(error)) (*wsaa.Ticket, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (storageColgado) Set(ctx context.Context, _ string, _ wsaa.Ticket) error {
	<-ctx.Done()
	return ctx.Err()
}
func (storageColgado) Delete(context.Context, string) error { return nil }

type storageFijo struct{ t *wsaa.Ticket }

func (s storageFijo) Get(context.Context, string, func(error)) (*wsaa.Ticket, error) { return s.t, nil }
func (storageFijo) Set(context.Context, string, wsaa.Ticket) error                   { return nil }
func (storageFijo) Delete(context.Context, string) error                             { return nil }

func TestConcurrencia(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := arcatest.NewTransportFunc(func(r *arcatest.Request) (*http.Response, error) {
			service := regexp.MustCompile(`<service>([^<]+)<`).FindStringSubmatch(string(mustTRA(r)))[1]
			if service == "wsfe" {
				time.Sleep(20 * time.Millisecond)
			}
			return ok("T-" + service)(r)
		})
		e := conTransporte(t, wsaa.Config{TicketStorage: &wsaa.MemoryTicketStorage{}}, tr)
		var wg sync.WaitGroup
		for i := range 40 {
			service := []string{"wsfe", "wsmtxca"}[i%2]
			wg.Go(func() {
				got, err := e.AccessTicket(t.Context(), service)
				if err != nil || got.Token != "T-"+service {
					t.Errorf("%s: %s, %v", service, got.Token, err)
				}
			})
		}
		wg.Wait()
		e.logins(t, 2)
	})
}

// mustTRA extrae el TRA sin parsear el CMS: es texto dentro del DER.
func mustTRA(r *arcatest.Request) []byte {
	der, _ := base64.StdEncoding.DecodeString(in0RE.FindStringSubmatch(r.Body)[1])
	return der
}

func TestCancelacion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		motivo := errors.New("el usuario canceló")
		abortada := func(err error) {
			t.Helper()
			var se *common.SoapError
			if !errors.As(err, &se) || !se.Aborted || se.Uncertain || !errors.Is(err, motivo) {
				t.Fatalf("%v; se esperaba un SoapError cancelado con su motivo", err)
			}
		}
		// Ya cancelado: no se inicia un login.
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(motivo)
		e := nuevo(t, wsaa.Config{}, func(r *arcatest.Request) (*http.Response, error) {
			select {
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-time.After(5 * time.Second):
				return ok("T1")(r)
			}
		})
		_, err := e.AccessTicket(ctx, "wsfe")
		abortada(err)
		e.logins(t, 0)

		// Cancelado durante el login: el login sigue y deja el ticket.
		ctx, cancel = context.WithCancelCause(t.Context())
		time.AfterFunc(time.Second, func() { cancel(motivo) })
		start := time.Now()
		_, err = e.AccessTicket(ctx, "wsfe")
		abortada(err)
		if d := time.Since(start); d != time.Second {
			t.Errorf("la espera se cortó a los %s", d)
		}
		time.Sleep(10 * time.Second)
		e.token(t, "wsfe", "T1")
		e.logins(t, 1)
		// Con el ticket en memoria no importa que ctx esté cancelado.
		if _, err := e.AccessTicket(ctx, "wsfe"); err != nil {
			t.Error(err)
		}
	})
}

func TestTicketVigente(t *testing.T) {
	t.Run("espera y después reintenta", func(t *testing.T) {
		for _, tc := range []struct {
			prod   bool
			espera time.Duration
		}{{true, 2 * time.Minute}, {false, 10 * time.Minute}} {
			synctest.Test(t, func(t *testing.T) {
				e := nuevo(t, wsaa.Config{Production: tc.prod, TicketStorage: &wsaa.MemoryTicketStorage{}}, vigenteReply(), ok("T1"))
				err := e.vigente(t)
				if err.RetryAfter != tc.espera || err.Service != "wsfe" || !err.Retryable ||
					err.FaultCode != "ns1:coe.alreadyAuthenticated" || err.StatusCode != http.StatusInternalServerError {
					t.Errorf("error inesperado: %+v", err)
				}
				time.Sleep(time.Minute)
				if again := e.vigente(t); again.RetryAfter != tc.espera-time.Minute {
					t.Errorf("RetryAfter = %s", again.RetryAfter)
				}
				e.logins(t, 1)
				time.Sleep(tc.espera - time.Minute)
				e.token(t, "wsfe", "T1")
				e.logins(t, 2)
			})
		}
	})
	t.Run("sin espera, y limpieza de la espera", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			sin := nuevo(t, wsaa.Config{AlreadyAuthenticatedCooldown: ptr(time.Duration(0))}, vigenteReply(), vigenteReply())
			if err := sin.vigente(t); err.RetryAfter != 0 {
				t.Errorf("RetryAfter = %s", err.RetryAfter)
			}
			_ = sin.vigente(t)
			sin.logins(t, 2)

			con := nuevo(t, wsaa.Config{}, vigenteReply(), vigenteReply(), vigenteReply(), vigenteReply())
			_ = con.vigente(t)
			con.ResetLoginCooldown("wsfe")
			_ = con.vigente(t)
			con.ClearTicket(t.Context(), "wsfe")
			_ = con.vigente(t)
			con.ClearAllTickets(t.Context())
			_ = con.vigente(t)
			con.logins(t, 4)
		})
	})
	t.Run("usa el ticket que otro proceso guardó, aunque tarde", func(t *testing.T) {
		for _, demora := range []time.Duration{0, 100 * time.Millisecond, 900 * time.Millisecond} {
			synctest.Test(t, func(t *testing.T) {
				s := &wsaa.MemoryTicketStorage{}
				var e *entorno
				e = nuevo(t, wsaa.Config{TicketStorage: s}, func(r *arcatest.Request) (*http.Response, error) {
					if demora == 0 {
						guardar(t, s, e.TicketKey("wsfe"), "OTRO", time.Hour)
					} else {
						time.AfterFunc(demora, func() { guardar(t, s, e.TicketKey("wsfe"), "OTRO", time.Hour) })
					}
					return vigenteReply()(r)
				})
				e.token(t, "wsfe", "OTRO")
			})
		}
	})
	t.Run("durante la espera usa el del storage; la espera es por servicio", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s}, vigenteReply(), ok("P1"))
			_ = e.vigente(t)
			e.token(t, "ws_sr_padron_a13", "P1")
			guardar(t, s, e.TicketKey("wsfe"), "OTRO", time.Hour)
			e.token(t, "wsfe", "OTRO")
			e.logins(t, 2)
		})
	})
	t.Run("por vencer y sin poder renovar: usa el vigente hasta que vence", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s}, vigenteReply(), ok("NUEVO"))
			guardar(t, s, e.TicketKey("wsfe"), "POR_VENCER", 90*time.Second)
			e.token(t, "wsfe", "POR_VENCER")
			time.Sleep(89 * time.Second)
			e.token(t, "wsfe", "POR_VENCER")
			e.logins(t, 1)
			time.Sleep(time.Second)
			e.token(t, "wsfe", "NUEVO")
		})
	})
}

func TestReloj(t *testing.T) {
	t.Run("corrige con el header Date y reintenta una vez", func(t *testing.T) {
		for code, d := range map[string]time.Duration{
			"xml.generationTime.invalid": 2 * time.Hour,
			"xml.expirationTime.expired": 14 * time.Hour,
		} {
			synctest.Test(t, func(t *testing.T) {
				e := nuevo(t, wsaa.Config{}, faultReloj(code, d),
					arcatest.XMLReply(arcatest.LoginResponse("T1", time.Now().Add(d+12*time.Hour))))
				e.token(t, "wsfe", "T1")
				if e.ClockOffset() != d || !e.Now().Equal(time.Now().Add(d)) {
					t.Errorf("offset %s", e.ClockOffset())
				}
				if gen := fecha(t, traDe(t, e.tr.Calls()[1]), "generationTime"); !gen.Equal(time.Now().Add(d - 2*time.Minute)) {
					t.Errorf("el reintento no usa el reloj corregido: %s", gen)
				}
				var skew common.ClockSkewEvent
				for _, ev := range e.eventos {
					if s, ok := ev.(common.ClockSkewEvent); ok {
						skew = s
					}
				}
				if skew != (common.ClockSkewEvent{Service: "wsfe", Offset: d}) {
					t.Errorf("evento %+v", skew)
				}
			})
		}
	})
	t.Run("si sigue fallando, inicia la espera transitoria", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := faultReloj("xml.generationTime.invalid", 2*time.Hour)
			e := nuevo(t, wsaa.Config{}, r, r)
			if err := e.falla(t, "wsfe"); !err.Retryable || err.FaultCode != "ns1:xml.generationTime.invalid" {
				t.Errorf("%+v", err)
			}
			if err := e.falla(t, "wsfe"); !strings.Contains(err.Message, "LoginErrorCooldown") {
				t.Error(err)
			}
			e.logins(t, 2)
		})
	})
	for name, tc := range map[string]struct {
		cfg   wsaa.Config
		reply arcatest.Reply
	}{
		"con DisableAutoClockSkew no reintenta":     {wsaa.Config{DisableAutoClockSkew: true}, faultReloj("xml.generationTime.invalid", time.Hour)},
		"sin header Date no reintenta":              {wsaa.Config{}, fault("xml.generationTime.invalid")},
		"un desfase de más de 24 h no se aplica":    {wsaa.Config{}, faultReloj("xml.generationTime.invalid", 72*time.Hour)},
		"un desfase de menos de -24 h no se aplica": {wsaa.Config{}, faultReloj("xml.generationTime.invalid", -72*time.Hour)},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				e := nuevo(t, tc.cfg, tc.reply, ok("T1"))
				_ = e.falla(t, "wsfe")
				e.logins(t, 1)
				if e.ClockOffset() != 0 || e.tipos()["auth:clock-skew"] != 0 {
					t.Errorf("offset %s", e.ClockOffset())
				}
				// No inicia una espera.
				e.token(t, "wsfe", "T1")
			})
		})
	}
	t.Run("sin un código conocido, lo reconoce por el texto", func(t *testing.T) {
		for _, texto := range []string{"generationTime posee formato o dato inválido", "expirationTime posee una fecha anterior a la actual"} {
			synctest.Test(t, func(t *testing.T) {
				e := nuevo(t, wsaa.Config{}, faultRelojTexto("otro", texto, time.Hour), ok("T1"))
				e.token(t, "wsfe", "T1")
			})
		}
	})
	t.Run("una vigencia de más de 24 h no es un desfase", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{}, faultRelojTexto("xml.expirationTime.invalid", "generationTime y expirationTime a más de 24 horas", 2*time.Hour))
			if err := e.falla(t, "wsfe"); err.Retryable {
				t.Error("no es reintentable")
			}
			e.logins(t, 1)
		})
	})
}

func TestErroresPermanentes(t *testing.T) {
	for _, code := range []string{"cms.cert.expired", "cms.sign.invalid", "cms.cert.untrusted", "coe.notAuthorized", "xml.bad", "wsn.notFound"} {
		t.Run(code, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				e := nuevo(t, wsaa.Config{}, fault(code), ok("T1"))
				err := e.falla(t, "wsfe")
				if err.Retryable || err.FaultCode != "ns1:"+code || err.StatusCode != http.StatusInternalServerError ||
					!strings.Contains(err.Message, `ResetLoginCooldown("wsfe")`) || !errors.Is(err, common.ErrSoap) {
					t.Errorf("%+v", err)
				}
				// No vence con el tiempo.
				time.Sleep(365 * 24 * time.Hour)
				err = e.falla(t, "wsfe")
				if err.Retryable || err.FaultCode != "ns1:"+code || !strings.Contains(err.Message, `ClearTicket(ctx, "wsfe")`) ||
					strings.Contains(err.Message, "PermanentErrorCooldown") {
					t.Errorf("%+v", err)
				}
				e.logins(t, 1)
				e.ResetLoginCooldown("wsfe")
				e.token(t, "wsfe", "T1")
			})
		})
	}
	t.Run("con límite, y desactivada", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{PermanentErrorCooldown: ptr(time.Hour)}, fault("coe.notAuthorized"), ok("T1"))
			_ = e.falla(t, "wsfe")
			if err := e.falla(t, "wsfe"); !strings.Contains(err.Message, "durante 3600s más, PermanentErrorCooldown") {
				t.Error(err)
			}
			time.Sleep(time.Hour)
			e.token(t, "wsfe", "T1")

			sin := nuevo(t, wsaa.Config{PermanentErrorCooldown: ptr(time.Duration(0))}, fault("coe.notAuthorized"), fault("coe.notAuthorized"))
			_ = sin.falla(t, "wsfe")
			_ = sin.falla(t, "wsfe")
			sin.logins(t, 2)
		})
	})
	t.Run("ResetLoginCooldown sin servicios limpia todo y no borra tickets", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{}, ok("A"), fault("coe.notAuthorized"), ok("B"))
			e.token(t, "wsfe", "A")
			_ = e.falla(t, "wsmtxca")
			e.ResetLoginCooldown()
			e.token(t, "wsfe", "A")
			e.token(t, "wsmtxca", "B")
		})
	})
}

func TestErroresTransitorios(t *testing.T) {
	for name, tc := range map[string]struct {
		reply  arcatest.Reply
		status int
	}{
		"wsaa.unavailable":   {fault("wsaa.unavailable"), 500},
		"wsaa.internalError": {fault("wsaa.internalError"), 500},
		"wsn.unavailable":    {fault("wsn.unavailable"), 500},
		"código desconocido": {fault("otro"), 500},
		"502 sin Fault":      {arcatest.StatusReply(502, "Bad gateway", nil), 502},
		"timeout":            {arcatest.HangReply(), 0},
		"conexión cortada":   {arcatest.ErrorReply(syscall.ECONNRESET), 0},
		"respuesta ilegible": {arcatest.XMLReply("<html>mantenimiento"), 200},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				// Aunque haya reintentos, WSAA pudo haber emitido el ticket.
				e := nuevo(t, wsaa.Config{Retries: ptr(3)}, tc.reply, ok("T1"))
				if err := e.falla(t, "wsfe"); !err.Retryable || err.StatusCode != tc.status {
					t.Errorf("%+v", err)
				}
				time.Sleep(59 * time.Second)
				err := e.falla(t, "wsfe")
				if !err.Retryable || !strings.Contains(err.Message, "no se reintenta por 1s más (LoginErrorCooldown)") {
					t.Error(err)
				}
				e.logins(t, 1)
				time.Sleep(time.Second)
				e.token(t, "wsfe", "T1")
			})
		})
	}
	t.Run("0 desactiva la espera", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{LoginErrorCooldown: ptr(time.Duration(0))}, fault("wsaa.unavailable"), ok("T1"))
			_ = e.falla(t, "wsfe")
			e.token(t, "wsfe", "T1")
		})
	})
	t.Run("sin enviar: reintenta y no inicia una espera", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := nuevo(t, wsaa.Config{Retries: ptr(1)}, arcatest.RefusedReply(), arcatest.RefusedReply(), arcatest.RefusedReply(), ok("T1"))
			if err := e.falla(t, "wsfe"); !err.Retryable {
				t.Error(err)
			}
			e.logins(t, 2)
			e.token(t, "wsfe", "T1")
			if n := e.tipos()["request:retry"]; n != 2 {
				t.Errorf("%d reintentos", n)
			}
		})
	})
	t.Run("con un ticket por vencer, la espera lo devuelve", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &wsaa.MemoryTicketStorage{}
			e := nuevo(t, wsaa.Config{TicketStorage: s}, fault("wsaa.unavailable"))
			guardar(t, s, e.TicketKey("wsfe"), "POR_VENCER", 90*time.Second)
			_ = e.falla(t, "wsfe")
			e.token(t, "wsfe", "POR_VENCER")
			e.logins(t, 1)
		})
	})
}

func TestRespuestaDelLogin(t *testing.T) {
	const creds = "<credentials><token>T</token><sign>S</sign></credentials>"
	header := func(exp string) string { return "<header><expirationTime>" + exp + "</expirationTime></header>" }
	ta := func(inner string) string { return "<loginTicketResponse>" + inner + "</loginTicketResponse>" }
	respuesta := func(xml string) arcatest.Reply {
		x := strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(xml)
		return arcatest.XMLReply(arcatest.Response("loginCmsResponse", "<loginCmsReturn>"+x+"</loginCmsReturn>", wsaa.Namespace))
	}
	// El reloj de synctest empieza el 2000-01-01T00:00:00Z.
	for name, tc := range map[string]struct {
		reply arcatest.Reply
		want  string
	}{
		"sin loginCmsReturn":      {arcatest.XMLReply(arcatest.Response("loginCmsResponse", "<x>1</x>", wsaa.Namespace)), "falta loginCmsReturn"},
		"loginCmsReturn vacío":    {respuesta(""), "falta loginCmsReturn"},
		"XML ilegible":            {respuesta("<a"), "XML ilegible"},
		"con DOCTYPE":             {respuesta("<!DOCTYPE a><a/>"), "XML ilegible"},
		"sin loginTicketResponse": {respuesta("<otro/>"), "falta loginTicketResponse"},
		"sin credentials":         {respuesta(ta(header("2000-01-01T12:00:00Z"))), "falta credentials"},
		"sin token":               {respuesta(ta("<credentials><sign>S</sign></credentials>")), "falta token o sign"},
		"sin sign":                {respuesta(ta("<credentials><token>T</token></credentials>")), "falta token o sign"},
		"expirationTime ilegible": {respuesta(ta(header("mañana") + creds)), "expirationTime ilegible"},
		"expirationTime vacío":    {respuesta(ta(header("") + creds)), "expirationTime ilegible"},
		"vencido":                 {respuesta(ta(header("1999-12-31T20:59:00.000-03:00") + creds)), "(1999-12-31T23:59:00.000Z) no es posterior a la hora actual"},
		"vence a más de 24 horas": {respuesta(ta(header("2000-01-02T00:00:01Z") + creds)), "está a más de 24 horas"},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				err := nuevo(t, wsaa.Config{}, tc.reply).falla(t, "wsfe")
				if !strings.Contains(err.Message, tc.want) || !err.Retryable {
					t.Errorf("%q (retryable %t); se esperaba %q", err.Message, err.Retryable, tc.want)
				}
			})
		})
	}
	t.Run("sin header vence a las 12 horas", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			got := nuevo(t, wsaa.Config{TokenTTL: time.Hour}, respuesta(ta(creds))).token(t, "wsfe", "T")
			if !got.ExpirationTime.Equal(time.Now().Add(12 * time.Hour)) {
				t.Errorf("vence %s", got.ExpirationTime)
			}
		})
	})
	t.Run("el token se lee sin escapar", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			if got := nuevo(t, wsaa.Config{}, ok(`a&b<c>"`)).token(t, "wsfe", `a&b<c>"`); got.Sign != `sign-a&b<c>"` {
				t.Error(got.Sign)
			}
		})
	})
	t.Run("MaxResponseBytes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			if err := nuevo(t, wsaa.Config{MaxResponseBytes: 100}, ok("T")).falla(t, "wsfe"); !strings.Contains(err.Message, "100 bytes") {
				t.Error(err)
			}
		})
	})
}

func TestTRADelLogin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct{ ttl, offset, want time.Duration }{
			{0, 0, 10 * time.Minute},
			{30 * time.Minute, 5 * time.Minute, 30 * time.Minute},
			{24 * time.Hour, 0, 24*time.Hour - 2*time.Minute},
		} {
			e := nuevo(t, wsaa.Config{TokenTTL: tc.ttl, ClockOffset: tc.offset}, ok("A"), ok("B"))
			e.token(t, "wsfe", "A")
			e.token(t, "wsmtxca", "B")
			tra := traDe(t, e.tr.Calls()[0])
			now := time.Now().Add(tc.offset)
			if campo(t, tra, "service") != "wsfe" || !fecha(t, tra, "generationTime").Equal(now.Add(-2*time.Minute)) ||
				!fecha(t, tra, "expirationTime").Equal(now.Add(tc.want)) {
				t.Errorf("TRA inesperado: %s", tra)
			}
			if campo(t, tra, "uniqueId") == campo(t, traDe(t, e.tr.Calls()[1]), "uniqueId") {
				t.Error("los uniqueId tienen que ser distintos")
			}
		}
	})
}

func TestServicioInvalido(t *testing.T) {
	e := nuevo(t, wsaa.Config{})
	for _, s := range []string{"ws", "wsfe;drop", strings.Repeat("a", 33), "ws fe", "", "1wsfe", "_wsfe", "-wsfe", "wsfe\n"} {
		_, err := e.AccessTicket(t.Context(), s)
		var ve *common.ValidationError
		if !errors.As(err, &ve) || ve.Field != "service" {
			t.Errorf("%q: %v", s, err)
		}
	}
	e.logins(t, 0)
}

func TestHookConPanico(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &wsaa.MemoryTicketStorage{}
		e := nuevo(t, wsaa.Config{TicketStorage: s, Hooks: func(common.Event) { panic("logger roto") }}, ok("T1"))
		e.token(t, "wsfe", "T1")
		if guardado(t, s, e.TicketKey("wsfe")) == nil {
			t.Error("no se guardó el ticket")
		}
	})
}

type storageConPanico struct{ storageFijo }

func (storageConPanico) Get(context.Context, string, func(error)) (*wsaa.Ticket, error) {
	panic("SECRETO")
}

// El login corre en otra goroutine: un pánico ahí terminaría el proceso.
func TestStorageConPanico(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := nuevo(t, wsaa.Config{TicketStorage: storageConPanico{}})
		for range 2 { // la segunda no queda esperando a la primera
			_, err := e.AccessTicket(t.Context(), "wsfe")
			if !errors.Is(err, common.ErrAuth) || strings.Contains(err.Error(), "SECRETO") {
				t.Errorf("err = %v", err)
			}
		}
		e.logins(t, 0)
	})
}

func TestConfig(t *testing.T) {
	cert, key := arcatest.TestCert()
	base := wsaa.Config{Cert: cert, Key: key}
	for field, set := range map[string][]func(*wsaa.Config){
		"endpoint": {
			func(c *wsaa.Config) { c.Endpoint = "http://wsaa.afip.gov.ar/ws" },
			func(c *wsaa.Config) { c.Endpoint = "https://u:p@wsaa.afip.gov.ar/ws" },
		},
		"tokenTTL": {
			func(c *wsaa.Config) { c.TokenTTL = time.Minute - 1 },
			func(c *wsaa.Config) { c.TokenTTL = 24*time.Hour + 1 },
			func(c *wsaa.Config) { c.TokenTTL = -time.Hour },
		},
		"timeout":          {func(c *wsaa.Config) { c.Timeout = -1 }},
		"retries":          {func(c *wsaa.Config) { c.Retries = ptr(-1) }},
		"retryDelay":       {func(c *wsaa.Config) { c.RetryDelay = ptr(time.Duration(-1)) }},
		"maxResponseBytes": {func(c *wsaa.Config) { c.MaxResponseBytes = -1 }},
		"clockOffset": {
			func(c *wsaa.Config) { c.ClockOffset = 24*time.Hour + 1 },
			func(c *wsaa.Config) { c.ClockOffset = -24*time.Hour - 1 },
		},
		"loginErrorCooldown":           {func(c *wsaa.Config) { c.LoginErrorCooldown = ptr(time.Duration(-1)) }},
		"permanentErrorCooldown":       {func(c *wsaa.Config) { c.PermanentErrorCooldown = ptr(time.Duration(-1)) }},
		"alreadyAuthenticatedCooldown": {func(c *wsaa.Config) { c.AlreadyAuthenticatedCooldown = ptr(time.Duration(-1)) }},
		"cert":                         {func(c *wsaa.Config) { c.Cert = "CERT" }, func(c *wsaa.Config) { c.Cert = "" }},
		"key":                          {func(c *wsaa.Config) { c.Key = "KEY" }, func(c *wsaa.Config) { c.Key = "" }},
	} {
		for i, f := range set {
			cfg := base
			f(&cfg)
			_, err := wsaa.New(cfg)
			var ve *common.ValidationError
			if !errors.As(err, &ve) || ve.Field != field {
				t.Errorf("%s #%d: %v", field, i, err)
			}
		}
	}
	for _, cfg := range []wsaa.Config{
		{TokenTTL: time.Minute}, {TokenTTL: 24 * time.Hour}, {ClockOffset: -24 * time.Hour}, {Endpoint: "http://localhost:8080/wsaa"},
	} {
		cfg.Cert, cfg.Key = cert, key
		if _, err := wsaa.New(cfg); err != nil {
			t.Error(err)
		}
	}
}

func TestEntornoYKey(t *testing.T) {
	const propio = "https://proxy.test/wsaa"
	for _, tc := range []struct {
		endpoint string
		pedido   bool
		prod     bool
		url, key string
	}{
		{"", false, false, wsaa.EndpointTesting, `^homo:[0-9a-f]{16}:wsfe$`},
		{"", true, true, wsaa.EndpointProduction, `^prod:[0-9a-f]{16}:wsfe$`},
		{wsaa.EndpointProduction, false, true, wsaa.EndpointProduction, `^prod:`},
		{wsaa.EndpointTesting, true, false, wsaa.EndpointTesting, `^homo:`},
		{propio, true, true, propio, `^[0-9a-f]{8}:[0-9a-f]{16}:wsfe$`},
		{propio, false, false, propio, `^[0-9a-f]{8}:`},
	} {
		e := nuevo(t, wsaa.Config{Endpoint: tc.endpoint, Production: tc.pedido})
		if e.Production() != tc.prod || e.Endpoint() != tc.url || !regexp.MustCompile(tc.key).MatchString(e.TicketKey("wsfe")) {
			t.Errorf("%+v: %t %s %s", tc, e.Production(), e.Endpoint(), e.TicketKey("wsfe"))
		}
	}
}

// TestSinSecretos: ni la clave ni los tickets aparecen al imprimir o loguear.
func TestSinSecretos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &wsaa.MemoryTicketStorage{}
		e := nuevo(t, wsaa.Config{TicketStorage: s}, ok("TOKEN_SECRETO"))
		ticket := e.token(t, "wsfe", "TOKEN_SECRETO")
		cert, key := arcatest.TestCert()
		cfg := wsaa.Config{Cert: cert, Key: key, KeyPassphrase: "CONTRASEÑA_SECRETA", TicketStorage: s} //nolint:gosec // datos de prueba
		secretos := []string{"SECRET", strings.Split(key, "\n")[1], strings.Split(cert, "\n")[1], "BEGIN",
			fmt.Sprintf("%x", "TOKEN_SECRETO"), fmt.Sprintf("%X", "TOKEN_SECRETO"), "84 79 75 69 78"}
		for _, v := range []any{e.Client, s, ticket, &ticket, []wsaa.Ticket{ticket}, map[string]any{"t": ticket}, cfg, &cfg} {
			var salidas []string
			for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x"} {
				salidas = append(salidas, fmt.Sprintf(verb, v))
			}
			var log bytes.Buffer
			slog.New(slog.NewTextHandler(&log, nil)).Info("x", "v", v)
			salidas = append(salidas, log.String())
			for _, out := range salidas {
				for _, secreto := range secretos {
					if strings.Contains(out, secreto) {
						t.Errorf("%T muestra %q: %s", v, secreto, out)
					}
				}
			}
		}
		// JSON: el ticket se serializa a propósito; el cliente, no.
		//nolint:staticcheck // se prueba justamente que no serializa nada
		if out, err := json.Marshal(e.Client); err != nil || string(out) != "{}" {
			t.Errorf("json del cliente: %s, %v", out, err)
		}
	})
}
