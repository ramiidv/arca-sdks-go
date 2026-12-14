package padron

import "github.com/ramiidv/arca-sdks-go/common"

// Las fechas (xs:dateTime) son textos, tal cual los envía ARCA. Los campos que
// no vinieron quedan en su valor cero; son punteros los que tienen un cero con
// significado, como la provincia 0 (Ciudad Autónoma de Buenos Aires).
//
// El orden de los campos es el del WSDL, que los ordena alfabéticamente.

// Metadata dice cuándo y en qué servidor procesó ARCA la consulta. Sirve para
// reportarle incidentes.
type Metadata struct {
	FechaHora string `xml:"fechaHora"`
	Servidor  string `xml:"servidor"`
}

// Lista es el resultado de una consulta que devuelve varios elementos.
type Lista[T any] struct {
	Items []T
	// Metadata es nil si ARCA no la informó.
	Metadata *Metadata
}

// Domicilio es un domicilio de la constancia o de A10.
type Domicilio struct {
	CodPostal            string            `xml:"codPostal"`
	DatoAdicional        string            `xml:"datoAdicional"`
	DescripcionProvincia string            `xml:"descripcionProvincia"`
	Direccion            string            `xml:"direccion"`
	IDProvincia          *common.Provincia `xml:"idProvincia"`
	Localidad            string            `xml:"localidad"`
	TipoDatoAdicional    string            `xml:"tipoDatoAdicional"`
	// TipoDomicilio es [DomicilioFiscal] o [DomicilioLegalReal].
	TipoDomicilio string `xml:"tipoDomicilio"`
}

// Actividad es una actividad económica de la constancia o de A4.
type Actividad struct {
	DescripcionActividad string `xml:"descripcionActividad"`
	IDActividad          string `xml:"idActividad" arca:"id,req"`
	Nomenclador          int    `xml:"nomenclador"`
	Orden                int    `xml:"orden"`
	// Periodo es el mes desde el que está vigente (YYYYMM), como en los demás
	// tipos.
	Periodo int `xml:"periodo"`
}

// Dependencia es la dependencia de ARCA del contribuyente en A4 y A10.
type Dependencia struct {
	DescripcionDependencia string `xml:"descripcionDependencia"`
	IDDependencia          int    `xml:"idDependencia"`
}

// --- Constancia de inscripción ---

// Constancia es la constancia de inscripción de un contribuyente.
//
// Si ARCA no puede emitirla entera, los datos vienen incompletos y
// ErrorConstancia, ErrorRegimenGeneral o ErrorMonotributo dicen por qué.
type Constancia struct {
	IDPersona string
	// TipoPersona es [TipoPersonaFisica] o [TipoPersonaJuridica].
	TipoPersona string
	TipoClave   string
	// EstadoClave es [EstadoClaveActivo] o [EstadoClaveInactivo].
	EstadoClave         string
	Nombre              string
	Apellido            string
	RazonSocial         string
	MesCierre           int
	FechaContratoSocial string
	FechaFallecimiento  string
	// EsSucesion es "SI" o "NO".
	EsSucesion      string
	DomicilioFiscal *Domicilio
	Dependencia     *DependenciaConstancia
	Caracterizacion []Caracterizacion
	// RegimenGeneral es nil si no está inscripto en ningún impuesto del régimen
	// general.
	RegimenGeneral *RegimenGeneral
	// Monotributo es nil si no es monotributista.
	Monotributo *Monotributo

	ErrorConstancia     *ErrorConstancia
	ErrorRegimenGeneral *ErrorRegimen
	ErrorMonotributo    *ErrorRegimen

	// Metadata es nil si ARCA no la informó. En [Client.Constancias] está en la
	// lista.
	Metadata *Metadata
}

// Impuestos devuelve los impuestos de los dos regímenes.
func (c *Constancia) Impuestos() []Impuesto {
	var out []Impuesto
	if c.RegimenGeneral != nil {
		out = append(out, c.RegimenGeneral.Impuestos...)
	}
	if c.Monotributo != nil {
		out = append(out, c.Monotributo.Impuestos...)
	}
	return out
}

// DependenciaConstancia es la dependencia de ARCA del contribuyente.
type DependenciaConstancia struct {
	CodPostal              string            `xml:"codPostal"`
	DescripcionDependencia string            `xml:"descripcionDependencia"`
	DescripcionProvincia   string            `xml:"descripcionProvincia"`
	Direccion              string            `xml:"direccion"`
	IDDependencia          int               `xml:"idDependencia"`
	IDProvincia            *common.Provincia `xml:"idProvincia"`
	Localidad              string            `xml:"localidad"`
}

