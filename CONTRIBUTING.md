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
