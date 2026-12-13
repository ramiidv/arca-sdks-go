package empleados

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/text/encoding/charmap"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Config es la configuración de un [Archivo]. El valor cero sirve para la
// mayoría de los casos.
type Config struct {
	// SoloFormato controla únicamente que cada registro se pueda escribir, sin las
	// reglas de [Registro.Validar].
	SoloFormato bool
	// FechaReferencia es la fecha en que se va a presentar el archivo, para el
	// límite de 90 días de anticipación de un alta. Si es el valor cero, es la
	// fecha actual en Argentina al agregar cada registro.
	FechaReferencia common.Fecha
	// Formato ajusta lo que el manual de ARCA no define.
	Formato Formato
}

// Archivo arma el archivo de ingreso masivo de relaciones laborales. Se crea con
// [New]. No se puede usar desde varias goroutines a la vez.
//
// Cada registro se valida al agregarlo: si hay un error, no se agrega. Los
// métodos que reciben varios agregan todos o ninguno.
type Archivo struct {
	cfg      Config
	entradas []entrada
}

type entrada struct {
	registro Registro
	linea    string
}

// New devuelve un archivo sin registros.
func New(cfg Config) *Archivo { return &Archivo{cfg: cfg} }

// Alta agrega un alta (AT).
//
// El error, en este y en los demás métodos que agregan registros, es un
// [*common.ValidationError] con todos los problemas. Con [Config].SoloFormato,
// un valor que no se puede escribir da un [*SerializationError].
func (a *Archivo) Alta(r Registro) error { return a.agregar(MovimientoAlta, r) }

// Baja agrega una baja (BT). La fecha de baja va en FechaFin.
func (a *Archivo) Baja(r Registro) error { return a.agregar(MovimientoBaja, r) }

// Modificacion agrega una modificación (MR). Conviene informar todos los datos
// vigentes de la relación: un numérico no informado se escribe en ceros.
func (a *Archivo) Modificacion(r Registro) error { return a.agregar(MovimientoModificacion, r) }

// Novedad agrega un registro con el código de r.Movimiento. Es la única forma de
// agregar NA y NB.
func (a *Archivo) Novedad(r Registro) error { return a.agregar("", r) }

// Altas agrega varias altas, o ninguna si alguna es inválida.
//
// El error, en este y en los demás métodos que agregan varios registros, es un
// [*common.ValidationError] con los problemas de todos: el campo de cada uno
// empieza con el índice del registro, por ejemplo "[2].cuil".
func (a *Archivo) Altas(rs []Registro) error { return a.agregarTodos(MovimientoAlta, rs) }

// Bajas agrega varias bajas, o ninguna si alguna es inválida.
func (a *Archivo) Bajas(rs []Registro) error { return a.agregarTodos(MovimientoBaja, rs) }

// Modificaciones agrega varias modificaciones, o ninguna si alguna es inválida.
func (a *Archivo) Modificaciones(rs []Registro) error {
	return a.agregarTodos(MovimientoModificacion, rs)
}

// Novedades agrega varios registros, cada uno con el código de su Movimiento, o
// ninguno si alguno es inválido.
func (a *Archivo) Novedades(rs []Registro) error { return a.agregarTodos("", rs) }

func (a *Archivo) agregar(m Movimiento, r Registro) error {
	e, err := a.preparar(m, r)
	if err != nil {
		return err
	}
	a.entradas = append(a.entradas, e)
	return nil
}