// Caracterizacion es una característica del contribuyente (por ejemplo, "IVA
// ANUAL AGROPECUARIO").
type Caracterizacion struct {
	DescripcionCaracterizacion string `xml:"descripcionCaracterizacion"`
	FechaSolicitud             int    `xml:"fechaSolicitud"` // YYYYMMDD
	IDCaracterizacion          int    `xml:"idCaracterizacion" arca:"req"`
	Periodo                    int    `xml:"periodo"`
}

// Impuesto es un impuesto de la constancia.
type Impuesto struct {
	DescripcionImpuesto string `xml:"descripcionImpuesto"`
	// EstadoImpuesto es el código del estado ("AC": activo).
	EstadoImpuesto string     `xml:"estadoImpuesto"`
	IDImpuesto     ImpuestoID `xml:"idImpuesto" arca:"req"`
	Motivo         string     `xml:"motivo"`
	Periodo        int        `xml:"periodo"`
}

// Categoria es la de autónomos o la de monotributo.
type Categoria struct {
	DescripcionCategoria string     `xml:"descripcionCategoria"`
	IDCategoria          int        `xml:"idCategoria" arca:"req"`
	IDImpuesto           ImpuestoID `xml:"idImpuesto"`
	Periodo              int        `xml:"periodo"`
}

// Regimen es un régimen de retención, percepción o información.
type Regimen struct {
	DescripcionRegimen string     `xml:"descripcionRegimen"`
	IDImpuesto         ImpuestoID `xml:"idImpuesto"`
	IDRegimen          int        `xml:"idRegimen" arca:"req"`
	Periodo            int        `xml:"periodo"`
	TipoRegimen        string     `xml:"tipoRegimen"`
}

// RegimenGeneral son los datos de la constancia en el régimen general (IVA,
// ganancias, autónomos, etc.).
type RegimenGeneral struct {
	Actividades       []Actividad `xml:"actividad"`
	CategoriaAutonomo *Categoria  `xml:"categoriaAutonomo"`
	Impuestos         []Impuesto  `xml:"impuesto"`
	Regimenes         []Regimen   `xml:"regimen"`
}

// Monotributo son los datos de la constancia en el monotributo.
type Monotributo struct {
	Actividades             []Actividad `xml:"actividad"`
	ActividadMonotributista *Actividad  `xml:"actividadMonotributista"`
	Categoria               *Categoria  `xml:"categoriaMonotributo"`
	// ComponentesDeSociedad son los de una sociedad monotributista.
	ComponentesDeSociedad []ComponenteSociedad `xml:"componenteDeSociedad"`
	Impuestos             []Impuesto           `xml:"impuesto"`
}

// ComponenteSociedad es un integrante de una sociedad monotributista.
type ComponenteSociedad struct {
	ApellidoPersonaAsociada    string `xml:"apellidoPersonaAsociada"`
	FfRelacion                 string `xml:"ffRelacion"`
	FfVencimiento              string `xml:"ffVencimiento"`
	IDPersonaAsociada          string `xml:"idPersonaAsociada" arca:"id"`
	NombrePersonaAsociada      string `xml:"nombrePersonaAsociada"`
	RazonSocialPersonaAsociada string `xml:"razonSocialPersonaAsociada"`
	TipoComponente             string `xml:"tipoComponente"`
}

// ErrorConstancia dice por qué ARCA no pudo emitir la constancia (por ejemplo,
// porque la CUIT está limitada).
type ErrorConstancia struct {
	Apellido  string   `xml:"apellido"`
	Errores   []string `xml:"error"`
	IDPersona string   `xml:"idPersona" arca:"id"`
	Nombre    string   `xml:"nombre"`
}

// ErrorRegimen dice por qué ARCA no pudo informar los datos de un régimen.
type ErrorRegimen struct {
	Errores []string `xml:"error"`
	Mensaje string   `xml:"mensaje"`
}

// datosGenerales son los datos generales de la constancia.
type datosGenerales struct {
	Apellido            string                 `xml:"apellido"`
	Caracterizacion     []Caracterizacion      `xml:"caracterizacion"`
	Dependencia         *DependenciaConstancia `xml:"dependencia"`
	DomicilioFiscal     *Domicilio             `xml:"domicilioFiscal"`
	EsSucesion          string                 `xml:"esSucesion"`
	EstadoClave         string                 `xml:"estadoClave"`
	FechaContratoSocial string                 `xml:"fechaContratoSocial"`
	FechaFallecimiento  string                 `xml:"fechaFallecimiento"`
	IDPersona           string                 `xml:"idPersona" arca:"id"`
	MesCierre           int                    `xml:"mesCierre"`
	Nombre              string                 `xml:"nombre"`
	RazonSocial         string                 `xml:"razonSocial"`
	TipoClave           string                 `xml:"tipoClave"`
	TipoPersona         string                 `xml:"tipoPersona"`
}

