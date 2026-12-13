package agro

import (
	"context"

	"github.com/ramiidv/arca-sdks-go/internal/soap"
)

// Pedidos de las consultas con uno o dos datos.
type (
	porPlanta struct {
		Planta int `xml:"planta" arca:"min=1,max=999999"`
	}
	porCUIT struct {
		CUIT string `xml:"cuit" arca:"cuit"`
	}
	porProvincia struct {
		CodProvincia int `xml:"codProvincia"`
	}
	porGrano struct {
		CodGrano int `xml:"codGrano" arca:"min=0,max=999,opt"`
	}
	porOperativo struct {
		NroOperativo int64 `xml:"nroOperativo" arca:"min=1,max=9999999999"`
	}
	renspaReq struct {
		CUIT         string `xml:"cuit" arca:"cuit"`
		CodProvincia int    `xml:"codProvincia"`
	}
	ultNroOrdenReq struct {
		Sucursal int     `xml:"sucursal" arca:"min=0,max=99999"`
		TipoCPE  TipoCPE `xml:"tipoCPE" arca:"min=1,max=999"`
	}
	ultNroOrdenResp struct {
		NroOrden int `xml:"nroOrden" arca:"req"`
	}
)

// ConsultarCPEPorDestino devuelve las CPE con destino en una planta, según la
// fecha de partida, en un rango de hasta 3 días.
func (c *CPE) ConsultarCPEPorDestino(ctx context.Context, p ConsultarCPEPorDestinoParams) ([]CPEResumen, error) {
	return listaCon[CPEResumen](ctx, c, "consultarCPEPorDestino", "cartaPorte", p)
}

// ConsultarCPEPPendientesDeResolucion devuelve las CPE pendientes de resolución,
// como solicitante o como destino.
func (c *CPE) ConsultarCPEPPendientesDeResolucion(ctx context.Context, p ConsultarCPEPendientesParams) ([]CPEResumen, error) {
	return listaCon[CPEResumen](ctx, c, "consultarCPEPPendientesDeResolucion", "cartaPorte", p)
}

// ConsultaCPEFerroviariaPorNroOperativo devuelve las CPE ferroviarias de un
// operativo.
func (c *CPE) ConsultaCPEFerroviariaPorNroOperativo(ctx context.Context, nroOperativo int64) (*OperativoFerroviarioCPE, error) {
	const operacion = "consultaCPEFerroviariaPorNroOperativo"
	node, advertencias, err := c.ejecutar(ctx, operacion, soap.Consulta, porOperativo{nroOperativo}, false)
	if err != nil {
		return nil, err
	}
	r, err := decodificar[OperativoFerroviarioCPE](node, operacion+".respuesta", soap.Consulta)
	if err != nil {
		return nil, err
	}
	r.Advertencias = advertencias
	return r, nil
}

// ConsultarUltNroOrden devuelve el último número de orden autorizado de una
// sucursal y un tipo de CPE, o 0 si no hay ninguno.
func (c *CPE) ConsultarUltNroOrden(ctx context.Context, sucursal int, tipo TipoCPE) (int, error) {
	const operacion = "consultarUltNroOrden"
	node, _, err := c.ejecutar(ctx, operacion, soap.Consulta, ultNroOrdenReq{sucursal, tipo}, false)
	if err != nil {
		return 0, err
	}
	r, err := decodificar[ultNroOrdenResp](node, operacion+".respuesta", soap.Consulta)
	if err != nil {
		return 0, err
	}
	return r.NroOrden, nil
}

// SiguienteNroOrden devuelve el número de orden que sigue al último autorizado.
//
// No lo reserva: dos procesos que lo llamen a la vez obtienen el mismo número, y
// ARCA rechaza la segunda autorización. Si autorizás en paralelo para la misma
// sucursal y el mismo tipo, hacé las autorizaciones de a una o llevá tu propio
// contador.
func (c *CPE) SiguienteNroOrden(ctx context.Context, sucursal int, tipo TipoCPE) (int, error) {
	n, err := c.ConsultarUltNroOrden(ctx, sucursal, tipo)
	if err != nil {
		return 0, err
	}
	return n + 1, nil
}

// ConsultarProvincias devuelve las provincias.
func (c *CPE) ConsultarProvincias(ctx context.Context) ([]CodigoDescripcion, error) {
	return lista[CodigoDescripcion](ctx, c, "consultarProvincias", "provincia")
}

