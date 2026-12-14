//go:build integration

package facturacion_test

import (
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

// TestHomologacion emite comprobantes en el entorno de homologación de ARCA.
// Ver [homologacion.Usuario] para las variables; además,
// ARCA_TEST_CUIT_RECEPTOR es el receptor (responsable inscripto) de la factura a
// un CUIT.
func TestHomologacion(t *testing.T) {
	u := homologacion.Principal(t)
	nuevo := func(hooks common.EventHandler) *facturacion.Client {
		cfg := facturacion.Config{Config: u.Config()}
		cfg.Hooks = hooks
		c, err := facturacion.New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := nuevo(nil)

	t.Run("Status", func(t *testing.T) {
		s := c.Status(t.Context())
		if !s.WSFE.OK() {
			t.Errorf("Status de WSFE: %v", s.WSFE.Err)
		}
		if !s.WSFEX.OK() {
			t.Errorf("Status de WSFEX: %v", s.WSFEX.Err)
		}
	})
	u.Requiere(t, "wsfe")

	emisor := common.CondicionIvaResponsableInscripto
	item := facturacion.Item{Neto: 1000, IVA: facturacion.Iva21}
	finales := []facturacion.Item{{Total: 1210, IVA: facturacion.Iva21}, {Total: 552.5, IVA: facturacion.Iva10Coma5}}
	if u.Monotributo {
		// La clase C no discrimina IVA.
		emisor = common.CondicionIvaMonotributista
		item = facturacion.Item{Total: 1000}
		finales = []facturacion.Item{{Total: 1210}, {Total: 552.5}}
	}
	tipo := func(receptor common.CondicionIva) facturacion.CbteTipo {
		tipo, err := facturacion.ResolverCbteTipo(emisor, receptor)
		if err != nil {
			t.Fatal(err)
		}
		return tipo
	}
	aConsumidorFinal, aCUIT := tipo(common.CondicionIvaConsumidorFinal), tipo(common.CondicionIvaResponsableInscripto)
	receptor := homologacion.Var(t, "CUIT_RECEPTOR")
	if receptor == "" {
		receptor = "20111111112"
	}
	docNro, err := strconv.ParseInt(common.NormalizeCUIT(receptor), 10, 64)
	if err != nil {
		t.Fatal("ARCA_TEST_CUIT_RECEPTOR debe ser una CUIT")
	}
	comprobante := func(tipo facturacion.CbteTipo) facturacion.Comprobante {
		doc := common.DocTipoCUIT
		return facturacion.Comprobante{
			PtoVta: u.PtoVta, CbteTipo: tipo, Items: []facturacion.Item{item},
			DocTipo: &doc, DocNro: docNro, CondicionIVA: common.CondicionIvaResponsableInscripto,
		}
	}
	autorizada := func(t *testing.T, f *facturacion.Factura, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^\d{14}$`).MatchString(f.CAE) {
			t.Errorf("CAE con formato inesperado")
		}
	}

	t.Run("el ticket guardado se reutiliza", func(t *testing.T) {
		if _, err := c.UltimoComprobante(t.Context(), u.PtoVta, aConsumidorFinal); err != nil {
			t.Fatal(err)
		}
		var mu sync.Mutex
		var tipos []string
		otro := nuevo(func(e common.Event) {
			mu.Lock()
			defer mu.Unlock()
			tipos = append(tipos, e.Type())
		})
		if _, err := otro.UltimoComprobante(t.Context(), u.PtoVta, aConsumidorFinal); err != nil {
			t.Fatal(err)
		}
		if len(tipos) == 0 || tipos[0] != "auth:cache-hit" {
			t.Errorf("eventos: %v", tipos)
		}
	})

	t.Run("a consumidor final con precios finales", func(t *testing.T) {
		ultimo, err := c.UltimoComprobante(t.Context(), u.PtoVta, aConsumidorFinal)
		if err != nil {
			t.Fatal(err)
		}
		f, err := c.Facturar(t.Context(), facturacion.Comprobante{
			PtoVta: u.PtoVta, CbteTipo: aConsumidorFinal, CbteNro: ultimo + 1, Items: finales, DescuentoGlobal: 10.01,
		})
		autorizada(t, f, err)
		if f.CbteNro != ultimo+1 {
			t.Errorf("número %d, se esperaba %d", f.CbteNro, ultimo+1)
		}
	})

	var original *facturacion.Factura
	if !t.Run("a un CUIT responsable inscripto", func(t *testing.T) {
		f, err := c.Facturar(t.Context(), comprobante(aCUIT))
		autorizada(t, f, err)
		original = f
	}) {
		return
	}

	t.Run("nota de crédito", func(t *testing.T) {
		f, err := c.NotaCredito(t.Context(), facturacion.ComprobanteRef{Tipo: aCUIT, PtoVta: u.PtoVta, Nro: original.CbteNro}, comprobante(0))
		autorizada(t, f, err)
	})

	intento := facturacion.Intento{
		PtoVta: u.PtoVta, CbteTipo: aCUIT, CbteNro: original.CbteNro, ImporteTotal: original.Importes.Total,
		DocTipo: original.DocTipo, DocNro: original.DocNro, Fecha: original.Fecha,
	}
	t.Run("recuperar un comprobante emitido", func(t *testing.T) {
		r, err := c.Recuperar(t.Context(), intento)
		if err != nil {
			t.Fatal(err)
		}
		if r.Estado != facturacion.Autorizado || r.Factura.CAE != original.CAE {
			t.Errorf("estado %s", r.Estado)
		}
	})
	t.Run("recuperar el próximo número", func(t *testing.T) {
		ultimo, err := c.UltimoComprobante(t.Context(), u.PtoVta, aCUIT)
		if err != nil {
			t.Fatal(err)
		}
		i := intento
		i.CbteNro, i.Fecha = ultimo+1, common.FechaDe(time.Now())
		if r, err := c.Recuperar(t.Context(), i); err != nil || r.Estado != facturacion.NoEmitido {
			t.Errorf("Recuperar = %+v, %v", r, err)
		}
	})
}
