package padron

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

// Constancia devuelve la constancia de inscripción de una CUIT, con o sin
// guiones: datos generales, domicilio fiscal, impuestos y monotributo. Con
// [CondicionIVA] se sabe cómo facturarle.
//
// Si la CUIT no existe, el error es [ErrInexistente]. Si ARCA no puede emitir la
// constancia, o una parte, no es un error: ver [Constancia].
func (c *Client) Constancia(ctx context.Context, cuit string) (*Constancia, error) {
	const method = "getPersona_v2"
	id, err := common.ValidateCUIT(cuit)
	if err != nil {
		return nil, err
	}
	res, err := c.constancia.consultar(ctx, method, param{"idPersona", []string{id}})
	if err != nil {
		return nil, err
	}
	r, err := decodificar[constanciaReturn](res, method+".personaReturn")
	if err != nil {
		return nil, err
	}
	p, err := r.constancia()
	if err != nil {
		return nil, err
	}
	p.Metadata = r.Metadata
	if r.DatosGenerales == nil {
		for _, msg := range r.ErrorConstancia.Errores {
			if errors.Is(motivoDe(msg), ErrInexistente) {
				return nil, newServiceError(method, common.ServiceErrorDetail{Msg: msg}, ErrInexistente, nil)
			}
		}
	}
	return p, nil
}

// Constancias devuelve las constancias de hasta [MaxConstancias] CUIT en un solo
// pedido: una por cada CUIT, en el mismo orden.
//
// El problema de una CUIT no hace fallar la consulta: está en su
// ErrorConstancia. Incluye a las que no existen, a las inválidas (que no se
// envían a ARCA) y a las que ARCA no respondió.
func (c *Client) Constancias(ctx context.Context, cuits []string) (*Lista[Constancia], error) {
	const method = "getPersonaList_v2"
	if len(cuits) == 0 || len(cuits) > MaxConstancias {
		return nil, invalido("cuits", len(cuits), fmt.Sprintf("%s acepta entre 1 y %d CUIT (recibió %d)", method, MaxConstancias, len(cuits)))
	}
	// Primero van las de cuits, en orden; las repetidas se consultan una vez.
	out := &Lista[Constancia]{Items: make([]Constancia, len(cuits))}
	posiciones := map[string][]int{}
	var ids []string
	for i, cuit := range cuits {
		id, err := common.ValidateCUIT(cuit)
		if err != nil {
			out.Items[i] = constanciaConError(cuit, err.Error()+" No se consultó a ARCA.")
			continue
		}
		if _, ok := posiciones[id]; !ok {
			ids = append(ids, id)
		}
		posiciones[id] = append(posiciones[id], i)
		out.Items[i] = constanciaConError(id, "ARCA no devolvió datos para esta CUIT.")
	}
	if len(ids) == 0 {
		return out, nil
	}

	res, err := c.constancia.consultar(ctx, method, param{"idPersona", ids})
	if err != nil {
		return nil, err
	}
	const path = method + ".personaListReturn"
	meta, err := decodificar[constanciaListReturn](res, path)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta.Metadata
	for i, e := range res.All("persona") {
		p := constanciaDeLista(e, fmt.Sprintf("%s.persona[%d]", path, i))
		if p == nil {
			continue
		}
		en := posiciones[p.IDPersona]
		if len(en) == 0 {
			// No se pidió, o ya vino: no se descarta.
			out.Items = append(out.Items, *p)
			continue
		}
		for _, j := range en {
			out.Items[j] = *p
		}
		posiciones[p.IDPersona] = nil
	}
	return out, nil
}

// constanciaConError es una constancia sin datos, con un error.
func constanciaConError(id, msg string) Constancia {
	return Constancia{IDPersona: id, ErrorConstancia: &ErrorConstancia{IDPersona: id, Errores: []string{msg}}}
}

// constanciaDeLista lee una persona de getPersonaList_v2. Si es inválida,
// devuelve una constancia con el error, o nil si no se sabe de qué CUIT es.
func constanciaDeLista(e *xmlutil.Element, path string) *Constancia {
	r, err := decodificar[constanciaResp](e, path)
	if err == nil {
		var p *Constancia
		if p, err = r.constancia(); err == nil {
			return p
		}
	}
	for _, bloque := range []string{"datosGenerales", "errorConstancia"} {
		if b := e.First(bloque); b != nil {
			if id := strings.TrimSpace(b.First("idPersona").Text()); id != "" {
				return new(constanciaConError(id, err.Error()))
			}
		}
	}
	return nil
}

// constancia arma la [Constancia] pública.
func (r *constanciaResp) constancia() (*Constancia, error) {
	g, ec := r.DatosGenerales, r.ErrorConstancia
	if g == nil && ec == nil {
		return nil, respuestaInvalida("Respuesta inválida: la constancia no tiene datosGenerales ni errorConstancia")
	}
	if g == nil {
		g = &datosGenerales{}
	}
	if ec == nil {
		ec = &ErrorConstancia{}
	}
	primero := func(valores ...string) string {
		if i := slices.IndexFunc(valores, func(s string) bool { return s != "" }); i >= 0 {
			return valores[i]
		}
		return ""
	}
	c := &Constancia{
		IDPersona:           primero(g.IDPersona, ec.IDPersona),
		TipoPersona:         g.TipoPersona,
		TipoClave:           g.TipoClave,
		EstadoClave:         g.EstadoClave,
		Nombre:              primero(g.Nombre, ec.Nombre),
		Apellido:            primero(g.Apellido, ec.Apellido),
		RazonSocial:         g.RazonSocial,
		MesCierre:           g.MesCierre,
		FechaContratoSocial: g.FechaContratoSocial,
		FechaFallecimiento:  g.FechaFallecimiento,
		EsSucesion:          g.EsSucesion,
		DomicilioFiscal:     g.DomicilioFiscal,
		Dependencia:         g.Dependencia,
		Caracterizacion:     g.Caracterizacion,
		RegimenGeneral:      r.DatosRegimenGeneral,
		Monotributo:         r.DatosMonotributo,
		ErrorConstancia:     r.ErrorConstancia,
		ErrorRegimenGeneral: r.ErrorRegimenGeneral,
		ErrorMonotributo:    r.ErrorMonotributo,
	}
	if c.IDPersona == "" {
		return nil, respuestaInvalida("Respuesta inválida: falta datosGenerales.idPersona")
	}
	return c, nil
}
