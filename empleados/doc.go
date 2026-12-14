// Package empleados genera el archivo TXT de ingreso masivo de relaciones
// laborales de Simplificación Registral: altas, bajas y modificaciones.
//
//	a := empleados.New(empleados.Config{})
//	err := a.Alta(empleados.Registro{
//		CUIL:              "20-12345678-6",
//		FechaInicio:       inicio,
//		ModalidadContrato: "8",
//		ObraSocial:        "126205",
//		Sucursal:          "1",
//		Retribucion:       new(850000.5),
//	})
//	if err != nil {
//		return err
//	}
//	contenido, err := a.Generar()
//	if err != nil {
//		return err
//	}
//	err = os.WriteFile("relaciones-laborales.txt", contenido, 0o600)
//
// No usa la red ni un certificado: ARCA no tiene un web service para esto. El
// archivo se sube a mano en Simplificación Registral, con clave fiscal.
//
// El formato es el del [Manual de Ayuda de Simplificación Registral] (feb. 2025,
// pág. 24). Lo que el manual no define se ajusta con [Formato].
//
// # Errores
//
//   - [*common.ValidationError]: los datos son inválidos. Details tiene todos los
//     problemas.
//   - [*SerializationError]: un valor no se puede escribir en su campo. Lo
//     devuelven [Registro.Linea] y, con [Config].SoloFormato, los métodos que
//     agregan un registro.
//
// [Manual de Ayuda de Simplificación Registral]: https://www.arca.gob.ar/simplificacionregistral/ayuda/documentos/SR_Manual-de-Ayuda_20250218_definitivo.pdf
package empleados
