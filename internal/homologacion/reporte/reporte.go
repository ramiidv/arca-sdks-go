package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/internal/homologacion"
)

// Resultados de un test, como los informa go test -json. El valor cero es un test
// que empezó y no terminó.
const (
	paso     = "pass"
	fallo    = "fail"
	salteado = "skip"
)

type test struct{ nombre, resultado string }

type paquete struct {
	ruta, resultado string
	tests           []test
}

// leerEventos lee la salida de go test -json y copia en salida el texto de los
// tests. Devuelve los paquetes que tienen tests o que fallaron.
func leerEventos(r io.Reader, salida io.Writer) ([]paquete, error) {
	var paquetes []paquete
	for dec := json.NewDecoder(r); ; {
		var e struct{ Action, Package, Test, Output string }
		if err := dec.Decode(&e); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("salida de go test: %w", err)
		}
		if e.Action == "output" || e.Action == "build-output" {
			_, _ = io.WriteString(salida, e.Output)
		}
		if e.Package == "" {
			continue
		}
		i := slices.IndexFunc(paquetes, func(p paquete) bool { return p.ruta == e.Package })
		if i < 0 {
			i = len(paquetes)
			paquetes = append(paquetes, paquete{ruta: e.Package})
		}
		p := &paquetes[i]
		termino := e.Action == paso || e.Action == fallo || e.Action == salteado
		switch {
		case e.Test == "" && termino:
			p.resultado = e.Action
		case e.Test != "" && e.Action == "run":
			p.tests = append(p.tests, test{nombre: e.Test})
		case e.Test != "" && termino:
			for k := range p.tests {
				if p.tests[k].nombre == e.Test {
					p.tests[k].resultado = e.Action
				}
			}
		}
	}
	return slices.DeleteFunc(paquetes, func(p paquete) bool { return len(p.tests) == 0 && p.resultado != fallo }), nil
}

// filas son los tests a informar: los que no tienen subtests y, de los que los
// tienen, los que se saltearon por la mitad o fallaron por su cuenta.
func (p paquete) filas() []test {
	if len(p.tests) == 0 {
		return []test{{nombre: "(paquete)", resultado: p.resultado}}
	}
	var out []test
	for _, t := range p.tests {
		subtests, falloUno := false, false
		for _, s := range p.tests {
			if strings.HasPrefix(s.nombre, t.nombre+"/") {
				subtests = true
				falloUno = falloUno || s.resultado != paso && s.resultado != salteado
			}
		}
		if subtests && (t.resultado == paso || t.resultado != salteado && falloUno) {
			continue
		}
		nombre := strings.TrimPrefix(t.nombre, "TestHomologacion/")
		if subtests && t.resultado == salteado {
			nombre = "(los demás)"
		}
		out = append(out, test{nombre: strings.ReplaceAll(nombre, "_", " "), resultado: t.resultado})
	}
	return out
}

// usuarios son los de la corrida. cruce es nil si no hay uno de cada perfil.
type usuarios struct{ principal, cruce *homologacion.Usuario }

func leerUsuarios(vars map[string]string) (usuarios, error) {
	principal, err := homologacion.LeerUsuario(vars, false)
	if err != nil {
		return usuarios{}, err
	}
	if principal == nil {
		return usuarios{}, errors.New("faltan ARCA_TEST_CERT, ARCA_TEST_KEY o ARCA_TEST_CUIT")
	}
	if principal.SinPerfil {
		return usuarios{}, errors.New("falta ARCA_TEST_PERFIL (ri o monotributo): el reporte indica el perfil")
	}
	contraparte, err := homologacion.LeerUsuario(vars, true)
	if err != nil {
		return usuarios{}, err
	}
	if contraparte != nil && contraparte.SinPerfil {
		return usuarios{}, errors.New("falta ARCA_TEST_CONTRAPARTE_PERFIL (ri o monotributo): los cruces dependen del perfil")
	}
	if contraparte != nil && contraparte.Monotributo == principal.Monotributo {
		contraparte = nil
	}
	return usuarios{principal: principal, cruce: contraparte}, nil
}

func perfil(u *homologacion.Usuario) string {
	if u.Monotributo {
		return "monotributo"
	}
	return "ri"
}

func servicios(u *homologacion.Usuario) string {
	if len(u.Servicios) == 0 {
		return "ninguno"
	}
	return strings.Join(slices.Sorted(slices.Values(u.Servicios)), ", ")
}

// corrida son los datos del reporte.
type corrida struct {
	usuarios            usuarios
	paquetes            []paquete
	fecha               common.Fecha
	commit, version     string
	sucio, interrumpida bool
}

// reporte arma el texto. Es un error si tiene algún dato privado.
func (c corrida) reporte(vars map[string]string) (string, error) {
	var detalle strings.Builder
	pasaron, fallaron, salteados := 0, 0, 0
	for _, p := range c.paquetes {
		for _, t := range p.filas() {
			estado := "falló"
			switch t.resultado {
			case paso:
				estado = "pasó"
				pasaron++
			case salteado:
				estado = "salteado"
				salteados++
			case fallo:
				fallaron++
			default:
				estado = "no terminó"
				fallaron++
			}
			fmt.Fprintf(&detalle, "| %s | %s | %s |\n", path.Base(p.ruta), strings.ReplaceAll(t.nombre, "|", `\|`), estado)
		}
	}

	u, cruce := c.usuarios.principal, c.usuarios.cruce
	perfiles, autorizados := perfil(u), servicios(u)
	if cruce != nil {
		if otros := servicios(cruce); otros != autorizados {
			autorizados = perfil(u) + ": " + autorizados + "; " + perfil(cruce) + ": " + otros
		}
		perfiles += " + " + perfil(cruce) + " (cruces)"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "### %s · %s\n\n- Commit: `%s`", c.fecha.ISO(), perfiles, c.commit)
	if c.sucio {
		b.WriteString(" (con cambios sin commitear)")
	}
	fmt.Fprintf(&b, "\n- Go: %s\n- Servicios autorizados: %s\n", c.version, autorizados)
	fmt.Fprintf(&b, "- Resultado: %d pasaron, %d fallaron, %d salteados\n", pasaron, fallaron, salteados)
	if c.interrumpida {
		b.WriteString("- **La corrida se interrumpió**: el resultado está incompleto.\n")
	}
	b.WriteString("\n<details><summary>Detalle por test</summary>\n\n| Paquete | Test | Resultado |\n| --- | --- | --- |\n")
	b.WriteString(detalle.String() + "\n</details>\n")

	texto := b.String()
	if tienePrivados(texto, vars) {
		return "", errors.New("tenía una CUIT o un PEM")
	}
	return texto, nil
}

var conFormaDeCUIT = regexp.MustCompile(`(?:^|\D)\d{2}-?\d{8}-?\d(?:\D|$)`)

// tienePrivados dice si el texto tiene un PEM, algo con forma de CUIT o alguna de
// las CUIT de las variables.
func tienePrivados(texto string, vars map[string]string) bool {
	if strings.Contains(texto, "-----BEGIN") || conFormaDeCUIT.MatchString(texto) {
		return true
	}
	for k, v := range vars {
		v = strings.ReplaceAll(v, "-", "")
		if strings.Contains(k, "CUIT") && v != "" && strings.Contains(strings.ReplaceAll(texto, "-", ""), v) {
			return true
		}
	}
	return false
}
