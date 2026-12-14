package sire

// TipoComprobante es el tipo del comprobante que respalda la retención (tabla
// TIPO_COMPROBANTE del manual). No son los códigos de la factura electrónica.
type TipoComprobante int

// Tipos de comprobante. Los "ajuste negativo" y "negativa" admiten un importe
// negativo.
const (
	Factura         TipoComprobante = 1
	Recibo          TipoComprobante = 2
	NotaCredito     TipoComprobante = 3
	NotaDebito      TipoComprobante = 4
	OtroComprobante TipoComprobante = 5
	OrdenDePago     TipoComprobante = 6
	// EscrituraPublica y Factura16Digitos llevan un número de hasta 16
	// caracteres.
	EscrituraPublica TipoComprobante = 9
	Factura16Digitos TipoComprobante = 11

	// Liquidaciones de servicios públicos, de clase A y B.
	LiquidacionServiciosPublicosA         TipoComprobante = 17
	LiquidacionServiciosPublicosB         TipoComprobante = 18
	LiquidacionServiciosPublicosANegativa TipoComprobante = 19
	LiquidacionServiciosPublicosBNegativa TipoComprobante = 20

	// Sector pecuario. CVLP es la cuenta de venta y líquido producto.
	CVLPAPecuario                                   TipoComprobante = 27
	CVLPAPecuarioAjusteNegativo                     TipoComprobante = 28
	CVLPBPecuario                                   TipoComprobante = 29
	CVLPBPecuarioAjusteNegativo                     TipoComprobante = 30
	LiquidacionCompraAPecuario                      TipoComprobante = 31
	LiquidacionCompraAPecuarioAjusteNegativo        TipoComprobante = 32
	LiquidacionCompraDirectaAPecuario               TipoComprobante = 35
	LiquidacionCompraDirectaAPecuarioAjusteNegativo TipoComprobante = 36
	LiquidacionCompraDirectaBPecuario               TipoComprobante = 37
	LiquidacionCompraDirectaBPecuarioAjusteNegativo TipoComprobante = 38

	// Granos. Llevan COE en lugar de número de comprobante.
	LiquidacionPrimariaGranos               TipoComprobante = 45
	LiquidacionPrimariaGranosAjusteNegativo TipoComprobante = 46
	LiquidacionSecundariaGranos             TipoComprobante = 63

	// Compra de caña de azúcar.
	LiquidacionCanaAzucarA               TipoComprobante = 47
	LiquidacionCanaAzucarAAjusteNegativo TipoComprobante = 48

	// Sector avícola.
	CVLPBAvicola                                   TipoComprobante = 49
	CVLPBAvicolaAjusteNegativo                     TipoComprobante = 50
	LiquidacionCompraDirectaBAvicola               TipoComprobante = 53
	LiquidacionCompraDirectaBAvicolaAjusteNegativo TipoComprobante = 54
	LiquidacionCrianzaPollosB                      TipoComprobante = 57
	LiquidacionCrianzaPollosBAjusteNegativo        TipoComprobante = 58

	// Liquidación única comercial impositiva.
	LiquidacionUnicaComercialImpositiva TipoComprobante = 64
	NotaCreditoLiquidacionUnica         TipoComprobante = 65
	NotaDebitoLiquidacionUnica          TipoComprobante = 66
)

// reglasTipo es lo que pide el manual (3.2.1, 3.2.2 y 5.3) para un tipo de
// comprobante.
type reglasTipo struct {
	// largo es el máximo de caracteres del número; 0, si el formato es
	// 99999-99999999.
	largo int
	cae   bool
	// coe: se identifica con el COE y no lleva número.
	coe bool
	// negativo: admite un importe negativo.
	negativo bool
	// original: exige los datos del certificado original.
	original bool
	// mismaFecha: la fecha del comprobante es la de la retención.
	mismaFecha bool
}

