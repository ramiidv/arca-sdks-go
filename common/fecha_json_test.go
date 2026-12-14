package common_test

import (
	"encoding/json"
	"testing"

	"github.com/ramiidv/arca-sdks-go/common"
)

func TestFechaJSON(t *testing.T) {
	type doc struct{ Fecha, Vacia common.Fecha }
	f, _ := common.NewFecha(2026, 12, 13)
	b, err := json.Marshal(doc{Fecha: f})
	if err != nil || string(b) != `{"Fecha":"20261213","Vacia":""}` {
		t.Fatalf("%s, %v", b, err)
	}
	var d doc
	if err := json.Unmarshal(b, &d); err != nil || d.Fecha != f || !d.Vacia.IsZero() {
		t.Errorf("%+v, %v", d, err)
	}
	if err := json.Unmarshal([]byte(`{"Fecha":"20260230"}`), &d); err == nil {
		t.Error("aceptó una fecha que no existe")
	}
}
