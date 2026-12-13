// Package facturacion es el cliente de factura electrónica de ARCA: WSFEv1
// (mercado interno, con CAE y CAEA).
//
//	client, err := facturacion.New(facturacion.Config{Config: arca.Config{
//		CUIT:          "20123456786",
//		Cert:          certPEM,
//		Key:           keyPEM,
//		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
//	}})
//	if err != nil {
//		return err
//	}
//	f, err := client.Facturar(ctx, facturacion.Comprobante{
//		PtoVta:   1,
//		CbteTipo: facturacion.FacturaB,
//		Items:    []facturacion.Item{{Total: 1210, IVA: facturacion.Iva21}},
//	})
//
// Por defecto usa el entorno de homologación; Config.Production usa el de
// producción.
//
// # Comprobantes
//
// [Client.Facturar], [Client.NotaCredito] y [Client.NotaDebito] calculan el
// IVA, los totales, el número y la fecha a partir de los items, y validan antes
// de enviar las reglas del manual de WSFEv1: el mensaje del error lleva el
// código de la validación. [Client.SolicitarCAE] recibe comprobantes ya
// armados, uno o un lote.
//
// En los campos opcionales, el valor cero significa "no informado".
//
// # Numeración
//
// Si el comprobante no lleva CbteNro se usa el siguiente al último autorizado.
// Para un mismo punto de venta y tipo, las emisiones tienen que ir de a una: dos
// simultáneas obtendrían el mismo número y ARCA rechazaría la segunda.
//
// # Resultado de una emisión
//
// Las emisiones nunca se reintentan solas. Cada una termina de una de tres
// formas:
//
//   - Autorizada: se devuelve una [Factura] con su CAE.
//   - Rechazada: un [*common.RechazoError] (el comprobante), un [*WSFEError] (el
//     pedido) o un [*common.AuthError]. No se emitió, salvo que
//     [RequiereRecuperacion] sea true.
//   - Incierta: un [*ResultadoIncierto]. No se sabe si se emitió: hay que
//     consultarlo con [Client.Recuperar].
//
// Los demás errores (validación, sin conexión) son anteriores al envío.
package facturacion
