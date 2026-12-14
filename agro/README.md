# agro

Servicios agropecuarios de ARCA (ex AFIP) en Go:

- **WSCPE** (RG 5017/2021): Carta de Porte Electrónica, de granos y de derivados granarios.
- **WSLPG**: liquidación primaria y secundaria de granos, y certificación.

En los dos:

- Valida los límites del servicio y las reglas del manual antes de enviar, e informa todos los problemas juntos.
- Nunca reintenta una operación que crea o modifica un comprobante, y avisa cuando no se sabe cómo terminó.

El número de CTG lo asigna WSCPE al autorizar la carta de porte. El servicio WSCTG ya no existe.

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior y un certificado digital de ARCA asociado a los servicios que uses: `wscpe` y `wslpg`.

- Homologación: [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx).
- Producción: [Administración de Certificados Digitales](https://www.afip.gob.ar/ws/documentacion/certificados.asp), con clave fiscal.

## Uso

```go
client, err := agro.New(agro.Config{Config: arca.Config{
	CUIT:          "20123456786",
	Cert:          certPEM,
	Key:           keyPEM,
	Production:    false, // homologación
	TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
}})
if err != nil {
	return err
}

nroOrden, err := client.CPE.SiguienteNroOrden(ctx, 1, agro.TipoCPEAutomotor)
if err != nil {
	return err
}
cpe, err := client.CPE.AutorizarCPEAutomotor(ctx, agro.AutorizarCPEAutomotorParams{
	Cabecera:           agro.CabeceraAutomotorCPE{TipoCP: agro.TipoCPEAutomotor, CUITSolicitante: "20123456786", Sucursal: 1, NroOrden: nroOrden},
	Origen:             agro.OrigenCPEAutomotor{Productor: &agro.OrigenProductorCPE{CodProvincia: 1, CodLocalidad: 10270}},
	EsSolicitanteCampo: true,
	DatosCarga:         agro.DatosCargaAutomotorCPE{CodGrano: 23, Cosecha: 2526, PesoBruto: 42000, PesoTara: 12000},
	Destino:            agro.DestinoCPE{CUIT: "30500011129", CodProvincia: 12, CodLocalidad: 5244, Planta: 1938},
	Destinatario:       agro.DestinatarioCPE{CUIT: "30500011129"},
	Transporte: agro.TransporteAutomotorCPE{
		CUITTransportista: "20999888772",
		Dominio:           []string{"AB123CD"},
		FechaHoraPartida:  partida,
		KmRecorrer:        250,
		CUITChofer:        "27300000008",
		Tarifa:            new(1500.5),
		CUITPagadorFlete:  "30712345671",
	},
})
if err != nil {
	return err // ver "Resultado incierto"
}
fmt.Println(cpe.Cabecera.NroCTG, cpe.Cabecera.Estado.Descripcion())
```

Los códigos del ejemplo son ilustrativos. Los válidos salen de las [tablas](#tablas).

Con `TicketStorage`, el ticket de acceso se conserva entre reinicios. Conviene usarlo en producción: ARCA no entrega otro ticket mientras el anterior siga vigente.

### Número de orden

`SiguienteNroOrden` no reserva el número: dos procesos que lo llamen a la vez obtienen el mismo, y ARCA rechaza la segunda autorización. Si autorizás en paralelo para la misma sucursal y el mismo tipo, hacelo de a una o llevá tu propio contador.

### Constancia en PDF

`PDF` trae la constancia en base64. Si ARCA no la pudo generar, la operación queda hecha igual: `PDF` está vacío y `Advertencias` tiene el error 550. Se puede pedir más tarde con la consulta de la carta de porte.

## Carta de porte

| Constante | Tipo |
| --- | --- |
| `TipoCPEAutomotor` | 74, automotor |
| `TipoCPEFerroviaria` | 75, ferroviaria |
| `TipoCPEAutomotorFleteCorto` | 274, automotor flete corto |
| `TipoCPEAutomotorDG` | 284, automotor de derivados granarios |
| `TipoCPEFerroviariaDG` | 285, ferroviaria de derivados granarios |
| `TipoCPEEmisionDestinoDG` | 286, de derivados granarios emitida en destino |
| `TipoCPEDuctosDG` | 287, ductos y otros medios terrestres |

### Operaciones

`Autorizar…` devuelve el detalle de la carta de porte, siempre con su CTG. Las demás devuelven un `CPEResultado`.

#### Granos

| Circuito | Métodos |
| --- | --- |
| Automotor | `AutorizarCPEAutomotor`, `EditarCPEAutomotor`, `EditarCPEConfirmadaAutomotor`, `ConfirmacionDefinitivaCPEAutomotor`, `NuevoDestinoDestinatarioCPEAutomotor`, `RegresoOrigenCPEAutomotor`, `DesvioCPEAutomotor` |
| Ferroviario | `AutorizarCPEFerroviaria`, `EditarCPEFerroviaria`, `EditarCPEConfirmadaFerroviaria`, `ConfirmacionDefinitivaCPEFerroviaria`, `NuevoDestinoDestinatarioCPEFerroviaria`, `RegresoOrigenCPEFerroviaria`, `DesvioCPEFerroviaria` |
| Los dos | `ConfirmarArriboCPE`, `DescargadoDestinoCPE`, `RechazoCPE`, `AnularCPE`, `InformarContingencia`, `CerrarContingenciaCPE` |

El arribo y la confirmación definitiva los informa el destino, con su CUIT y su certificado.

#### Derivados granarios

| Circuito | Métodos |
| --- | --- |
| Automotor | `AutorizarCPEAutomotorDG`, `EditarCPEDGAutomotor`, `EditarCPEDGConfirmadaAutomotor`, `ConfirmacionDefinitivaCPEAutomotorDG`, `DesvioCPEAutomotorDG`, `NuevoDestinoDestinatarioCPEAutomotorDG`, `RegresoOrigenCPEAutomotorDG` |
| Ferroviario | `AutorizarCPEFerroviariaDG`, `EditarCPEDGFerroviaria`, `EditarCPEDGConfirmadaFerroviaria`, `ConfirmacionDefinitivaCPEFerroviariaDG`, `DesvioCPEFerroviariaDG`, `NuevoDestinoDestinatarioCPEFerroviariaDG`, `RegresoOrigenCPEFerroviariaDG` |
| Pendientes de emisión | `AceptarEmisionDG`, `RechazarEmisionDG` |
| Emitida en destino | `AutorizarCPEEmisionDestinoDG`, `AceptarEmisionDestinoDG`, `RechazarEmisionDestinoDG`, `AnularCPEEmisionDestinoDG`, `InformarContingenciaEmisionDestinoDG`, `CerrarContingenciaCPEEmisionDestinoDG`, `DescargadoDestinoCPEEmisionDestinoDG`, `NuevoDestinoDestinatarioCPEEmisionDestinoDG`, `RegresoOrigenCPEEmisionDestinoDG` |
| Ductos | `EditarCPEDGDuctos`, `EditarCPEConfirmadaDuctos`, `ConfirmacionDefinitivaCPEDuctosDG` |

- Automotor y ferroviario usan también los métodos comunes de granos. Ductos también, salvo `DescargadoDestinoCPE`.
- La emitida en destino usa `ConfirmarArriboCPE` y, para editar, confirmar y desviar, los de automotor de derivados granarios.
- No hay un método para autorizar cartas de porte por ductos: ARCA discontinuó esa operación.

#### Ediciones

En `EditarCPEAutomotor`, `EditarCPEFerroviaria` y las `EditarCPEConfirmada…` de granos, ARCA borra las CUIT opcionales que no se informan. Para mantenerlas, pasalas de nuevo o usá `PreservarIntervinientes`:

```go
_, err := client.CPE.EditarCPEAutomotor(ctx, agro.EditarCPEAutomotorParams{
	NroCTG:            "010100012345",
	CUITDestinatario:  "30500011129",
	CUITChofer:        "27300000008",
	CUITTransportista: "20999888772",
	Destino:           agro.DestinoCPE{CUIT: "30500011129", CodProvincia: 12, CodLocalidad: 5244, Planta: 1938},
	PesoBruto:         41000,
	CodGrano:          23,
	CUITCorredorVentaPrimaria: agro.AnularCUIT, // la quita
	PreservarIntervinientes:   true,            // mantiene las demás
})
```

Son dos llamadas: una consulta y la edición. Si otro sistema edita la carta de porte entre las dos, esos cambios se pisan. Si la consulta falla, la edición no se envía.

### Consultas

| Método | Devuelve |
| --- | --- |
| `ConsultarCPEAutomotor`, `ConsultarCPEFerroviaria` | Una carta de porte, por su número o por su CTG |
| `ConsultarCPEAutomotorDG`, `ConsultarCPEFerroviariaDG`, `ConsultarCPEEmisionDestinoDG`, `ConsultarCPEDuctos` | Una de derivados granarios |
| `ConsultaCPEFerroviariaPorNroOperativo` | Las de un operativo ferroviario |
| `ConsultarCPEPorDestino` | Las que tienen como destino una planta, en un rango de hasta 3 días |
| `ConsultarCPEPPendientesDeResolucion` | Las pendientes de resolución |
| `ConsultarCPEDGPendienteActivacion`, `ConsultarCPEEmitidasDestinoDGPendientesActivacion` | Las de derivados granarios pendientes de activación |
| `ConsultarUltNroOrden`, `SiguienteNroOrden` | El último número de orden de una sucursal y un tipo, y el que sigue |

Las listas vienen vacías si ARCA no encontró nada. Las consultas se reintentan ante errores transitorios (`Config.Retries`).

#### Tablas

| Método | Devuelve |
| --- | --- |
| `ConsultarProvincias`, `ConsultarLocalidadesPorProvincia` | Provincias y localidades |
| `ConsultarTiposGrano`, `ConsultarDerivadosGranarios` | Granos y derivados |
| `ConsultarCategoriasSemillas`, `ConsultarVariedadesSemillas` | Semillas. Con 0, las variedades de todos los granos |
| `ConsultarTiposEmbalaje`, `ConsultarUnidadesMedida` | Embalajes y unidades de medida |
| `ConsultarPlantas`, `ConsultarPlantasDG` | Plantas de una CUIT |
| `ConsultarLocalidadesProductor`, `ConsultarRenspa`, `ConsultarDomiciliosPorCUIT` | Campos, RENSPA y domicilios de una CUIT |

`Status` informa si el servicio funciona. No usa el certificado.

## Liquidación de granos

Las operaciones de WSLPG están en `client.LPG`:

```go
ultimo, err := client.LPG.LiquidacionUltimoNroOrdenConsultar(ctx, 1)
if err != nil {
	return err
}
r, err := client.LPG.LiquidacionAutorizar(ctx, agro.LiquidacionAutorizarParams{
	Liquidacion: agro.LiquidacionLPG{
		PtoEmision: 1, NroOrden: ultimo + 1,
		CUITComprador: "20123456786", NroActComprador: 40, NroIngBrutoComprador: 901234567,
		CUITVendedor: "30712345671", NroIngBrutoVendedor: 900123,
		CodTipoOperacion: "1", EsLiquidacionPropia: agro.No, EsCanje: "N",
		ActuaCorredor: agro.No, LiquidaCorredor: agro.No,
		CodPuerto: 14, CodGrano: 31, CampaniaPPal: 2526,
		FechaPrecioOperacion: fechaPrecio, PrecioRefTn: 250000, AlicIVAOperacion: new(10.5),
		CodGradoEnt: agro.GradoG2, ValGradoEnt: 1, FactorEnt: 100,
		CodLocalidadProcedencia: 3, CodProvProcedencia: 1,
		Certificados: certificados,
	},
	Deducciones: []agro.DeduccionLPG{{CodigoConcepto: "CO", ComisionGastosAdm: new(1.5), AlicuotaIVA: 21}},
	Retenciones: []agro.RetencionLPG{{CodigoConcepto: "RG", BaseCalculo: new(7500000.0), Alicuota: 2}},
})
if err != nil {
	return err // ver "Resultado incierto"
}
fmt.Println(r.Autorizacion.COE, r.Autorizacion.TotalNetoAPagar)
```

| Grupo | Operaciones | Consultas |
| --- | --- | --- |
| Liquidación primaria | `LiquidacionAutorizar`, `LPGAnularContraDocumento`, `AsociarLiquidacionAContrato` | `LiquidacionXCOEConsultar`, `LiquidacionXNroOrdenConsultar`, `LiquidacionUltimoNroOrdenConsultar`, `LiquidacionPorContratoConsultar` |
| Anticipos | `LPGAutorizarAnticipo`, `LPGCancelarAnticipo` | Las de la liquidación primaria |
| Ajustes | `LiquidacionAjustarUnificado`, `LiquidacionAjustarContrato` | `AjusteXCOEConsultar`, `AjusteXNroOrdenConsultar`, `AjustePorContratoConsultar` |
| Liquidación secundaria | `LSGAutorizar`, `LSGAjustarXCOE`, `LSGAjustarXContrato`, `LSGAsociarAContrato`, `LSGAnularContraDocumento` | `LSGConsultarXCOE`, `LSGConsultarXNroOrden`, `LSGConsultarUltimoNroOrden`, `LSGConsultarXContrato` |
| Certificación | `CGAutorizar`, `CGInformarCalidad`, `CGSolicitarAnulacion`, `CGConfirmarAnulacion` | `CGConsultarXCOE`, `CGConsultarXNroOrden`, `CGConsultarUltimoNroOrden`, `CGBuscarCTG`, `CGBuscarCertConSaldoDisponible` |
| Tablas | | `ProvinciasConsultar`, `LocalidadXProvinciaConsultar`, `TipoGranoConsultar`, `PuertoConsultar`, `TipoActividadConsultar`, `TipoActividadRepresentadoConsultar`, `TipoOperacionXActividadConsultar`, `TipoDeduccionConsultar`, `TipoRetencionConsultar`, `TipoCertificadoDepositoConsultar`, `CodigoGradoReferenciaConsultar`, `CodigoGradoEntregadoXTipoGranoConsultar`, `CampaniasConsultar` |

- **Número de orden:** las liquidaciones primarias, los anticipos, los ajustes y los contradocumentos comparten el contador del punto de emisión. La secundaria y la certificación tienen el suyo.
- **Anulación:** una liquidación se anula con un contradocumento, que es otra liquidación con los mismos datos. Usa un número de orden y empieza en estado `PA`: el vendedor la acepta desde el sistema web.
- **Certificación:** `CGAutorizar` lleva solo el bloque de su `TipoCertificado`. Si no interviene un corredor, `CUITCorredor` puede ser `SinCorredor`.
- **Constancia en PDF:** el último parámetro de las consultas por COE la pide. Si ARCA no la pudo generar, `Advertencias` tiene el error 1021.
- **Sin resultados:** las listas vienen vacías. Si se busca un solo comprobante y no existe, el error es un `*agro.ServiceError` con el código 600.

## Validación

Los datos se controlan antes de pedir el ticket. Además de los límites del servicio, se controlan estas reglas del manual:

- El origen lleva el operador o el productor.
- Hasta 3 dominios, y el formato del código de turno y del RENSPA.
- Los motivos de anulación y de rechazo van de 1 a 3.
- El motivo de una contingencia depende del tipo de carta de porte: G es solo para las ferroviarias, y ductos no admite B ni G.
- En derivados granarios:
  - `CUITTitularPlanta` va solo con `EsUsuarioIndustria`;
  - `CantidadUnidades` y `KgLitroM3`, solo si el embalaje no es a granel;
  - `FechaLote`, solo con `Lote`.

En la liquidación de granos:

- Los ajustes llevan el crédito, el débito o los dos.
- `CGAutorizar` lleva solo el bloque de su tipo de certificado.
- En la calidad de una certificación va el grado, el factor o los dos. El valor del grado es obligatorio con FG y F1 a F3, y no va con G1 a G3.
- En `LiquidacionAutorizar`:
  - `EsLiquidacionPropia` es obligatorio si el comprador liquida una compraventa, y `ActuaCorredor`, si no es una liquidación propia;
  - va el grado entregado, el factor o los dos, y el valor del grado, solo con el grado;
  - el peso y la procedencia sin certificado van solo si no hay `Certificados`. El peso va siempre con la procedencia.

`Validar`, en los datos de las autorizaciones, las ediciones de granos, las confirmaciones definitivas de granos, los ajustes y la calidad, hace los mismos controles sin enviar nada.

## Resultado incierto

Si se corta la conexión después de enviar una operación, ARCA pudo haberla procesado. `EsIncierto` lo indica:

```go
cpe, err := client.CPE.AutorizarCPEAutomotor(ctx, params)
if agro.EsIncierto(err) {
	// averiguar si se autorizó antes de volver a enviarla
}
```

Si era una autorización de una carta de porte:

1. Esperá unos segundos: ARCA puede seguir procesando el pedido.
2. Consultá el último número de orden con `ConsultarUltNroOrden`. Si es menor que el que enviaste, no se autorizó: volvé a enviarla con el mismo número.
3. Si es igual o mayor, consultá la carta de porte con ese número y compará el destino, los dominios y los pesos. Otro proceso pudo haber usado el número.

Si era otra operación sobre una carta de porte, consultá la carta de porte y revisá `Cabecera.Estado` y los datos que cambiaste.

Cancelar el `context` de un pedido ya enviado también deja el resultado incierto.

En la liquidación de granos, los pasos son los mismos con estas consultas:

| Operación | Último número de orden | Comprobante |
| --- | --- | --- |
| Liquidación, anticipo y contradocumento | `LiquidacionUltimoNroOrdenConsultar` | `LiquidacionXNroOrdenConsultar`. Si un contradocumento no aparece, `AjusteXNroOrdenConsultar` |
| Ajuste | `LiquidacionUltimoNroOrdenConsultar` | `AjusteXNroOrdenConsultar` |
| Liquidación secundaria, su ajuste y su contradocumento | `LSGConsultarUltimoNroOrden` | `LSGConsultarXNroOrden` |
| Certificación | `CGConsultarUltimoNroOrden` | `CGConsultarXNroOrden` |
| Asociación a un contrato | | `LiquidacionXCOEConsultar` (`Autorizacion.NumeroContrato`) o `LSGConsultarXCOE` (`Liquidacion.NroContrato`) |
| Calidad de una certificación | | `CGConsultarXCOE` (`Primaria.Calidad`) |
| Anulación de una certificación | | `CGConsultarXCOE` (`Autorizacion.Estado`). Consultala ante cualquier error |

Los ejemplos de [carta de porte](../examples/agro/carta-de-porte/main.go) y de [liquidación](../examples/agro/liquidacion-granos/main.go) hacen estos pasos.

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | Los datos son inválidos. No se envió nada. `Details` tiene todos los problemas |
| `*agro.ServiceError` | ARCA rechazó la operación. `Errors` tiene el motivo. También es un `*common.ServiceError` |
| `*common.AuthError` | No se pudo obtener el ticket de acceso. No se hizo nada |
| `*common.SoapError` | Error de red o del servidor. En una operación, puede ser incierto |
| `*common.ResponseError` | La respuesta no trae un dato obligatorio. En una operación, es incierto |

En un `*agro.ServiceError`, `Uncertain` es `true` si la respuesta a una operación que crea un comprobante trae errores y también el comprobante. `ID` es el CTG o el COE.

Ante algunos errores, WSCPE responde con un SOAP Fault que trae más datos. `FaultDe` los devuelve:

```go
if f := agro.FaultDe(err); f != nil {
	log.Println(f.BusinessErrorID, f.UUID, f.ExceptionDetails)
}
```

## Entornos

| Entorno | WSCPE | WSLPG | WSAA |
| --- | --- | --- | --- |
| Homologación | `cpea-ws-qaext.afip.gob.ar` | `fwshomo.afip.gov.ar` | `wsaahomo.afip.gov.ar` |
| Producción | `cpea-ws.afip.gob.ar` | `serviciosjava.afip.gob.ar` | `wsaa.afip.gov.ar` |
