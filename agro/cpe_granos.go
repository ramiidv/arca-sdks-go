package agro

import "context"

// AutorizarCPEAutomotor autoriza una CPE automotor, común ([TipoCPEAutomotor])
// o de flete corto ([TipoCPEAutomotorFleteCorto]).
//
// Si [EsIncierto] es true, antes de reintentar hay que ver si quedó
// autorizada, con [CPE.ConsultarUltNroOrden] y [CPE.ConsultarCPEAutomotor].
func (c *CPE) AutorizarCPEAutomotor(ctx context.Context, p AutorizarCPEAutomotorParams) (*CPEAutomotorDetalle, error) {
	return autorizar[CPEAutomotorDetalle](ctx, c, "autorizarCPEAutomotor", p)
}

// ConsultarCPEAutomotor devuelve una CPE automotor.
func (c *CPE) ConsultarCPEAutomotor(ctx context.Context, p ConsultarCPEParams) (*CPEAutomotorDetalle, error) {
	return consultar[CPEAutomotorDetalle](ctx, c, "consultarCPEAutomotor", p)
}

// EditarCPEAutomotor edita una CPE automotor activa o confirmada.
//
// ARCA anula las CUIT opcionales que no se informan: ver
// PreservarIntervinientes.
func (c *CPE) EditarCPEAutomotor(ctx context.Context, p EditarCPEAutomotorParams) (*CPEResultado, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	vigente := &CPEAutomotorDetalle{}
	if p.PreservarIntervinientes {
		var err error
		if vigente, err = c.ConsultarCPEAutomotor(ctx, ConsultarCPEParams{NroCTG: p.NroCTG}); err != nil {
			return nil, err
		}
	}
	p.completar(vigente)
	return c.operar(ctx, "editarCPEAutomotor", p)
}

// completar pone las CUIT de v en las opcionales que están vacías y quita las
// que son [AnularCUIT].
func (p *EditarCPEAutomotorParams) completar(v *CPEAutomotorDetalle) {
	i := valor(v.Intervinientes)
	completarCUIT(&p.CUITRemitenteComercialVentaPrimaria, i.CUITRemitenteComercialVentaPrimaria)
	completarCUIT(&p.CUITRemitenteComercialVentaSecundaria, i.CUITRemitenteComercialVentaSecundaria)
	completarCUIT(&p.CUITRemitenteComercialVentaSecundaria2, i.CUITRemitenteComercialVentaSecundaria2)
	completarCUIT(&p.CUITCorredorVentaPrimaria, i.CUITCorredorVentaPrimaria)
	completarCUIT(&p.CUITCorredorVentaSecundaria, i.CUITCorredorVentaSecundaria)
}

func completarCUIT(campo *string, vigente string) {
	switch *campo {
	case "":
		*campo = vigente
	case AnularCUIT:
		*campo = ""
	}
}

// valor devuelve *p, o el valor cero si p es nil.
func valor[T any](p *T) T {
	if p == nil {
		p = new(T)
	}
	return *p
}

// EditarCPEConfirmadaAutomotor edita los intervinientes de una CPE automotor
// confirmada. ARCA anula los que no se informan: ver PreservarIntervinientes.
func (c *CPE) EditarCPEConfirmadaAutomotor(ctx context.Context, p EditarCPEConfirmadaParams) (*CPEResultado, error) {
	return c.editarConfirmada(ctx, "editarCPEConfirmadaAutomotor", p, func(q ConsultarCPEParams) (v IntervinientesConfirmadaCPE, err error) {
		d, err := c.ConsultarCPEAutomotor(ctx, q)
		if err != nil {
			return v, err
		}
		i := valor(d.Intervinientes)
		v.CUITCorredorVentaPrimaria = i.CUITCorredorVentaPrimaria
		v.CUITCorredorVentaSecundaria = i.CUITCorredorVentaSecundaria
		v.CUITRemitenteComercialVentaPrimaria = i.CUITRemitenteComercialVentaPrimaria
		v.CUITRemitenteComercialVentaSecundaria = i.CUITRemitenteComercialVentaSecundaria
		v.CUITRemitenteComercialProductor = valor(d.RetiroProductor).CUITRemitenteComercialProductor
		return v, nil
	})
}

// editarConfirmada edita una CPE confirmada. consultar devuelve los
// intervinientes vigentes.
func (c *CPE) editarConfirmada(ctx context.Context, operacion string, p EditarCPEConfirmadaParams,
	consultar func(ConsultarCPEParams) (IntervinientesConfirmadaCPE, error),
) (*CPEResultado, error) {
	if err := p.validarComo(operacion); err != nil {
		return nil, err
	}
	var vigente IntervinientesConfirmadaCPE
	if p.PreservarIntervinientes {
		var err error
		if vigente, err = consultar(ConsultarCPEParams{NroCTG: p.NroCTG}); err != nil {
			return nil, err
		}
	}
	p.completar(vigente)
	return c.operar(ctx, operacion, p)
}