// ConsultarLocalidadesPorProvincia devuelve las localidades de una provincia.
func (c *CPE) ConsultarLocalidadesPorProvincia(ctx context.Context, codProvincia int) ([]CodigoDescripcion, error) {
	return listaCon[CodigoDescripcion](ctx, c, "consultarLocalidadesPorProvincia", "localidad", porProvincia{codProvincia})
}

// ConsultarTiposGrano devuelve los tipos de grano.
func (c *CPE) ConsultarTiposGrano(ctx context.Context) ([]CodigoDescripcion, error) {
	return lista[CodigoDescripcion](ctx, c, "consultarTiposGrano", "grano")
}

// ConsultarPlantas devuelve las plantas habilitadas de una CUIT.
func (c *CPE) ConsultarPlantas(ctx context.Context, cuit string) ([]PlantaCPE, error) {
	return listaCon[PlantaCPE](ctx, c, "consultarPlantas", "planta", porCUIT{cuit})
}

// ConsultarPlantasDG devuelve las plantas de derivados granarios de una CUIT.
func (c *CPE) ConsultarPlantasDG(ctx context.Context, cuit string) ([]PlantaDGCPE, error) {
	return listaCon[PlantaDGCPE](ctx, c, "consultarPlantasDG", "planta", porCUIT{cuit})
}

// ConsultarDerivadosGranarios devuelve los derivados granarios, con el grano
// del que derivan.
func (c *CPE) ConsultarDerivadosGranarios(ctx context.Context) ([]DerivadoGranarioCPE, error) {
	return lista[DerivadoGranarioCPE](ctx, c, "consultarDerivadosGranarios", "derivadoGranario")
}

// ConsultarLocalidadesProductor devuelve las localidades (campos) de un
// productor.
func (c *CPE) ConsultarLocalidadesProductor(ctx context.Context, cuit string) ([]LocalidadProductorCPE, error) {
	return listaCon[LocalidadProductorCPE](ctx, c, "consultarLocalidadesProductor", "localidad", porCUIT{cuit})
}

// ConsultarCategoriasSemillas devuelve las categorías de semillas.
func (c *CPE) ConsultarCategoriasSemillas(ctx context.Context) ([]CodigoDescripcion, error) {
	return lista[CodigoDescripcion](ctx, c, "consultarCategoriasSemillas", "categoria")
}

// ConsultarVariedadesSemillas devuelve las variedades de semillas de un grano,
// o todas si codGrano es 0.
func (c *CPE) ConsultarVariedadesSemillas(ctx context.Context, codGrano int) ([]VariedadSemillaCPE, error) {
	return listaDirecta[VariedadSemillaCPE](ctx, c, "consultarVariedadesSemillas", "variedad", porGrano{codGrano})
}

// ConsultarRenspa devuelve los RENSPA de un productor en una provincia.
func (c *CPE) ConsultarRenspa(ctx context.Context, cuit string, codProvincia int) ([]RenspaCPE, error) {
	return listaDirecta[RenspaCPE](ctx, c, "consultarRenspa", "renspa", renspaReq{cuit, codProvincia})
}

// ConsultarDomiciliosPorCUIT devuelve los domicilios de una CUIT, para
// [DomicilioPUC].
func (c *CPE) ConsultarDomiciliosPorCUIT(ctx context.Context, cuit string) ([]DomicilioCPE, error) {
	return listaDirecta[DomicilioCPE](ctx, c, "consultarDomiciliosPorCUIT", "domicilio", porCUIT{cuit})
}

// ConsultarTiposEmbalaje devuelve los tipos de embalaje, con sus unidades de
// medida.
func (c *CPE) ConsultarTiposEmbalaje(ctx context.Context) ([]TipoEmbalajeCPE, error) {
	return lista[TipoEmbalajeCPE](ctx, c, "consultarTiposEmbalaje", "tipoEmbalaje")
}

// ConsultarUnidadesMedida devuelve las unidades de medida.
func (c *CPE) ConsultarUnidadesMedida(ctx context.Context) ([]CodigoDescripcion, error) {
	return lista[CodigoDescripcion](ctx, c, "consultarUnidadesMedida", "unidadMedida")
}
