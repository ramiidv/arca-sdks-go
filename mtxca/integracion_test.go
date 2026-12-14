//go:build integration

package mtxca_test

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
	"github.com/ramiidv/arca-sdks-go/mtxca"
)

// TestHomologacion consulta el entorno de homologación de ARCA. Ver
// [homologacion.Usuario] para las variables.
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	c, err := mtxca.New(mtxca.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Status", func(t *testing.T) {
		if s := c.Status(t.Context()); !s.OK() {
			t.Errorf("Status: %v", s.Err)
		}
	})
	u.Requiere(t, "wsmtxca")

	t.Run("TiposComprobante", func(t *testing.T) {
		if l, err := c.TiposComprobante(t.Context()); err != nil || len(l) == 0 {
			t.Errorf("TiposComprobante: %d, %v", len(l), err)
		}
	})
}
