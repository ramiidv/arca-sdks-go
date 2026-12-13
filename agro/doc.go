// Package agro implementa la Carta de Porte Electrónica de ARCA (ex AFIP) con
// el servicio WSCPE: la de granos (automotor y ferroviaria) y la de derivados
// granarios (automotor, ferroviaria, emitida en destino y ductos).
//
// [New] crea un [Client]. Las operaciones de WSCPE están en [Client].CPE.
//
// # Emisiones
//
// Las operaciones que crean o modifican una carta de porte no se reintentan. Si
// terminan con un error, [EsIncierto] dice si ARCA pudo haberla procesado: en ese
// caso hay que consultar la carta de porte antes de volver a enviarla.
//
// Antes de pedir el ticket de acceso se validan los límites del servicio y las
// reglas del manual. El error es un [*common.ValidationError], con todos los
// problemas.
//
// # Errores de ARCA
//
// Un rechazo es un [*ServiceError], que también es un [*common.ServiceError]. El
// error 550 de WSCPE (no se pudo generar el PDF) no rechaza la operación: va a
// Advertencias, en el resultado.
package agro
