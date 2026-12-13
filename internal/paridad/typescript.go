package main

import (
	"slices"
	"strings"
)

// literalesTS devuelve los strings literales de un archivo de TypeScript
// ('…', "…" y `…`), sin los comentarios ni las expresiones regulares. De un
// template con ${…} devuelve el texto tal cual y, aparte, los literales de
// adentro. No resuelve los escapes: alcanza para buscar nombres de operaciones.
func literalesTS(src string) []string {
	s := &escanerTS{src: src}
	s.codigo(false)
	return s.literales
}

type escanerTS struct {
	src       string
	i         int
	literales []string
	// previo es el último token de código, para saber si una "/" abre una
	// expresión regular o es una división.
	previo string
}

// codigo avanza hasta el final o, si interpolado, hasta la "}" que cierra un
// ${…}.
func (s *escanerTS) codigo(interpolado bool) {
	s.previo = ""
	llaves := 0
	for s.i < len(s.src) {
		c := s.src[s.i]
		resto := s.src[s.i:]
		switch {
		case strings.HasPrefix(resto, "//"):
			s.saltarHasta("\n")
		case strings.HasPrefix(resto, "/*"):
			s.i += 2
			s.saltarHasta("*/")
		case c == '\'' || c == '"':
			s.comillas(c)
		case c == '`':
			s.template()
		case c == '/' && s.abreRegex():
			s.regex()
		case c == '{':
			llaves++
			s.avanzar("{")
		case c == '}':
			if interpolado && llaves == 0 {
				return
			}
			llaves--
			s.avanzar("}")
		case esIdentificador(c):
			j := s.i
			for j < len(s.src) && esIdentificador(s.src[j]) {
				j++
			}
			s.avanzar(s.src[s.i:j])
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			s.i++
		default:
			s.avanzar(string(c))
		}
	}
}

func (s *escanerTS) avanzar(tok string) {
	s.previo = tok
	s.i += len(tok)
}

func (s *escanerTS) saltarHasta(fin string) {
	j := strings.Index(s.src[s.i:], fin)
	if j < 0 {
		s.i = len(s.src)
		return
	}
	s.i += j + len(fin)
}

func (s *escanerTS) comillas(c byte) {
	inicio := s.i + 1
	for s.i++; s.i < len(s.src) && s.src[s.i] != c && s.src[s.i] != '\n'; s.i++ {
		if s.src[s.i] == '\\' {
			s.i++
		}
	}
	s.cerrar(inicio)
}

func (s *escanerTS) template() {
	inicio := s.i + 1
	for s.i++; s.i < len(s.src) && s.src[s.i] != '`'; s.i++ {
		if s.src[s.i] == '\\' {
			s.i++
		} else if strings.HasPrefix(s.src[s.i:], "${") {
			s.i += 2
			s.codigo(true)
		}
	}
	s.cerrar(inicio)
}

// cerrar guarda el literal que empieza en inicio y termina en la posición
// actual, y salta la comilla de cierre.
func (s *escanerTS) cerrar(inicio int) {
	s.i = min(s.i, len(s.src))
	s.literales = append(s.literales, s.src[min(inicio, s.i):s.i])
	s.i = min(s.i+1, len(s.src))
	s.previo = "literal"
}

// abreRegex: después de un valor, "/" es una división; si no, una expresión
// regular.
func (s *escanerTS) abreRegex() bool {
	if s.previo == "" {
		return true
	}
	if esIdentificador(s.previo[0]) {
		return slices.Contains([]string{"return", "typeof", "case", "in", "of", "delete", "void", "throw", "new", "do", "else", "await", "yield"}, s.previo)
	}
	return s.previo != ")" && s.previo != "]" && s.previo != "}"
}

func (s *escanerTS) regex() {
	clase := false
	for s.i++; s.i < len(s.src) && s.src[s.i] != '\n'; s.i++ {
		switch s.src[s.i] {
		case '\\':
			s.i++
		case '[':
			clase = true
		case ']':
			clase = false
		case '/':
			if !clase {
				s.i++
				s.previo = "regex"
				return
			}
		}
	}
	s.i = min(s.i, len(s.src))
}

func esIdentificador(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}
