// Package fecred gestiona Facturas de Crédito Electrónicas MiPyME (FCE) con el
// servicio WSFECRED de ARCA: dice si una CUIT está obligada a recibirlas, y
// permite consultarlas, aceptarlas, rechazarlas e informar su cancelación.
//
//	client, err := fecred.New(fecred.Config{Config: arca.Config{
//		CUIT: "20123456786",
//		Cert: certPEM,
//		Key:  keyPEM,
//	}})
//	if err != nil {
//		return err
//	}
//	r, err := client.ConsultarCtaCte(ctx, fecred.IDCtaCte{CodCtaCte: "1234567890"})
//	if err != nil {
//		return err
//	}
//	cta := r.CtaCte // nil si ARCA no la devuelve
//	op, err := client.AceptarFECred(ctx, fecred.Aceptacion{
//		IDCtaCte:            fecred.IDCtaCte{CodCtaCte: cta.CodCtaCte},
//		SaldoAceptado:       &cta.Saldo,
//		CodMoneda:           cta.CodMoneda,
//		CotizacionMonedaUlt: cta.CotizacionMonedaUlt,
//	})
//
// Por defecto usa el entorno de homologación; Config.Production usa el de
// producción.
//
// Las FCE se emiten con el paquete facturacion. Acá se opera sobre su cuenta
// corriente: lo que registra ARCA de cada una (estado, saldo, notas asociadas,
// cancelaciones y retenciones).
//
// En los campos opcionales, el valor cero significa "no informado".
//
// # Operaciones que modifican algo
//
// [Client.AceptarFECred], [Client.RechazarFECred],
// [Client.InformarCancelacionTotalFECred], [Client.RechazarNotaDC],
// [Client.ModificarOpcionTransferencia] y [Client.InformarFacturaAgtDptoCltv]
// nunca se reintentan solas. Si devuelven un error y [EsIncierto] es true, no se
// sabe si ARCA las registró: hay que consultar el estado de la cuenta corriente
// antes de repetirlas. Las consultas se reintentan ante errores transitorios.
//
// # Errores
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA rechazó la operación; no se registró nada.
//   - [*common.ServiceError]: ARCA respondió con otros errores. Incluye a los
//     RechazoError.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso, o ARCA lo
//     rechazó; la operación no se hizo.
//   - [*common.SoapError]: error de red o del servidor.
//   - [*common.ResponseError]: la respuesta no trae un dato obligatorio.
package fecred
