# facturacion

Factura electrónica de ARCA (ex AFIP) en Go: WSFEv1, con CAE y CAEA.

- Todos los comprobantes de WSFEv1: A, B, C, M, FCE MiPyME, recibos, liquidaciones y compra de bienes usados.
- Calcula el IVA, los totales, el número y la fecha a partir de los items.
- Valida las reglas del [manual de WSFEv1](https://www.arca.gob.ar/fe/ayuda/documentos/wsfev1-RG-4291.pdf) antes de enviar. El error dice qué validación no se cumple (por ejemplo, la 10163).
- Las emisiones nunca se reintentan solas. Si no se sabe cómo terminó una, el error trae lo necesario para averiguarlo.

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y un certificado digital de ARCA asociado al servicio `wsfe`:

- Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
- Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.

## Uso

```go
client, err := facturacion.New(facturacion.Config{Config: arca.Config{
	CUIT:          "20123456786",
	Cert:          certPEM,
	Key:           keyPEM,
	Production:    false, // homologación
	TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
}})
if err != nil {
	return err
}

// Factura B a consumidor final, con precios finales.
f, err := client.Facturar(ctx, facturacion.Comprobante{
	PtoVta:   1,
	CbteTipo: facturacion.FacturaB,
	Items: []facturacion.Item{
		{Total: 1210, IVA: facturacion.Iva21},
		{Total: 552.50, IVA: facturacion.Iva10Coma5},
	},
})
if err != nil {
	return err
}
fmt.Println(f.CbteNro, f.CAE, f.CAEVencimiento)

url, err := client.URLQR(f, nil) // el QR del comprobante impreso
```

Con `TicketStorage`, el ticket de acceso se conserva entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

### Items

Cada item lleva el importe en `Neto` (sin IVA) o en `Total` (precio final), y la alícuota en `IVA`. Sin alícuota es no gravado, o exento con `Exento: true`. En los comprobantes C, los importes van sin alícuota.

Los importes son `float64`, se redondean a 2 decimales y las sumas se hacen en centavos, así que el neto, el IVA, los tributos y el total siempre cierran.

### Receptor

Sin `DocTipo`, el comprobante es a consumidor final sin identificar. Para identificar al receptor:

```go
cbte.DocTipo = new(common.DocTipoCUIT)
cbte.DocNro = 30500010912
cbte.CondicionIVA = common.CondicionIvaResponsableInscripto
```

`ResolverCbteTipo` dice qué factura corresponde (A, B o C) según la condición frente al IVA del emisor y del receptor.

Un consumidor final tiene que estar identificado desde los $10.000.000 (RG 5700/2025). El SDK lo controla antes de enviar; el monto se cambia con `Config.MontoIdentificacionConsumidorFinal`.

### Servicios

Con `Servicio` (el período) el concepto pasa a ser servicios, y `VtoPago` es obligatorio:

```go
cbte.Servicio = &facturacion.Servicio{Desde: desde, Hasta: hasta}
cbte.VtoPago = vencimiento
```

### Notas de crédito y de débito

El tipo sale del comprobante original, que queda asociado:

```go
original := facturacion.ComprobanteRef{Tipo: facturacion.FacturaB, PtoVta: 1, Nro: 150}
nc, err := client.NotaCredito(ctx, original, facturacion.Comprobante{
	PtoVta: 1,
	Items:  []facturacion.Item{{Total: 121, IVA: facturacion.Iva21}},
})
```

### Numeración

Si el comprobante no lleva `CbteNro` se usa el siguiente al último autorizado. Las emisiones de un mismo punto de venta y tipo tienen que ir de a una: dos simultáneas obtendrían el mismo número, y ARCA rechazaría la segunda.

## Resultado de una emisión

| Resultado | Qué devuelve el SDK | ¿Se emitió? |
| --- | --- | --- |
| Autorizada | La `Factura`, con su CAE | Sí |
| Rechazada | `*common.RechazoError`, `*WSFEError` o `*common.AuthError` | No, salvo que `RequiereRecuperacion(err)` sea `true` |
| Incierta | `*ResultadoIncierto` | Hay que averiguarlo con `Recuperar` |

Los demás errores son anteriores al envío: `*common.ValidationError` (datos inválidos) o un `*common.SoapError` con `Uncertain` en `false` (no hubo conexión).

```go
f, err := client.Facturar(ctx, cbte)

if rechazo, ok := errors.AsType[*common.RechazoError](err); ok {
	log.Println("rechazada:", rechazo.Observaciones)
}
if incierto, ok := errors.AsType[*facturacion.ResultadoIncierto](err); ok {
	r, err := client.Recuperar(ctx, incierto.Intento)
	// r.Estado: Autorizado, NoEmitido o Conflicto
}
```

`Recuperar` solo consulta, y devuelve uno de estos estados:

- `Autorizado`: ARCA la autorizó. `Factura` tiene el CAE.
- `NoEmitido`: no existe. Se puede reintentar **con el mismo número**.
- `Conflicto`: ese número existe con otros datos, porque lo usó otra emisión.

Después de un timeout conviene esperar unos segundos antes de llamarla: ARCA puede seguir procesando el pedido.

Para no perder el rastro si el proceso se corta, guardá el intento antes de enviar:

```go
armado, err := client.Armar(cbte) // con CbteNro; no usa la red
guardar(armado.Intento)           // se puede convertir a JSON
f, err := client.Facturar(ctx, cbte)
```

El ejemplo completo está en [examples/facturacion/emision-segura](../examples/facturacion/emision-segura/main.go).

Cancelar el `context` de una emisión ya enviada también deja el resultado incierto.

## CAEA

El CAEA es solo para contingencias, y cada comprobante se informa con la fecha y la hora en que se generó (RG 5782).

| Método | Para qué |
| --- | --- |
| `SolicitarCAEA` / `ConsultarCAEA` | Pedir o consultar el CAEA de una quincena |
| `FacturarCAEA` | Informar un comprobante, con los mismos datos que `Facturar` |
| `RegistrarCAEA` | Informar uno o más comprobantes ya armados |
| `InformarSinMovimientoCAEA` / `ConsultarSinMovimientoCAEA` | Puntos de venta sin movimientos |

## Consultas

| Método | Qué devuelve |
| --- | --- |
| `UltimoComprobante` | El número del último autorizado, o 0 |
| `ConsultarComprobante` | Los datos de un comprobante |
| `PuntosVenta` | Los puntos de venta del emisor |
| `Cotizacion` | La cotización oficial de una moneda |
| `TiposComprobante`, `TiposConcepto`, `TiposDocumento`, `TiposIva`, `TiposTributo`, `TiposOpcional`, `Monedas`, `CondicionesIva`, `Actividades`, `Paises` | Las tablas de ARCA. Se guardan en memoria 24 horas (`Config.ParamCacheTTL`) |
| `CantMaxRegistros` | Cuántos comprobantes admite un pedido |
| `Status` | Si el servicio funciona. No usa el certificado |

Las consultas se reintentan ante errores transitorios (`Config.Retries`).

## Comprobante impreso

El SDK autoriza el comprobante; el ticket o el PDF los arma tu sistema. Además de los datos de la RG 1415, lleva el CAE, su vencimiento, el QR (`URLQR`) y la condición frente al IVA del receptor.

En los comprobantes a consumidor final, exentos o monotributistas van también el "IVA Contenido" y los "Otros Impuestos Nacionales Indirectos" (RG 5614/2024). Están en `Factura.Importes.TransparenciaFiscal`. Los tributos que cuentan como "Otros" se cambian con `Config.TributosTransparenciaFiscal`.

## Entornos

| Entorno | WSFEv1 | WSAA |
| --- | --- | --- |
| Homologación | `wswhomo.afip.gov.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `servicios1.afip.gov.ar` | `wsaa.afip.gov.ar` |
