//go:build integration

package padron_test

import (
	"errors"
	"testing"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
	"github.com/ramiidv/arca-sdks-go/padron"
)

// TestHomologacion consulta los padrones del entorno de homologación de ARCA.
// Ver [homologacion.Usuario] para las variables. La CUIT de un usuario de prueba
// puede no existir en esos padrones: ahí se espera [padron.ErrInexistente].
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	c, err := padron.New(padron.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Status", func(t *testing.T) {
		s := c.Status(t.Context())
		for nombre, e := range map[string]arca.ServiceStatus{"constancia": s.Constancia, "A4": s.A4, "A10": s.A10, "A13": s.A13, "A100": s.A100} {
			if !e.OK() {
				t.Errorf("Status de %s: %v", nombre, e.Err)
			}
		}
	})
	t.Run("Constancia", func(t *testing.T) {
		u.Requiere(t, "ws_sr_constancia_inscripcion")
		p, err := c.Constancia(t.Context(), u.CUIT)
		switch {
		case errors.Is(err, padron.ErrInexistente):
			t.Log("la CUIT no existe en el padrón de homologación")
		case err != nil:
			t.Fatal(err)
		case p.IDPersona == "":
			t.Error("la constancia no trae IDPersona")
		}
		l, err := c.Constancias(t.Context(), []string{u.CUIT, "123"})
		if err != nil {
			t.Fatal(err)
		}
		if len(l.Items) != 2 || l.Items[1].ErrorConstancia == nil {
			t.Errorf("%d constancias, o la CUIT inválida vino sin error", len(l.Items))
		}
	})
	t.Run("A13", func(t *testing.T) {
		u.Requiere(t, "ws_sr_padron_a13")
		if _, err := c.PersonaA13(t.Context(), u.CUIT); err != nil && !errors.Is(err, padron.ErrInexistente) {
			t.Error(err)
		}
	})
	t.Run("A100", func(t *testing.T) {
		u.Requiere(t, "ws_sr_padron_a100")
		l, err := c.Parametros(t.Context(), padron.ColeccionProvincia)
		if err != nil {
			t.Fatal(err)
		}
		if len(l.Items) == 0 {
			t.Error("no hay provincias")
		}
	})
}
