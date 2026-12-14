//go:build integration

package sire_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
	"github.com/ramiidv/arca-sdks-go/sire"
)

// TestHomologacion consulta el entorno de homologación de ARCA, sin emitir nada.
// Ver [homologacion.Usuario] para las variables.
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	c, err := sire.New(sire.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Status", func(t *testing.T) {
		s := c.Status(t.Context())
		if !s.OK() {
			t.Errorf("Status: %v", s.Err)
		}
		if !strings.Contains(strings.ToLower(s.Ambiente), "homolog") {
			t.Errorf("ambiente %q", s.Ambiente)
		}
	})
	u.Requiere(t, "sire-ws")

	t.Run("Consultar un certificado inexistente", func(t *testing.T) {
		_, err := c.Consultar(t.Context(), strings.Repeat("9", 25))
		// SIRE controla antes que la CUIT esté en su padrón de agentes.
		sinAgente := errors.Is(err, common.ErrService) && strings.Contains(err.Error(), "No existe persona")
		if !errors.Is(err, sire.ErrNoConsta) && !sinAgente {
			t.Errorf("error %v", err)
		}
	})
}
