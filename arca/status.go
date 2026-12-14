package arca

import "strings"

// ServerStatus es el estado que informa un web service de ARCA en su método
// dummy. Los valores son los que devolvió el servicio; "OK" si funciona.
type ServerStatus struct {
	AppServer  string
	DBServer   string
	AuthServer string
}

// OK dice si los tres servidores están en "OK" (sin distinguir mayúsculas).
func (s ServerStatus) OK() bool {
	for _, v := range []string{s.AppServer, s.DBServer, s.AuthServer} {
		if !strings.EqualFold(strings.TrimSpace(v), "OK") {
			return false
		}
	}
	return true
}

// ServiceStatus es el estado de un servicio cuando se consultan varios a la
// vez.
type ServiceStatus struct {
	// Server es lo que informó el servicio; el valor cero si no respondió.
	Server ServerStatus
	// Err es el motivo por el que el servicio no está disponible: el error del
	// pedido, o un [*common.ResponseError] si respondió con algún servidor que
	// no está en "OK". nil si funciona.
	Err error
}

// OK dice si el servicio respondió y todos sus servidores están en "OK".
func (s ServiceStatus) OK() bool { return s.Err == nil }