// constanciaReturn es la respuesta de getPersona_v2.
type constanciaReturn struct {
	constanciaResp
	Metadata *Metadata `xml:"metadata"`
}

// constanciaListReturn es la respuesta de getPersonaList_v2, sin sus personas:
// se leen de a una para que una inválida no haga fallar a las demás.
type constanciaListReturn struct {
	Metadata *Metadata `xml:"metadata"`
}

// constanciaResp es una persona de la constancia.
type constanciaResp struct {
	DatosGenerales      *datosGenerales  `xml:"datosGenerales"`
	DatosMonotributo    *Monotributo     `xml:"datosMonotributo"`
	DatosRegimenGeneral *RegimenGeneral  `xml:"datosRegimenGeneral"`
	ErrorConstancia     *ErrorConstancia `xml:"errorConstancia"`
	ErrorMonotributo    *ErrorRegimen    `xml:"errorMonotributo"`
	ErrorRegimenGeneral *ErrorRegimen    `xml:"errorRegimenGeneral"`
}

// --- A4, A10 y A13 ---

// personaReturn es la respuesta de getPersona en A4, A10 y A13.
type personaReturn[T any] struct {
	Metadata *Metadata `xml:"metadata"`
	Persona  T         `xml:"persona" arca:"req"`
}

// DomicilioA4 es un domicilio de A4.
type DomicilioA4 struct {
	CodPostal            string            `xml:"codPostal"`
	DatoAdicional        string            `xml:"datoAdicional"`
	DescripcionProvincia string            `xml:"descripcionProvincia"`
	Direccion            string            `xml:"direccion"`
	IDProvincia          *common.Provincia `xml:"idProvincia"`
	Localidad            string            `xml:"localidad"`
	Orden                int               `xml:"orden"`
	TipoDatoAdicional    string            `xml:"tipoDatoAdicional"`
	// TipoDomicilio es [DomicilioFiscal], [DomicilioLegalReal] o
	// [DomicilioLocales].
	TipoDomicilio string `xml:"tipoDomicilio"`
}

// ImpuestoA4 es un impuesto de A4.
type ImpuestoA4 struct {
	DescripcionImpuesto string `xml:"descripcionImpuesto"`
	DiaPeriodo          int    `xml:"diaPeriodo"`
	// Estado es ACTIVO, ACTIVO EN TRAMITE, BAJA PROVISORIA, BAJA DEFINITIVA,
	// EXENTO, EXENTO EN TRAMITE o NO APORTANTE.
	Estado        string     `xml:"estado"`
	FfInscripcion string     `xml:"ffInscripcion"`
	IDImpuesto    ImpuestoID `xml:"idImpuesto" arca:"req"`
	Periodo       int        `xml:"periodo"`
}

// CategoriaA4 es una categoría de autónomos o de monotributo de A4.
type CategoriaA4 struct {
	DescripcionCategoria string     `xml:"descripcionCategoria"`
	Estado               string     `xml:"estado"`
	IDCategoria          int        `xml:"idCategoria" arca:"req"`
	IDImpuesto           ImpuestoID `xml:"idImpuesto"`
	Periodo              int        `xml:"periodo"`
}

// RegimenA4 es un régimen de A4.
type RegimenA4 struct {
	DescripcionRegimen string     `xml:"descripcionRegimen"`
	DiaPeriodo         int        `xml:"diaPeriodo"`
	Estado             string     `xml:"estado"`
	IDImpuesto         ImpuestoID `xml:"idImpuesto"`
	IDRegimen          int        `xml:"idRegimen" arca:"req"`
	Periodo            int        `xml:"periodo"`
	TipoRegimen        string     `xml:"tipoRegimen"`
}

// RelacionA4 es la relación con otra persona (por ejemplo, de un socio).
type RelacionA4 struct {
	FfRelacion        string `xml:"ffRelacion"`
	FfVencimiento     string `xml:"ffVencimiento"`
	IDPersona         string `xml:"idPersona" arca:"id,req"`
	IDPersonaAsociada string `xml:"idPersonaAsociada" arca:"id"`
	SubtipoRelacion   string `xml:"subtipoRelacion"`
	TipoRelacion      string `xml:"tipoRelacion"`
}

