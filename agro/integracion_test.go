//go:build integration

package agro_test

import (
	"testing"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

// TestHomologacion consulta el entorno de homologación de ARCA. Ver
// [homologacion.Usuario] para las variables.
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	c, err := agro.New(agro.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Status", func(t *testing.T) {
		if s := c.Status(t.Context()); !s.CPE.OK() {
			t.Errorf("CPE: %v", s.CPE.Err)
		} else if !s.LPG.OK() {
			t.Errorf("LPG: %v", s.LPG.Err)
		}
	})

	t.Run("CPE", func(t *testing.T) {
		u.Requiere(t, "wscpe")
		if l, err := c.CPE.ConsultarProvincias(t.Context()); err != nil || len(l) == 0 {
			t.Errorf("provincias: %d, %v", len(l), err)
		}
		if l, err := c.CPE.ConsultarTiposGrano(t.Context()); err != nil || len(l) == 0 {
			t.Errorf("granos: %d, %v", len(l), err)
		}
		if n, err := c.CPE.ConsultarUltNroOrden(t.Context(), 1, agro.TipoCPEAutomotor); err != nil || n < 0 {
			t.Errorf("último número de orden: %d, %v", n, err)
		}
		// Sin resultados o con ellos, una consulta válida no es un error.
		if _, err := c.CPE.ConsultarPlantas(t.Context(), u.CUIT); err != nil {
			t.Errorf("plantas: %v", err)
		}
	})

	t.Run("LPG", func(t *testing.T) {
		u.Requiere(t, "wslpg")
		if l, err := c.LPG.TipoGranoConsultar(t.Context()); err != nil || len(l) == 0 {
			t.Errorf("granos: %d, %v", len(l), err)
		}
		if l, err := c.LPG.CodigoGradoEntregadoXTipoGranoConsultar(t.Context(), 23); err != nil || len(l) == 0 {
			t.Errorf("grados: %d, %v", len(l), err)
		}
		if n, err := c.LPG.LiquidacionUltimoNroOrdenConsultar(t.Context(), 1); err != nil || n < 0 {
			t.Errorf("último número de orden: %d, %v", n, err)
		}
	})
}
