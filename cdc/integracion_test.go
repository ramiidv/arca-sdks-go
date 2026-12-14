//go:build integration

package cdc_test

import (
	"context"
	"testing"

	"github.com/ramiidv/arca-sdks-go/cdc"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

// TestHomologacion consulta el entorno de homologación de ARCA. Ver
// [homologacion.Usuario] para las variables.
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	c, err := cdc.New(cdc.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("Status", func(t *testing.T) {
		if s := c.Status(t.Context()); !s.OK() {
			t.Errorf("Status: %v", s.Err)
		}
	})
	u.Requiere(t, "wscdc")

	t.Run("Tablas", func(t *testing.T) {
		for nombre, consulta := range map[string]func(context.Context) (int, error){
			"Modalidades":      func(ctx context.Context) (int, error) { return cantidad(c.Modalidades(ctx)) },
			"TiposComprobante": func(ctx context.Context) (int, error) { return cantidad(c.TiposComprobante(ctx)) },
			"TiposDocumento":   func(ctx context.Context) (int, error) { return cantidad(c.TiposDocumento(ctx)) },
		} {
			if n, err := consulta(t.Context()); err != nil || n == 0 {
				t.Errorf("%s: %d, %v", nombre, n, err)
			}
		}
		// En homologación puede estar vacía.
		if _, err := c.TiposOpcional(t.Context()); err != nil {
			t.Errorf("TiposOpcional: %v", err)
		}
	})
	t.Run("Constatar un CAE inexistente", func(t *testing.T) {
		fecha, err := common.ParseFecha("20260315")
		if err != nil {
			t.Fatal(err)
		}
		r, err := c.Constatar(t.Context(), cdc.Comprobante{
			CbteModo: cdc.ModoCAE, CUITEmisor: u.CUIT, PtoVta: 1, CbteTipo: 6, CbteNro: 99999999, CbteFch: fecha,
			ImpTotal: 121, CodAutorizacion: "11111111111111",
		})
		if err != nil {
			t.Fatal(err)
		}
		if r.Constatado() || len(r.Observaciones) == 0 {
			t.Errorf("resultado %s, %d observaciones", r.Resultado, len(r.Observaciones))
		}
	})
}

func cantidad[T any](l *cdc.Lista[T], err error) (int, error) {
	if err != nil {
		return 0, err
	}
	return len(l.Items), nil
}