// EmailA4 es un correo electrónico declarado.
type EmailA4 struct {
	Direccion string `xml:"direccion" arca:"req,minLen=1"`
	Estado    string `xml:"estado"`
	TipoEmail string `xml:"tipoEmail"`
}

// TelefonoA4 es un teléfono declarado.
type TelefonoA4 struct {
	Numero       string `xml:"numero" arca:"id,req"`
	TipoLinea    string `xml:"tipoLinea"`
	TipoTelefono string `xml:"tipoTelefono"`
}

// PersonaA4 son los datos completos de un contribuyente.
type PersonaA4 struct {
	Actividades               []Actividad   `xml:"actividad"`
	Apellido                  string        `xml:"apellido"`
	CantidadSociosEmpresaMono int           `xml:"cantidadSociosEmpresaMono"`
	Categorias                []CategoriaA4 `xml:"categoria"`
	// ClavesInactivasAsociadas son las CUIT o CUIL anteriores.
	ClavesInactivasAsociadas []string      `xml:"claveInactivaAsociada" arca:"id"`
	Dependencia              *Dependencia  `xml:"dependencia"`
	Domicilios               []DomicilioA4 `xml:"domicilio"`
	Emails                   []EmailA4     `xml:"email"`
	// EstadoClave es [EstadoClaveActivo] o [EstadoClaveInactivo].
	EstadoClave               string       `xml:"estadoClave"`
	FechaContratoSocial       string       `xml:"fechaContratoSocial"`
	FechaFallecimiento        string       `xml:"fechaFallecimiento"`
	FechaInscripcion          string       `xml:"fechaInscripcion"`
	FechaJubilado             string       `xml:"fechaJubilado"`
	FechaNacimiento           string       `xml:"fechaNacimiento"`
	FechaVencimientoMigracion string       `xml:"fechaVencimientoMigracion"`
	FormaJuridica             string       `xml:"formaJuridica"`
	IDPersona                 string       `xml:"idPersona" arca:"id,req"`
	Impuestos                 []ImpuestoA4 `xml:"impuesto"`
	LeyJubilacion             int          `xml:"leyJubilacion"`
	LocalidadInscripcion      string       `xml:"localidadInscripcion"`
	MesCierre                 int          `xml:"mesCierre"`
	Nombre                    string       `xml:"nombre"`
	NumeroDocumento           string       `xml:"numeroDocumento"`
	NumeroInscripcion         string       `xml:"numeroInscripcion"`
	OrganismoInscripcion      string       `xml:"organismoInscripcion"`
	OrganismoOriginante       string       `xml:"organismoOriginante"`
	PorcentajeCapitalNacional *float64     `xml:"porcentajeCapitalNacional" arca:"dec=2"`
	ProvinciaInscripcion      string       `xml:"provinciaInscripcion"`
	RazonSocial               string       `xml:"razonSocial"`
	Regimenes                 []RegimenA4  `xml:"regimen"`
	Relaciones                []RelacionA4 `xml:"relacion"`
	Sexo                      string       `xml:"sexo"`
	Telefonos                 []TelefonoA4 `xml:"telefono"`
	TipoClave                 string       `xml:"tipoClave"`
	TipoDocumento             string       `xml:"tipoDocumento"`
	TipoOrganismoOriginante   string       `xml:"tipoOrganismoOriginante"`
	// TipoPersona es [TipoPersonaFisica] o [TipoPersonaJuridica].
	TipoPersona    string `xml:"tipoPersona" arca:"req,minLen=1"`
	TipoResidencia string `xml:"tipoResidencia"`

	// Metadata es nil si ARCA no la informó.
	Metadata *Metadata `xml:"-"`
}

// PersonaA10 son los datos básicos de un contribuyente.
type PersonaA10 struct {
	Apellido string `xml:"apellido"`
	// ClavesInactivasAsociadas son las CUIT o CUIL anteriores.
	ClavesInactivasAsociadas      []string     `xml:"claveInactivaAsociada" arca:"id"`
	Dependencia                   *Dependencia `xml:"dependencia"`
	DescripcionActividadPrincipal string       `xml:"descripcionActividadPrincipal"`
	Domicilios                    []Domicilio  `xml:"domicilio"`
	// EstadoClave es [EstadoClaveActivo] o [EstadoClaveInactivo].
	EstadoClave          string `xml:"estadoClave"`
	IDActividadPrincipal string `xml:"idActividadPrincipal" arca:"id"`
	IDPersona            string `xml:"idPersona" arca:"id,req"`
	Nombre               string `xml:"nombre"`
	NumeroDocumento      string `xml:"numeroDocumento"`
	RazonSocial          string `xml:"razonSocial"`
	TipoClave            string `xml:"tipoClave"`
	TipoDocumento        string `xml:"tipoDocumento"`
	// TipoPersona es [TipoPersonaFisica] o [TipoPersonaJuridica].
	TipoPersona string `xml:"tipoPersona" arca:"req,minLen=1"`

	// Metadata es nil si ARCA no la informó.
	Metadata *Metadata `xml:"-"`
}

