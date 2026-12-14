# sire

Certificados de retención de IVA de ARCA (ex AFIP) en Go, con el servicio SIRE (formulario C2005, RG 4523/2019): emisión, anulación y consulta.

- Valida las reglas del [manual de SIRE](https://www.arca.gob.ar/sire/documentos/SOAP-SIRE-IVA-Manualparaeldesarrollador_V1_0_0.pdf) antes de enviar, e informa todos los problemas juntos.
- Nunca reintenta una emisión ni una anulación, y avisa cuando no se sabe cómo terminó.

Los certificados se imprimen desde el [micrositio de SIRE](https://www.arca.gob.ar/sire/), con clave fiscal.

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y un certificado digital de ARCA asociado al servicio `sire-ws`, para la CUIT del agente de retención.

- Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
- Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.

## Uso

```go
client, err := sire.New(sire.Config{Config: arca.Config{
	CUIT:          "20123456786", // el agente de retención
	Cert:          certPEM,
	Key:           keyPEM,
	Production:    false, // homologación
	TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
}})
if err != nil {
	return err
}

emitido, err := client.Emitir(ctx, sire.Certificado{
	CodigoTrazabilidad: "OP-2026-000123", // tu identificador
	Regimen:            831,
	Condicion:          sire.Inscripto,
	FechaRetencion:     time.Now(),
	ImporteRetencion:   2100,
	ImporteBaseCalculo: 20000,
	TipoComprobante:    sire.Factura,
	FechaComprobante:   fecha,
	NumeroComprobante:  "00003-00008497",
	ImporteComprobante: 24200,
	CUITRetenido:       "30-50001091-2",
})
if err != nil {
	return err // ver "Resultado incierto"
}
fmt.Println(emitido.CertificadoNro, emitido.CodigoSeguridad)
```

Con `TicketStorage`, el ticket de acceso se conserva entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

El ejemplo completo está en [examples/sire/emitir](../examples/sire/emitir/main.go).

### Régimen y condición

El régimen es el código de la retención. Que exista lo controla ARCA.

La condición del sujeto retenido es obligatoria en algunos regímenes, y cada uno admite solo algunas. `CondicionesDeRegimen` las devuelve:

```go
sire.CondicionesDeRegimen(831) // Inscripto, NoInscripto y NoCategorizado
sire.CondicionesDeRegimen(867) // NoInscripto y NoCategorizado
```

Desde el 01/04/2027, la RG 5921/2026 obliga a informar por SIRE regímenes de retención de IVA que iban por SICORE: entre otros, los de granos, hacienda, caña de azúcar y facturas A con leyenda de retención.

### Datos según el tipo de comprobante

| Comprobante | `NumeroComprobante` | Qué más lleva |
| --- | --- | --- |
| Factura, recibo, nota de débito | `99999-99999999` | |
| Nota de crédito | `99999-99999999` | `MotivoEmisionNotaCredito` y el certificado original |
| Orden de pago | Hasta 12 caracteres | |
| Escritura pública, factura de 16 dígitos, otro comprobante | Hasta 16 caracteres | |
| Liquidaciones de servicios públicos | `99999-99999999` | En las negativas, el certificado original |
| Liquidaciones pecuarias, avícolas y de caña de azúcar | `99999-99999999` | `CAE`. En los ajustes negativos, el certificado original |
| Liquidación única comercial impositiva | `99999-99999999` | `CAE`. En sus notas de crédito y de débito, el certificado original |
| Liquidaciones de granos | No va | `COE`. En el ajuste negativo, también `COEOriginal` y el certificado original |

- El certificado original son tres campos que van juntos: `NumeroCertificadoOriginal`, `FechaRetencionCertificadoOriginal` e `ImporteCertificadoOriginal`.
- En la liquidación primaria de granos, `COEOriginal` y el certificado original son opcionales.
- `LlevaCAE`, `LlevaCOE` y `LlevaCertificadoOriginal` lo informan para cada `TipoComprobante`.
- Un dato que no corresponde al tipo es un error de validación.

### Fechas e importes

- La retención va desde el 01/12/2019, y el comprobante no puede ser posterior a ella.
- En las notas de crédito, los ajustes negativos, las liquidaciones de servicios públicos negativas y la liquidación primaria de granos, las dos fechas tienen que ser del mismo día. La nota de débito de la liquidación única no tiene esa exigencia.
- Los días son los de Argentina.
- Los importes se redondean a 2 decimales. Solo `ImporteComprobante` puede ser negativo, y solo en los ajustes negativos y las liquidaciones negativas.

### Retención no efectuada y exclusiones

- Si la retención no se pudo efectuar, va `ImposibilidadRetencion` en `true`, con `MotivoNoRetencion`.
- Si el sujeto tiene un certificado de exclusión, va `RegimenExclusion` en `true`, con `PorcentajeExclusion` (50 o 100) y `FechaPublicacion`.

## Anular

```go
anulacion, err := client.Anular(ctx, sire.Anulacion{
	NumeroCertificado: emitido.CertificadoNro,
	MotivoAnulacion:   sire.MotivoCUITErronea,
})
```

Devuelve el número y el código de seguridad del certificado de anulación.

## Consultar

```go
cert, err := client.Consultar(ctx, "2005000000000000000012345")
if errors.Is(err, sire.ErrNoConsta) {
	// ARCA no tiene ese certificado
}

certs, err := client.ConsultarPorComprobante(ctx, sire.ConsultaComprobante{
	Periodo:           "202610",
	TipoComprobante:   sire.Factura,
	NumeroComprobante: "00003-00008497",
})
```

Solo aparecen los certificados que emitió el agente. `ConsultarPorComprobante` devuelve una lista vacía si no hay ninguno.

Para las liquidaciones de granos, que no llevan `NumeroComprobante`, el manual no dice qué número va en `ConsultarPorComprobante`. Usá `Consultar` o el micrositio de SIRE.

## Resultado incierto

Si se corta la conexión después de enviar una emisión o una anulación, ARCA pudo haberla registrado. `EsIncierto` lo indica:

```go
emitido, err := client.Emitir(ctx, cert)
if sire.EsIncierto(err) {
	// averiguar si se emitió antes de volver a enviarlo
}
```

No la envíes de nuevo sin averiguarlo: ARCA puede emitir otro certificado, aunque lleve el mismo `CodigoTrazabilidad`.

1. Antes de emitir, guardá la operación como pendiente, con un `CodigoTrazabilidad` propio: por ejemplo, el número de la orden de pago.
2. Si el resultado es incierto, esperá unos segundos: ARCA puede seguir procesando el pedido.
3. Si era una emisión, buscá el certificado con `ConsultarPorComprobante` y compará el `CodigoTrazabilidad`. Si era una anulación, consultá el certificado con `Consultar` y revisá su `Estado`.
4. Volvé a enviarla solo si no quedó registrada.

Cancelar el `context` de un pedido ya enviado también deja el resultado incierto.

## Métodos

| Método | Qué hace |
| --- | --- |
| `Emitir` | Emite un certificado. Devuelve su número y su código de seguridad |
| `Anular` | Anula un certificado |
| `Consultar` | Devuelve un certificado por su número |
| `ConsultarPorComprobante` | Devuelve los certificados de un comprobante en un período |
| `Status` | Informa si el servicio funciona, y el ambiente que respondió. No usa el certificado |

Las consultas se reintentan ante errores transitorios (`Config.Retries`).

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | Los datos son inválidos. No se envió nada. `Details` tiene todos los problemas |
| `*common.RechazoError` | ARCA rechazó una emisión o una anulación. `Operacion` dice cuál, y `Errors` tiene el motivo |
| `*common.ServiceError` | ARCA rechazó una consulta |
| `*common.AuthError` | No se pudo obtener el ticket de acceso, o ARCA lo rechazó. No se registró nada |
| `*common.SoapError` | Error de red o del servidor. En una emisión o una anulación, puede ser incierto |
| `*common.ResponseError` | La respuesta no trae un dato obligatorio. En una emisión o una anulación, es incierto |

## Entornos

| Entorno | SIRE | WSAA |
| --- | --- | --- |
| Homologación | `ws-aplicativos-reca.homo.afip.gob.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `ws-aplicativos-reca.afip.gob.ar` | `wsaa.afip.gov.ar` |
