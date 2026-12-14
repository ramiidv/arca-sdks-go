//go:build integration

package fecred_test

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/fecred"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

// TestHomologacion consulta el entorno de homologación de ARCA. Ver
// [homologacion.Usuario] para las variables.
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	c, err := fecred.New(fecred.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Status", func(t *testing.T) {
		if s := c.Status(t.Context()); !s.OK() {
			t.Errorf("Status: %v", s.Err)
		}
	})
	u.Requiere(t, "wsfecred")

	t.Run("ConsultarTiposRetenciones", func(t *testing.T) {
		if l, err := c.ConsultarTiposRetenciones(t.Context()); err != nil || len(l) == 0 {
			t.Errorf("%d, %v", len(l), err)
		}
	})
}
