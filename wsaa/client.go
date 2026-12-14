package wsaa

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/endpoint"
	"github.com/ramiidv/arca-sdks-go/internal/soap"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const (
	// expiryMargin es el margen antes del vencimiento a partir del cual se
	// intenta renovar un ticket.
	expiryMargin = 2 * time.Minute
	// defaultTicketLifetime es la vida de un ticket según el manual de WSAA:
	// se usa si la respuesta no trae expirationTime.
	defaultTicketLifetime = 12 * time.Hour
	// maxTicketLifetime: un ticket que vence más tarde no es plausible (WSAA
	// los emite por 12 horas) y se trata como inválido, venga de WSAA o del
	// storage.
	maxTicketLifetime = 24 * time.Hour
)

// rereadDelays son las esperas entre relecturas del storage tras
// coe.alreadyAuthenticated: otro proceso pudo haber obtenido el ticket y estar
// por guardarlo.
var rereadDelays = []time.Duration{0, 250 * time.Millisecond, 750 * time.Millisecond}

// serviceNameRE es el nombre de un servicio (WSN) según el XSD del TRA.
var serviceNameRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{2,31}$`)

// Client obtiene Tickets de Acceso de WSAA y los reutiliza mientras están
// vigentes. Busca primero en memoria, después en el TicketStorage y, si no hay
// ninguno utilizable, hace el login. Es seguro para uso concurrente: las
// llamadas simultáneas para un mismo servicio comparten un único login.
//
// Al imprimirlo con fmt o slog no muestra la clave ni los tickets.
type Client struct {
	creds      *credentials
	endpoint   string
	production bool
	keyPrefix  string
	tokenTTL   time.Duration
	soapOpts   soap.Options
	hooks      common.EventHandler
	storage    TicketStorage
	autoSkew   bool

	loginErrorCooldown           time.Duration
	permanentErrorCooldown       time.Duration
	alreadyAuthenticatedCooldown time.Duration

	// offset es el reloj de ARCA menos el local, en nanosegundos.
	offset atomic.Int64

	mu      sync.Mutex
	tickets map[string]Ticket
	pending map[string]*pendingLogin
	// blocked: servicios para los que WSAA rechazó renovar el ticket mientras
	// el actual seguía vigente. Hasta esa hora local se usa el actual.
	blocked map[string]time.Time
	// failures es el último login fallido de cada servicio, mientras dura su espera.
	failures map[string]loginFailure
}

// pendingLogin es una búsqueda de ticket en curso. ticket y err se leen
// después de que se cierra done.
type pendingLogin struct {
	done   chan struct{}
	ticket Ticket
	err    error
}

type failureKind int

const (
	failureNone failureKind = iota
	// failureTransient espera LoginErrorCooldown.
	failureTransient
	// failurePermanent espera PermanentErrorCooldown.
	failurePermanent
	// failureVigente (coe.alreadyAuthenticated) espera AlreadyAuthenticatedCooldown.
	failureVigente
)

type loginFailure struct {
	kind failureKind
	err  error
	// until es la hora local en que termina la espera; cero si no termina sola.
	until time.Time
}

// New crea un cliente de WSAA. Devuelve un [*common.ValidationError] si el
// certificado o la clave son inválidos o no se corresponden, si Endpoint no es
// una URL https o si algún valor de la configuración está fuera de rango.
func New(cfg Config) (*Client, error) {
	if cfg.Endpoint != "" {
		if _, err := endpoint.Validate(cfg.Endpoint, "endpoint"); err != nil {
			return nil, err
		}
	}
	creds, err := parseCredentials(cfg.Cert, cfg.Key, cfg.KeyPassphrase)
	if err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	url := cfg.Endpoint
	if url == "" {
		url = common.ServiceEndpoints{Testing: EndpointTesting, Production: EndpointProduction}.URL(cfg.Production)
	}
	c := &Client{
		creds:      creds,
		endpoint:   url,
		production: url == EndpointProduction || (url != EndpointTesting && cfg.Production),
		keyPrefix:  environmentLabel(url) + ":" + certFingerprint(creds.cert.Raw),
		tokenTTL:   cfg.tokenTTL(),
		soapOpts:   cfg.soapOptions(),
		hooks:      cfg.Hooks,
		storage:    cfg.TicketStorage,
		autoSkew:   !cfg.DisableAutoClockSkew,
		tickets:    map[string]Ticket{},
		pending:    map[string]*pendingLogin{},
		blocked:    map[string]time.Time{},
		failures:   map[string]loginFailure{},
	}
	c.offset.Store(int64(cfg.ClockOffset))
	already := alreadyAuthenticatedTesting
	if c.production {
		already = alreadyAuthenticatedProduction
	}
	c.loginErrorCooldown = orDefault(cfg.LoginErrorCooldown, DefaultLoginErrorCooldown)
	c.permanentErrorCooldown = orDefault(cfg.PermanentErrorCooldown, Forever)
	c.alreadyAuthenticatedCooldown = orDefault(cfg.AlreadyAuthenticatedCooldown, already)
	return c, nil
}

func orDefault(v *time.Duration, def time.Duration) time.Duration {
	if v == nil {
		return def
	}
	return *v
}

// environmentLabel identifica el entorno en la key del storage.
func environmentLabel(url string) string {
	switch url {
	case EndpointProduction:
		return "prod"
	case EndpointTesting:
		return "homo"
	}
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:])[:8]
}

// certFingerprint es una huella corta del certificado: lo identifica sin
// exponer el PEM. Se calcula sobre el DER en base64, como en el SDK de
// TypeScript, para que los dos usen la misma key en un storage compartido.
func certFingerprint(der []byte) string {
	sum := sha256.Sum256([]byte(base64.StdEncoding.EncodeToString(der)))
	return hex.EncodeToString(sum[:])[:16]
}

// Endpoint devuelve la URL de WSAA que usa el cliente.
func (c *Client) Endpoint() string { return c.endpoint }

// Production dice si el cliente usa WSAA de producción. Con un Endpoint propio,
// es true si es la URL oficial de producción o si se configuró Production.
func (c *Client) Production() bool { return c.production }

// ClockOffset devuelve la diferencia vigente entre el reloj de ARCA y el
// local. Puede cambiar si el cliente corrige el reloj (ver
// Config.DisableAutoClockSkew).
func (c *Client) ClockOffset() time.Duration { return time.Duration(c.offset.Load()) }

// Now devuelve la hora actual según el reloj de ARCA.
func (c *Client) Now() time.Time { return localNow().Add(c.ClockOffset()) }

// localNow es la hora local sin lectura monotónica: las esperas y los
// vencimientos tienen que avanzar también mientras el equipo está suspendido.
func localNow() time.Time { return time.Now().Round(0) }

// TicketKey devuelve la key con la que se guarda el ticket de service en el
// TicketStorage: "{entorno}:{huella del certificado}:{servicio}". Es la misma
// que usa el SDK de TypeScript.
func (c *Client) TicketKey(service string) string { return c.keyPrefix + ":" + service }

// String no muestra la clave ni los tickets.
func (c *Client) String() string {
	if c == nil {
		return "(*wsaa.Client)(nil)"
	}
	return fmt.Sprintf("wsaa.Client{Endpoint: %q, Production: %t}", c.endpoint, c.production)
}

// Format hace que todos los verbos de fmt usen String.
func (c *Client) Format(f fmt.State, verb rune) { formatRedacted(f, verb, c.String()) }

// LogValue muestra el cliente en slog sin la clave ni los tickets.
func (c *Client) LogValue() slog.Value { return slog.StringValue(c.String()) }

// AccessTicket devuelve un ticket vigente para service (ej: "wsfe").
//
// Cancelar ctx solo corta la espera de esta llamada: un login en curso sigue,
// porque si WSAA lo procesa y la respuesta se pierde queda un ticket vigente
// que no se puede recuperar. Con ctx ya cancelado, y sin ticket en memoria, no
// se inicia ningún login.
//
// Errores:
//   - [*common.ValidationError] si service no es un nombre de servicio válido.
//   - [*common.SoapError] con Aborted en true si se canceló la espera.
//   - [*common.TicketVigenteError] si WSAA indica que ya hay un ticket vigente
//     y no se encuentra, o durante la espera posterior a ese rechazo.
//   - [*common.AuthError] si el login falla, o durante la espera posterior a un
//     login fallido.
func (c *Client) AccessTicket(ctx context.Context, service string) (Ticket, error) {
	if !serviceNameRE.MatchString(service) {
		return Ticket{}, &common.ValidationError{
			Message: fmt.Sprintf("Nombre de servicio WSAA inválido: %q. Debe empezar con una letra y tener de 3 a 32 "+
				`letras, dígitos, "_" o "-" (ej: "wsfe", "ws_sr_padron_a13").`, service),
			Field:   "service",
			Details: []common.ValidationErrorDetail{{Field: "service", Message: "nombre de servicio inválido", Value: service}},
		}
	}

	c.mu.Lock()
	if t, ok := c.tickets[service]; ok && (c.valid(t) || (c.blocked[service].After(localNow()) && c.notExpired(t))) {
		c.mu.Unlock()
		c.emit(common.CacheHitEvent{Service: service, Source: common.TicketSourceMemory})
		return t, nil
	}
	// Cancelado antes de empezar: no se inicia un login que nadie va a esperar.
	if ctx.Err() != nil {
		c.mu.Unlock()
		return Ticket{}, soap.AbortedBeforeSend("AccessTicket", context.Cause(ctx))
	}
	p := c.pending[service]
	if p == nil {
		p = &pendingLogin{done: make(chan struct{})}
		c.pending[service] = p
		go func() {
			defer func() {
				// Un pánico de un TicketStorage propio, en esta goroutine,
				// terminaría el proceso sin que nadie lo pueda atrapar. El
				// valor no se informa: puede traer el ticket.
				if recover() != nil {
					p.err = common.NewAuthError("WSAA: pánico al buscar el ticket de acceso para el servicio \""+service+
						"\". Revisá el TicketStorage configurado.", common.AuthErrorOptions{})
				}
				c.mu.Lock()
				delete(c.pending, service)
				c.mu.Unlock()
				close(p.done)
			}()
			p.ticket, p.err = c.resolve(context.WithoutCancel(ctx), service)
		}()
	}
	c.mu.Unlock()

	select {
	case <-p.done:
		return p.ticket, p.err
	case <-ctx.Done():
		return Ticket{}, soap.AbortedBeforeSend("AccessTicket", context.Cause(ctx))
	}
}

// ClearTicket borra el ticket de un servicio, en memoria y en el
// TicketStorage, y limpia la espera tras un login fallido.
//
// Borrar un ticket vigente no garantiza obtener otro: WSAA rechaza los pedidos
// repetidos durante un lapso de retención. Para volver a intentar el login
// después de corregir un error, sin borrar tickets, usá ResetLoginCooldown. Un
// error del storage se informa con un [common.StorageErrorEvent].
func (c *Client) ClearTicket(ctx context.Context, service string) {
	c.mu.Lock()
	delete(c.tickets, service)
	delete(c.blocked, service)
	delete(c.failures, service)
	c.mu.Unlock()
	c.deleteStored(ctx, service)
}

// ClearAllTickets borra todos los tickets que el cliente tiene en memoria,
// también en el TicketStorage, y limpia las esperas tras logins fallidos. Vale
// la advertencia de [Client.ClearTicket].
func (c *Client) ClearAllTickets(ctx context.Context) {
	c.mu.Lock()
	services := make([]string, 0, len(c.tickets))
	for s := range c.tickets {
		services = append(services, s)
	}
	clear(c.tickets)
	clear(c.blocked)
	clear(c.failures)
	c.mu.Unlock()
	for _, s := range services {
		c.deleteStored(ctx, s)
	}
}

// ResetLoginCooldown limpia la espera tras un login fallido de los servicios
// indicados, o de todos si no se indica ninguno, sin tocar los tickets. Usalo
// después de corregir la causa de un error que no se resuelve reintentando
// (ej: renovar el certificado o autorizarlo para el servicio).
func (c *Client) ResetLoginCooldown(services ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(services) == 0 {
		clear(c.failures)
		return
	}
	for _, s := range services {
		delete(c.failures, s)
	}
}

func (c *Client) emit(e common.Event) { common.Emit(c.hooks, e) }

// remaining es cuánto falta para que venza t, según el reloj de ARCA; 0 o
// menos si ya venció o si vence a más de 24 horas (no es plausible).
func (c *Client) remaining(t Ticket) time.Duration {
	d := t.ExpirationTime.Sub(c.Now())
	if d > maxTicketLifetime {
		return 0
	}
	return d
}

// valid dice si t se puede usar sin intentar renovarlo.
func (c *Client) valid(t Ticket) bool { return c.remaining(t) > expiryMargin }

// notExpired dice si WSAA todavía acepta t (sin el margen de renovación).
func (c *Client) notExpired(t Ticket) bool { return c.remaining(t) > 0 }

// setTicket guarda el ticket en memoria.
func (c *Client) setTicket(service string, t Ticket) {
	c.mu.Lock()
	c.tickets[service] = t
	c.mu.Unlock()
}

// resolve busca un ticket en el storage y, si no hay uno vigente, hace el
// login. Corre una sola vez por servicio a la vez.
func (c *Client) resolve(ctx context.Context, service string) (Ticket, error) {
	stored := c.readStored(ctx, service)
	if stored != nil && c.valid(*stored) {
		c.setTicket(service, *stored)
		c.emit(common.CacheHitEvent{Service: service, Source: common.TicketSourceStorage})
		return *stored, nil
	}

	// Ticket por vencer (dentro del margen): se intenta renovar, pero si WSAA
	// todavía no lo permite se sigue usando hasta que venza.
	c.mu.Lock()
	var expiring *Ticket
	if t, ok := c.tickets[service]; ok && c.notExpired(t) {
		expiring = &t
	} else if stored != nil && c.notExpired(*stored) {
		expiring = stored
	}
	failure, failed := c.failures[service]
	wait := Forever
	if failed && !failure.until.IsZero() {
		if wait = failure.until.Sub(localNow()); wait <= 0 {
			delete(c.failures, service)
			failed = false
		}
	}
	c.mu.Unlock()

	// Login fallido hace poco: WSAA pide no reintentar enseguida.
	if failed {
		if expiring != nil {
			c.setTicket(service, *expiring)
			c.emit(common.CacheHitEvent{Service: service, Source: common.TicketSourceMemory})
			return *expiring, nil
		}
		return Ticket{}, cooldownError(service, failure, wait)
	}

	ticket, skewRetried, err := c.loginWithClockSkew(ctx, service)
	if err != nil {
		if isAlreadyAuthenticated(err) {
			return c.resolveVigente(ctx, service, expiring, err)
		}
		return Ticket{}, c.loginFailed(service, err, skewRetried)
	}

	c.mu.Lock()
	c.tickets[service] = ticket
	delete(c.blocked, service)
	c.mu.Unlock()
	c.writeStored(ctx, service, ticket)
	return ticket, nil
}

// resolveVigente resuelve un login rechazado porque ya hay un ticket vigente:
// otro proceso pudo haber guardado uno nuevo mientras tanto, y si no, sirve el
// que está por vencer.
func (c *Client) resolveVigente(ctx context.Context, service string, expiring *Ticket, cause error) (Ticket, error) {
	if t, source := c.findUsable(ctx, service, expiring); t != nil {
		c.mu.Lock()
		c.tickets[service] = *t
		if !c.valid(*t) {
			c.blocked[service] = localNow().Add(c.remaining(*t))
		}
		c.mu.Unlock()
		c.emit(common.CacheHitEvent{Service: service, Source: source})
		return *t, nil
	}
	wait := c.alreadyAuthenticatedCooldown
	c.setFailure(service, failureVigente, cause, wait)
	return Ticket{}, common.NewTicketVigenteError(service, wait, cause)
}

// loginFailed inicia la espera que corresponde al error de un login y devuelve
// el error para el caller.
func (c *Client) loginFailed(service string, err error, skewRetried bool) error {
	kind := classifyLoginError(err, skewRetried)
	switch kind {
	case failurePermanent:
		c.setFailure(service, kind, err, c.permanentErrorCooldown)
	case failureTransient:
		c.setFailure(service, kind, err, c.loginErrorCooldown)
	case failureNone, failureVigente:
	}
	var authErr *common.AuthError
	if errors.As(err, &authErr) {
		return err
	}
	advice := ""
	if kind == failurePermanent {
		advice = ". Es un error que no se resuelve reintentando: corregí la causa (certificado, autorización del " +
			fmt.Sprintf("servicio en ARCA, configuración) y llamá a ResetLoginCooldown(%q) para volver a intentar", service)
	}
	return common.NewAuthError(
		fmt.Sprintf("WSAA login falló para servicio %q: %s%s", service, err.Error(), advice),
		common.AuthErrorOptions{Cause: err, Retryable: kind != failurePermanent},
	)
}

// setFailure registra un login fallido y su espera (nada si wait es 0).
func (c *Client) setFailure(service string, kind failureKind, err error, wait time.Duration) {
	if wait <= 0 {
		return
	}
	f := loginFailure{kind: kind, err: err}
	if wait != Forever {
		f.until = localNow().Add(wait)
	}
	c.mu.Lock()
	c.failures[service] = f
	c.mu.Unlock()
}

// findUsable relee el storage unas pocas veces (otro proceso puede estar por
// guardar el ticket que obtuvo) y, si no aparece, devuelve el que está por
// vencer. Sin ninguno, devuelve nil.
func (c *Client) findUsable(ctx context.Context, service string, expiring *Ticket) (*Ticket, common.TicketSource) {
	if c.storage != nil {
		for _, d := range rereadDelays {
			time.Sleep(d)
			if t := c.readStored(ctx, service); t != nil && c.notExpired(*t) {
				return t, common.TicketSourceStorage
			}
			if expiring != nil && c.notExpired(*expiring) {
				break // con un ticket utilizable no hace falta esperar más
			}
		}
	}
	if expiring != nil && c.notExpired(*expiring) {
		return expiring, common.TicketSourceMemory
	}
	return nil, ""
}

// loginWithClockSkew hace el login y, si WSAA lo rechaza por el reloj, corrige
// la diferencia con el header Date de la respuesta y reintenta una vez.
// skewRetried dice si el resultado es el de ese reintento.
func (c *Client) loginWithClockSkew(ctx context.Context, service string) (t Ticket, skewRetried bool, err error) {
	t, err = c.login(ctx, service)
	if err == nil || !c.autoSkew || !isClockSkewError(err) {
		return t, false, err
	}
	se := asSoapError(err)
	if se.ResponseDate.IsZero() {
		return t, false, err
	}
	offset := se.ResponseDate.Sub(localNow())
	if offset > maxClockOffset || offset < -maxClockOffset {
		return t, false, err
	}
	previous := time.Duration(c.offset.Swap(int64(offset)))
	c.emit(common.ClockSkewEvent{Service: service, Offset: offset, PreviousOffset: previous})
	t, err = c.login(ctx, service)
	return t, true, err
}

// login pide un ticket a WSAA.
func (c *Client) login(ctx context.Context, service string) (Ticket, error) {
	start := time.Now()
	now := c.Now()
	uniqueID, err := randomUniqueID()
	if err != nil {
		return Ticket{}, err
	}
	tra, err := createTRA(service, now, uniqueID, c.tokenTTL)
	if err != nil {
		return Ticket{}, err
	}
	cms, err := signTRA(c.creds, tra, now)
	if err != nil {
		return Ticket{}, err
	}
	body := `<loginCms xmlns="` + Namespace + `"><in0>` + cms + `</in0></loginCms>`

	// Solo se reintenta si es seguro que el pedido no se envió: un login que
	// llega a WSAA y cuya respuesta se pierde deja un ticket vigente inaccesible.
	doc, err := soap.CallWith(ctx, c.endpoint, body, c.soapOpts, isNotSent)
	if err != nil {
		return Ticket{}, err
	}
	ticket, err := c.parseLoginResponse(doc)
	if err != nil {
		return Ticket{}, err
	}
	ticket.Service = service
	c.emit(common.LoginEvent{Service: service, Duration: time.Since(start)})
	return ticket, nil
}

// randomUniqueID es el uniqueId del TRA (xsd:unsignedInt, mayor que 0): un
// valor al azar evita colisiones entre pedidos del mismo segundo.
func randomUniqueID() (uint32, error) {
	var b [4]byte
	for {
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		if n := binary.BigEndian.Uint32(b[:]); n != 0 {
			return n, nil
		}
	}
}

func (c *Client) parseLoginResponse(doc *xmlutil.Element) (Ticket, error) {
	response, err := soap.ExtractMethodResult(doc, "loginCms", soap.Consulta, "", true)
	if err != nil {
		return Ticket{}, err
	}
	values := response.All("loginCmsReturn")
	if len(values) == 0 {
		values = response.All("return")
	}
	if len(values) != 1 || values[0].IsObject() || values[0].Text() == "" {
		return Ticket{}, common.NewAuthError("Respuesta WSAA inválida: falta loginCmsReturn", common.AuthErrorOptions{Retryable: true})
	}
	return c.parseTicket(values[0].Text())
}

// parseTicket lee el loginTicketResponse, el XML que viene como texto en
// loginCmsReturn.
func (c *Client) parseTicket(xml string) (Ticket, error) {
	invalid := func(msg string, cause error) (Ticket, error) {
		return Ticket{}, common.NewAuthError("Access ticket inválido: "+msg, common.AuthErrorOptions{Retryable: true, Cause: cause})
	}
	doc, err := xmlutil.Parse(xml, xmlutil.ParseOptions{StripPrefixes: true})
	if err != nil {
		return invalid("XML ilegible", err)
	}
	root := doc.First("loginTicketResponse")
	if root == nil || !root.IsObject() {
		return invalid("falta loginTicketResponse", nil)
	}
	creds := root.First("credentials")
	if creds == nil || !creds.IsObject() {
		return invalid("falta credentials", nil)
	}
	ticket := Ticket{Token: childText(creds, "token"), Sign: childText(creds, "sign")}
	if ticket.Token == "" || ticket.Sign == "" {
		return invalid("falta token o sign", nil)
	}

	// Sin vencimiento en la respuesta: la vida de un ticket según el manual.
	now := c.Now()
	ticket.ExpirationTime = now.Add(defaultTicketLifetime)
	if header := root.First("header"); header != nil {
		if header.First("expirationTime") != nil {
			var ok bool
			if ticket.ExpirationTime, ok = parseTime(childText(header, "expirationTime")); !ok {
				return invalid("expirationTime ilegible", nil)
			}
		}
		ticket.GenerationTime, _ = parseTime(childText(header, "generationTime"))
	}
	switch remaining := ticket.ExpirationTime.Sub(now); {
	case remaining <= 0:
		return invalid("expirationTime ("+ticket.ExpirationTime.UTC().Format(isoLayout)+") no es posterior a la hora actual", nil)
	case remaining > maxTicketLifetime:
		return invalid("expirationTime ("+ticket.ExpirationTime.UTC().Format(isoLayout)+") está a más de 24 horas de la hora actual", nil)
	}
	return ticket, nil
}

// childText es el texto del hijo name, o "" si falta o no es un texto.
func childText(e *xmlutil.Element, name string) string {
	v := e.All(name)
	if len(v) != 1 || v[0].IsObject() {
		return ""
	}
	return v[0].Text()
}

// storageContext limita cada operación del storage durante un login: la espera
// de los callers se puede cancelar, pero el login sigue, y un storage que no
// responde no tiene que dejarlo trabado.
func (c *Client) storageContext(ctx context.Context) (context.Context, context.CancelFunc) {
	d := c.soapOpts.Timeout
	if d == 0 {
		d = soap.DefaultTimeout
	}
	return context.WithTimeout(ctx, d)
}

// readStored lee el ticket del storage; nil si no hay, no es válido o falla.
func (c *Client) readStored(ctx context.Context, service string) *Ticket {
	if c.storage == nil {
		return nil
	}
	ctx, cancel := c.storageContext(ctx)
	defer cancel()
	report := func(err error) { c.storageError(service, common.StorageGet, err) }
	t, err := c.storage.Get(ctx, c.TicketKey(service), report)
	if err != nil {
		report(err)
		return nil
	}
	if !t.usable() {
		return nil
	}
	return t
}

// writeStored guarda el ticket. Si falla, el ticket sigue sirviendo en memoria.
func (c *Client) writeStored(ctx context.Context, service string, t Ticket) {
	if c.storage == nil {
		return
	}
	ctx, cancel := c.storageContext(ctx)
	defer cancel()
	if err := c.storage.Set(ctx, c.TicketKey(service), t); err != nil {
		c.storageError(service, common.StorageSet, err)
	}
}

func (c *Client) deleteStored(ctx context.Context, service string) {
	if c.storage == nil {
		return
	}
	if err := c.storage.Delete(ctx, c.TicketKey(service)); err != nil {
		c.storageError(service, common.StorageDelete, err)
	}
}

func (c *Client) storageError(service string, op common.StorageOp, err error) {
	c.emit(common.StorageErrorEvent{Service: service, Operation: op, Err: err})
}
