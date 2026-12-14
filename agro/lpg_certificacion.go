package agro

import "context"

// CGAutorizar autoriza una certificación: primaria, de retiro, de transferencia o
// preexistente.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el último número
// con [LPG.CGConsultarUltimoNroOrden] y la certificación con
// [LPG.CGConsultarXNroOrden].
func (l *LPG) CGAutorizar(ctx context.Context, p CGAutorizarParams) (*CertificacionResultado, error) {
	return ejecutarLPG[CertificacionResultado](ctx, l, lpgOp("cgAutorizar", "cgAutorizarReq"), creaLPG, p)
}

// CGInformarCalidad informa la calidad de una certificación primaria, y la
// devuelve.
func (l *LPG) CGInformarCalidad(ctx context.Context, p CGInformarCalidadParams) (*CertificacionConsultaResultado, error) {
	return ejecutarLPG[CertificacionConsultaResultado](ctx, l, lpgOp("cgInformarCalidad", "CgInformarCalidadReq"), modificaLPG, p)
}

// CGConsultarXCOE consulta una certificación por COE, con la constancia en PDF si
// se pide.
func (l *LPG) CGConsultarXCOE(ctx context.Context, coe string, conPDF bool) (*CertificacionConsultaResultado, error) {
	return ejecutarLPG[CertificacionConsultaResultado](ctx, l, lpgOp("cgConsultarXCoe", "cgConsultarXCoeReq"), consultaLPG, porCOE{coe, conPDF})
}

// CGConsultarXNroOrden consulta una certificación por punto de emisión y número de
// orden.
func (l *LPG) CGConsultarXNroOrden(ctx context.Context, ptoEmision int, nroOrden int64) (*CertificacionConsultaResultado, error) {
	return ejecutarLPG[CertificacionConsultaResultado](ctx, l, lpgOp("cgConsultarXNroOrden", "CgConsultarXNroOrdenReq"), consultaLPG, porNroOrden{ptoEmision, nroOrden})
}

// CGConsultarUltimoNroOrden devuelve el último número de orden de las
// certificaciones de un punto de emisión.
func (l *LPG) CGConsultarUltimoNroOrden(ctx context.Context, ptoEmision int) (int64, error) {
	return l.ultimoNroOrden(ctx, lpgOp("cgConsultarUltimoNroOrden", "cgConsultarUltimoNroOrdenReq"), ptoEmision)
}

// CGBuscarCTG devuelve las cartas de porte confirmadas que se pueden certificar.
func (l *LPG) CGBuscarCTG(ctx context.Context, p CGBuscarCTGParams) ([]CTGCertificableLPG, error) {
	r, err := listaLPG[ctgResp](ctx, l, lpgOp("cgBuscarCtg", "cgBuscarCtgReq"), p)
	if err != nil {
		return nil, err
	}
	return r.CTG, nil
}

// CGBuscarCertConSaldoDisponible devuelve los certificados de depósito con saldo
// disponible.
func (l *LPG) CGBuscarCertConSaldoDisponible(ctx context.Context, p CGBuscarCertConSaldoDisponibleParams) ([]CertificadoConSaldoLPG, error) {
	r, err := listaLPG[certificadoResp](ctx, l, lpgOp("cgBuscarCertConSaldoDisponible", "cgBuscarCertConSaldoDisponibleReq"), p)
	if err != nil {
		return nil, err
	}
	return r.Certificado, nil
}

// CGSolicitarAnulacion solicita la anulación de una certificación, con la constancia en
// PDF si se pide.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el estado con
// [LPG.CGConsultarXCOE].
func (l *LPG) CGSolicitarAnulacion(ctx context.Context, coe string, conPDF bool) (*AnulacionCertificacionResultado, error) {
	return l.anularCertificacion(ctx, lpgOp("cgSolicitarAnulacion", "cgSolicitarAnulacionReq"), coe, conPDF)
}

// CGConfirmarAnulacion confirma la anulación de una certificación, con la constancia en
// PDF si se pide.
//
// Si falla y [EsIncierto] es true, antes de reintentar consultá el estado con
// [LPG.CGConsultarXCOE].
func (l *LPG) CGConfirmarAnulacion(ctx context.Context, coe string, conPDF bool) (*AnulacionCertificacionResultado, error) {
	return l.anularCertificacion(ctx, lpgOp("cgConfirmarAnulacion", "cgConfirmarAnulacionReq"), coe, conPDF)
}

type (
	ctgResp struct {
		CTG []CTGCertificableLPG `xml:"ctg"`
	}
	certificadoResp struct {
		Certificado []CertificadoConSaldoLPG `xml:"certificado"`
	}
)
