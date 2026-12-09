// Package aplicacion publica los eventos guardados, en el orden en que se guardaron.
package aplicacion

import (
	"context"
	"errors"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

// Lote son los eventos pendientes más antiguos que tomó un trabajador. Mientras el lote siga
// abierto, ningún otro trabajador publica, así cada grupo llega en orden.
type Lote interface {
	Eventos() []dominio.Guardado
	// Confirmar marca como publicados los primeros eventos del lote y lo cierra.
	Confirmar(ctx context.Context, publicados int) error
	// Soltar cierra el lote sin marcar nada; después de Confirmar no hace nada.
	Soltar(ctx context.Context)
}

// Bandeja entrega los eventos pendientes. Si otro trabajador ya tiene un lote, entrega uno vacío.
type Bandeja interface {
	Tomar(ctx context.Context, maximo int) (Lote, error)
}

// Publicador envía un evento a quienes lo consumen.
type Publicador interface {
	Publicar(ctx context.Context, evento dominio.Guardado) error
}

// Publicacion publica los eventos pendientes.
type Publicacion struct {
	bandeja    Bandeja
	publicador Publicador
	maximo     int
}

// NuevaPublicacion publica hasta maximo eventos cada vez que se llama a PublicarPendientes.
func NuevaPublicacion(bandeja Bandeja, publicador Publicador, maximo int) *Publicacion {
	return &Publicacion{bandeja: bandeja, publicador: publicador, maximo: maximo}
}

// PublicarPendientes publica en orden los eventos pendientes más antiguos y devuelve cuántos
// publicó. Si uno falla, se detiene ahí: ese y los siguientes se reintentan en la próxima vuelta,
// en el mismo orden. Un evento puede llegar dos veces si la base falla justo después de
// publicarlo; SNS FIFO lo descarta por su ID y los consumidores lo toleran.
func (p *Publicacion) PublicarPendientes(ctx context.Context) (int, error) {
	lote, err := p.bandeja.Tomar(ctx, p.maximo)
	if err != nil {
		return 0, fmt.Errorf("tomar los eventos pendientes: %w", err)
	}
	defer lote.Soltar(ctx)

	publicados := 0
	var errPublicar error
	for _, evento := range lote.Eventos() {
		if err := p.publicador.Publicar(ctx, evento); err != nil {
			errPublicar = fmt.Errorf("publicar el evento %s: %w", evento.ID, err)
			break
		}
		publicados++
	}
	if err := lote.Confirmar(ctx, publicados); err != nil {
		return 0, errors.Join(errPublicar, fmt.Errorf("marcar %d eventos como publicados: %w", publicados, err))
	}
	return publicados, errPublicar
}