// DomicilioA13 es un domicilio de A13.
type DomicilioA13 struct {
	Calle                string `xml:"calle"`
	CodigoPostal         string `xml:"codigoPostal"`
	DatoAdicional        string `xml:"datoAdicional"`
	DescripcionProvincia string `xml:"descripcionProvincia"`
	// Direccion es la dirección completa, con el número.
	Direccion         string            `xml:"direccion"`
	EstadoDomicilio   string            `xml:"estadoDomicilio"`
	IDProvincia       *common.Provincia `xml:"idProvincia"`
	Localidad         string            `xml:"localidad"`
	Manzana           string            `xml:"manzana"`
	Numero            int               `xml:"numero"`
	OficinaDptoLocal  string            `xml:"oficinaDptoLocal"`
	Piso              string            `xml:"piso"`
	Sector            string            `xml:"sector"`
	TipoDatoAdicional string            `xml:"tipoDatoAdicional"`
	// TipoDomicilio es [DomicilioFiscal] o [DomicilioLegalReal].
	TipoDomicilio string `xml:"tipoDomicilio"`
	Torre         string `xml:"torre"`
}

// PersonaA13 son los datos básicos de un contribuyente.
type PersonaA13 struct {
	Apellido string `xml:"apellido"`
	// ClavesInactivasAsociadas son las CUIT o CUIL anteriores.
	ClavesInactivasAsociadas      []string       `xml:"claveInactivaAsociada" arca:"id"`
	DescripcionActividadPrincipal string         `xml:"descripcionActividadPrincipal"`
	Domicilios                    []DomicilioA13 `xml:"domicilio"`
	// EstadoClave es [EstadoClaveActivo] o [EstadoClaveInactivo].
	EstadoClave               string `xml:"estadoClave"`
	FechaContratoSocial       string `xml:"fechaContratoSocial"`
	FechaFallecimiento        string `xml:"fechaFallecimiento"`
	FechaNacimiento           string `xml:"fechaNacimiento"`
	FormaJuridica             string `xml:"formaJuridica"`
	IDActividadPrincipal      string `xml:"idActividadPrincipal" arca:"id"`
	IDPersona                 string `xml:"idPersona" arca:"id,req"`
	MesCierre                 int    `xml:"mesCierre"`
	Nombre                    string `xml:"nombre"`
	NumeroDocumento           string `xml:"numeroDocumento"`
	PeriodoActividadPrincipal int    `xml:"periodoActividadPrincipal"`
	RazonSocial               string `xml:"razonSocial"`
	TipoClave                 string `xml:"tipoClave"`
	TipoDocumento             string `xml:"tipoDocumento"`
	// TipoPersona es [TipoPersonaFisica] o [TipoPersonaJuridica].
	TipoPersona string `xml:"tipoPersona" arca:"req,minLen=1"`

	// Metadata es nil si ARCA no la informó.
	Metadata *Metadata `xml:"-"`
}

// idPersonaListReturn es la respuesta de getIdPersonaListByDocumento.
type idPersonaListReturn struct {
	IDPersona []string  `xml:"idPersona" arca:"id"`
	Metadata  *Metadata `xml:"metadata"`
}

// --- A100 ---

// Atributo es un dato adicional de un [Parametro].
type Atributo struct {
	Nombre string `xml:"name" arca:"req,minLen=1"`
	Valor  string `xml:"value"`
}

// Parametro es un registro de una tabla de A100.
type Parametro struct {
	Atributos   []Atributo `xml:"attributeList"`
	Descripcion string     `xml:"description"`
	ID          string     `xml:"id" arca:"str,req,minLen=1"`
}

type parameterCollectionReturn struct {
	Metadata  *Metadata           `xml:"metadata"`
	Coleccion parameterCollection `xml:"parameterCollection" arca:"req"`
}

type parameterCollection struct {
	Nombre     string      `xml:"name"`
	Parametros []Parametro `xml:"parameterList"`
}
