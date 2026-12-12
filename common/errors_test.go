package common_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

func TestErroresCodigoYJerarquia(t *testing.T) {
	vigente := common.NewTicketVigenteError("wsfe", 0, nil)
	rechazo := &common.RechazoError{
		ServiceError:  common.ServiceError{Message: "rechazado", Errors: []common.ServiceErrorDetail{{Code: 10016, Msg: "x"}}},
		Observaciones: []common.ServiceErrorDetail{{Code: 10017, Msg: "y"}},
		Operacion:     "FECAESolicitar",
	}
	casos := []struct {
		err    error
		codigo string
		es     []error
		noEs   []error
	}{
		{vigente, "ARCA_TICKET_VIGENTE", []error{common.ErrTicketVigente, common.ErrAuth, common.ErrArca}, []error{common.ErrSoap}},
		{rechazo, "ARCA_RECHAZO", []error{common.ErrRechazo, common.ErrService, common.ErrArca}, []error{common.ErrValidation}},
		{&common.ServiceError{}, "ARCA_SERVICE_ERROR", []error{common.ErrService, common.ErrArca}, []error{common.ErrRechazo}},
		{&common.AuthError{}, "ARCA_AUTH_ERROR", []error{common.ErrAuth, common.ErrArca}, []error{common.ErrTicketVigente}},
		{&common.SoapError{}, "ARCA_SOAP_ERROR", []error{common.ErrSoap, common.ErrArca}, nil},
		{&common.ValidationError{}, "ARCA_VALIDATION_ERROR", []error{common.ErrValidation, common.ErrArca}, nil},
		{&common.ResponseError{}, "ARCA_RESPONSE_ERROR", []error{common.ErrResponse, common.ErrArca}, nil},
	}
	for _, c := range casos {
		if got := c.err.(common.Coder).Code(); got != c.codigo {
			t.Errorf("%T: Code() = %s; se esperaba %s", c.err, got, c.codigo)
		}
		// También envuelto con %w.
		envuelto := fmt.Errorf("contexto: %w", c.err)
		for _, k := range c.es {
			if !errors.Is(envuelto, k) {
				t.Errorf("%T: errors.Is(%v) = false", c.err, k)
			}
		}
		for _, k := range c.noEs {
			if errors.Is(envuelto, k) {
				t.Errorf("%T: errors.Is(%v) = true", c.err, k)
			}
		}
	}
	if errors.Is(errors.New("x"), common.ErrArca) {
		t.Error("un error ajeno no es ErrArca")
	}
}

func TestErroresAsConLaClaseMadre(t *testing.T) {
	var auth *common.AuthError
	vigente := common.NewTicketVigenteError("wsfe", 90*time.Second, nil)
	if !errors.As(fmt.Errorf("x: %w", vigente), &auth) || !auth.Retryable {
		t.Fatalf("errors.As(**AuthError) con un TicketVigenteError: %v %+v", auth, auth)
	}
	var svc *common.ServiceError
	rechazo := &common.RechazoError{ServiceError: common.ServiceError{Errors: []common.ServiceErrorDetail{{Code: 1}}}, Operacion: "m"}
	if !errors.As(rechazo, &svc) || len(svc.Errors) != 1 {
		t.Fatalf("errors.As(**ServiceError) con un RechazoError: %+v", svc)
	}
	var r *common.RechazoError
	if errors.As(&common.ServiceError{}, &r) {
		t.Error("un ServiceError no es un RechazoError")
	}
}

func TestTicketVigenteMensaje(t *testing.T) {
	e := common.NewTicketVigenteError("wsfe", 1500*time.Millisecond, nil)
	want := `WSAA indica que ya existe un Ticket de Acceso vigente para el servicio "wsfe", pero no está disponible en memoria ni en el ticketStorage. WSAA rechaza los pedidos repetidos durante un lapso de retención (minutos). El próximo login se intenta en 2s. Para evitarlo, configurá un ticketStorage persistente.`
	if e.Error() != want || e.Service != "wsfe" || e.RetryAfter != 1500*time.Millisecond || !e.Retryable {
		t.Errorf("mensaje o campos inesperados: %q %+v", e.Error(), e)
	}
	sin := common.NewTicketVigenteError("wsfe", 0, nil).Error()
	if want := `(minutos). Para evitarlo`; !contiene(sin, want) {
		t.Errorf("sin espera: %q", sin)
	}
}

func TestAuthErrorTomaDatosDelSoapError(t *testing.T) {
	soap := &common.SoapError{Message: "fault", StatusCode: http.StatusInternalServerError, FaultCode: "ns1:cms.cert.expired"}
	e := common.NewAuthError("falló", common.AuthErrorOptions{Cause: soap})
	if e.FaultCode != "ns1:cms.cert.expired" || e.StatusCode != http.StatusInternalServerError || e.Retryable || !errors.Is(e, common.ErrSoap) {
		t.Errorf("%+v", e)
	}
	e = common.NewAuthError("falló", common.AuthErrorOptions{Cause: soap, FaultCode: "otro", StatusCode: http.StatusBadRequest, Retryable: true})
	if e.FaultCode != "otro" || e.StatusCode != http.StatusBadRequest || !e.Retryable {
		t.Errorf("los valores explícitos tienen prioridad: %+v", e)
	}
}

func TestErroresConCause(t *testing.T) {
	raiz := errors.New("raíz")
	for _, e := range []error{
		&common.ServiceError{Cause: raiz},
		&common.RechazoError{ServiceError: common.ServiceError{Cause: raiz}},
		&common.ValidationError{Cause: raiz},
		&common.ResponseError{Cause: raiz},
		&common.SoapError{Cause: raiz},
	} {
		if !errors.Is(e, raiz) {
			t.Errorf("%T no deja llegar a su Cause", e)
		}
	}
}

func TestCollectErrors(t *testing.T) {
	var errs []common.ValidationErrorDetail
	_, err1 := common.ValidateCUIT("1")
	_, err2 := common.ValidateCUIT("1")
	if common.CollectErrors(err1, &errs) != nil || common.CollectErrorsWithPrefix(fmt.Errorf("x: %w", err2), &errs, "emisor") != nil {
		t.Fatal("los errores de validación se recolectan")
	}
	if len(errs) != 2 || errs[1].Field != "emisor.cuit" {
		t.Fatalf("%+v", errs)
	}
	bug := errors.New("bug")
	if !errors.Is(common.CollectErrors(bug, &errs), bug) || !errors.Is(common.CollectErrorsWithPrefix(bug, &errs, "p"), bug) || len(errs) != 2 {
		t.Error("los errores que no son de validación se devuelven tal cual")
	}
	if common.CollectErrors(nil, &errs) != nil || len(errs) != 2 {
		t.Error("nil no suma nada")
	}
}

func contiene(s, sub string) bool { return strings.Contains(s, sub) }
