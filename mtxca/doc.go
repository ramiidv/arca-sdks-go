// Package mtxca es el cliente de factura electrónica con detalle de ítems de
// ARCA (WSMTXCA), con CAE y con CAEA.
//
//	client, err := mtxca.New(mtxca.Config{Config: arca.Config{
//		CUIT:          "20123456786",
//		Cert:          certPEM,
//		Key:           keyPEM,
//		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
//	}})
//	if err != nil {
//		return err
//	}
//	a, err := client.Autorizar(ctx, mtxca.Comprobante{
//		CodigoTipoComprobante: mtxca.FacturaB,
//		NumeroPuntoVenta:      4000,
//		CondicionIVAReceptor:  common.CondicionIvaConsumidorFinal,
//		ImporteGravado:        100,
//		ImporteSubtotal:       100,
//		ImporteTotal:          121,
//		CodigoMoneda:          mtxca.MonedaPesos,
//		CotizacionMoneda:      1,
//		CodigoConcepto:        mtxca.ConceptoProductos,
//		Items: []mtxca.Item{{
//			UnidadesMtx: 1, CodigoMtx: "7790001000012", Descripcion: "Producto",
//			Cantidad: 1, CodigoUnidadMedida: 7, PrecioUnitario: new(121.0),
//			CodigoCondicionIVA: mtxca.IVA21, ImporteItem: 121,
//		}},
//		SubtotalesIVA: []mtxca.SubtotalIVA{{Codigo: mtxca.IVA21, Importe: 21}},
//	})
//
// Por defecto usa el entorno de homologación; Config.Production usa el de
// producción.
//
// # Comprobantes
//
// Los campos de [Comprobante] se llaman como en el manual de WSMTXCA. Los
// importes los calcula quien llama: [Client.Autorizar] y
// [Client.InformarComprobanteCAEA] validan antes de enviar las reglas del
// manual, y el mensaje del error lleva el código de la validación.
//
// En los campos opcionales, el valor cero significa "no informado".
//
// # Numeración
//
// Al autorizar con CAE, si el comprobante no lleva NumeroComprobante se usa el
// siguiente al último autorizado. Para un mismo punto de venta y tipo, las
// emisiones tienen que ir de a una: dos simultáneas obtendrían el mismo número y
// ARCA rechazaría la segunda.
//
// # Resultado de una emisión
//
// Las emisiones nunca se reintentan solas. Cada una termina de una de tres
// formas:
//
//   - Aprobada: se devuelve un [ComprobanteAutorizado] con su CAE o su CAEA.
//   - Rechazada: un [*common.RechazoError] (el comprobante), un
//     [*common.ServiceError] (el pedido) o un [*common.AuthError]. No se emitió,
//     salvo que [RequiereRecuperacion] sea true.
//   - Incierta: un [*ResultadoIncierto]. No se sabe si se emitió: hay que
//     consultarlo con [Client.Recuperar].
//
// Los demás errores (validación, sin conexión) son anteriores al envío.
package mtxca
