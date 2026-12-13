// Package padron consulta los padrones de contribuyentes de ARCA: la constancia
// de inscripción, A4, A10, A13 y las tablas de A100.
//
//	client, err := padron.New(padron.Config{Config: arca.Config{
//		CUIT: "20123456786",
//		Cert: certPEM,
//		Key:  keyPEM,
//	}})
//	if err != nil {
//		return err
//	}
//	c, err := client.Constancia(ctx, "30-71234567-1")
//	if errors.Is(err, padron.ErrInexistente) {
//		// la CUIT no existe
//	}
//	if err != nil {
//		return err
//	}
//	condicion, motivo, err := padron.CondicionIVA(c)
//
// Por defecto usa el entorno de homologación; Config.Production usa el de
// producción. Cada padrón es un servicio distinto, y el certificado tiene que
// estar autorizado para los que se usen.
//
// Todas las operaciones son consultas: se reintentan ante errores transitorios.
//
// # Errores
//
//   - [*common.ValidationError]: la CUIT o el documento son inválidos; no se
//     consultó a ARCA.
//   - [*ServiceError]: ARCA rechazó la consulta. El motivo se controla con
//     errors.Is: [ErrInexistente], [ErrInactiva], [ErrIDInvalido] o
//     [ErrNoAutorizado].
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso.
//   - [*common.SoapError]: error de red o del servidor.
//   - [*common.ResponseError]: la respuesta no trae un dato obligatorio.
package padron
