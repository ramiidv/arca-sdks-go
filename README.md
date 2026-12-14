# arca-sdks-go

SDK en Go para los web services de ARCA (ex AFIP).

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior.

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
| [wsaa](wsaa) | Autenticación (los demás paquetes ya lo usan) |
| [arcatest](arcatest) | Utilidades para testear sin red el código que usa el SDK |
