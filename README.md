# arca-sdks-go

SDK en Go para los web services de ARCA (ex AFIP).

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior.

| Paquete | Servicio |
| --- | --- |
| [facturacion](facturacion/README.md) | Factura electrónica: WSFEv1 (con CAE y CAEA) y WSFEX (exportación) |
| [wsaa](wsaa) | Autenticación (los demás paquetes ya lo usan) |
| [arcatest](arcatest) | Utilidades para testear sin red el código que usa el SDK |
