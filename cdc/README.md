# cdc

Constatación de comprobantes de ARCA (ex AFIP) en Go, con el servicio WSCDC: consulta si ARCA autorizó una factura, propia o de un proveedor, con los datos que figuran en ella.

- Constata comprobantes con CAE, CAEA o CAI.
- Valida las reglas del [manual de WSCDC](https://www.afip.gob.ar/ws/WSCDCV1/WSCDC-manual-desarrollador-v4.pdf) antes de consultar, e informa todos los problemas juntos.

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y un certificado digital de ARCA asociado al servicio `wscdc`. No hace falta un punto de venta.

- Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
- Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.

## Uso

```go
client, err := cdc.New(cdc.Config{Config: arca.Config{
	CUIT:          "20123456786", // quien consulta
	Cert:          certPEM,
	Key:           keyPEM,
	Production:    false, // homologación
	TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
}})
if err != nil {
	return err
}

r, err := client.Constatar(ctx, cdc.Comprobante{
	CbteModo:        cdc.ModoCAE,
	CUITEmisor:      "30-71234567-1",
	PtoVta:          1,
	CbteTipo:        1, // factura A
	CbteNro:         150,
	CbteFch:         fecha,
	ImpTotal:        12100,
	CodAutorizacion: "73429843294823",
	DocTipoReceptor: new(common.DocTipoCUIT),
	DocNroReceptor:  "20123456786",
})
if err != nil {
	return err // no se pudo consultar
}
if !r.Constatado() {
	fmt.Println(r.Observaciones)
}
```

Con `TicketStorage`, el ticket de acceso se conserva entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

El ejemplo completo está en [examples/cdc/constatar](../examples/cdc/constatar/main.go).

### Receptor

`DocTipoReceptor` y `DocNroReceptor` van siempre juntos.

| Comprobante | Receptor |
| --- | --- |
| A, A con leyenda "operación sujeta a retención" y FCE MiPyME | Obligatorio, con CUIT |
| B, C, recibos y demás | Obligatorio si el importe supera el monto que fija ARCA |
| T (195, 196 y 197) | Opcional. Si va, con CUIT, CI extranjera, pasaporte o DNI |

### Importe

ARCA compara el importe con un margen: acepta una diferencia de hasta 1 peso o del 0,01%. Si el comprobante no tiene importe total, va 0.

## Resultado

| Respuesta | Qué significa |
| --- | --- |
| `Constatado()` es `true` | ARCA autorizó el comprobante con esos datos. Puede traer avisos en `Observaciones`: por ejemplo, 200 si el emisor todavía no informó un comprobante con CAEA |
| `Constatado()` es `false` | ARCA no lo constató. El motivo está en `Observaciones`: el código no existe (100), la CUIT del emisor no coincide (102), el importe no coincide (110), etc. |
| Un error | No se pudo consultar. No dice nada sobre el comprobante |

`Comprobante` son los datos que devuelve ARCA. Puede ser `nil` si no se constató.

## Métodos

| Método | Qué devuelve |
| --- | --- |
| `Constatar` | Si ARCA autorizó un comprobante |
| `Modalidades` | Las modalidades de autorización: CAE, CAI y CAEA |
| `TiposComprobante` | Los tipos de comprobante que se pueden constatar |
| `TiposDocumento` | Los tipos de documento |
| `TiposOpcional` | Los datos que admite `Opcionales`. Puede estar vacía |
| `Status` | Si el servicio funciona. No usa el certificado |

Las tablas devuelven una `Lista`: los datos están en `Items`, y los avisos de ARCA, en `Eventos`.

Todas las operaciones son consultas, y se reintentan ante errores transitorios (`Config.Retries`).

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | Los datos son inválidos. No se consultó a ARCA. `Details` tiene todos los problemas |
| `*common.ServiceError` | ARCA no pudo hacer la consulta: datos con mal formato, ticket inválido (600 a 602) o un problema del servicio (500 a 503) |
| `*common.AuthError` | No se pudo obtener el ticket de acceso |
| `*common.SoapError` | Error de red o del servidor |
| `*common.ResponseError` | La respuesta no trae un dato obligatorio |

## Entornos

| Entorno | WSCDC | WSAA |
| --- | --- | --- |
| Homologación | `wswhomo.afip.gov.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `servicios1.afip.gov.ar` | `wsaa.afip.gov.ar` |
