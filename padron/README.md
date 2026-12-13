# padron

Consultas a los padrones de contribuyentes de ARCA (ex AFIP) en Go: constancia de inscripción, A4, A10, A13 y A100.

- La constancia de inscripción de una CUIT, o de hasta 250 en un solo pedido.
- La condición frente al IVA de un receptor, que es obligatoria en la factura electrónica (RG 5616).
- Los CUIT y CUIL de un número de documento.
- Controla el dígito verificador de cada CUIT antes de consultar.

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y un certificado digital de ARCA. Cada padrón es un servicio distinto, y el certificado tiene que estar autorizado para cada uno de los que uses:

| Padrón | Servicio | Manual |
| --- | --- | --- |
| Constancia de inscripción (ex A5) | `ws_sr_constancia_inscripcion` | [v4.1](https://www.afip.gob.ar/ws/WSCI/manual_ws_sr_ws_constancia_inscripcion.pdf) |
| A4: datos completos | `ws_sr_padron_a4` | [v1.3](https://www.arca.gob.ar/ws/ws_sr_padron_a4/manual_ws_sr_padron_a4_v1.3.pdf) |
| A10: datos básicos | `ws_sr_padron_a10` | [v1.2](https://www.arca.gob.ar/ws/ws_sr_padron_a10/manual_ws_sr_padron_a10_v1.2.pdf) |
| A13: datos básicos y búsqueda por documento | `ws_sr_padron_a13` | [v1.4](https://www.arca.gob.ar/ws/ws-padron-a13/manual-ws-sr-padron-a13-v1.4.pdf) |
| A100: tablas de parámetros | `ws_sr_padron_a100` | [v2.1](https://www.arca.gob.ar/ws/ws_sr_padron_a100/manual_ws_sr_padron_a100_v2.1.pdf) |

- Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
- Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.

Algunos padrones requieren además un acuerdo con ARCA: ver el [catálogo de web services](https://www.arca.gob.ar/ws/documentacion/catalogo.asp).

## Uso

```go
client, err := padron.New(padron.Config{Config: arca.Config{
	CUIT:          "20123456786", // quien consulta
	Cert:          certPEM,
	Key:           keyPEM,
	Production:    false, // homologación
	TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
}})
if err != nil {
	return err
}

c, err := client.Constancia(ctx, "30-71234567-1") // con o sin guiones
if errors.Is(err, padron.ErrInexistente) {
	// la CUIT no existe
}
if err != nil {
	return err
}
fmt.Println(c.RazonSocial, c.EstadoClave)
```

Con `TicketStorage`, los tickets de acceso se conservan entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

### Con otros paquetes

Para usar el mismo certificado en facturación y en padrón, compartí el cliente de autenticación:

```go
cfg.WSAA = facturador.WSAA() // el *facturacion.Client
client, err := padron.New(padron.Config{Config: cfg})
```

## Métodos

| Método | Qué devuelve | Padrón |
| --- | --- | --- |
| `Constancia` | La constancia de inscripción de una CUIT | Constancia |
| `Constancias` | Las de hasta 250 CUIT, en el mismo orden | Constancia |
| `PersonaA4` | Los datos completos: domicilios, impuestos, actividades, relaciones, categorías, correos y teléfonos | A4 |
| `PersonaA10` | Los datos básicos, con la dependencia y los domicilios | A10 |
| `PersonaA13` | Los datos básicos, aunque la clave esté inactiva | A13 |
| `PersonaActivaA13` | Lo mismo, pero con una clave inactiva devuelve `ErrInactiva` | A13 |
| `CUITsPorDocumento` | Las CUIT y CUIL de un número de documento | A13 |
| `Parametros` | Una tabla de ARCA, como `ColeccionProvincia` | A100 |
| `Status` | Si funciona cada padrón. No usa el certificado | Todos |

`CondicionIVA` es una función, no un método: usa los datos ya consultados.

Los métodos que devuelven varios elementos usan una `Lista`: los datos están en `Items`, y la fecha y el servidor que informa ARCA, en `Metadata`.

Los códigos que pueden tener ceros adelante (postales, documentos), las CUIT y las fechas son `string`, tal como los envía ARCA.

## Condición frente al IVA

```go
condicion, motivo, err := padron.CondicionIVA(c) // una *Constancia o una *PersonaA4
if errors.Is(err, padron.ErrSinCondicionIVA) {
	// el padrón no alcanza: hay que decidirlo según la operación
}
```

| En el padrón | Condición |
| --- | --- |
| Monotributo activo | `CondicionIvaMonotributista` |
| Monotributo social (categorías 61, 99, 100 y 101 a 104) | `CondicionIvaMonotributoSocial` |
| Monotributo de trabajador independiente promovido | `CondicionIvaMonotributoIndependientePromovido` |
| IVA activo | `CondicionIvaResponsableInscripto` |
| IVA exento | `CondicionIvaExento` |
| IVA no alcanzado | `CondicionIvaIVANoAlcanzado` |
| Ninguno de los anteriores | `ErrSinCondicionIVA` |

- Si figuran monotributo e IVA activos a la vez, vale el monotributo.
- Un impuesto dado de baja no cuenta.
- Sin datos suficientes no supone que es consumidor final.

`motivo` explica de dónde sale la condición. También avisa si la CUIT no está activa o si ARCA informó errores en la constancia: conviene revisarlo antes de facturar.

El ejemplo completo, que además elige el tipo de factura, está en [examples/padron/constancia](../examples/padron/constancia/main.go).

## Constancias con errores

ARCA puede no emitir una constancia, o emitirla sin una parte. No es un error de la consulta: la respuesta lo dice en `ErrorConstancia`, `ErrorRegimenGeneral` o `ErrorMonotributo`.

Con `Constancias`, el problema de una CUIT no afecta a las demás. Las que no existen, las inválidas (que no se envían a ARCA) y las que ARCA no respondió vuelven con su `ErrorConstancia`:

```go
l, err := client.Constancias(ctx, []string{"20224107030", "27015942210"})
if err != nil {
	return err
}
for _, c := range l.Items {
	if c.ErrorConstancia != nil {
		log.Println(c.IDPersona, c.ErrorConstancia.Errores)
	}
}
```

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | La CUIT o el documento son inválidos. No se consultó a ARCA |
| `*ServiceError` | ARCA rechazó la consulta |
| `*common.AuthError` | No se pudo obtener el ticket de acceso. Por ejemplo, el certificado no está autorizado para ese padrón |
| `*common.SoapError` | Error de red o del servidor |
| `*common.ResponseError` | La respuesta no trae un dato obligatorio |

El motivo de un `*ServiceError` se controla con `errors.Is`:

| Motivo | Significado |
| --- | --- |
| `ErrInexistente` | La CUIT no existe |
| `ErrInactiva` | La clave está inactiva |
| `ErrIDInvalido` | ARCA no acepta la CUIT |
| `ErrNoAutorizado` | El ticket o la CUIT que consulta no están autorizados |

Todas las operaciones son consultas, y se reintentan ante errores transitorios (`Config.Retries`).

## Entornos

| Entorno | Padrones | WSAA |
| --- | --- | --- |
| Homologación | `awshomo.afip.gov.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `aws.afip.gov.ar` | `wsaa.afip.gov.ar` |
