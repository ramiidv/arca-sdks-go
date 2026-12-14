//go:build integration

package mtxca_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
	"github.com/ramiidv/arca-sdks-go/mtxca"
)

// TestHomologacion consulta y emite en el entorno de homologación de ARCA. Ver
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

	if u.Monotributo {
		t.Skip("WSMTXCA no tiene clase C: emite solo un responsable inscripto")
	}

	var cbte mtxca.Comprobante
	var original *mtxca.ComprobanteAutorizado
	if !t.Run("factura B con detalle de ítems", func(t *testing.T) {
		ultimo, err := c.UltimoComprobante(t.Context(), u.PtoVta, mtxca.FacturaB)
		if err != nil {
			t.Fatal(err)
		}
		cbte = mtxca.Comprobante{
			CodigoTipoComprobante: mtxca.FacturaB, NumeroPuntoVenta: u.PtoVta, NumeroComprobante: ultimo + 1,
			FechaEmision: common.FechaDe(time.Now()), CondicionIVAReceptor: common.CondicionIvaConsumidorFinal,
			ImporteGravado: 100, ImporteExento: 100, ImporteSubtotal: 200, ImporteTotal: 221,
			CodigoMoneda: mtxca.MonedaPesos, CotizacionMoneda: 1, CodigoConcepto: mtxca.ConceptoProductos,
			Items: []mtxca.Item{
				{
					UnidadesMtx: 1, CodigoMtx: "7790001000012", Codigo: "P0001", Descripcion: "Producto gravado", Cantidad: 1,
					CodigoUnidadMedida: 7, PrecioUnitario: new(121.0), CodigoCondicionIVA: mtxca.IVA21, ImporteItem: 121,
				},
				{
					UnidadesMtx: 1, CodigoMtx: "7790001000029", Codigo: "P0002", Descripcion: "Producto exento", Cantidad: 2,
					CodigoUnidadMedida: 7, PrecioUnitario: new(50.0), CodigoCondicionIVA: mtxca.Exento, ImporteItem: 100,
				},
			},
			SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
		}
		original, err = c.Autorizar(t.Context(), cbte)
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^\d{14}$`).MatchString(original.CodigoAutorizacion) {
			t.Error("CAE con formato inesperado")
		}
		if original.NumeroComprobante != ultimo+1 {
			t.Errorf("número %d, se esperaba %d", original.NumeroComprobante, ultimo+1)
		}
	}) {
		return
	}

	t.Run("recuperar un comprobante emitido", func(t *testing.T) {
		r, err := c.Recuperar(t.Context(), cbte.Intento())
		if err != nil {
			t.Fatal(err)
		}
		if r.Estado != mtxca.Autorizado || r.Comprobante.CodigoAutorizacion != original.CodigoAutorizacion {
			t.Errorf("estado %s", r.Estado)
		}
	})
	t.Run("recuperar el próximo número", func(t *testing.T) {
		i := cbte.Intento()
		i.NumeroComprobante++
		r, err := c.Recuperar(t.Context(), i)
		if err != nil {
			t.Fatal(err)
		}
		if r.Estado != mtxca.NoEmitido {
			t.Errorf("estado %s", r.Estado)
		}
	})
}
