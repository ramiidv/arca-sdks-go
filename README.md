# arca-sdks-go

SDK en Go para los web services de ARCA (ex AFIP): factura electrónica, padrones, constatación de comprobantes y más.

- Se conecta, pide el ticket de acceso y lo reutiliza hasta que vence. No hace falta OpenSSL.
- Valida los datos con las reglas de los manuales de ARCA antes de enviar.
- Nunca reintenta sola una emisión. Si no se sabe cómo terminó, el error lo dice.
- Una sola dependencia, `golang.org/x/text`, que mantiene el equipo de Go.

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior.

## Paquetes

| Paquete | Servicio |
| --- | --- |
| [facturacion](facturacion/README.md) | Factura electrónica: WSFEv1 (con CAE y CAEA) y WSFEX (exportación) |
| [mtxca](mtxca/README.md) | Factura electrónica con detalle de ítems: WSMTXCA, con CAE y CAEA |
| [padron](padron/README.md) | Padrones: constancia de inscripción, A4, A10, A13 y A100 |
| [cdc](cdc/README.md) | Constatación de comprobantes: WSCDC |
| [fecred](fecred/README.md) | Factura de Crédito Electrónica MiPyME: WSFECRED |
| [sire](sire/README.md) | Certificados de retención de IVA: SIRE (C2005) |
| [agro](agro/README.md) | Carta de Porte Electrónica y liquidación de granos: WSCPE y WSLPG |
| [empleados](empleados/README.md) | Archivo de ingreso masivo de relaciones laborales (Simplificación Registral) |
| [wsaa](https://pkg.go.dev/github.com/ramiidv/arca-sdks-go/wsaa) | Autenticación. Los demás paquetes ya la usan |
| [common](https://pkg.go.dev/github.com/ramiidv/arca-sdks-go/common) | Errores, fechas, validación de CUIT y CBU, y tablas compartidas |
| [arcatest](https://pkg.go.dev/github.com/ramiidv/arca-sdks-go/arcatest) | Utilidades para testear sin red el código que usa el SDK |

## Primeros pasos

1. Generá la clave privada y el pedido de certificado:

   ```sh
   openssl genrsa -out clave.key 2048
   openssl req -new -key clave.key -subj "/C=AR/O=Mi Empresa/CN=miapp/serialNumber=CUIT 20123456786" -out pedido.csr
   ```

   Guardá la clave: el certificado no sirve sin ella.
2. Con el pedido, obtené el certificado:
   - Homologación, para probar: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx) ([cómo adherirse](https://www.afip.gob.ar/ws/WSASS/WSASS_como_adherirse.pdf)).
   - Producción: "Administración de Certificados Digitales", con clave fiscal en [arca.gob.ar](https://www.arca.gob.ar).
3. Autorizá el certificado para cada servicio que uses (`wsfe`, `wscdc`, etc.): en WSASS o, en producción, en el "Administrador de Relaciones de Clave Fiscal" ([instructivo](https://www.afip.gob.ar/ws/WSAA/ADMINREL.DelegarWS.pdf)).

Cada certificado sirve solo en su entorno.

## Uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/facturacion"
	"github.com/ramiidv/arca-sdks-go/wsaa"
)

func main() {
	cert, err := os.ReadFile("certificado.crt")
	if err != nil {
		log.Fatal(err)
	}
	key, err := os.ReadFile("clave.key")
	if err != nil {
		log.Fatal(err)
	}

	client, err := facturacion.New(facturacion.Config{Config: arca.Config{
		CUIT:          "20123456786",
		Cert:          string(cert),
		Key:           string(key),
		Production:    false, // homologación
		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
	}})
	if err != nil {
		log.Fatal(err)
	}

	f, err := client.Facturar(context.Background(), facturacion.Comprobante{
		PtoVta:   1,
		CbteTipo: facturacion.FacturaB,
		Items:    []facturacion.Item{{Total: 1210, IVA: facturacion.Iva21}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(f.CbteNro, f.CAE, f.CAEVencimiento)
}
```

Un cliente se puede usar desde varias goroutines. Creá uno al iniciar el programa y reutilizalo.

## Configuración

Todos los paquetes que se conectan a ARCA comparten [`arca.Config`](https://pkg.go.dev/github.com/ramiidv/arca-sdks-go/arca#Config). Solo `CUIT`, `Cert` y `Key` son obligatorios.

| Campo | Para qué | Por defecto |
| --- | --- | --- |
| `CUIT` | El contribuyente representado, con o sin guiones | |
| `Cert`, `Key`, `KeyPassphrase` | El certificado y la clave, en PEM, y la contraseña de la clave | |
| `Production` | Usar el entorno de producción | Homologación |
| `TicketStorage` | Dónde guardar los tickets de acceso | Solo en memoria |
| `WSAA` | Un cliente de autenticación compartido con otros paquetes | Uno nuevo |
| `Timeout` | El límite de cada pedido | 30 segundos |
| `Retries`, `RetryDelay` | Los reintentos de las consultas y la espera entre ellos | 1 reintento, 1 segundo |
| `HTTPClient` | Un cliente HTTP propio (proxy, mTLS) | El de la librería estándar |
| `Hooks` | Recibe los eventos del SDK, para registros y métricas | |

### Tickets de acceso

El ticket dura 12 horas, y ARCA no entrega otro mientras el anterior siga vigente. Si el programa se reinicia y lo pierde, hay que esperar: el error es un `*common.TicketVigenteError`.

Para evitarlo, usá `TicketStorage` en producción. `wsaa.NewFileTicketStorage` los guarda en un directorio. Para una base de datos o un servidor compartido, implementá [`wsaa.TicketStorage`](https://pkg.go.dev/github.com/ramiidv/arca-sdks-go/wsaa#TicketStorage). Un ticket permite operar en nombre del contribuyente: guardalo con el mismo cuidado que la clave.

Para usar el mismo certificado en varios paquetes, compartí el cliente de autenticación:

```go
consultas, err := padron.New(padron.Config{Config: arca.Config{
	CUIT: "20123456786",
	WSAA: client.WSAA(), // el *facturacion.Client
}})
```

### Eventos

```go
cfg.Hooks = func(e common.Event) {
	switch e := e.(type) {
	case common.LoginEvent:
		slog.Info("login en WSAA", "servicio", e.Service, "duracion", e.Duration)
	case common.RequestEndEvent:
		slog.Info("pedido a ARCA", "metodo", e.Method, "duracion", e.Duration)
	case common.RequestErrorEvent:
		slog.Error("pedido a ARCA", "metodo", e.Method, "error", e.Err)
	}
}
```

La función puede recibir llamadas simultáneas.

## Importes

Los importes son `float64`, que representa sin pérdida los que admite ARCA: hasta 13 enteros y 2 decimales. El error aparece al acumular cuentas, así que tené cuidado con las que hacés antes de llamar al SDK:

- Para sumar o prorratear, trabajá en centavos (`int64`) o con un tipo decimal, y convertí a `float64` al final.
- Para redondear como ARCA, usá `common.RoundHalfEven(v, 2)`.
- En una base de datos, guardalos como `NUMERIC` o `DECIMAL`, no como `FLOAT`.

```go
var centavos int64
for _, l := range lineas {
	centavos += l.Centavos
}
total := float64(centavos) / 100
```

`facturacion` calcula los totales a partir de los ítems. En `mtxca` los calculás vos, y el SDK los valida antes de enviar.

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | Los datos son inválidos. No se envió nada. `Details` tiene los problemas: todos juntos, salvo en `facturacion`, que informa el primero |
| `*common.AuthError` | No se pudo obtener el ticket de acceso. `Retryable` dice si sirve volver a intentar sin cambiar nada |
| `*common.TicketVigenteError` | Ya hay un ticket vigente y no está guardado. También es un `*common.AuthError` |
| `*common.ServiceError` | ARCA respondió con errores |
| `*common.RechazoError` | ARCA rechazó una emisión. También es un `*common.ServiceError` |
| `*common.SoapError` | Error de red, o del servidor de ARCA |
| `*common.ResponseError` | La respuesta de ARCA no tiene la forma esperada |

Con `errors.AsType` se obtienen los datos del error:

```go
if v, ok := errors.AsType[*common.ValidationError](err); ok {
	for _, d := range v.Details {
		log.Println(d.Field, d.Message)
	}
}
```

Para controlar solo el tipo, usá `errors.Is` con `common.ErrAuth`, `common.ErrValidation`, etc. Todos cumplen `errors.Is(err, common.ErrArca)`.

### Emisiones sin respuesta

Si se corta la conexión después de enviar una emisión, ARCA pudo haberla procesado. **No la repitas sin averiguarlo antes**: podrías emitir dos veces. Cada paquete indica cómo se detecta y qué consultar, en la sección sobre el resultado de una operación.

## Tests sin red

`arcatest` simula las respuestas de ARCA:

```go
func TestUltimoComprobante(t *testing.T) {
	transport := arcatest.NewTransportByMethod(map[string][]arcatest.Reply{
		"FECompUltimoAutorizado": {arcatest.XMLReply(arcatest.Response(
			"FECompUltimoAutorizadoResponse",
			"<FECompUltimoAutorizadoResult><PtoVta>1</PtoVta><CbteTipo>6</CbteTipo><CbteNro>150</CbteNro></FECompUltimoAutorizadoResult>",
			"http://ar.gov.afip.dif.FEV1/",
		))},
	})
	cert, key := arcatest.TestCert()
	client, err := facturacion.New(facturacion.Config{Config: arca.Config{
		CUIT:          "20123456786",
		Cert:          cert,
		Key:           key,
		TicketStorage: arcatest.FakeTicketStorage{}, // sin login
		HTTPClient:    transport.Client(),
	}})
	if err != nil {
		t.Fatal(err)
	}

	nro, err := client.UltimoComprobante(t.Context(), 1, facturacion.FacturaB)
	if err != nil || nro != 150 {
		t.Fatalf("UltimoComprobante() = %d, %v", nro, err)
	}
}
```

## TLS

El SDK usa el TLS de la librería estándar de Go, sin bajar el nivel de seguridad. Go no admite el intercambio de claves DHE. Si un servidor de ARCA ofreciera solo ese, la conexión fallaría: la salida es usar en `HTTPClient` un transporte propio o un proxy que lo admita.

## Versiones

El módulo está en v0: una versión menor puede cambiar la API. Los cambios están en el [CHANGELOG](CHANGELOG.md), y lo que sigue, en el [ROADMAP](ROADMAP.md).

Si usás [arca-sdks](https://github.com/ramiidv/arca-sdks), el SDK para TypeScript, mirá las [diferencias](CHANGELOG.md#diferencias-con-el-sdk-para-typescript).

Este proyecto no es oficial ni está asociado a ARCA.

## Licencia

[MIT](LICENSE)
