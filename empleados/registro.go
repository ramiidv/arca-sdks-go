package empleados

import (
	"slices"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Movimiento es el código de movimiento de un registro.
type Movimiento string

// Códigos de movimiento del manual. El manual no describe NA ni NB: se escriben
// tal cual, con [Archivo.Novedad].
const (
	MovimientoAlta         Movimiento = "AT"
	MovimientoBaja         Movimiento = "BT"
	MovimientoModificacion Movimiento = "MR"
	MovimientoNA           Movimiento = "NA"
	MovimientoNB           Movimiento = "NB"
)

const listaMovimientos = "AT, BT, MR, NA, NB"

func (m Movimiento) valido() bool {
	switch m {
	case MovimientoAlta, MovimientoBaja, MovimientoModificacion, MovimientoNA, MovimientoNB:
		return true
	}
	return false
}

// Registro son los datos de una relación laboral. El valor cero de un campo
// indica que no se informa.
//
// Los códigos numéricos son strings de dígitos, y se completan con ceros a la
// izquierda: "8" y "008" son la misma modalidad de contrato. Las tablas de
// códigos se consultan en Simplificación Registral ("Ver tablas informativas de
// códigos"), con clave fiscal.
type Registro struct {
	// Movimiento lo completan [Archivo.Alta], [Archivo.Baja] y
	// [Archivo.Modificacion].
	Movimiento Movimiento
	// CUIL del trabajador, con o sin guiones.
	CUIL string
	// TrabajadorAgropecuario es la marca de trabajador agropecuario (1 carácter).
	// El manual no dice qué valor lleva: se escribe tal cual.
	TrabajadorAgropecuario string
	// ModalidadContrato es el código de modalidad de contrato (3 dígitos).
	ModalidadContrato string
	// FechaInicio de la relación laboral. Es obligatoria en todos los
	// movimientos. En un alta puede ser hasta 90 días posterior a la fecha en que
	// se comunica.
	FechaInicio common.Fecha
	// FechaFin de la relación laboral. En una baja es la fecha de baja. En un
	// alta es obligatoria si el contrato es a plazo fijo, y ARCA la rechaza si es
	// por tiempo indeterminado.
	FechaFin common.Fecha
	// ObraSocial es el código de obra social (RNOS, 6 dígitos).
	ObraSocial string
	// SituacionRevista es el código de situación de revista (2 dígitos).
	SituacionRevista string
	// FechaTelegramaRenuncia es la de recepción del telegrama de renuncia.
	FechaTelegramaRenuncia common.Fecha
	// Retribucion es la retribución pactada en pesos, con 2 decimales como
	// máximo; nil si no se informa.
	Retribucion *float64
	// ModalidadLiquidacion es el código de modalidad de liquidación (1 dígito).
	ModalidadLiquidacion string
	// Sucursal es el código del domicilio de desempeño (5 dígitos).
	Sucursal string
	// Actividad es la del domicilio de desempeño (6 dígitos).
	Actividad string
	// Puesto desempeñado (hasta 4 caracteres).
	Puesto string
	// Rectificacion va de "0" a "5"; si no se informa, se escribe 0.
	Rectificacion string
	// CCT es el código de convenio colectivo de trabajo (hasta 10 caracteres).
	// "9999/99" es excluido de convenio.
	CCT string
	// CategoriaProfesional es el código de categoría profesional (6 dígitos).
	CategoriaProfesional string
	// TipoServicio es el código de tipo de servicio (3 dígitos).
	TipoServicio string
	// FechaSuspensionServiciosTemporarios es la de suspensión de los servicios
	// temporarios.
	FechaSuspensionServiciosTemporarios common.Fecha
	// NumeroFormularioAgropecuario tiene hasta 10 dígitos.
	NumeroFormularioAgropecuario string
	// MarcaCovidTipoContratoCCG es la marca de trabajador licenciado por COVID o
	// el tipo de contrato CCG, de "0" a "9"; si no se informa, se escribe 0.
	MarcaCovidTipoContratoCCG string
}

// valores devuelve el valor de cada campo, en el orden de diseno.
func (r Registro) valores() []any {
	return []any{
		"01", r.Movimiento, r.CUIL, r.TrabajadorAgropecuario, r.ModalidadContrato, r.FechaInicio, r.FechaFin,
		r.ObraSocial, r.SituacionRevista, r.FechaTelegramaRenuncia, r.Retribucion, r.ModalidadLiquidacion,
		r.Sucursal, r.Actividad, r.Puesto, r.Rectificacion, r.CCT, r.CategoriaProfesional, r.TipoServicio,
		r.FechaSuspensionServiciosTemporarios, r.NumeroFormularioAgropecuario, r.MarcaCovidTipoContratoCCG,
	}
}

// TipoCampo es el tipo de un campo del registro.
type TipoCampo string

// Tipos de campo.
const (
	TipoNumerico     TipoCampo = "N"
	TipoAlfanumerico TipoCampo = "A"
	TipoFecha        TipoCampo = "F" // AAAA/MM/DD
)

// Campo es un campo del diseño de registro. Las posiciones se cuentan desde 1 y
// Hasta está incluida.
type Campo struct {
	// Nombre es el que usan los errores (por ejemplo, "fechaInicio").
	Nombre string
	// Descripcion es la del manual.
	Descripcion  string
	Desde, Hasta int
	Tipo         TipoCampo
}

// Longitud devuelve cuántas posiciones ocupa el campo.
func (c Campo) Longitud() int { return c.Hasta - c.Desde + 1 }

// Campos con un tratamiento propio.
const (
	campoCUIL          = "cuil"
	campoFechaInicio   = "fechaInicio"
	campoFechaFin      = "fechaFin"
	campoRectificacion = "rectificacion"
	campoMarca         = "marcaCovidTipoContratoCCG"
)

// diseno es el registro tipo 01 del Manual de Ayuda de Simplificación Registral
// (ARCA, feb. 2025, pág. 24).
var diseno = []Campo{
	{"tipoRegistro", "Tipo de registro", 1, 2, TipoNumerico},
	{"movimiento", "Código de movimiento", 3, 4, TipoAlfanumerico},
	{campoCUIL, "Cuil del empleado", 5, 15, TipoNumerico},
	{"trabajadorAgropecuario", "Marca de trabajador agropecuario", 16, 16, TipoAlfanumerico},
	{"modalidadContrato", "Modalidad de contrato", 17, 19, TipoNumerico},
	{campoFechaInicio, "Fecha de inicio de rel. laboral", 20, 29, TipoFecha},
	{campoFechaFin, "Fecha de fin de rel. laboral", 30, 39, TipoFecha},
	{"obraSocial", "Código obra social", 40, 45, TipoNumerico},
	{"situacionRevista", "Código de situación de revista", 46, 47, TipoNumerico},
	{"fechaTelegramaRenuncia", "Fecha recepción telegrama de renuncia", 48, 57, TipoFecha},
	{"retribucion", "Retribución pactada", 58, 72, TipoNumerico},
	{"modalidadLiquidacion", "Modalidad de liquidación", 73, 73, TipoNumerico},
	{"sucursal", "Sucursal - Domicilio de desempeño", 74, 78, TipoNumerico},
	{"actividad", "Actividad en el domicilio de desempeño", 79, 84, TipoNumerico},
	{"puesto", "Puesto desempeñado", 85, 88, TipoAlfanumerico},
	{campoRectificacion, "Rectificación", 89, 90, TipoNumerico},
	{"cct", "Código de Convenio Colectivo de Trabajo", 91, 100, TipoAlfanumerico},
	{"categoriaProfesional", "Categoría profesional", 101, 106, TipoNumerico},
	{"tipoServicio", "Tipo de servicio", 107, 109, TipoNumerico},
	{"fechaSuspensionServiciosTemporarios", "Fecha de suspensión servicios temporarios", 110, 119, TipoFecha},
	{"numeroFormularioAgropecuario", "Número formulario agropecuario", 120, 129, TipoNumerico},
	{campoMarca, "Marca de trabajador licenciado por COVID / Tipo de contrato CCG", 130, 130, TipoNumerico},
}

// Diseno devuelve los campos del registro, en orden: 130 posiciones en total.
func Diseno() []Campo { return slices.Clone(diseno) }
