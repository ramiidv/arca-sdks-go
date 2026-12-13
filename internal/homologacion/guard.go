// Package homologacion es la base de los tests de integración contra el entorno
// de homologación de ARCA (tag integration): lee el usuario de prueba y da una
// configuración que solo puede conectarse a ese entorno.
package homologacion

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"
)

// hosts son los de homologación de WSAA y de cada web service. Cualquier otro,
// producción incluida, se bloquea antes de abrir la conexión.
var hosts = []string{
	"wsaahomo.afip.gov.ar",
	"wswhomo.afip.gov.ar",
	"awshomo.afip.gov.ar",
	"fwshomo.afip.gov.ar",
	"fwshomo.afip.gob.ar",
	"cpea-ws-qaext.afip.gob.ar",
	"ws-aplicativos-reca.homo.afip.gob.ar",
}

// clienteHTTP devuelve un cliente que solo se conecta a hosts de homologación.
// No usa proxy: con un proxy, el host de la conexión no sería el del pedido.
func clienteHTTP() *http.Client {
	d := &net.Dialer{Timeout: 30 * time.Second}
	return &http.Client{Transport: &http.Transport{
		ForceAttemptHTTP2: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if err := permitido(addr); err != nil {
				return nil, err
			}
			return d.DialContext(ctx, network, addr)
		},
	}}
}

// permitido controla la dirección host:puerto de una conexión.
func permitido(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if port != "443" || !slices.Contains(hosts, strings.ToLower(strings.TrimSuffix(host, "."))) {
		return fmt.Errorf("homologacion: conexión a %s bloqueada (solo hosts de homologación de ARCA)", addr)
	}
	return nil
}
