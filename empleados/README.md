# empleados

Archivo TXT de "Ingreso masivo de datos - Relaciones laborales" de Simplificación Registral de ARCA (ex AFIP) en Go: altas, bajas y modificaciones de relaciones laborales, en registros de 130 posiciones.

- Valida el CUIL, los campos obligatorios y las fechas, e informa todos los problemas juntos.
- Nunca trunca un valor: si no entra en su campo, da error.
- No usa la red: ARCA no tiene un web service para esto. El archivo se sube a mano.

El formato es el del [Manual de Ayuda de Simplificación Registral](https://www.arca.gob.ar/simplificacionregistral/ayuda/documentos/SR_Manual-de-Ayuda_20250218_definitivo.pdf) (feb. 2025, pág. 24).

## Instalación

```sh
go get github.com/ramiidv/arca-sdks-go
```

Hace falta Go 1.26 o posterior. No hace falta un certificado digital. Para subir el archivo, hace falta clave fiscal con acceso a Simplificación Registral.

## Uso

```go
a := empleados.New(empleados.Config{})

err := a.Alta(empleados.Registro{
	CUIL:              "20-12345678-6",
	FechaInicio:       inicio,
	ModalidadContrato: "8",
	ObraSocial:        "126205",
	Sucursal:          "1",
	Retribucion:       new(850000.5),
	CCT:               "9999/99", // excluido de convenio
})
if err != nil {
	return err
}

contenido, err := a.Generar()
if err != nil {
	return err
}
err = os.WriteFile("relaciones-laborales.txt", contenido, 0o600)
```

Para subirlo: Simplificación Registral → Relaciones laborales → Carga Masiva → Nuevo → Cargar Archivo → Enviar. Antes de enviarlo, revisalo con "Ver el archivo cargado".

Los ejemplos completos están en [examples/empleados/novedades](../examples/empleados/novedades/main.go) y [examples/empleados/carga-masiva](../examples/empleados/carga-masiva/main.go).

## Registro

Cada registro se valida al agregarlo. Si hay un error, no se agrega. El valor cero de un campo indica que no se informa.

| Campo | Posiciones | Contenido |
| --- | --- | --- |
| (fijo) | 1-2 | Tipo de registro, `01` |
| `Movimiento` | 3-4 | `AT`, `BT`, `MR`, `NA` o `NB` |
| `CUIL` | 5-15 | 11 dígitos, con o sin guiones |
| `TrabajadorAgropecuario` | 16 | 1 carácter. El manual no dice cuál es la marca |
| `ModalidadContrato` | 17-19 | 3 dígitos |
| `FechaInicio` | 20-29 | `AAAA/MM/DD` |
| `FechaFin` | 30-39 | `AAAA/MM/DD` |
| `ObraSocial` | 40-45 | 6 dígitos |
| `SituacionRevista` | 46-47 | 2 dígitos |
| `FechaTelegramaRenuncia` | 48-57 | `AAAA/MM/DD` |
| `Retribucion` | 58-72 | 15 dígitos, los últimos 2 son los centavos: 1500,50 es `000000000150050` |
| `ModalidadLiquidacion` | 73 | 1 dígito |
| `Sucursal` | 74-78 | 5 dígitos |
| `Actividad` | 79-84 | 6 dígitos |
| `Puesto` | 85-88 | 4 caracteres |
| `Rectificacion` | 89-90 | `00` a `05` |
| `CCT` | 91-100 | 10 caracteres |
| `CategoriaProfesional` | 101-106 | 6 dígitos |
| `TipoServicio` | 107-109 | 3 dígitos |
| `FechaSuspensionServiciosTemporarios` | 110-119 | `AAAA/MM/DD` |
| `NumeroFormularioAgropecuario` | 120-129 | 10 dígitos |
| `MarcaCovidTipoContratoCCG` | 130 | `0` a `9` |

`Diseno()` devuelve esta tabla.

- **Códigos.** Son strings de dígitos y se completan con ceros a la izquierda. Se consultan en Simplificación Registral, en "Ver tablas informativas de códigos". ARCA no los publica en otro lado, así que el SDK controla solo que entren en su campo.
- **Retribución.** Informala en pesos, con 2 decimales como máximo. Si tu cálculo da más, redondealo antes: en un importe grande, los decimales de más se redondean al centavo sin dar error.
- **Fechas.** Son `common.Fecha`: se crean con `common.NewFecha`, `common.ParseFecha` o `common.FechaDe`, que convierte un `time.Time` a la fecha de Argentina.

### Campos obligatorios

| Movimiento | Campos |
| --- | --- |
| Alta (`AT`) | `CUIL`, `FechaInicio`, `ModalidadContrato`, `ObraSocial`, `Sucursal` |
| Baja (`BT`) | `CUIL`, `FechaInicio`, `FechaFin` (la fecha de baja) |
| Modificación (`MR`), `NA` y `NB` | `CUIL`, `FechaInicio` |

- La fecha de inicio de un alta puede ser hasta 90 días posterior a la fecha en que se comunica.
- Un alta a plazo fijo también lleva `FechaFin`, y ARCA la rechaza si el contrato es por tiempo indeterminado. El SDK no controla esta regla, porque depende de la tabla de modalidades.
- En una baja o una modificación, informá todos los datos vigentes de la relación: un numérico no informado se escribe en ceros.

ARCA hace además sus propias validaciones al importar el archivo, y muestra los rechazos en el listado de novedades.

## Métodos

| Método | Qué hace |
| --- | --- |
| `Alta`, `Baja`, `Modificacion` | Agrega un registro con ese movimiento |
| `Novedad` | Agrega un registro con el código de su `Movimiento`. Es la única forma de usar `NA` y `NB`, que el manual no describe |
| `Altas`, `Bajas`, `Modificaciones`, `Novedades` | Agrega varios registros, o ninguno si alguno es inválido |
| `Generar` | Devuelve el contenido del archivo |
| `Registros`, `Lineas`, `Resumen` | Los registros agregados, sus líneas y cuántos hay de cada movimiento |
| `Limpiar` | Quita todos los registros |

Para usar un registro sin armar un archivo están `Registro.Validar` y `Registro.Linea`. `ValidarCUIL` valida el CUIL de un trabajador.

## Configuración

| Opción | Por defecto |
| --- | --- |
| `SoloFormato` | Se aplican todas las reglas. Con `true`, solo se controla que cada registro se pueda escribir |
| `FechaReferencia` | El límite de 90 días del alta se cuenta desde hoy, en Argentina. Usala si el archivo se va a presentar otro día |
| `Formato.LF` | Las líneas terminan en CRLF. Con `true`, en LF |
| `Formato.SinFinDeLineaFinal` | El último registro también lleva fin de línea |
| `Formato.ASCII` | El archivo está en ISO-8859-1. Con `true`, solo admite ASCII |
| `Formato.Transliterar` | Un carácter no representable da error. Con `true` pierde el diacrítico: en ASCII, `Ñ` pasa a `N` |
| `Formato.NumericosEnBlanco` | Los numéricos no informados van en ceros. Con `true`, en espacios, salvo la rectificación y la marca de la posición 130 |

El manual no define nada de lo que ajusta `Formato`: los valores por defecto son los habituales en los archivos de ARCA.

## Errores

| Error | Cuándo |
| --- | --- |
| `*common.ValidationError` | Los datos son inválidos. `Details` tiene todos los problemas. Si se agregan varios registros, el campo empieza con el índice: `[2].cuil` |
| `*empleados.SerializationError` | Un valor no se puede escribir en su campo. Lo devuelven `Registro.Linea` y, con `SoloFormato`, los métodos que agregan un registro. `Field`, `Desde` y `Hasta` indican el campo |
