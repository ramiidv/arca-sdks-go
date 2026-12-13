package empleados

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ramiidv/arca-sdks-go/common"
)

// maxDiasAnticipacionAlta es con cuántos días de anticipación se puede comunicar
// un alta (manual, pág. 19).
const maxDiasAnticipacionAlta = 90

// CamposObligatorios devuelve los campos que [Registro.Validar] exige para un
// movimiento. ARCA hace además sus propias validaciones al importar el archivo.
func CamposObligatorios(m Movimiento) []string {
	// La fecha de inicio es obligatoria en todos los movimientos (manual, pág. 23).
	switch m {
	case MovimientoAlta: // datos mínimos del alta: RG 5508/2024
		return []string{campoCUIL, campoFechaInicio, "modalidadContrato", "obraSocial", "sucursal"}
	case MovimientoBaja:
		return []string{campoCUIL, campoFechaInicio, campoFechaFin}
	case MovimientoModificacion, MovimientoNA, MovimientoNB:
		return []string{campoCUIL, campoFechaInicio}
	}
	return nil
}

// ValidarCUIL valida el CUIL de un trabajador y lo devuelve con 11 dígitos, sin
// separadores. Controla el dígito verificador y que el prefijo sea de una
// persona física (20, 23, 24 o 27). El error es un [*common.ValidationError].
func ValidarCUIL(cuil string) (string, error) {
	n, err := common.ValidateCUITField(cuil, campoCUIL)
	if err != nil {
		var detalles []common.ValidationErrorDetail
		_ = common.CollectErrors(err, &detalles) // siempre es un *common.ValidationError
		for i, d := range detalles {
			detalles[i].Message = strings.ReplaceAll(d.Message, "CUIT", "CUIL")
		}
		return "", &common.ValidationError{
			Message: strings.Replace(err.Error(), "CUIT", "CUIL", 1), Field: campoCUIL, Details: detalles, Cause: err,
		}
	}
	if prefijo := n[:2]; !slices.Contains([]string{"20", "23", "24", "27"}, prefijo) {
		return "", &common.ValidationError{
			Message: fmt.Sprintf("CUIL inválido: \"%s\". El prefijo %s no corresponde a una persona física (20, 23, 24 o 27).", cuil, prefijo),
			Field:   campoCUIL,
			Details: []common.ValidationErrorDetail{{
				Field: campoCUIL, Message: fmt.Sprintf("Prefijo %s no es de persona física", prefijo), Value: cuil,
			}},
		}
	}
	return n, nil
}

// Validar controla que el registro se pueda escribir y además:
//
//   - el CUIL, con [ValidarCUIL];
//   - los campos obligatorios del movimiento ([CamposObligatorios]);
//   - que la rectificación vaya de 0 a 5;
//   - que la fecha de fin no sea anterior a la de inicio;
//   - en un alta, que la fecha de inicio sea a lo sumo 90 días posterior a hoy.
//
// Si hoy es el valor cero, es la fecha actual en Argentina. El error es un
// [*common.ValidationError] con todos los problemas.
func (r Registro) Validar(f Formato, hoy common.Fecha) error {
	var errs []common.ValidationErrorDetail
	add := func(field string, value any, format string, args ...any) {
		errs = append(errs, common.ValidationErrorDetail{Field: field, Message: fmt.Sprintf(format, args...), Value: value})
	}

	informado := map[string]bool{}
	cuilLegible := true
	for i, v := range r.valores() {
		c := diseno[i]
		informado[c.Nombre] = !esVacio(v)
		if _, err := f.campo(c, v); err != nil {
			errs = append(errs, err.detalle())
			cuilLegible = cuilLegible && c.Nombre != campoCUIL
		}
	}
	if cuilLegible {
		_, err := ValidarCUIL(r.CUIL)
		_ = common.CollectErrors(err, &errs) // siempre es un *common.ValidationError
	}
	for _, c := range CamposObligatorios(r.Movimiento) {
		if !informado[c] {
			add(c, nil, "El campo \"%s\" es obligatorio para el movimiento %s", c, r.Movimiento)
		}
	}
	if informado[campoRectificacion] {
		if n, err := strconv.Atoi(r.Rectificacion); err != nil || n < 0 || n > 5 {
			add(campoRectificacion, r.Rectificacion, "\"rectificacion\" debe ser uno de 0, 1, 2, 3, 4, 5")
		}
	}

	if r.Movimiento == MovimientoAlta {
		if hoy.IsZero() {
			hoy = common.FechaDe(time.Now())
		}
		if limite := common.FechaDe(hoy.Time().AddDate(0, 0, maxDiasAnticipacionAlta)); r.FechaInicio.After(limite) {
			add(campoFechaInicio, r.FechaInicio, "fechaInicio (%s) supera los %d días de anticipación permitidos para el alta (límite %s, referencia %s)",
				textoFecha(r.FechaInicio), maxDiasAnticipacionAlta, textoFecha(limite), textoFecha(hoy))
		}
	}
	if informado[campoFechaFin] && r.FechaFin.Before(r.FechaInicio) {
		add(campoFechaFin, r.FechaFin, "fechaFin (%s) es anterior a fechaInicio (%s)", textoFecha(r.FechaFin), textoFecha(r.FechaInicio))
	}

	if len(errs) == 0 {
		return nil
	}
	return &common.ValidationError{
		Message: fmt.Sprintf("Registro %s inválido: %s", r.Movimiento, unirMensajes(errs, false)),
		Field:   errs[0].Field,
		Details: errs,
	}
}

// unirMensajes junta los mensajes de errs, con el campo de cada uno si conCampo.
func unirMensajes(errs []common.ValidationErrorDetail, conCampo bool) string {
	mensajes := make([]string, len(errs))
	for i, d := range errs {
		mensajes[i] = d.Message
		if conCampo {
			mensajes[i] = d.Field + ": " + d.Message
		}
	}
	return strings.Join(mensajes, "; ")
}
