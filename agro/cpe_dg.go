package agro

import "context"

// AutorizarCPEAutomotorDG autoriza una CPE automotor de derivados granarios
// ([TipoCPEAutomotorDG]).
//
// Si [EsIncierto] es true, antes de reintentar hay que ver si quedó
// autorizada, con [CPE.ConsultarUltNroOrden] y [CPE.ConsultarCPEAutomotorDG].
func (c *CPE) AutorizarCPEAutomotorDG(ctx context.Context, p AutorizarCPEAutomotorDGParams) (*CPEAutomotorDGDetalle, error) {
	return autorizar[CPEAutomotorDGDetalle](ctx, c, "autorizarCPEAutomotorDG", p)
}

// ConsultarCPEAutomotorDG devuelve una CPE automotor de derivados granarios.
func (c *CPE) ConsultarCPEAutomotorDG(ctx context.Context, p ConsultarCPEDGParams) (*CPEAutomotorDGDetalle, error) {
	return consultar[CPEAutomotorDGDetalle](ctx, c, "consultarCPEAutomotorDG", p)
}

// EditarCPEDGAutomotor edita una CPE activa de derivados granarios, automotor o
// emitida en destino.
func (c *CPE) EditarCPEDGAutomotor(ctx context.Context, p EditarCPEDGAutomotorParams) (*CPEResultado, error) {
	return c.operar(ctx, "editarCPEDGAutomotor", p)
}

// EditarCPEDGConfirmadaAutomotor edita los intervinientes y las observaciones
// de una CPE automotor de derivados granarios confirmada.
func (c *CPE) EditarCPEDGConfirmadaAutomotor(ctx context.Context, p EditarCPEDGConfirmadaParams) (*CPEResultado, error) {
	return c.operar(ctx, "editarCPEDGConfirmadaAutomotor", p)
}

// ConfirmacionDefinitivaCPEAutomotorDG confirma una CPE de derivados granarios,
// automotor o emitida en destino.
func (c *CPE) ConfirmacionDefinitivaCPEAutomotorDG(ctx context.Context, p ConfirmacionDefinitivaCPEAutomotorDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "confirmacionDefinitivaCPEAutomotorDG", p)
}

// DesvioCPEAutomotorDG desvía una CPE de derivados granarios, automotor o
// emitida en destino.
func (c *CPE) DesvioCPEAutomotorDG(ctx context.Context, p DesvioCPEAutomotorDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "desvioCPEAutomotorDG", p)
}

// NuevoDestinoDestinatarioCPEAutomotorDG cambia el destino de una CPE automotor
// de derivados granarios y, si va, el destinatario.
func (c *CPE) NuevoDestinoDestinatarioCPEAutomotorDG(ctx context.Context, p NuevoDestinoDestinatarioCPEAutomotorDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "nuevoDestinoDestinatarioCPEAutomotorDG", p)
}

// RegresoOrigenCPEAutomotorDG informa el regreso a origen de una CPE automotor
// de derivados granarios.
func (c *CPE) RegresoOrigenCPEAutomotorDG(ctx context.Context, p RegresoOrigenCPEAutomotorDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "regresoOrigenCPEAutomotorDG", p)
}

// AutorizarCPEFerroviariaDG autoriza una CPE ferroviaria de derivados
// granarios.
//
// Si [EsIncierto] es true, antes de reintentar hay que ver si quedó
// autorizada, con [CPE.ConsultarUltNroOrden] y [CPE.ConsultarCPEFerroviariaDG].
func (c *CPE) AutorizarCPEFerroviariaDG(ctx context.Context, p AutorizarCPEFerroviariaDGParams) (*CPEFerroviariaDGDetalle, error) {
	return autorizar[CPEFerroviariaDGDetalle](ctx, c, "autorizarCPEFerroviariaDG", p)
}

// ConsultarCPEFerroviariaDG devuelve una CPE ferroviaria de derivados
// granarios.
func (c *CPE) ConsultarCPEFerroviariaDG(ctx context.Context, p ConsultarCPEDGParams) (*CPEFerroviariaDGDetalle, error) {
	return consultar[CPEFerroviariaDGDetalle](ctx, c, "consultarCPEFerroviariaDG", p)
}