func (p *EditarCPEConfirmadaParams) completar(v IntervinientesConfirmadaCPE) {
	i := &p.Intervinientes
	completarCUIT(&i.CUITCorredorVentaPrimaria, v.CUITCorredorVentaPrimaria)
	completarCUIT(&i.CUITCorredorVentaSecundaria, v.CUITCorredorVentaSecundaria)
	completarCUIT(&i.CUITRemitenteComercialVentaPrimaria, v.CUITRemitenteComercialVentaPrimaria)
	completarCUIT(&i.CUITRemitenteComercialVentaSecundaria, v.CUITRemitenteComercialVentaSecundaria)
	completarCUIT(&i.CUITRemitenteComercialProductor, v.CUITRemitenteComercialProductor)
}

// ConfirmarArriboCPE informa que la CPE llegó a destino.
func (c *CPE) ConfirmarArriboCPE(ctx context.Context, p SolicitanteCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "confirmarArriboCPE", p)
}

// ConfirmacionDefinitivaCPEAutomotor confirma una CPE automotor, con los pesos
// de la descarga.
func (c *CPE) ConfirmacionDefinitivaCPEAutomotor(ctx context.Context, p ConfirmacionDefinitivaCPEAutomotorParams) (*CPEResultado, error) {
	return c.operar(ctx, "confirmacionDefinitivaCPEAutomotor", p)
}

// DescargadoDestinoCPE informa la descarga en destino.
func (c *CPE) DescargadoDestinoCPE(ctx context.Context, p SolicitanteCartaPorteParams) (*CPEResultado, error) {
	return c.operar(ctx, "descargadoDestinoCPE", p)
}

// RechazoCPE rechaza una CPE en destino.
func (c *CPE) RechazoCPE(ctx context.Context, p RechazoCPEParams) (*CPEResultado, error) {
	return c.operar(ctx, "rechazoCPE", p)
}

// AnularCPE anula una CPE.
func (c *CPE) AnularCPE(ctx context.Context, p AnularCPEParams) (*CPEResultado, error) {
	return c.operar(ctx, "anularCPE", p)
}

// NuevoDestinoDestinatarioCPEAutomotor cambia el destino de una CPE automotor
// y, si va, el destinatario.
func (c *CPE) NuevoDestinoDestinatarioCPEAutomotor(ctx context.Context, p NuevoDestinoDestinatarioCPEAutomotorParams) (*CPEResultado, error) {
	return c.operar(ctx, "nuevoDestinoDestinatarioCPEAutomotor", p)
}

// RegresoOrigenCPEAutomotor informa el regreso a origen de una CPE automotor.
func (c *CPE) RegresoOrigenCPEAutomotor(ctx context.Context, p RegresoOrigenCPEAutomotorParams) (*CPEResultado, error) {
	return c.operar(ctx, "regresoOrigenCPEAutomotor", p)
}

// DesvioCPEAutomotor desvía una CPE automotor a otra planta.
func (c *CPE) DesvioCPEAutomotor(ctx context.Context, p DesvioCPEAutomotorParams) (*CPEResultado, error) {
	return c.operar(ctx, "desvioCPEAutomotor", p)
}

// InformarContingencia informa una contingencia de una CPE de cualquier tipo,
// salvo la emitida en destino, que usa
// [CPE.InformarContingenciaEmisionDestinoDG].
func (c *CPE) InformarContingencia(ctx context.Context, p InformarContingenciaParams) (*CPEResultado, error) {
	return c.operar(ctx, "informarContingencia", p)
}

// CerrarContingenciaCPE cierra o extiende una contingencia, o desactiva la CPE.
func (c *CPE) CerrarContingenciaCPE(ctx context.Context, p CerrarContingenciaCPEParams) (*CPEResultado, error) {
	return c.operar(ctx, "cerrarContingenciaCPE", p)
}

// AutorizarCPEFerroviaria autoriza una CPE ferroviaria.
//
// Si [EsIncierto] es true, antes de reintentar hay que ver si quedó
// autorizada, con [CPE.ConsultarUltNroOrden] y [CPE.ConsultarCPEFerroviaria].
func (c *CPE) AutorizarCPEFerroviaria(ctx context.Context, p AutorizarCPEFerroviariaParams) (*CPEFerroviariaDetalle, error) {
	return autorizar[CPEFerroviariaDetalle](ctx, c, "autorizarCPEFerroviaria", p)
}

