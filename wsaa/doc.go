// Package wsaa es el cliente de WSAA, el web service de autenticación y
// autorización de ARCA.
//
// Para llamar a un web service de ARCA hace falta un Ticket de Acceso (TA) por
// servicio, que dura 12 horas. [Client] arma el pedido (TRA), lo firma con el
// certificado, obtiene el ticket y lo reutiliza hasta que vence:
//
//	client, err := wsaa.New(wsaa.Config{
//		Cert:          certPEM,
//		Key:           keyPEM,
//		TicketStorage: wsaa.NewFileTicketStorage(".arca-tickets"),
//	})
//	if err != nil {
//		return err
//	}
//	ticket, err := client.AccessTicket(ctx, "wsfe")
//
// WSAA no entrega un segundo ticket mientras el anterior siga vigente: en
// producción conviene configurar un [TicketStorage] persistente, para que un
// reinicio del proceso no lo pierda.
package wsaa
