package agro

// TipoCPE es el tipo de una carta de porte.
type TipoCPE int

// Tipos de carta de porte. Los terminados en DG son de derivados granarios.
const (
	TipoCPEAutomotor           TipoCPE = 74
	TipoCPEFerroviaria         TipoCPE = 75
	TipoCPEAutomotorFleteCorto TipoCPE = 274
	TipoCPEAutomotorDG         TipoCPE = 284
	TipoCPEFerroviariaDG       TipoCPE = 285
	TipoCPEEmisionDestinoDG    TipoCPE = 286
	// TipoCPEDuctosDG es "otros medios terrestres".
	TipoCPEDuctosDG TipoCPE = 287
)

// EstadoCPE es el estado de una carta de porte.
type EstadoCPE string

// Estados de una carta de porte.
const (
	EstadoActiva                       EstadoCPE = "AC"
	EstadoAnulada                      EstadoCPE = "AN"
	EstadoBorrador                     EstadoCPE = "BR"
	EstadoActivaConArribo              EstadoCPE = "CF"
	EstadoConfirmada                   EstadoCPE = "CN"
	EstadoActivaConContingencia        EstadoCPE = "CO"
	EstadoDesactivada                  EstadoCPE = "DE"
	EstadoRechazada                    EstadoCPE = "RE"
	EstadoPendienteAceptacionProductor EstadoCPE = "PA"
	EstadoAnuladaProductor             EstadoCPE = "AP"
	EstadoDescargadoEnDestino          EstadoCPE = "DD"
	EstadoPendienteEmision             EstadoCPE = "PE"
	EstadoInactiva                     EstadoCPE = "IN"
	EstadoPendienteAceptacionOrigen    EstadoCPE = "PO"
)

var descripcionesEstado = map[EstadoCPE]string{
	EstadoActiva:                       "Activa",
	EstadoAnulada:                      "Anulada",
	EstadoBorrador:                     "Borrador",
	EstadoActivaConArribo:              "Activa con confirmación de arribo",
	EstadoConfirmada:                   "Confirmada",
	EstadoActivaConContingencia:        "Activa con contingencia",
	EstadoDesactivada:                  "Desactivada",
	EstadoRechazada:                    "Rechazada",
	EstadoPendienteAceptacionProductor: "Pendiente de aceptación por el productor",
	EstadoAnuladaProductor:             "Anulación por el productor",
	EstadoDescargadoEnDestino:          "Descargado en destino",
	EstadoPendienteEmision:             "Pendiente de emisión",
	EstadoInactiva:                     "Inactiva",
	EstadoPendienteAceptacionOrigen:    "Pendiente de aceptación por el origen",
}

// Descripcion devuelve el nombre del estado, o el código si no es uno conocido.
func (e EstadoCPE) Descripcion() string {
	if d, ok := descripcionesEstado[e]; ok {
		return d
	}
	return string(e)
}

// AnularCUIT quita la CUIT que tiene la carta de porte. Va en una CUIT opcional de
// una edición con PreservarIntervinientes.
const AnularCUIT = "anular"

// SiNo es "S" o "N". Vacío es que no se informa.
type SiNo string

// Valores de [SiNo].
const (
	Si SiNo = "S"
	No SiNo = "N"
)

// Grado es el grado de un grano.
type Grado string

// Grados. G1 a G3 no llevan valor; los demás, sí.
const (
	GradoG1 Grado = "G1"
	GradoG2 Grado = "G2"
	GradoG3 Grado = "G3"
	GradoFG Grado = "FG"
	GradoF1 Grado = "F1"
	GradoF2 Grado = "F2"
	GradoF3 Grado = "F3"
)

// TipoCertificado es el tipo de una certificación de granos.
type TipoCertificado string

// Tipos de certificado.
const (
	CertificadoPrimaria      TipoCertificado = "P"
	CertificadoRetiro        TipoCertificado = "R"
	CertificadoTransferencia TipoCertificado = "T"
	CertificadoPreexistente  TipoCertificado = "E"
)

// CertificadoElectronico es el único tipo de certificado de depósito que se
// puede liquidar.
const CertificadoElectronico = "332"

// SinCorredor es la CUIT del corredor si no interviene ninguno, en
// [CabeceraCG] y en [LSGAjustarXContratoParams].
const SinCorredor = "0"
