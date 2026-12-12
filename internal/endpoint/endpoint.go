// Package endpoint valida las URLs de los web services antes de mandarles
// credenciales.
package endpoint

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/ramiidv/arca-sdks-go/common"
)

var loopbackIPv4 = regexp.MustCompile(`^127\.\d{1,3}\.\d{1,3}\.\d{1,3}$`)

// esLoopback dice si host (sin puerto) es localhost, 127.0.0.0/8 o ::1.
func esLoopback(host string) bool {
	h := strings.ToLower(host)
	return h == "localhost" || h == "::1" || h == "[::1]" || loopbackIPv4.MatchString(h)
}

// Validate valida la URL de un web service antes de mandarle credenciales
// (token, sign, el CMS firmado de WSAA): tiene que ser https:// y no llevar
// usuario ni contraseña. http:// se acepta solo en loopback (localhost,
// 127.0.0.0/8, ::1), para servidores de prueba locales. Devuelve la URL ya
// parseada, o un [*common.ValidationError] para field que nunca incluye la
// ruta, la query ni las credenciales.
func Validate(raw, field string) (*url.URL, error) {
	u, motivo, origen := problema(raw)
	if motivo == "" {
		return u, nil
	}
	detalle := common.ValidationErrorDetail{Field: field, Message: motivo}
	if origen != "" {
		detalle.Value = origen
	}
	return nil, &common.ValidationError{
		Message: fmt.Sprintf("%s inválido: %s. Tiene que ser una URL https:// (http:// solo en localhost, 127.0.0.0/8 o ::1).", field, motivo),
		Field:   field,
		Details: []common.ValidationErrorDetail{detalle},
	}
}

// problema devuelve la URL parseada si raw es un endpoint válido; si no, el
// motivo y, si se pudo parsear, el origen (protocolo y host).
func problema(raw string) (u *url.URL, motivo, origen string) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" ||
		((u.Scheme == "http" || u.Scheme == "https") && u.Host == "") {
		return nil, "no es una URL válida", ""
	}
	origen = Origin(u)
	if u.User != nil {
		return nil, "no puede llevar usuario ni contraseña", origen
	}
	switch u.Scheme {
	case "https":
		return u, "", ""
	case "http":
		if esLoopback(u.Hostname()) {
			return u, "", ""
		}
		return nil, "http:// no está permitido para " + hostConPuerto(u), origen
	}
	return nil, fmt.Sprintf("protocolo %s: no permitido", u.Scheme), origen
}

// Origin devuelve el protocolo y el host de u (https://host:puerto), sin la
// ruta, la query ni las credenciales: lo único de una URL que se muestra en un
// mensaje de error. Como en el estándar URL de los navegadores, el host va en
// minúsculas y sin el puerto por defecto del protocolo.
func Origin(u *url.URL) string {
	return strings.ToLower(u.Scheme) + "://" + hostConPuerto(u)
}

// hostConPuerto es URL.host del estándar URL: host en minúsculas y el puerto
// solo si no es el del protocolo.
func hostConPuerto(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	port := u.Port()
	if port == "" || (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		return host
	}
	return host + ":" + port
}
