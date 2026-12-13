// Package cdc constata comprobantes: consulta si ARCA autorizó una factura,
// propia o de un proveedor, con los datos que figuran en ella (WSCDC).
//
//	client, err := cdc.New(cdc.Config{Config: arca.Config{
//		CUIT: "20123456786",
//		Cert: certPEM,
//		Key:  keyPEM,
//	}})
//	if err != nil {
//		return err
//	}
//	r, err := client.Constatar(ctx, cdc.Comprobante{
//		CbteModo:        cdc.ModoCAE,
//		CUITEmisor:      "30-71234567-1",
//		PtoVta:          1,
//		CbteTipo:        6,
//		CbteNro:         150,
//		CbteFch:         fecha,
//		ImpTotal:        12100,
//		CodAutorizacion: "73429843294823",
//	})
//	if err != nil {
//		return err
//	}
//	if !r.Constatado() {
//		// el motivo está en r.Observaciones
//	}
//
// Por defecto usa el entorno de homologación; Config.Production usa el de
// producción.
//
// Todas las operaciones son consultas: se reintentan ante errores transitorios.
//
// # Errores
//
//   - [*common.ValidationError]: los datos son inválidos; no se consultó a ARCA.
//   - [*common.ServiceError]: ARCA no pudo hacer la consulta. No dice nada sobre
//     el comprobante.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso.
//   - [*common.SoapError]: error de red o del servidor.
//   - [*common.ResponseError]: la respuesta no trae un dato obligatorio.
package cdc
