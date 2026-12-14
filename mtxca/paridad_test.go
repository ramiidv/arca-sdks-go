package mtxca

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// refComprobante es un comprobante de testdata/referencia-ts.json, con los
// campos que tienen otra forma en arca-sdks.
type refComprobante struct {
	Comprobante
	CAEA         string
	FechaHoraGen string
	Actividades  []int64
}

func (r refComprobante) comprobante(t *testing.T) Comprobante {
	c := r.Comprobante
	c.CodigoAutorizacion = r.CAEA
	for _, a := range r.Actividades {
		c.Actividades = append(c.Actividades, Actividad{Codigo: a})
	}
	if r.FechaHoraGen != "" {
		gen, err := time.ParseInLocation("2006-01-02T15:04:05", r.FechaHoraGen, common.UbicacionAR())
		if err != nil {
			t.Fatal(err)
		}
		c.FechaHoraGen = gen
	}
	return c
}

// plano escribe los elementos en una línea: "a(b(1) c(2))".
func plano(els []*xmlutil.Element) string {
	partes := make([]string, len(els))
	for i, e := range els {
		contenido := e.ScalarText(false)
		if len(e.Children) > 0 {
			contenido = plano(e.Children)
		}
		partes[i] = e.Name + "(" + contenido + ")"
	}
	return strings.Join(partes, " ")
}

// mensajesDeGo cambia los nombres de los métodos en los mensajes.
var mensajesDeGo = strings.NewReplacer("getCondicionesIVAReceptor()", "CondicionesIVAReceptor", "getCondicionesIVA()", "CondicionesIVA")

// Los casos de testdata/referencia-ts.json son resultados del SDK de TypeScript,
// que es la referencia (ver generar-referencia.mjs): el pedido armado, con los
// importes redondeados, o todos los problemas, en orden.
func TestParidad(t *testing.T) {
	data, err := os.ReadFile("testdata/referencia-ts.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Modo    string
		O       refComprobante
		Ok      string
		Errores [][2]string
	}
	if err := json.Unmarshal(data, &casos); err != nil {
		t.Fatal(err)
	}
	cert, key := arcatest.TestCert()
	c, err := New(Config{Config: arca.Config{CUIT: "20123456786", Cert: cert, Key: key}})
	if err != nil {
		t.Fatal(err)
	}
	ok := 0
	for i, caso := range casos {
		cbte := caso.O.comprobante(t)
		caea, aplicar := caso.Modo == "caea", (*reglas).cae
		if caea {
			aplicar = (*reglas).caea
		}
		els, err := c.codificar(&cbte, caea, aplicar)
		if caso.Ok != "" {
			ok++
			if got := plano(els); err != nil || got != caso.Ok {
				t.Errorf("caso %d: %v\n  Go %s\n  TS %s", i, err, got, caso.Ok)
			}
			continue
		}
		var got, want []string
		if ve, esVal := errors.AsType[*common.ValidationError](err); esVal {
			for _, d := range ve.Details {
				got = append(got, d.Field+" | "+d.Message)
			}
		}
		for _, e := range caso.Errores {
			want = append(want, e[0]+" | "+mensajesDeGo.Replace(e[1]))
		}
		if !slices.Equal(got, want) {
			t.Errorf("caso %d:\n  Go %s\n  TS %s", i, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
		}
	}
	if ok < 400 || len(casos)-ok < 900 {
		t.Errorf("%d casos válidos y %d con errores", ok, len(casos)-ok)
	}
}
