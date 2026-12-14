# fecred

Factura de Crédito Electrónica MiPyME (FCE) de ARCA (ex AFIP) en Go, con el servicio WSFECRED: consultar si una CUIT está obligada a recibirlas, y aceptar, rechazar o informar la cancelación de las recibidas.

- Todas las operaciones vigentes del servicio: cuentas corrientes, comprobantes, aceptación, rechazo, cancelación, opción de transferencia y Agentes de Depósito Colectivo.
- Valida las reglas del [manual de WSFECRED](https://servicioscf.afip.gob.ar/facturadecreditoelectronica/documentos/Manual_Desarrollador_WSFECRED_v2.0.3.pdf) antes de enviar, e informa todos los problemas juntos.
- Las operaciones que modifican algo nunca se reintentan solas. Si no se sabe cómo terminó una, el SDK lo dice.

Las FCE se emiten con [facturacion](../facturacion/README.md).

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y un certificado digital de ARCA asociado al servicio `wsfecred`:

- Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
- Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.

## Uso

```go
client, err := fecred.New(fecred.Config{Config: arca.Config{
	CUIT:          "20123456786",
	Cert:          certPEM,
	Key:           keyPEM,
	Production:    false, // homologación
	TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
}})
if err != nil {
	return err
}

// ¿Esta CUIT está obligada a recibir FCE, y desde qué monto?
r, err := client.ConsultarMontoObligadoRecepcion(ctx, "30-71234567-1", fecha)
if err != nil {
	return err
}
if r.Obligado != nil && *r.Obligado {
	fmt.Println("obligada")
}
```

`Obligado` es `nil` si ARCA no lo informa; el motivo suele estar en `Observaciones`.

Con `TicketStorage`, el ticket de acceso se conserva entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

El ejemplo completo está en [examples/fecred/aceptar](../examples/fecred/aceptar/main.go).

### Cuentas corrientes

ARCA registra cada FCE en una cuenta corriente, con su estado, su saldo, sus notas de débito y crédito, sus cancelaciones y sus retenciones. Las operaciones se hacen sobre ella, y se identifica por su código o por la factura:

```go
porCodigo := fecred.IDCtaCte{CodCtaCte: "1234567890"}
porFactura := fecred.IDCtaCte{IDFactura: &fecred.IDComprobante{
	CUITEmisor: "30-71234567-1", CodTipoCmp: 201, PtoVta: 3, NroCmp: 125,
}}
```

`ConsultarCtasCtes` y `ConsultarComprobantes` devuelven de a una página. Si `HayMas` es `true`, la siguiente se pide con `NroPagina`:

```go
filtro := fecred.FiltroCtasCtes{Rol: fecred.RolReceptor, EstadoCtaCte: fecred.CtaCteModificable}
for filtro.NroPagina = 1; ; filtro.NroPagina++ {
	pagina, err := client.ConsultarCtasCtes(ctx, filtro)
	if err != nil {
		return err
	}
	procesar(pagina.CtasCtes)
	if !pagina.HayMas {
		break
	}
}
```

### Aceptar

```go
r, err := client.ConsultarCtaCte(ctx, porCodigo)
if err != nil {
	return err
}
cta := r.CtaCte // nil si ARCA no la devuelve: ver Observaciones

op, err := client.AceptarFECred(ctx, fecred.Aceptacion{
	IDCtaCte:            porCodigo,
	SaldoAceptado:       &cta.Saldo,
	CodMoneda:           cta.CodMoneda,
	CotizacionMonedaUlt: cta.CotizacionMonedaUlt,
})
```

Si el comprador no la acepta ni la rechaza antes de que venza el plazo legal, la FCE queda aceptada en forma tácita. `TipoAcep` dice cómo se aceptó cada una.

Los demás datos son opcionales. El SDK controla las reglas que los relacionan; el mensaje del error lleva el código de la validación:

| Datos | Regla |
| --- | --- |
| `ImporteCancelado`, `FormasCancelacion` y `TipoCancelacion` | Van juntos (12008) |
| `Retenciones` e `ImporteTotalRetPesos` | Van juntos (12007) |
| `CBUComprador` e `InformaCBU` en `true` | Van juntos (12013). No van si la cancelación es total (12012) o el saldo aceptado es 0 (2016) |
| `CotizacionMonedaUlt` | En pesos es 1 (2007, 12000) |
| Códigos de retenciones, ajustes y formas de cancelación | No se repiten (2003, 2013, 4002) |

Los importes son `float64` y se redondean a 2 decimales, mitad al par, como pide el manual.

### Rechazar

```go
motivos, err := client.ConsultarTiposMotivosRechazo(ctx) // los códigos
// ...
op, err := client.RechazarFECred(ctx, porFactura, []fecred.MotivoRechazo{{
	CodMotivo:     motivos[0].Codigo,
	DescMotivo:    motivos[0].Descripcion,
	Justificacion: "La mercadería no fue entregada",
}})
```

Los motivos no se pueden repetir (3001). Una nota de débito o de crédito se rechaza con `RechazarNotaDC`.

## Resultado de una operación

| Resultado | Qué devuelve el SDK | ¿Se registró? |
| --- | --- | --- |
| Aprobada | La operación, con `Resultado` `A`, u `O` si tiene observaciones | Sí |
| Rechazada | `*common.RechazoError`, con los motivos en `Errors` y `Observaciones` | No |
| No procesada | `*common.ServiceError` o `*common.AuthError` | No. Si `Reintentable(err)` es `true` (error 1103), se puede repetir más tarde |
| Incierta | Un error con el que `EsIncierto(err)` es `true` | Hay que averiguarlo |

Una operación queda incierta si se corta la conexión, vence el tiempo o la respuesta no se puede leer. También si ARCA responde con errores y, a la vez, con un resultado que no es un rechazo. Antes de repetirla, consultá el estado:

```go
op, err := client.AceptarFECred(ctx, aceptacion)
if fecred.EsIncierto(err) {
	h, err := client.ConsultarHistorialEstadosCtaCte(ctx, aceptacion.IDCtaCte)
	// si ya figura como Aceptada, no hay que repetirla
}
```

Cancelar el `context` de una operación ya enviada también deja el resultado incierto.

## Métodos

### Consultas

| Método | Qué devuelve |
| --- | --- |
| `ConsultarMontoObligadoRecepcion` | Si una CUIT está obligada a recibir FCE, y desde qué monto |
| `ConsultarCtasCtes` | Una página de cuentas corrientes |
| `ConsultarCtaCte` | El detalle de una cuenta corriente |
| `ConsultarComprobantes` | Una página de facturas y notas |
| `ConsultarHistorialEstadosCtaCte`, `ConsultarHistorialEstadosComprobante` | Los estados por los que pasó |
| `ObtenerRemitos` | Los remitos de un comprobante |
| `ConsultarCuentasEnAgtDptoCltv` | Las cuentas propias en Agentes de Depósito Colectivo |
| `ConsultarFacturasAgtDptoCltv` | Las facturas informadas a esos agentes |
| `ConsultarTiposRetenciones`, `ConsultarTiposFormasCancelacion`, `ConsultarTiposMotivosRechazo`, `ConsultarTiposAjustesOperacion` | Las tablas de códigos |
| `Status` | Si el servicio funciona. No usa el certificado |

Se reintentan ante errores transitorios (`Config.Retries`).

### Operaciones

| Método | Para qué |
| --- | --- |
| `AceptarFECred` | Aceptar una FCE |
| `RechazarFECred` | Rechazar una FCE |
| `InformarCancelacionTotalFECred` | Informar que se canceló el total de una FCE aceptada |
| `RechazarNotaDC` | Rechazar una nota de débito o de crédito |
| `ModificarOpcionTransferencia` | Cambiar la opción de transferencia: Sistema de Circulación Abierta (`TransferenciaSCA`) o Agente de Depósito Colectivo (`TransferenciaADC`) |
| `InformarFacturaAgtDptoCltv` | Informar una FCE a un Agente de Depósito Colectivo |

Nunca se reintentan.

## Respuestas

- Los estados, la opción de transferencia y el tipo de aceptación tienen constantes con los valores conocidos, pero se devuelven como los envía ARCA. Si agrega uno, la consulta no falla: un `switch` necesita un caso `default`.
- Las fechas son textos, como las envía ARCA (`2026-11-01`, `2026-11-01T10:00:00-03:00`).
- `Evento` es un aviso general de ARCA. No afecta el resultado.

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | Los datos son inválidos. No se envió nada. `Details` tiene todos los problemas |
| `*common.RechazoError` | ARCA rechazó la operación. También es un `*common.ServiceError` |
| `*common.ServiceError` | ARCA respondió con errores. `Errors` trae los errores y después las observaciones |
| `*common.AuthError` | No se pudo obtener el ticket de acceso, o ARCA rechazó las credenciales |
| `*common.SoapError` | Error de red o del servidor |
| `*common.ResponseError` | La respuesta no trae un dato obligatorio |

## Entornos

| Entorno | WSFECRED | WSAA |
| --- | --- | --- |
| Homologación | `fwshomo.afip.gob.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `serviciosjava.afip.gob.ar` | `wsaa.afip.gov.ar` |
