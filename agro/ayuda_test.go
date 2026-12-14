package agro_test

import (
	"context"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/agro"
	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
)

const (
	cuit1 = "20123456786" // la de la configuración
	cuit2 = "30712345671"
	cuit3 = "27111111117"
	cuit4 = "30500010912"
	cuit5 = "20111111112"
)

func cliente(t *testing.T, replies ...arcatest.Reply) (*agro.Client, *arcatest.Transport) {
	t.Helper()
	return clienteCon(t, nil, arcatest.NewTransport(replies...))
}

func clienteCon(t *testing.T, cambio func(*agro.Config), tr *arcatest.Transport) (*agro.Client, *arcatest.Transport) {
	t.Helper()
	cert, key := arcatest.TestCert()
	cfg := agro.Config{Config: arca.Config{
		CUIT: "20-12345678-6", Cert: cert, Key: key, HTTPClient: tr.Client(),
		TicketStorage: arcatest.FakeTicketStorage{}, Retries: new(2), RetryDelay: new(time.Millisecond),
	}}
	if cambio != nil {
		cambio(&cfg)
	}
	c, err := agro.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

// cuerpo es el XML de un pedido, sin la indentación.
func cuerpo(r *arcatest.Request) string {
	lineas := strings.Split(r.Body, "\n")
	for i, l := range lineas {
		lineas[i] = strings.TrimSpace(l)
	}
	return strings.Join(lineas, "")
}

func fecha(t *testing.T, s string) common.Fecha {
	t.Helper()
	f, err := common.ParseFecha(s)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// operacionWSDL es lo que dice el WSDL de una operación.
type operacionWSDL struct{ pedido, respuesta, soapAction string }

var (
	mensajeRE   = regexp.MustCompile(`(?s)<wsdl:message name="(\w+)">\s*<wsdl:part [^>]*element="\w+:(\w+)"`)
	operacionRE = regexp.MustCompile(`(?s)<wsdl:operation name="(\w+)">\s*(?:<wsdl:documentation>[^<]*</wsdl:documentation>\s*)?<wsdl:input message="\w+:(\w+)".*?<wsdl:output message="\w+:(\w+)"`)
	soapRE      = regexp.MustCompile(`(?s)<wsdl:operation name="(\w+)">\s*<soap:operation soapAction="([^"]*)"`)
)

func leerWSDL(t *testing.T, archivo string) map[string]operacionWSDL {
	t.Helper()
	b, err := os.ReadFile(archivo) //nolint:gosec // rutas fijas del test
	if err != nil {
		t.Fatal(err)
	}
	mensajes, acciones := map[string]string{}, map[string]string{}
	for _, m := range mensajeRE.FindAllStringSubmatch(string(b), -1) {
		mensajes[m[1]] = m[2]
	}
	for _, m := range soapRE.FindAllStringSubmatch(string(b), -1) {
		acciones[m[1]] = m[2]
	}
	ops := map[string]operacionWSDL{}
	for _, m := range operacionRE.FindAllStringSubmatch(string(b), -1) {
		ops[m[1]] = operacionWSDL{mensajes[m[2]], mensajes[m[3]], acciones[m[1]]}
	}
	return ops
}

// metodo es un método de una API que llama a una operación de ARCA.
type metodo struct {
	nombre, operacion string
	// llamar lo llama con datos válidos en todos los campos.
	llamar func(ctx context.Context, api any) (any, error)
}

// metodos son todos los métodos públicos de api.
func metodos(t *testing.T, api any) []metodo {
	t.Helper()
	var out []metodo
	typ := reflect.TypeOf(api)
	for i := range typ.NumMethod() {
		m := typ.Method(i)
		out = append(out, metodo{
			nombre: m.Name, operacion: strings.ToLower(m.Name[:1]) + m.Name[1:],
			llamar: func(ctx context.Context, api any) (any, error) {
				args := []reflect.Value{reflect.ValueOf(api), reflect.ValueOf(ctx)}
				for j := 2; j < m.Type.NumIn(); j++ {
					arg := reflect.New(m.Type.In(j)).Elem()
					completar(t, arg, "", "cuit")
					args = append(args, reflect.ValueOf(conReglasLPG(arg.Interface())))
				}
				res := m.Func.Call(args)
				err, _ := res[1].Interface().(error)
				return res[0].Interface(), err
			},
		})
	}
	return out
}

// conReglasLPG quita los datos de un pedido completo de WSLPG que no pueden ir
// juntos.
func conReglasLPG(p any) any {
	switch p := p.(type) {
	case agro.CGAutorizarParams:
		p.RetiroTransferencia, p.Preexistente, p.PreexistenteFusion = nil, nil, nil
		return p
	case agro.LiquidacionAutorizarParams:
		l := &p.Liquidacion
		l.PesoNetoSinCertificado, l.CodLocalidadProcedenciaSinCertificado, l.CodProvProcedenciaSinCertificado = 0, 0, nil
		return p
	case agro.CGInformarCalidadParams:
		p.Calidad.ValorGrado = 0
		return p
	}
	return p
}

// conFormato son los valores de los campos que tienen un formato propio o reglas
// que dependen de otros campos.
var conFormato = map[string]any{
	"nroRenspa":    "01.234.5.67890/12",
	"codigoTurno":  "T-12_3/A 4",
	"dominio":      "AB123CD",
	"tipoEmbalaje": 2, // con 1, a granel, no van otros datos
}

var limiteRE = regexp.MustCompile(`(?:^|,)(min|minLen|values)=([^,|]*)`)

// completar pone un valor válido en v y en todo lo que contiene, según la
// etiqueta arca del campo.
func completar(t *testing.T, v reflect.Value, nombre, etiqueta string) {
	t.Helper()
	limites := map[string]string{}
	for _, m := range limiteRE.FindAllStringSubmatch(etiqueta, -1) {
		limites[m[1]] = m[2]
	}
	if x, ok := conFormato[nombre]; ok && v.Kind() != reflect.Slice {
		v.Set(reflect.ValueOf(x).Convert(v.Type()))
		return
	}
	switch v.Interface().(type) {
	case time.Time:
		v.Set(reflect.ValueOf(time.Date(2026, 11, 1, 11, 30, 0, 0, time.UTC)))
		return
	case common.Fecha:
		v.Set(reflect.ValueOf(fecha(t, "2026-11-01")))
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		completar(t, v.Elem(), nombre, etiqueta)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		completar(t, v.Index(0), nombre, etiqueta)
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if x := f.Tag.Get("xml"); x != "-" {
				completar(t, v.Field(i), x, f.Tag.Get("arca"))
			}
		}
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int64:
		n := 1
		if s := limites["min"] + limites["values"]; s != "" && s != "0" {
			var err error
			if n, err = strconv.Atoi(s); err != nil {
				t.Fatalf("%s: %v", nombre, err)
			}
		}
		if strings.Contains(etiqueta, "minEx") && limites["min"] != "0" {
			n++
		}
		v.SetInt(int64(n))
	case reflect.Float64:
		v.SetFloat(1)
	case reflect.String:
		switch {
		case limites["values"] != "":
			v.SetString(limites["values"])
		case strings.HasPrefix(etiqueta, "cuit"):
			v.SetString(cuit2)
		case strings.HasPrefix(etiqueta, "id"):
			v.SetString(nroCTG)
		default:
			n, _ := strconv.Atoi(limites["minLen"])
			v.SetString(strings.Repeat("x", max(n, 1)))
		}
	default:
		t.Fatalf("%s: no sé completar un %s", nombre, v.Type())
	}
}
