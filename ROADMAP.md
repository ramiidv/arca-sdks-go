# Próximos pasos

## Hacia la v1

- Confirmar la API con el uso. Hasta la v1, una versión menor puede cambiarla.
- Desde la v1, los cambios incompatibles salen solo en una versión mayor.

## Pendientes por paquete

- **sire:** desde el 01/04/2027, la RG 5921/2026 obliga a informar en SIRE tres regímenes de percepción de IVA (RG 2459, 3873 y 4199). El manual vigente describe solo certificados de retención. Cuando ARCA publique cómo se informan las percepciones, evaluar si entran en el paquete.
- **sire:** el XSD y el manual describen de forma distinta la respuesta de las consultas. El paquete acepta las dos. Con una respuesta real, dejar solo la correcta.
- **padron:** el manual v4.1 de la constancia de inscripción publica el servicio en `aws.arca.gob.ar`, pero el host de homologación, `awshomo.arca.gob.ar`, no responde. Cambiar las URL cuando respondan los dos.

## Mantenimiento

- Seguir los cambios de [arca-sdks](https://github.com/ramiidv/arca-sdks), el SDK para TypeScript, que es la referencia de la funcionalidad.
- Mantener las dos versiones de Go con soporte. Al salir una nueva, subir la mínima.
- Revisar cada seis meses la normativa que usan `facturacion` y `mtxca`: la transparencia fiscal y el monto desde el que hay que identificar al consumidor final. Próxima revisión: junio de 2027.
- Cuando un manual discontinúe una operación, marcarla como obsoleta y quitarla en la versión mayor siguiente.
