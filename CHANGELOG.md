# Cambios

El módulo sigue [SemVer](https://semver.org/lang/es/). Mientras esté en v0, una versión menor puede cambiar la API.

## Sin publicar

- **facturacion:** `FacturarCAEA` y `RegistrarCAEA` ya no rechazan un comprobante a consumidor final sin identificar por alcanzar `MontoIdentificacionConsumidorFinal`. El comprobante ya se emitió y hay que poder informarlo. `mtxca` ya funcionaba así.
- **empleados:** una `Retribucion` con más de 2 decimales es siempre un error. Antes, desde $5.000 se redondeaba al centavo sin avisar.

Los dos cambios son diferencias con el SDK para TypeScript.

## 0.1.0

Primera versión. Tiene las mismas operaciones que [arca-sdks](https://github.com/ramiidv/arca-sdks), el SDK para TypeScript.

### Paquetes

| Paquete | Servicio | Equivale en TypeScript a |
| --- | --- | --- |
| `facturacion` | WSFEv1, con CAE y CAEA, y WSFEX | `@ramiidv/arca-facturacion` 7.2.0 |
| `mtxca` | WSMTXCA | `@ramiidv/arca-mtxca` 0.9.0 |
| `padron` | Constancia de inscripción, A4, A10, A13 y A100 | `@ramiidv/arca-padron` 0.9.4 |
| `cdc` | WSCDC | `@ramiidv/arca-cdc` 0.8.6 |
| `fecred` | WSFECRED | `@ramiidv/arca-fecred` 0.8.4 |
| `sire` | SIRE, formulario C2005 | `@ramiidv/arca-sire` 0.8.0 |
| `agro` | WSCPE y WSLPG | `@ramiidv/arca-agro` 0.9.1 |
| `empleados` | Archivo de Simplificación Registral | `@ramiidv/arca-empleados` 0.6.3 |
| `arca`, `wsaa`, `common` y `arcatest` | Configuración, autenticación, tipos compartidos y utilidades para tests | `@ramiidv/arca-common` 0.11.0 |

### Diferencias con el SDK para TypeScript

Lo que se envía a ARCA, lo que se valida y cómo se interpreta la respuesta es igual, salvo lo que se indica abajo. Cambia la forma de la API.

#### En todos los paquetes

- Es un solo módulo, con una sola versión para todos los paquetes.
- Las llamadas reciben un `context.Context` en lugar de `signal`.
- `Config.Hooks` reemplaza a `onEvent`, `on` y `off`.
- Las duraciones son `time.Duration`, y las fechas sin hora, `common.Fecha`.
- Los errores son tipos para `errors.AsType` y centinelas para `errors.Is`. Los códigos son los mismos: `ARCA_AUTH_ERROR`, `ARCA_RECHAZO`, etc.
- Los nombres no llevan `get`: `getPuntosVenta` es `PuntosVenta`.
- Las URL propias son un campo por servicio, como `WSFEEndpoint`, en lugar de `endpoints`.
- Al leer una respuesta, un entero que no entra en su tipo, o una fecha inválida en un campo de tipo fecha, es un `*common.ResponseError`.
- Una clave encriptada con RC2 no se admite.

No está la opción `legacyTls`, ni su evento `request:legacy-tls`. El TLS de Go no admite el intercambio de claves DHE, que es lo que esa opción habilita. Para un servidor que lo necesite, se puede usar un transporte propio en `HTTPClient`.

Estas piezas son públicas en `@ramiidv/arca-common` e internas acá:

- el cliente SOAP: `soapCall`, `arcaSoapCall`, `SoapServiceClient` y los clientes de bajo nivel de cada servicio;
- el XML: `parseXml`, `buildXml`, `ensureArray` y `getNestedValue`;
- los schemas de `/schema`;
- el control contra el XSD de `/testing`: `checkSchemaAgainstXsd` y `loadXsdTypes`.

#### facturacion

| TypeScript | Go |
| --- | --- |
| `armarComprobante`, `recuperarComprobante` | `Armar`, `Recuperar` |
| `crearFactura` | `SolicitarCAE` |
| `registrarFacturaCAEA` | `FacturarCAEA` |
| `crearFacturaExportacion` | `AutorizarExpo` |
| `checkPermisoExpo` | `VerificarPermisoExpo` |

En exportación:

- `Permiso_existente` se envía siempre, vacío si no corresponde.
- Con la unidad 97, un total de 0 se rechaza como faltante.
- En `AutorizarExpo`, un ID, un número o un tipo en 0 es un error.
- Cada renglón admite hasta 13 enteros en sus importes.
- `FacturaExpo` trae el `Total`.

#### mtxca

- Un mismo tipo, `Comprobante`, sirve para enviar y para consultar. `ComprobanteAutorizado` trae el CAE o el CAEA.
- `ResultadoIncierto`, `Recuperar` y `RequiereRecuperacion` funcionan como en `facturacion`.
- `AutorizarSinReglas` reemplaza a `validarImportes: false`.
- Una `Cantidad` en 0 equivale a no informarla.

#### padron

- Una respuesta inválida es un `*common.ResponseError`: no hay un `ArcaPadronError`.
- El motivo de un `*ServiceError` se controla con `errors.Is`, por ejemplo con `ErrInexistente`.
- `CondicionIVA` devuelve `ErrSinCondicionIVA` en lugar de `null`.
- `PersonaA13` también devuelve claves inactivas, como `getPersonaA13V2`. `PersonaActivaA13` equivale a `getPersonaA13`.
- Las listas son `Lista[T]`, con los datos de ARCA en `Metadata`.

#### cdc

- `Constatado()` dice si el resultado es "A". `cmpResp` es `Comprobante`.
- Las tablas son `Lista[T]`, con los avisos de ARCA en `Eventos`.
- `DocTipoReceptor` es un puntero, porque 0 es un tipo de documento válido.

#### fecred

- `EsIncierto(err)` y `Reintentable(err)` reemplazan a las propiedades del error.
- Si la respuesta a una operación trae errores y también un resultado que no es `R`, el error es un `*common.ResponseError` y `EsIncierto(err)` es `true`. En TypeScript es un `ArcaServiceError`.
- `SaldoAceptado` es un puntero: es obligatorio aunque sea 0.
- `RechazarFECred`, `InformarCancelacionTotalFECred`, `RechazarNotaDC`, `ModificarOpcionTransferencia` e `InformarFacturaAgtDptoCltv` reciben los datos como argumentos, no en un objeto.

#### sire

- `Consultar` devuelve `ErrNoConsta` en lugar de `null`.
- `EsIncierto(err)` dice si hay que averiguar cómo terminó una operación. Un rechazo es un `*common.RechazoError`.
- El código de trazabilidad va en el certificado.
- `LlevaCAE`, `LlevaCOE` y `LlevaCertificadoOriginal` reemplazan a las listas de tipos.

#### agro

- Las operaciones están en `client.CPE` y `client.LPG`, y las siglas van en mayúscula: `LiquidacionXCOEConsultar`.
- `AnularCUIT` quita un interviniente, en lugar de `null`. `PreservarIntervinientes` es un campo de la edición.
- `EsIncierto(err)` dice si hay que averiguar cómo terminó una operación, y `FaultDe(err)` reemplaza a `cpeFaultException`.
- `ServiceError.ID` es el CTG o el COE del comprobante.
- `Validar()` es un método de los datos, en lugar de las funciones `validate…`.
- En la liquidación de granos, la constancia en PDF se pide con un argumento, `conPDF`.
- Las listas sin resultados son `nil`.

#### empleados

- Los códigos son `string`, `Retribucion` es `*float64` y las fechas son `common.Fecha`.
- `Config.Formato` reúne las opciones del archivo.
- `Altas`, `Bajas`, `Modificaciones` y `Novedades` informan los errores de todos los registros, con el índice en el nombre del campo.
- `Generar` devuelve los bytes del archivo.