// ConsultarCPEFerroviaria devuelve una CPE ferroviaria.
func (c *CPE) ConsultarCPEFerroviaria(ctx context.Context, p ConsultarCPEParams) (*CPEFerroviariaDetalle, error) {
	return consultar[CPEFerroviariaDetalle](ctx, c, "consultarCPEFerroviaria", p)
}

// EditarCPEFerroviaria edita una CPE ferroviaria activa.
//
// ARCA anula las CUIT opcionales que no se informan: ver
// PreservarIntervinientes.
func (c *CPE) EditarCPEFerroviaria(ctx context.Context, p EditarCPEFerroviariaParams) (*CPEResultado, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	vigente := &CPEFerroviariaDetalle{}
	if p.PreservarIntervinientes {
		var err error
		if vigente, err = c.ConsultarCPEFerroviaria(ctx, ConsultarCPEParams{NroCTG: p.NroCTG}); err != nil {
			return nil, err
		}
	}
	p.completar(vigente)
	return c.operar(ctx, "editarCPEFerroviaria", p)
}

func (p *EditarCPEFerroviariaParams) completar(v *CPEFerroviariaDetalle) {
	i := valor(v.Intervinientes)
	completarCUIT(&p.CUITDestinatario, valor(v.Destinatario).CUIT)
	completarCUIT(&p.CUITRemitenteComercialVentaPrimaria, i.CUITRemitenteComercialVentaPrimaria)
	completarCUIT(&p.CUITRemitenteComercialVentaSecundaria, i.CUITRemitenteComercialVentaSecundaria)
	completarCUIT(&p.CUITRemitenteComercialVentaSecundaria2, i.CUITRemitenteComercialVentaSecundaria2)
	completarCUIT(&p.CUITCorredorVentaPrimaria, i.CUITCorredorVentaPrimaria)
	completarCUIT(&p.CUITCorredorVentaSecundaria, i.CUITCorredorVentaSecundaria)
	completarCUIT(&p.CUITTransportista, valor(v.Transporte).CUITTransportista)
}

// EditarCPEConfirmadaFerroviaria edita los intervinientes de una CPE ferroviaria
// confirmada. ARCA anula los que no se informan: ver PreservarIntervinientes.
func (c *CPE) EditarCPEConfirmadaFerroviaria(ctx context.Context, p EditarCPEConfirmadaParams) (*CPEResultado, error) {
	return c.editarConfirmada(ctx, "editarCPEConfirmadaFerroviaria", p, func(q ConsultarCPEParams) (v IntervinientesConfirmadaCPE, err error) {
		d, err := c.ConsultarCPEFerroviaria(ctx, q)
		if err != nil {
			return v, err
		}
		i := valor(d.Intervinientes)
		v.CUITCorredorVentaPrimaria = i.CUITCorredorVentaPrimaria
		v.CUITCorredorVentaSecundaria = i.CUITCorredorVentaSecundaria
		v.CUITRemitenteComercialVentaPrimaria = i.CUITRemitenteComercialVentaPrimaria
		v.CUITRemitenteComercialVentaSecundaria = i.CUITRemitenteComercialVentaSecundaria
		v.CUITRemitenteComercialProductor = valor(d.RetiroProductor).CUITRemitenteComercialProductor
		return v, nil
	})
}

// ConfirmacionDefinitivaCPEFerroviaria confirma una CPE ferroviaria, con los
// pesos de la descarga.
func (c *CPE) ConfirmacionDefinitivaCPEFerroviaria(ctx context.Context, p ConfirmacionDefinitivaCPEFerroviariaParams) (*CPEResultado, error) {
	return c.operar(ctx, "confirmacionDefinitivaCPEFerroviaria", p)
}

// NuevoDestinoDestinatarioCPEFerroviaria cambia el destino de una CPE
// ferroviaria y, si va, el destinatario.
func (c *CPE) NuevoDestinoDestinatarioCPEFerroviaria(ctx context.Context, p NuevoDestinoDestinatarioCPEFerroviariaParams) (*CPEResultado, error) {
	return c.operar(ctx, "nuevoDestinoDestinatarioCPEFerroviaria", p)
}

// RegresoOrigenCPEFerroviaria informa el regreso a origen de una CPE
// ferroviaria.
func (c *CPE) RegresoOrigenCPEFerroviaria(ctx context.Context, p RegresoOrigenCPEFerroviariaParams) (*CPEResultado, error) {
	return c.operar(ctx, "regresoOrigenCPEFerroviaria", p)
}

// DesvioCPEFerroviaria desvía una CPE ferroviaria a otra planta.
func (c *CPE) DesvioCPEFerroviaria(ctx context.Context, p DesvioCPEFerroviariaParams) (*CPEResultado, error) {
	return c.operar(ctx, "desvioCPEFerroviaria", p)
}
