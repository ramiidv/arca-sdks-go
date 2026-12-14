package agro

import "context"

// LSGAutorizar autoriza una liquidación secundaria.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LSGConsultarUltimoNroOrden] y la liquidación con
// [LPG.LSGConsultarXNroOrden].
func (l *LPG) LSGAutorizar(ctx context.Context, p LSGAutorizarParams) (*LSGAutorizarResultado, error) {
	return ejecutarLPG[LSGAutorizarResultado](ctx, l, lpgOp("lsgAutorizar", "lsgAutorizarReq"), creaLPG, p)
}

// LSGConsultarXCOE consulta una liquidación secundaria por COE, con la constancia
// en PDF si se pide. Un ajuste con crédito y débito trae dos liquidaciones.
func (l *LPG) LSGConsultarXCOE(ctx context.Context, coe string, conPDF bool) (*LSGConsultaResultado, error) {
	return ejecutarLPG[LSGConsultaResultado](ctx, l, lpgOp("lsgConsultarXCoe", "lsgConsultarXCoeReq"), consultaLPG, porCOE{coe, conPDF})
}

// LSGConsultarXNroOrden consulta una liquidación secundaria por punto de emisión y
// número de orden.
func (l *LPG) LSGConsultarXNroOrden(ctx context.Context, ptoEmision int, nroOrden int64) (*LSGConsultaResultado, error) {
	return ejecutarLPG[LSGConsultaResultado](ctx, l, lpgOp("lsgConsultarXNroOrden", "lsgConsultarXNroOrdenReq"), consultaLPG, porNroOrden{ptoEmision, nroOrden})
}

// LSGConsultarUltimoNroOrden devuelve el último número de orden de las
// liquidaciones secundarias de un punto de emisión.
func (l *LPG) LSGConsultarUltimoNroOrden(ctx context.Context, ptoEmision int) (int64, error) {
	return l.ultimoNroOrden(ctx, lpgOp("lsgConsultarUltimoNroOrden", "lsgConsultarUltimoNroOrdenReq"), ptoEmision)
}

// LSGConsultarXContrato devuelve los COE de las liquidaciones secundarias de un
// contrato.
func (l *LPG) LSGConsultarXContrato(ctx context.Context, p LiquidacionPorContratoParams) ([]string, error) {
	return l.coeRelacionados(ctx, lpgOp("lsgConsultarXContrato", "lsgConsultarXContratoReq"), p)
}

// LSGAnularContraDocumento anula una liquidación secundaria con un
// contradocumento: otra liquidación con los mismos datos.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LSGConsultarUltimoNroOrden] y el contradocumento con
// [LPG.LSGConsultarXNroOrden].
func (l *LPG) LSGAnularContraDocumento(ctx context.Context, p AnulacionContraDocumentoParams) (*LiquidacionConsultaResultado, error) {
	return ejecutarLPG[LiquidacionConsultaResultado](ctx, l, lpgOp("lsgAnularContraDocumento", "LsgAnularContraDocumentoReq"), creaLPG, p)
}

// LSGAjustarXCOE ajusta una liquidación secundaria.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LSGConsultarUltimoNroOrden] y el ajuste con
// [LPG.LSGConsultarXNroOrden].
func (l *LPG) LSGAjustarXCOE(ctx context.Context, p LSGAjustarXCOEParams) (*LSGAjusteResultado, error) {
	return ejecutarLPG[LSGAjusteResultado](ctx, l, lpgOp("lsgAjustarXCoe", "lsgAjustarXCoeReq"), creaLPG, p)
}

// LSGAjustarXContrato ajusta las liquidaciones secundarias de un contrato.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.LSGConsultarUltimoNroOrden] y el ajuste con
// [LPG.LSGConsultarXNroOrden].
func (l *LPG) LSGAjustarXContrato(ctx context.Context, p LSGAjustarXContratoParams) (*LSGAjusteResultado, error) {
	return ejecutarLPG[LSGAjusteResultado](ctx, l, lpgOp("lsgAjustarXContrato", "lsgAjustarXContratoReq"), creaLPG, p)
}

// LSGAsociarAContrato asocia una liquidación secundaria a un contrato, y la
// devuelve.
func (l *LPG) LSGAsociarAContrato(ctx context.Context, p AsociarAContratoParams) (*LSGConsultaResultado, error) {
	return ejecutarLPG[LSGConsultaResultado](ctx, l, lpgOp("lsgAsociarAContrato", "lsgAsociarAContratoReq"), modificaLPG, p)
}
