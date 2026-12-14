package wsaa

import (
	"strconv"
	"time"

	"github.com/ramiidv/arca-sdks-go/internal/xmlutil"
)

const (
	// traGenerationOffset es la antigüedad del generationTime del TRA, para
	// tolerar relojes levemente adelantados.
	traGenerationOffset = 2 * time.Minute
	// DefaultTokenTTL es la vigencia por defecto del TRA. Corta a propósito:
	// el TRA solo se usa para un login y el ticket dura 12 horas igual, así
	// que una vigencia larga solo amplía la ventana en que sirve un CMS
	// filtrado.
	DefaultTokenTTL = 10 * time.Minute
	// MaxTokenTTL es la vigencia máxima del TRA que acepta WSAA (24 horas).
	MaxTokenTTL = 24 * time.Hour
)

// createTRA arma el Ticket de Requerimiento de Acceso (TRA). uniqueID es
// xsd:unsignedInt en la spec de WSAA.
func createTRA(service string, now time.Time, uniqueID uint32, ttl time.Duration) (string, error) {
	// WSAA rechaza un expirationTime a más de 24 horas de su propia hora (no
	// la del generationTime): el margen cubre un reloj local adelantado.
	ttl = min(ttl, MaxTokenTTL-traGenerationOffset)
	iso := func(t time.Time) string { return t.UTC().Format(isoLayout) }
	header := &xmlutil.Element{Name: "header", Children: []*xmlutil.Element{
		xmlutil.NewElement("uniqueId", strconv.FormatUint(uint64(uniqueID), 10)),
		xmlutil.NewElement("generationTime", iso(now.Add(-traGenerationOffset))),
		xmlutil.NewElement("expirationTime", iso(now.Add(ttl))),
	}}
	root := &xmlutil.Element{
		Name:     "loginTicketRequest",
		Attrs:    []xmlutil.Attr{{Name: "version", Value: "1.0"}},
		Children: []*xmlutil.Element{header, xmlutil.NewElement("service", service)},
	}
	body, err := xmlutil.Build(root)
	if err != nil {
		return "", err
	}
	return "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" + body, nil
}