var (
	conNumero  = reglasTipo{}
	conCAE     = reglasTipo{cae: true}
	ajuste     = reglasTipo{negativo: true, original: true, mismaFecha: true}
	ajusteCAE  = reglasTipo{cae: true, negativo: true, original: true, mismaFecha: true}
	numero16   = reglasTipo{largo: 16}
	tablaTipos = map[TipoComprobante]reglasTipo{
		Factura:          conNumero,
		Recibo:           conNumero,
		NotaCredito:      {original: true, mismaFecha: true},
		NotaDebito:       conNumero,
		OtroComprobante:  numero16,
		OrdenDePago:      {largo: 12},
		EscrituraPublica: numero16,
		Factura16Digitos: numero16,

		LiquidacionServiciosPublicosA:         conNumero,
		LiquidacionServiciosPublicosB:         conNumero,
		LiquidacionServiciosPublicosANegativa: ajuste,
		LiquidacionServiciosPublicosBNegativa: ajuste,

		CVLPAPecuario:                                   conCAE,
		CVLPAPecuarioAjusteNegativo:                     ajusteCAE,
		CVLPBPecuario:                                   conCAE,
		CVLPBPecuarioAjusteNegativo:                     ajusteCAE,
		LiquidacionCompraAPecuario:                      conCAE,
		LiquidacionCompraAPecuarioAjusteNegativo:        ajusteCAE,
		LiquidacionCompraDirectaAPecuario:               conCAE,
		LiquidacionCompraDirectaAPecuarioAjusteNegativo: ajusteCAE,
		LiquidacionCompraDirectaBPecuario:               conCAE,
		LiquidacionCompraDirectaBPecuarioAjusteNegativo: ajusteCAE,

		LiquidacionPrimariaGranos:               {coe: true, mismaFecha: true},
		LiquidacionPrimariaGranosAjusteNegativo: {coe: true, negativo: true, original: true, mismaFecha: true},
		LiquidacionSecundariaGranos:             {coe: true},

		LiquidacionCanaAzucarA:               conCAE,
		LiquidacionCanaAzucarAAjusteNegativo: ajusteCAE,

		CVLPBAvicola:                                   conCAE,
		CVLPBAvicolaAjusteNegativo:                     ajusteCAE,
		LiquidacionCompraDirectaBAvicola:               conCAE,
		LiquidacionCompraDirectaBAvicolaAjusteNegativo: ajusteCAE,
		LiquidacionCrianzaPollosB:                      conCAE,
		LiquidacionCrianzaPollosBAjusteNegativo:        ajusteCAE,

		LiquidacionUnicaComercialImpositiva: conCAE,
		NotaCreditoLiquidacionUnica:         {cae: true, original: true, mismaFecha: true},
		NotaDebitoLiquidacionUnica:          {cae: true, original: true},
	}
)

// LlevaCAE dice si el tipo exige [Certificado].CAE. En los demás no va.
func (t TipoComprobante) LlevaCAE() bool { return tablaTipos[t].cae }

// LlevaCOE dice si el tipo se identifica con [Certificado].COE en lugar de
// NumeroComprobante: son las liquidaciones de granos.
func (t TipoComprobante) LlevaCOE() bool { return tablaTipos[t].coe }

// LlevaCertificadoOriginal dice si el tipo exige los datos del certificado
// original. En [LiquidacionPrimariaGranos] son opcionales, y devuelve false.
func (t TipoComprobante) LlevaCertificadoOriginal() bool { return tablaTipos[t].original }

// Condicion es la condición del sujeto retenido frente al IVA (tabla CONDICION).
type Condicion int

// Condiciones.
const (
	Inscripto      Condicion = 1
	NoInscripto    Condicion = 2
	NoCategorizado Condicion = 3
)

// CondicionesDeRegimen devuelve las condiciones que admite un régimen (tabla
// REGIMEN_CONDICION del manual), o nil si no está en la tabla. En los regímenes
// de la tabla, [Certificado].Condicion es obligatoria.
func CondicionesDeRegimen(regimen int) []Condicion {
	switch regimen {
	case 208, 209, 210, 211, 212, 214, 215, 216, 217, 218, 219, 225, 252, 253, 257, 258, 260, 261, 280,
		703, 704, 705, 706, 707, 708:
		return []Condicion{Inscripto, NoCategorizado}
	case 686, 687, 688, 831:
		return []Condicion{Inscripto, NoInscripto, NoCategorizado}
	case 867, 883:
		return []Condicion{NoInscripto, NoCategorizado}
	}
	return nil
}

// MotivoAnulacion es el motivo de una anulación (tabla MOTIVO_DE_ANULACION).
type MotivoAnulacion int

// Motivos de anulación.
const (
	MotivoCUITErronea       MotivoAnulacion = 1 // la del sujeto retenido
	MotivoFechaErronea      MotivoAnulacion = 2 // la de la retención
	MotivoRegimenIncorrecto MotivoAnulacion = 3
	MotivoOtros             MotivoAnulacion = 4
)
