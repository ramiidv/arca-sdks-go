package agro

import "context"

// LiquidacionAutorizar autoriza una liquidación primaria.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LiquidacionUltimoNroOrdenConsultar] y la liquidación con
// [LPG.LiquidacionXNroOrdenConsultar].
func (l *LPG) LiquidacionAutorizar(ctx context.Context, p LiquidacionAutorizarParams) (*LiquidacionResultado, error) {
	return ejecutarLPG[LiquidacionResultado](ctx, l, lpgOp("liquidacionAutorizar", "liquidacionReq"), creaLPG, p)
}

// LiquidacionXCOEConsultar consulta una liquidación por COE, con la constancia en
// PDF si se pide.
func (l *LPG) LiquidacionXCOEConsultar(ctx context.Context, coe string, conPDF bool) (*LiquidacionConsultaResultado, error) {
	return ejecutarLPG[LiquidacionConsultaResultado](ctx, l, lpgOp("liquidacionXCoeConsultar", "liqConsXCoeReq"), consultaLPG, porCOE{coe, conPDF})
}

// LiquidacionXNroOrdenConsultar consulta una liquidación por punto de emisión y
// número de orden.
func (l *LPG) LiquidacionXNroOrdenConsultar(ctx context.Context, ptoEmision int, nroOrden int64) (*LiquidacionConsultaResultado, error) {
	return ejecutarLPG[LiquidacionConsultaResultado](ctx, l, lpgOp("liquidacionXNroOrdenConsultar", "liqConsXNroOrdenReq"), consultaLPG, porNroOrden{ptoEmision, nroOrden})
}

// LiquidacionUltimoNroOrdenConsultar devuelve el último número de orden de un
// punto de emisión. Es un solo contador para las liquidaciones, los anticipos, los
// ajustes y los contradocumentos.
func (l *LPG) LiquidacionUltimoNroOrdenConsultar(ctx context.Context, ptoEmision int) (int64, error) {
	return l.ultimoNroOrden(ctx, lpgOp("liquidacionUltimoNroOrdenConsultar", "liqUltNroOrdenReq"), ptoEmision)
}

// LPGAnularContraDocumento anula una liquidación con un contradocumento: otra
// liquidación con los mismos datos, que empieza en estado "PA" (pendiente de
// aceptación del vendedor).
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LiquidacionUltimoNroOrdenConsultar] y el contradocumento con
// [LPG.LiquidacionXNroOrdenConsultar].
func (l *LPG) LPGAnularContraDocumento(ctx context.Context, p AnulacionContraDocumentoParams) (*LiquidacionConsultaResultado, error) {
	return ejecutarLPG[LiquidacionConsultaResultado](ctx, l, lpgOp("lpgAnularContraDocumento", "LpgAnularContraDocumentoReq"), creaLPG, p)
}

// LiquidacionAjustarUnificado ajusta una liquidación, a crédito, a débito o las
// dos cosas.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LiquidacionUltimoNroOrdenConsultar] y el ajuste con
// [LPG.AjusteXNroOrdenConsultar].
func (l *LPG) LiquidacionAjustarUnificado(ctx context.Context, p AjusteUnificadoParams) (*AjusteUnificadoResultado, error) {
	return ejecutarLPG[AjusteUnificadoResultado](ctx, l, lpgOp("liquidacionAjustarUnificado", "ajustarUnificadoReq"), creaLPG, p)
}

// LiquidacionAjustarContrato hace un ajuste único de todas las liquidaciones
// activas de un contrato.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LiquidacionUltimoNroOrdenConsultar] y el ajuste con
// [LPG.AjusteXNroOrdenConsultar] o [LPG.AjustePorContratoConsultar].
func (l *LPG) LiquidacionAjustarContrato(ctx context.Context, p AjusteContratoParams) (*AjusteContratoResultado, error) {
	return ejecutarLPG[AjusteContratoResultado](ctx, l, lpgOp("liquidacionAjustarContrato", "ajustarContratoReq"), creaLPG, p)
}

// AsociarLiquidacionAContrato asocia una liquidación a un contrato, y la devuelve.
func (l *LPG) AsociarLiquidacionAContrato(ctx context.Context, p AsociarAContratoParams) (*LiquidacionConsultaResultado, error) {
	op := lpgOp("asociarLiquidacionAContrato", "asociarLiqAContratoReq")
	op.contenido = "liquidacion"
	return ejecutarLPG[LiquidacionConsultaResultado](ctx, l, op, modificaLPG, p)
}

// LPGAutorizarAnticipo autoriza un anticipo.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LiquidacionUltimoNroOrdenConsultar] y el anticipo con
// [LPG.LiquidacionXNroOrdenConsultar].
func (l *LPG) LPGAutorizarAnticipo(ctx context.Context, p AutorizarAnticipoParams) (*LiquidacionResultado, error) {
	return ejecutarLPG[LiquidacionResultado](ctx, l, lpgOp("lpgAutorizarAnticipo", "LpgAutorizarAnticipoReq"), creaLPG, p)
}

// LPGCancelarAnticipo cancela un anticipo con una liquidación nueva.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LiquidacionUltimoNroOrdenConsultar] y la liquidación con
// [LPG.LiquidacionXNroOrdenConsultar].
func (l *LPG) LPGCancelarAnticipo(ctx context.Context, p CancelarAnticipoParams) (*LiquidacionConsultaResultado, error) {
	return ejecutarLPG[LiquidacionConsultaResultado](ctx, l, lpgOp("lpgCancelarAnticipo", "LpgCancelarAnticipoReq"), creaLPG, p)
}

// AjusteXCOEConsultar consulta un ajuste por COE, con la constancia en PDF si se
// pide.
func (l *LPG) AjusteXCOEConsultar(ctx context.Context, coe string, conPDF bool) (*AjusteConsultaResultado, error) {
	return ejecutarLPG[AjusteConsultaResultado](ctx, l, opLPG{nombre: "ajusteXCoeConsultar", pedido: "ajusteXCoeConsReq", respuesta: "ajusteXcoeConsResp"}, consultaLPG, porCOE{coe, conPDF})
}

// AjusteXNroOrdenConsultar consulta un ajuste por punto de emisión y número de
// orden.
func (l *LPG) AjusteXNroOrdenConsultar(ctx context.Context, ptoEmision int, nroOrden int64) (*AjusteConsultaResultado, error) {
	return ejecutarLPG[AjusteConsultaResultado](ctx, l, lpgOp("ajusteXNroOrdenConsultar", "ajusteXNroOrdenConsReq"), consultaLPG, porNroOrden{ptoEmision, nroOrden})
}

// AjustePorContratoConsultar consulta el ajuste de un contrato. Si no tiene, es un
// [ServiceError] con el código 600.
func (l *LPG) AjustePorContratoConsultar(ctx context.Context, nroContrato int64) (*AjusteConsultaResultado, error) {
	return ejecutarLPG[AjusteConsultaResultado](ctx, l, lpgOp("ajustePorContratoConsultar", "ajustePorContratoConsultarReq"), consultaLPG, porContrato{nroContrato})
}

// LiquidacionPorContratoConsultar devuelve los COE de las liquidaciones de un
// contrato.
func (l *LPG) LiquidacionPorContratoConsultar(ctx context.Context, p LiquidacionPorContratoParams) ([]string, error) {
	return l.coeRelacionados(ctx, lpgOp("liquidacionPorContratoConsultar", "liquidacionPorContratoConsultarReq"), p)
}
