package wsaa

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// TicketStorage guarda los Tickets de Acceso fuera del proceso.
//
// WSAA rechaza un login si ya existe un ticket vigente para el mismo
// certificado y servicio, así que un proceso que se reinicia necesita
// recuperar el ticket que obtuvo antes. Implementalo sobre tu base de datos,
// Redis, archivos, etc. Tiene que ser seguro para usar desde varias goroutines.
//
// La key la arma el [Client] e identifica entorno, certificado y servicio
// (ej: "homo:3f9a0c1b2d4e5f60:wsfe"), así que un mismo storage se puede
// compartir entre varios certificados, CUITs y entornos.
type TicketStorage interface {
	// Get devuelve el ticket guardado, o nil si no hay. Puede devolver un
	// ticket vencido: el cliente lo descarta. Si el storage resuelve un
	// problema por su cuenta (ej: descarta un archivo corrupto), lo informa
	// con report sin devolver error; el cliente lo emite como un
	// [common.StorageErrorEvent].
	Get(ctx context.Context, key string, report func(error)) (*Ticket, error)
	Set(ctx context.Context, key string, t Ticket) error
	Delete(ctx context.Context, key string) error
}

// MemoryTicketStorage guarda los tickets en memoria. Sirve para tests o para
// compartir tickets entre varios clientes del mismo proceso; no sobrevive a un
// reinicio. Guarda copias en JSON, como un storage real, así los problemas de
// serialización aparecen también en los tests. El valor cero está listo para
// usar.
type MemoryTicketStorage struct {
	mu      sync.Mutex
	tickets map[string][]byte
}

// Get devuelve una copia del ticket guardado, o nil.
func (s *MemoryTicketStorage) Get(_ context.Context, key string, _ func(error)) (*Ticket, error) {
	s.mu.Lock()
	raw, ok := s.tickets[key]
	s.mu.Unlock()
	if !ok {
		return nil, nil
	}
	var t Ticket
	if json.Unmarshal(raw, &t) != nil {
		return nil, nil //nolint:nilerr // no es un ticket utilizable: es como si no hubiera
	}
	return &t, nil
}

// Set guarda una copia del ticket.
func (s *MemoryTicketStorage) Set(_ context.Context, key string, t Ticket) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tickets == nil {
		s.tickets = make(map[string][]byte)
	}
	s.tickets[key] = raw
	return nil
}

// Delete borra el ticket.
func (s *MemoryTicketStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tickets, key)
	return nil
}

// String no muestra los tickets.
func (s *MemoryTicketStorage) String() string { return "wsaa.MemoryTicketStorage{...}" }

// Format hace que todos los verbos de fmt usen String.
func (s *MemoryTicketStorage) Format(f fmt.State, verb rune) { formatRedacted(f, verb, s.String()) }
