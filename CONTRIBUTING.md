# Cómo contribuir

## Requisitos

- Go 1.26 o posterior.
- Docker o Podman, solo para correr `golangci-lint` como en el CI.

## Antes de abrir un PR

Desde la raíz del repo:

```sh
gofmt -l .                                   # no tiene que listar nada
go mod tidy -diff
go vet ./...
go test -race ./...
go tool -modfile=tools/go.mod govulncheck ./...
docker run --rm -v "$PWD":/app -w /app golangci/golangci-lint:v2.16.0 golangci-lint run ./...
```

El CI corre lo mismo con Go 1.26 y 1.27, además de `apidiff` y el escaneo de secretos.

## Criterios

- **Funcionalidad igual a la de [arca-sdks](https://github.com/ramiidv/arca-sdks).** El SDK en TypeScript es la referencia de cómo se habla con ARCA: qué se manda, qué se valida y cómo se interpreta la respuesta. Ante una duda de comportamiento, se hace lo mismo que ahí. La forma de la API es la que se acostumbra en Go.
- **Sin dependencias nuevas** en `go.mod` sin discutirlo antes en un issue.
- **Capas.** `internal/capas` controla qué paquete puede importar a cuál. Un paquete nuevo tiene que sumarse a esa tabla.
- **Paridad con TypeScript.** `testdata/paridad.json` dice qué operación de cada WSDL está implementada y cuál no, con el motivo. Con un checkout de [arca-sdks](https://github.com/ramiidv/arca-sdks) en el commit de `testdata/REF`, se controla con `go run ./internal/paridad -ts DIR`.
- **Tests.** Cada cambio de comportamiento lleva su test. Los tests de homologación usan el tag `integration` y no corren en el CI.
- **Datos sensibles.** Nunca subas certificados, claves, tickets de WSAA, archivos `.env` ni CUIT reales, tampoco en tests ni en issues.

## Probar contra homologación

Los tests con el tag `integration` consultan y emiten comprobantes en el entorno de pruebas de ARCA. Solo se conectan a hosts de homologación: cualquier otro se bloquea.

1. Generá un certificado en [WSASS](https://wsass-homo.afip.gob.ar/wsass/portal/main.aspx) y autorizalo en los servicios que quieras probar.
2. Cargá las variables en un archivo `.env` en la raíz, que no va al repo:

   | Variable | Qué es |
   | --- | --- |
   | `ARCA_TEST_CUIT` | La CUIT del certificado |
   | `ARCA_TEST_CERT`, `ARCA_TEST_KEY` | El certificado y la clave: el PEM, o la ruta al archivo |
   | `ARCA_TEST_PERFIL` | `ri` o `monotributo` |
   | `ARCA_TEST_SERVICES` | Los servicios autorizados, separados por comas: `wsfe,wscdc` |
   | `ARCA_TEST_PTO_VTA` | El punto de venta (opcional; por defecto, 1) |
   | `ARCA_TEST_CUIT_RECEPTOR` | El responsable inscripto al que se le factura (opcional) |
   | `ARCA_TEST_TICKETS_DIR` | Dónde se guardan los tickets (opcional) |

   Para las pruebas entre un responsable inscripto y un monotributista, sumá el segundo usuario con el prefijo `ARCA_TEST_CONTRAPARTE_`.
3. Corré los tests:

   ```sh
   go run ./internal/homologacion/reporte
   ```

El resultado queda en `homologacion-reporte.md`, sin CUIT, certificados, tokens ni CAE. Para compartirlo, abrí un issue con la plantilla [Reporte de homologación](https://github.com/ramiidv/arca-sdks-go/issues/new?template=reporte-homologacion.yml). No pegues la salida de la terminal: los mensajes de error pueden traer tu CUIT.
