# mtxca

Factura electrónica con detalle de ítems de ARCA (ex AFIP) en Go, con el servicio WSMTXCA: cada renglón lleva su código de barras, cantidad, precio e IVA.

- Facturas y notas de crédito y de débito A, B, M y FCE MiPyME, con CAE y con CAEA.
- Valida las reglas del [manual de WSMTXCA](https://www.afip.gob.ar/fe/ayuda/documentos/wsmtxca-RG-2904.pdf) antes de enviar, e informa todos los problemas juntos, con el código de cada validación.
- Las emisiones nunca se reintentan solas. Si no se sabe cómo terminó una, el error trae lo necesario para averiguarlo.

Si no necesitás informar los ítems, usá [facturacion](../facturacion/README.md).

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y:

- Un certificado digital de ARCA asociado al servicio `wsmtxca`.
  - Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
  - Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.
- Estar empadronado en "Codificación de Productos – Factura con Detalle".
- Un punto de venta "Codificación de Productos - Web Services". Para CAEA, uno "CAEA - Codificación de Productos".

## Uso

```go
client, err := mtxca.New(mtxca.Config{Config: arca.Config{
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
a, err := client.Autorizar(ctx, mtxca.Comprobante{
	CodigoTipoComprobante: mtxca.FacturaB,
	NumeroPuntoVenta:      4000,
	CondicionIVAReceptor:  common.CondicionIvaConsumidorFinal,
	ImporteGravado:        100,
	ImporteSubtotal:       100,
	ImporteTotal:          121,
	CodigoMoneda:          mtxca.MonedaPesos,
	CotizacionMoneda:      1,
	CodigoConcepto:        mtxca.ConceptoProductos,
	Items: []mtxca.Item{{
		UnidadesMtx:        1,
		CodigoMtx:          "7790001000012",
		Descripcion:        "Producto",
		Cantidad:           1,
		CodigoUnidadMedida: 7, // unidades
		PrecioUnitario:     new(121.0),
		CodigoCondicionIVA: mtxca.IVA21,
		ImporteItem:        121,
	}},
	SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
})
if err != nil {
	return err
}
fmt.Println(a.NumeroComprobante, a.CodigoAutorizacion, a.FechaVencimiento)

url, err := client.URLQR(a, nil) // el QR del comprobante impreso
```

Con `TicketStorage`, el ticket de acceso se conserva entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

En los campos opcionales, el valor cero significa "no informado". `PrecioUnitario` e `ImporteIVA` son punteros porque 0 es un valor válido.

### Importes

Los importes los calculás vos, y el SDK controla que cierren:

| Campo | Comprobantes A y M | Comprobantes B |
| --- | --- | --- |
| `PrecioUnitario` | Sin IVA | Con IVA |
| `ImporteIVA` del ítem | Obligatorio, aunque sea 0 | No va |
| `ImporteItem` | (precio × cantidad − bonificación) × (1 + alícuota) | precio × cantidad − bonificación |

- `ImporteGravado`, `ImporteNoGravado` e `ImporteExento` son la suma, sin IVA, de los ítems de cada condición. `ImporteSubtotal` es la suma de los tres.
- `SubtotalesIVA` lleva el IVA de cada alícuota mayor a 0.
- `ImporteTotal` es el subtotal, más `ImporteOtrosTributos`, más los subtotales de IVA.

ARCA admite una diferencia del 0,01%, o de 0,01 por ítem. Al enviar, los valores se redondean mitad al par (8,565 pasa a 8,56): a 2 decimales los importes, y a 6 las cantidades, los precios, las bonificaciones y la cotización. Para calcular igual, usá `common.RoundHalfEven`.

Las señas (`UnidadSena`) y las bonificaciones (`UnidadBonificacion`) van sin cantidad ni precio. Una bonificación lleva el importe negativo, y necesita otro ítem con la misma condición de IVA.

### Validación

`Autorizar` valida el comprobante antes de enviarlo. `Validar` hace lo mismo sin enviarlo ni usar la red.

Si ARCA acepta un caso que el SDK rechaza, usá `AutorizarSinReglas`: controla solo el formato de los campos y los CUIT.

### Receptor

`CondicionIVAReceptor` es obligatoria (RG 5616). Los valores que admite cada tipo los devuelve `CondicionesIVAReceptor`.

Los comprobantes A, M y FCE llevan la CUIT del receptor. En los B, un consumidor final tiene que estar identificado desde los $10.000.000 (RG 5700/2025). El SDK lo controla antes de enviar; el monto se cambia con `Config.MontoIdentificacionConsumidorFinal`.

### Notas de crédito y de débito

Llevan los comprobantes que ajustan en `ComprobantesAsociados`, o un período en `PeriodoComprobantesAsociados`:

```go
cbte.CodigoTipoComprobante = mtxca.NotaCreditoB
cbte.ComprobantesAsociados = []mtxca.ComprobanteAsociado{
	{CodigoTipoComprobante: mtxca.FacturaB, NumeroPuntoVenta: 4000, NumeroComprobante: 150},
}
```

Los ajustes de IVA se emiten con `AutorizarAjusteIVA`, que no controla los importes.

### Numeración

Si el comprobante no lleva `NumeroComprobante` se usa el siguiente al último autorizado. Las emisiones de un mismo punto de venta y tipo tienen que ir de a una: dos simultáneas obtendrían el mismo número, y ARCA rechazaría la segunda.

## Resultado de una emisión

| Resultado | Qué devuelve el SDK | ¿Se emitió? |
| --- | --- | --- |
| Aprobada | El `ComprobanteAutorizado`. Con `Resultado` "O" trae avisos en `Observaciones` | Sí |
| Rechazada | `*common.RechazoError`, `*common.ServiceError` o `*common.AuthError` | No, salvo que `RequiereRecuperacion(err)` sea `true` |
| Incierta | `*ResultadoIncierto` | Hay que averiguarlo con `Recuperar` |

Los demás errores son anteriores al envío: `*common.ValidationError` (datos inválidos) o un `*common.SoapError` con `Uncertain` en `false` (no hubo conexión).

```go
a, err := client.Autorizar(ctx, cbte)

if rechazo, ok := errors.AsType[*common.RechazoError](err); ok {
	log.Println("rechazada:", rechazo.Errors, rechazo.Observaciones)
}
if incierto, ok := errors.AsType[*mtxca.ResultadoIncierto](err); ok {
	r, err := client.Recuperar(ctx, incierto.Intento)
	// r.Estado: Autorizado, NoEmitido o Conflicto
}
```

`Recuperar` solo consulta, y devuelve uno de estos estados:

- `Autorizado`: ARCA lo autorizó. `Comprobante` tiene el CAE.
- `NoEmitido`: no existe. Se puede reintentar **con el mismo número**.
- `Conflicto`: ese número existe con otros datos, porque lo usó otra emisión.

`Recuperar` reconoce la emisión por el número, el importe total, el receptor y la fecha. Si dos ventas iguales obtuvieron el mismo número por emitirse a la vez, no las puede distinguir, y las dos parecen autorizadas con el mismo CAE. Emitir [de a una](#numeración) lo evita.

Después de un timeout conviene esperar unos segundos antes de llamarla: ARCA puede seguir procesando el pedido.

Para no perder el rastro si el proceso se corta, guardá el intento antes de enviar:

```go
guardar(cbte.Intento()) // con NumeroComprobante; se puede convertir a JSON
a, err := client.Autorizar(ctx, cbte)
```

El ejemplo completo está en [examples/mtxca/factura-con-items](../examples/mtxca/factura-con-items/main.go).

Cancelar el `context` de una emisión ya enviada también deja el resultado incierto.

## CAEA

El CAEA es solo para contingencias, y cada comprobante se informa con la fecha y la hora en que se generó (RG 5782):

```go
cbte.CodigoAutorizacion = caea.CAEA
cbte.FechaHoraGen = generado
a, err := client.InformarComprobanteCAEA(ctx, cbte)
```

| Método | Para qué |
| --- | --- |
| `SolicitarCAEA` | Pedir el CAEA de una quincena |
| `ConsultarCAEA`, `ConsultarCAEAEntreFechas` | Consultar los CAEA otorgados |
| `InformarComprobanteCAEA` | Informar un comprobante |
| `InformarAjusteIVACAEA` | Informar un ajuste de IVA |
| `ValidarCAEA` | Validar un comprobante sin enviarlo |
| `InformarCAEANoUtilizado`, `InformarCAEANoUtilizadoPtoVta` | Informar que un CAEA no se usó, en general o en un punto de venta |
| `PuntosVentaCAEANoInformados` | Los puntos de venta que faltan informar |

Si el resultado de `SolicitarCAEA` o de `InformarCAEANoUtilizado` es incierto, el error es un `*common.SoapError` o un `*common.ResponseError` con `Uncertain` en `true`. Verificalo con `ConsultarCAEAEntreFechas` o con `PuntosVentaCAEANoInformados`.

## Consultas

| Método | Qué devuelve |
| --- | --- |
| `UltimoComprobante` | El número del último autorizado, o 0 |
| `ConsultarComprobante` | Los datos de un comprobante |
| `PuntosVenta`, `PuntosVentaCAE`, `PuntosVentaCAEA` | Los puntos de venta del emisor |
| `Actividades` | Las actividades del emisor |
| `Cotizacion` | La cotización oficial de una moneda. `Valor` es 0 si ARCA no tiene la de esa fecha |
| `TiposComprobante`, `TiposDocumento`, `AlicuotasIVA`, `CondicionesIVA`, `CondicionesIVAReceptor`, `UnidadesMedida`, `TiposTributo`, `TiposDatosAdicionales`, `Monedas` | Las tablas de ARCA. No se guardan en memoria |
| `Status` | Si el servicio funciona. No usa el certificado |

Las consultas se reintentan ante errores transitorios (`Config.Retries`).

ARCA puede agregar un aviso general, como un mantenimiento programado, a cualquier respuesta. Para recibirlos todos, usá `Config.OnEvento`.

## Comprobante impreso

El SDK autoriza el comprobante; el ticket o el PDF los arma tu sistema. Además de los datos de la RG 1415, lleva el CAE, su vencimiento, el QR (`URLQR`) y la condición frente al IVA del receptor.

En los comprobantes a consumidor final, exentos o monotributistas van también el "IVA Contenido" y los "Otros Impuestos Nacionales Indirectos" (RG 5614/2024). Los calcula `Comprobante.TransparenciaFiscal`.

## Entornos

| Entorno | WSMTXCA | WSAA |
| --- | --- | --- |
| Homologación | `fwshomo.afip.gov.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `serviciosjava.afip.gob.ar` | `wsaa.afip.gov.ar` |
