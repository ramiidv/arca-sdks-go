//go:build integration

// Package cruces prueba en homologación lo que necesita dos contribuyentes: un
// responsable inscripto y un monotributista (ver [homologacion.Cruce]).
package cruces

import (
	"regexp"
	"slices"
	"testing"

	"github.com/ramiidv/arca-sdks-go/cdc"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/facturacion"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

var caeRE = regexp.MustCompile(`^\d{14}$`)

func clienteFacturacion(t *testing.T, u *homologacion.Usuario) *facturacion.Client {
	t.Helper()
	c, err := facturacion.New(facturacion.Config{Config: u.Config()})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func requieren(t *testing.T, servicio string, usuarios ...*homologacion.Usuario) {
	t.Helper()
	for _, u := range usuarios {
		u.Requiere(t, servicio)
	}
}

// TestHomologacion: cada uno le factura al otro, y el otro constata la factura.
func TestHomologacion(t *testing.T) {
	ri, mono := homologacion.Cruce(t)

	t.Run("facturas", func(t *testing.T) {
		requieren(t, "wsfe", ri, mono)
		requieren(t, "wscdc", ri, mono)
		t.Run("A del RI al monotributista", func(t *testing.T) {
			facturarYConstatar(t, ri, mono, facturacion.Comprobante{
				CbteTipo: facturacion.FacturaA, CondicionIVA: common.CondicionIvaMonotributista,
				Items: []facturacion.Item{{Neto: 1000, IVA: facturacion.Iva21}},
			})
		})
		t.Run("C del monotributista al RI", func(t *testing.T) {
			facturarYConstatar(t, mono, ri, facturacion.Comprobante{
				CbteTipo: facturacion.FacturaC, CondicionIVA: common.CondicionIvaResponsableInscripto,
				Items: []facturacion.Item{{Total: 1500}},
			})
		})
	})
	t.Run("WSFEX, el ID es por CUIT", func(t *testing.T) {
		requieren(t, "wsfex", ri, mono)
		mismoIDExpo(t, ri, mono)
	})
}

func facturarYConstatar(t *testing.T, emisor, receptor *homologacion.Usuario, cbte facturacion.Comprobante) {
	t.Helper()
	doc := common.DocTipoCUIT
	cbte.PtoVta, cbte.DocTipo, cbte.DocNro = emisor.PtoVta, &doc, receptor.DocNro()
	f, err := clienteFacturacion(t, emisor).Facturar(t.Context(), cbte)
	if err != nil {
		t.Fatal(err)
	}
	if !caeRE.MatchString(f.CAE) {
		t.Fatal("CAE con formato inesperado")
	}

	c, err := cdc.New(cdc.Config{Config: receptor.Config()})
	if err != nil {
		t.Fatal(err)
	}
	datos := cdc.Comprobante{
		CbteModo: cdc.ModoCAE, CUITEmisor: emisor.CUIT, PtoVta: f.PtoVta, CbteTipo: int(f.CbteTipo), CbteNro: f.CbteNro,
		CbteFch: f.Fecha, ImpTotal: f.Importes.Total, CodAutorizacion: f.CAE, DocTipoReceptor: &doc, DocNroReceptor: receptor.CUIT,
	}
	r, err := c.Constatar(t.Context(), datos)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Constatado() {
		t.Errorf("el receptor no la constató: %v", r.Observaciones)
	}
	datos.ImpTotal += 1000
	if r, err = c.Constatar(t.Context(), datos); err != nil {
		t.Fatal(err)
	}
	if r.Constatado() || !slices.ContainsFunc(r.Observaciones, func(m cdc.Mensaje) bool { return m.Code == 110 }) {
		t.Errorf("con otro importe, resultado %s: %v", r.Resultado, r.Observaciones)
	}
}

// mismoIDExpo emite en las dos CUIT con el mismo ID.
func mismoIDExpo(t *testing.T, a, b *homologacion.Usuario) {
	t.Helper()
	ultimo := func(u *homologacion.Usuario) int64 {
		id, err := clienteFacturacion(t, u).UltimoIDExpo(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	emitir := func(u *homologacion.Usuario, id int64) *facturacion.FacturaExpo {
		f, err := clienteFacturacion(t, u).FacturarExpo(t.Context(), facturacion.ComprobanteExpo{
			ID: id, PtoVta: u.PtoVta, CbteTipo: facturacion.FacturaE, TipoExpo: facturacion.ExpoServicios, Pais: 212,
			Cliente: facturacion.ClienteExpo{Nombre: "ACME Corp", CUITPais: 55000002126, Domicilio: "123 Main St", IDImpositivo: "12-3456789"},
			Moneda:  facturacion.MonedaPesos, Cotizacion: 1, FormaPago: "Transferencia",
			Items: []facturacion.ItemExpo{{Codigo: "S1", Descripcion: "Servicio", Cantidad: 1, Unidad: 7, PrecioUnitario: 100}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	// adelante ya usó el ID que le toca a atras. Si tienen el mismo, emite una antes.
	adelante, atras := a, b
	idAdelante, idAtras := ultimo(a), ultimo(b)
	if idAdelante < idAtras {
		adelante, atras, idAdelante, idAtras = b, a, idAtras, idAdelante
	}
	if idAdelante == idAtras {
		emitir(adelante, idAdelante+1)
	}
	f := emitir(atras, idAtras+1)
	if f.ID != idAtras+1 || f.Reproceso || !caeRE.MatchString(f.CAE) {
		t.Errorf("ID %d (se esperaba %d), reproceso %t", f.ID, idAtras+1, f.Reproceso)
	}
}