// EditarCPEDGFerroviaria edita una CPE ferroviaria de derivados granarios
// activa o confirmada.
func (c *CPE) EditarCPEDGFerroviaria(ctx context.Context, p EditarCPEDGFerroviariaParams) (*CPEResultado, error) {
	return c.operar(ctx, "editarCPEDGFerroviaria", p)
}

// EditarCPEDGConfirmadaFerroviaria edita los intervinientes y las observaciones
// de una CPE ferroviaria de derivados granarios confirmada.
func (c *CPE) EditarCPEDGConfirmadaFerroviaria(ctx context.Context, p EditarCPEDGConfirmadaParams) (*CPEResultado, error) {
	return c.operar(ctx, "editarCPEDGConfirmadaFerroviaria", p)
}

// ConfirmacionDefinitivaCPEFerroviariaDG confirma una CPE ferroviaria de
// derivados granarios.
func (c *CPE) ConfirmacionDefinitivaCPEFerroviariaDG(ctx context.Context, p ConfirmacionDefinitivaCPEFerroviariaDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "confirmacionDefinitivaCPEFerroviariaDG", p)
}

// DesvioCPEFerroviariaDG desvía una CPE ferroviaria de derivados granarios.
func (c *CPE) DesvioCPEFerroviariaDG(ctx context.Context, p DesvioCPEFerroviariaDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "desvioCPEFerroviariaDG", p)
}

// NuevoDestinoDestinatarioCPEFerroviariaDG cambia el destino de una CPE
// ferroviaria de derivados granarios y, si va, el destinatario.
func (c *CPE) NuevoDestinoDestinatarioCPEFerroviariaDG(ctx context.Context, p NuevoDestinoDestinatarioCPEFerroviariaDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "nuevoDestinoDestinatarioCPEFerroviariaDG", p)
}

// RegresoOrigenCPEFerroviariaDG informa el regreso a origen de una CPE
// ferroviaria de derivados granarios.
func (c *CPE) RegresoOrigenCPEFerroviariaDG(ctx context.Context, p RegresoOrigenCPEFerroviariaDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "regresoOrigenCPEFerroviariaDG", p)
}

// ConsultarCPEDGPendienteActivacion devuelve las CPE de derivados granarios,
// automotor y ferroviarias, pendientes de emisión ([EstadoPendienteEmision]) de
// una planta.
func (c *CPE) ConsultarCPEDGPendienteActivacion(ctx context.Context, planta int) ([]CPEDGPendiente, error) {
	return listaCon[CPEDGPendiente](ctx, c, "consultarCPEDGPendienteActivacion", "cartaPorte", porPlanta{Planta: planta})
}

// AceptarEmisionDG acepta una CPE de derivados granarios pendiente de emisión.
func (c *CPE) AceptarEmisionDG(ctx context.Context, p SolicitanteCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "aceptarEmisionDG", p)
}

// RechazarEmisionDG rechaza una CPE de derivados granarios pendiente de
// emisión.
func (c *CPE) RechazarEmisionDG(ctx context.Context, p SolicitanteCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "rechazarEmisionDG", p)
}

// AutorizarCPEEmisionDestinoDG autoriza una CPE de derivados granarios que
// emite el destino ([TipoCPEEmisionDestinoDG]). Queda pendiente de que la
// acepte el origen ([EstadoPendienteAceptacionOrigen]).
//
// Si [EsIncierto] es true, antes de reintentar hay que ver si quedó
// autorizada, con [CPE.ConsultarUltNroOrden] y
// [CPE.ConsultarCPEEmisionDestinoDG].
func (c *CPE) AutorizarCPEEmisionDestinoDG(ctx context.Context, p AutorizarCPEEmisionDestinoDGParams) (*CPEEmisionDestinoDGDetalle, error) {
	return autorizar[CPEEmisionDestinoDGDetalle](ctx, c, "autorizarCPEEmisionDestinoDG", p)
}

// ConsultarCPEEmisionDestinoDG devuelve una CPE emitida en destino.
func (c *CPE) ConsultarCPEEmisionDestinoDG(ctx context.Context, p ConsultarCPEDGParams) (*CPEEmisionDestinoDGDetalle, error) {
	return consultar[CPEEmisionDestinoDGDetalle](ctx, c, "consultarCPEEmisionDestinoDG", p)
}

