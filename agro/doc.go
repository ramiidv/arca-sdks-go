// Package agro implementa los servicios agropecuarios de ARCA (ex AFIP):
//
//   - WSCPE, la Carta de Porte Electrónica: la de granos (automotor y
//     ferroviaria) y la de derivados granarios (automotor, ferroviaria, emitida en
//     destino y ductos). Está en [Client].CPE.
//   - WSLPG, la liquidación de granos: la primaria, con sus ajustes y anticipos,
//     la secundaria y la certificación. Está en [Client].LPG.
//
// [New] crea un [Client].
//
// # Emisiones
//
// Las operaciones que crean o modifican un comprobante no se reintentan. Si
// terminan con un error, [EsIncierto] dice si ARCA pudo haberla procesado: en ese
// caso hay que consultar el comprobante antes de volver a enviarla.
//
// Antes de pedir el ticket de acceso se validan los límites del servicio y las
// reglas del manual. El error es un [*common.ValidationError], con todos los
// problemas.
//
// # Errores de ARCA
//
// Un rechazo es un [*ServiceError], que también es un [*common.ServiceError]. Los
// errores 550 de WSCPE y 1021 de WSLPG (no se pudo generar el PDF) no rechazan la
// operación: van a Advertencias, en el resultado.
package agro
