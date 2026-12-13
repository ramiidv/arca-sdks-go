package schema

import (
	"errors"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

type fuzzItem struct {
	Nro  int     `xml:"nro" arca:"req"`
	Desc *string `xml:"desc"`
}

type fuzzChoice struct {
	A string `xml:"a" arca:"opt"`
	B *int   `xml:"b" arca:"opt"`
}

type fuzzResp struct {
	S     string       `xml:"s" arca:"values=A|R"`
	I     int32        `xml:"i"`
	U     *uint8       `xml:"u"`
	D     float64      `xml:"d" arca:"dec=2"`
	Bo    bool         `xml:"bo"`
	SN    *bool        `xml:"sn" arca:"siNo"`
	C     int64        `xml:"c" arca:"cuit"`
	F     common.Fecha `xml:"f" arca:"fecha"`
	T     time.Time    `xml:"t"`
	Dig   digitos      `xml:"dig"`
	L     []fuzzItem   `xml:"l>item"`
	M     []*string    `xml:"m"`
	Ch    *fuzzChoice  `xml:"ch" arca:"choice"`
	Obj   *fuzzItem    `xml:"obj"`
	Items []fuzzItem   `xml:"items" arca:"req"`
}

// FuzzDecode: cualquier respuesta se decodifica o da un ResponseError, sin
// pánico.
func FuzzDecode(f *testing.F) {
	for _, s := range []string{
		"<r><s>A</s><i>1</i><d>1.5</d><bo>1</bo><sn>S</sn><c>20123456786</c><f>2026-01-01</f><items><nro>1</nro></items></r>",
		"<r><l><item><nro>1</nro></item><item/></l><m>x</m><m nil='true'/><ch><b>2</b></ch><items/></r>",
		"<r><obj><nro>x</nro></obj><t>2026-11-01T10:00:00</t><dig>12</dig><u>300</u></r>",
		"<r>texto</r>", "<r/>", "<r><items><nro>1</nro></items><items><nro>2</nro></items></r>",
	} {
		f.Add(s, false)
	}
	f.Fuzz(func(t *testing.T, data string, parseNumbers bool) {
		doc, err := xmlutil.Parse(data, xmlutil.ParseOptions{StripPrefixes: true})
		if err != nil || len(doc.Children) == 0 {
			return
		}
		var out fuzzResp
		err = Decode(doc.Children[0], &out, "r", DecodeOptions{ParseNumbers: parseNumbers})
		if err != nil && !errors.Is(err, common.ErrResponse) {
			t.Fatalf("error de otro tipo: %T %v", err, err)
		}
	})
}

// FuzzEncodeString: cualquier string se envía o da un ValidationError; si se
// envía, Build lo escribe.
func FuzzEncodeString(f *testing.F) {
	for _, s := range []string{"", "x", "a\x00", "\xed\xa0\x80", "😀", "2026-11-01T10:00:00Z", "20123456786"} {
		f.Add(s)
	}
	type req struct {
		S  string `xml:"s" arca:"maxLen=20"`
		ID string `xml:"id" arca:"id"`
		C  string `xml:"c" arca:"cuit"`
		F  string `xml:"f" arca:"fecha"`
		T  string `xml:"t" arca:"fechaHora"`
		N  string `xml:"n" arca:"noVacio"`
	}
	f.Fuzz(func(t *testing.T, s string) {
		els, err := Encode(req{S: s, ID: s, C: s, F: s, T: s, N: s}, "t", nil)
		if err != nil {
			if !errors.Is(err, common.ErrValidation) {
				t.Fatalf("error de otro tipo: %T %v", err, err)
			}
			return
		}
		if _, err := xmlutil.Build(els...); err != nil {
			t.Fatal(err)
		}
	})
}