func (a *Archivo) agregarTodos(m Movimiento, rs []Registro) error {
	var (
		nuevas   []entrada
		detalles []common.ValidationErrorDetail
		causas   []error
	)
	for i, r := range rs {
		e, err := a.preparar(m, r)
		if err == nil {
			nuevas = append(nuevas, e)
			continue
		}
		causas = append(causas, err)
		indice := fmt.Sprintf("[%d]", i)
		if s, ok := errors.AsType[*SerializationError](err); ok {
			d := s.detalle()
			d.Field = indice + "." + d.Field
			detalles = append(detalles, d)
		} else {
			_ = common.CollectErrorsWithPrefix(err, &detalles, indice) // si no, es un *common.ValidationError
		}
	}
	if len(causas) > 0 {
		return &common.ValidationError{
			Message: fmt.Sprintf("%d de %d registros inválidos; no se agregó ninguno. %s", len(causas), len(rs), unirMensajes(detalles, true)),
			Field:   detalles[0].Field,
			Details: detalles,
			Cause:   errors.Join(causas...),
		}
	}
	a.entradas = append(a.entradas, nuevas...)
	return nil
}

// preparar valida r y arma su línea. m es el movimiento que le corresponde, o
// vacío si es el que trae.
func (a *Archivo) preparar(m Movimiento, r Registro) (entrada, error) {
	errMovimiento := func(mensaje, detalle string) error {
		return &common.ValidationError{
			Message: mensaje, Field: "movimiento",
			Details: []common.ValidationErrorDetail{{Field: "movimiento", Message: detalle, Value: r.Movimiento}},
		}
	}
	if m != "" {
		if r.Movimiento != "" && r.Movimiento != m {
			return entrada{}, errMovimiento(
				fmt.Sprintf("El registro trae movimiento \"%s\" pero se agregó como %s.", r.Movimiento, m),
				fmt.Sprintf("Se esperaba %s", m))
		}
		r.Movimiento = m
	}
	if !r.Movimiento.valido() {
		return entrada{}, errMovimiento(
			fmt.Sprintf("Código de movimiento inválido: %q. Valores: %s.", r.Movimiento, listaMovimientos),
			"Debe ser uno de "+listaMovimientos)
	}

	r = r.copia()
	if !a.cfg.SoloFormato {
		if err := r.Validar(a.cfg.Formato, a.cfg.FechaReferencia); err != nil {
			return entrada{}, err
		}
	}
	linea, err := r.Linea(a.cfg.Formato)
	if err != nil {
		return entrada{}, err
	}
	return entrada{r, linea}, nil
}

// copia devuelve r sin memoria compartida con el original.
func (r Registro) copia() Registro {
	if r.Retribucion != nil {
		r.Retribucion = new(*r.Retribucion)
	}
	return r
}

// Registros devuelve una copia de los registros agregados.
func (a *Archivo) Registros() []Registro {
	rs := make([]Registro, len(a.entradas))
	for i, e := range a.entradas {
		rs[i] = e.registro.copia()
	}
	return rs
}

// Lineas devuelve la línea de cada registro, de 130 caracteres y sin fin de
// línea.
func (a *Archivo) Lineas() []string {
	lineas := make([]string, len(a.entradas))
	for i, e := range a.entradas {
		lineas[i] = e.linea
	}
	return lineas
}

// Resumen devuelve cuántos registros hay de cada movimiento.
func (a *Archivo) Resumen() map[Movimiento]int {
	n := map[Movimiento]int{}
	for _, e := range a.entradas {
		n[e.registro.Movimiento]++
	}
	return n
}

// Limpiar quita todos los registros.
func (a *Archivo) Limpiar() { a.entradas = nil }

// Generar devuelve el contenido del archivo, ya codificado y listo para guardar.
// Si no hay registros devuelve un [*common.ValidationError].
func (a *Archivo) Generar() ([]byte, error) {
	if len(a.entradas) == 0 {
		return nil, &common.ValidationError{
			Message: "No hay registros para generar el archivo.",
			Field:   "registros",
			Details: []common.ValidationErrorDetail{{
				Field: "registros", Message: "Agregue al menos un registro antes de generar el archivo",
			}},
		}
	}
	eol := "\r\n"
	if a.cfg.Formato.LF {
		eol = "\n"
	}
	texto := strings.Join(a.Lineas(), eol)
	if !a.cfg.Formato.SinFinDeLineaFinal {
		texto += eol
	}
	return charmap.ISO8859_1.NewEncoder().Bytes([]byte(texto)) // ASCII es un subconjunto
}