// ConsultarCPEEmitidasDestinoDGPendientesActivacion devuelve las CPE emitidas
// en destino que el origen todavía no aceptó, de una planta.
func (c *CPE) ConsultarCPEEmitidasDestinoDGPendientesActivacion(ctx context.Context, planta int) ([]CPEDGPendiente, error) {
	return listaCon[CPEDGPendiente](ctx, c, "consultarCPEEmitidasDestinoDGPendientesActivacion", "cartaPorte", porPlanta{Planta: planta})
}

// AceptarEmisionDestinoDG acepta, como origen, una CPE emitida en destino.
func (c *CPE) AceptarEmisionDestinoDG(ctx context.Context, p SolicitanteDestinoCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "aceptarEmisionDestinoDG", p)
}

// RechazarEmisionDestinoDG rechaza, como origen, una CPE emitida en destino.
func (c *CPE) RechazarEmisionDestinoDG(ctx context.Context, p SolicitanteDestinoCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "rechazarEmisionDestinoDG", p)
}

// AnularCPEEmisionDestinoDG anula una CPE emitida en destino.
func (c *CPE) AnularCPEEmisionDestinoDG(ctx context.Context, p AnularCPEEmisionDestinoDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "anularCPEEmisionDestinoDG", p)
}

// InformarContingenciaEmisionDestinoDG informa una contingencia de una CPE
// emitida en destino.
func (c *CPE) InformarContingenciaEmisionDestinoDG(ctx context.Context, p InformarContingenciaEmisionDestinoDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "informarContingenciaEmisionDestinoDG", p)
}

// CerrarContingenciaCPEEmisionDestinoDG cierra o extiende una contingencia de
// una CPE emitida en destino, o la desactiva.
func (c *CPE) CerrarContingenciaCPEEmisionDestinoDG(ctx context.Context, p CerrarContingenciaCPEEmisionDestinoDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "cerrarContingenciaCPEEmisionDestinoDG", p)
}

// DescargadoDestinoCPEEmisionDestinoDG informa la descarga de una CPE emitida
// en destino.
func (c *CPE) DescargadoDestinoCPEEmisionDestinoDG(ctx context.Context, p SolicitanteDestinoCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "descargadoDestinoCPEEmisionDestinoDG", p)
}

// NuevoDestinoDestinatarioCPEEmisionDestinoDG cambia el destino de una CPE
// emitida en destino y, si va, el destinatario.
func (c *CPE) NuevoDestinoDestinatarioCPEEmisionDestinoDG(ctx context.Context, p NuevoDestinoDestinatarioCPEEmisionDestinoDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "nuevoDestinoDestinatarioCPEEmisionDestinoDG", p)
}

// RegresoOrigenCPEEmisionDestinoDG informa el regreso a origen de una CPE
// emitida en destino.
func (c *CPE) RegresoOrigenCPEEmisionDestinoDG(ctx context.Context, p RegresoOrigenCPEEmisionDestinoDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "regresoOrigenCPEEmisionDestinoDG", p)
}

// ConsultarCPEDuctos devuelve una CPE de ductos.
func (c *CPE) ConsultarCPEDuctos(ctx context.Context, p ConsultarCPEDuctosParams) (*CPEDuctosDetalle, error) {
	return consultar[CPEDuctosDetalle](ctx, c, "consultarCPEDuctos", p)
}

// EditarCPEDGDuctos edita una CPE de ductos activa.
func (c *CPE) EditarCPEDGDuctos(ctx context.Context, p EditarCPEDGDuctosParams) (*CPEResultado, error) {
	return c.operar(ctx, "editarCPEDGDuctos", p)
}

// EditarCPEConfirmadaDuctos edita los intervinientes y las observaciones de una
// CPE de ductos confirmada.
func (c *CPE) EditarCPEConfirmadaDuctos(ctx context.Context, p EditarCPEDGConfirmadaParams) (*CPEResultado, error) {
	return c.operar(ctx, "editarCPEConfirmadaDuctos", p)
}

// ConfirmacionDefinitivaCPEDuctosDG confirma una CPE de ductos.
func (c *CPE) ConfirmacionDefinitivaCPEDuctosDG(ctx context.Context, p ConfirmacionDefinitivaCPEDuctosDGParams) (*CPEResultado, error) {
	return c.operar(ctx, "confirmacionDefinitivaCPEDuctosDG", p)
}
