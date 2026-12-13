// Package sire emite, anula y consulta certificados de retención de IVA, con el
// servicio SIRE de ARCA (formulario C2005).
//
//	client, err := sire.New(sire.Config{Config: arca.Config{
//		CUIT: "20123456786", // el agente de retención
//		Cert: certPEM,
//		Key:  keyPEM,
//	}})
//	if err != nil {
//		return err
//	}
//	emitido, err := client.Emitir(ctx, sire.Certificado{
//		CodigoTrazabilidad: "OP-2026-000123", // tu identificador
//		Regimen:            831,
//		Condicion:          sire.Inscripto,
//		FechaRetencion:     time.Now(),
//		ImporteRetencion:   2100,
//		ImporteBaseCalculo: 20000,
//		TipoComprobante:    sire.Factura,
//		FechaComprobante:   fecha,
//		NumeroComprobante:  "00003-00008497",
//		ImporteComprobante: 24200,
//		CUITRetenido:       "30-50001091-2",
//	})
//
// Por defecto usa el entorno de homologación; Config.Production usa el de
// producción.
//
// # Resultado incierto
//
// [Client.Emitir] y [Client.Anular] nunca se reintentan. Si la respuesta se
// pierde, el certificado pudo haber quedado registrado: [EsIncierto] lo indica.
// Antes de volver a enviarlo hay que buscarlo con
// [Client.ConsultarPorComprobante], porque ARCA puede emitir otro igual.
//
// Las consultas se reintentan ante errores transitorios.
//
// # Errores
//
//   - [*common.ValidationError]: los datos son inválidos; no se envió nada.
//   - [*common.RechazoError]: ARCA rechazó la emisión o la anulación.
//   - [*common.ServiceError]: ARCA rechazó una consulta. Con [ErrNoConsta], el
//     certificado no existe.
//   - [*common.AuthError]: no se pudo obtener el ticket de acceso o ARCA lo
//     rechazó.
//   - [*common.SoapError]: error de red o del servidor.
//   - [*common.ResponseError]: la respuesta no trae un dato obligatorio.
package sire
