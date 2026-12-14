package agro

import "context"

// ProvinciasConsultar devuelve las provincias.
func (l *LPG) ProvinciasConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaProvincias](ctx, l, lpgOp("provinciasConsultar", "provinciasReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// LocalidadXProvinciaConsultar devuelve las localidades de una provincia.
func (l *LPG) LocalidadXProvinciaConsultar(ctx context.Context, codProvincia string) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaLocalidades](ctx, l, lpgOp("localidadXProvinciaConsultar", "localidadReq"), porProvinciaLPG{codProvincia})
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoOperacionXActividadConsultar devuelve los tipos de operación de una
// actividad.
func (l *LPG) TipoOperacionXActividadConsultar(ctx context.Context, nroActLiquida int) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaTiposOperacion](ctx, l, lpgOp("tipoOperacionXActividadConsultar", "tipoOperacionReq"), porActividad{nroActLiquida})
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// PuertoConsultar devuelve los puertos.
func (l *LPG) PuertoConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaPuertos](ctx, l, lpgOp("puertoConsultar", "puertoReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoActividadConsultar devuelve los tipos de actividad.
func (l *LPG) TipoActividadConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaTiposActividad](ctx, l, lpgOp("tipoActividadConsultar", "tipoActividadReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoActividadRepresentadoConsultar devuelve los tipos de actividad del
// representado.
func (l *LPG) TipoActividadRepresentadoConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaTiposActividad](ctx, l, lpgOp("tipoActividadRepresentadoConsultar", "tipoActividadRepresentadoReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoCertificadoDepositoConsultar devuelve los tipos de certificado de
// depósito.
func (l *LPG) TipoCertificadoDepositoConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaTiposCertDep](ctx, l, lpgOp("tipoCertificadoDepositoConsultar", "tipoCertificadoDepReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoRetencionConsultar devuelve los conceptos de retención.
func (l *LPG) TipoRetencionConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaTiposRetencion](ctx, l, lpgOp("tipoRetencionConsultar", "tipoRetencionReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoDeduccionConsultar devuelve los conceptos de deducción.
func (l *LPG) TipoDeduccionConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaTiposDeduccion](ctx, l, lpgOp("tipoDeduccionConsultar", "tipoDeduccionReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// TipoGranoConsultar devuelve los tipos de grano.
func (l *LPG) TipoGranoConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaGranos](ctx, l, lpgOp("tipoGranoConsultar", "tipoGranoReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// CodigoGradoReferenciaConsultar devuelve los grados de referencia.
func (l *LPG) CodigoGradoReferenciaConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaGradosRef](ctx, l, lpgOp("codigoGradoReferenciaConsultar", "gradoReferenciaReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// CampaniasConsultar devuelve las campañas.
func (l *LPG) CampaniasConsultar(ctx context.Context) ([]CodigoDescripcion, error) {
	r, err := listaLPG[tablaCampanias](ctx, l, lpgOp("campaniasConsultar", "campaniaReq"), nil)
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// CodigoGradoEntregadoXTipoGranoConsultar devuelve los grados entregados de un
// grano, con su valor.
func (l *LPG) CodigoGradoEntregadoXTipoGranoConsultar(ctx context.Context, codGrano int) ([]GradoEntregadoLPG, error) {
	r, err := listaLPG[tablaGradoEnt](ctx, l, lpgOp("codigoGradoEntregadoXTipoGranoConsultar", "gradoEntregadoReq"), porGranoLPG{codGrano})
	if err != nil {
		return nil, err
	}
	return r.Items, nil
}

// Pedidos y respuestas de las tablas.
type (
	tablaProvincias struct {
		Items []CodigoDescripcion `xml:"provincias>codigoDescripcion"`
	}
	tablaLocalidades struct {
		Items []CodigoDescripcion `xml:"localidades>codigoDescripcion"`
	}
	tablaTiposOperacion struct {
		Items []CodigoDescripcion `xml:"tiposOperacion>codigoDescripcion"`
	}
	tablaPuertos struct {
		Items []CodigoDescripcion `xml:"puertos>codigoDescripcion"`
	}
	tablaTiposActividad struct {
		Items []CodigoDescripcion `xml:"tiposActividad>codigoDescripcion"`
	}
	tablaTiposCertDep struct {
		Items []CodigoDescripcion `xml:"tiposCertDep>codigoDescripcion"`
	}
	tablaTiposRetencion struct {
		Items []CodigoDescripcion `xml:"tiposRetencion>codigoDescripcion"`
	}
	tablaTiposDeduccion struct {
		Items []CodigoDescripcion `xml:"tiposDeduccion>codigoDescripcion"`
	}
	tablaGranos struct {
		Items []CodigoDescripcion `xml:"granos>codigoDescripcion"`
	}
	tablaGradosRef struct {
		Items []CodigoDescripcion `xml:"gradosRef>codigoDescripcion"`
	}
	tablaCampanias struct {
		Items []CodigoDescripcion `xml:"campanias>codigoDescripcion"`
	}
	tablaGradoEnt struct {
		Items []GradoEntregadoLPG `xml:"gradoEnt>gradoEnt"`
	}
	porProvinciaLPG struct {
		CodProvincia string `xml:"codProvincia" arca:"noVacio"`
	}
	porActividad struct {
		NroActLiquida int `xml:"nroActLiquida" arca:"min=0"`
	}
	porGranoLPG struct {
		CodGrano int `xml:"codGrano" arca:"min=0,minEx,max=999"`
	}
)
