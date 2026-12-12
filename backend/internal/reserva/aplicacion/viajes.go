package aplicacion

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const (
	viajesPorPagina = 10
	// Nadie recorre más de mil páginas: el tope evita pedirle a la base un salto enorme.
	maximoDePaginas = 1000
)

type LectorDeViajes interface {
	MisViajes(ctx context.Context, titular string, ahora time.Time, cuales dominio.CualesViajes, limite, saltar int) ([]dominio.Viaje, error)
	MiViaje(ctx context.Context, titular, codigo string) (dominio.Viaje, error)
}

// MisViajes atiende a quien tiene cuenta y quiere ver sus viajes.
type MisViajes struct {
	lector LectorDeViajes
	ahora  func() time.Time
}

func NuevosMisViajes(lector LectorDeViajes, ahora func() time.Time) *MisViajes {
	return &MisViajes{lector: lector, ahora: ahora}
}

// Listar lee una página de viajes de la cuenta. Pide uno más de los que muestra: así sabe si hay otra
// página sin contar todos los viajes.
func (m *MisViajes) Listar(ctx context.Context, usuarioID string, cuales dominio.CualesViajes, pagina int) (dominio.PaginaDeViajes, error) {
	conocidos := cuales == dominio.ViajesProximos || cuales == dominio.ViajesAnteriores
	if !conocidos || pagina < 1 || pagina > maximoDePaginas {
		return dominio.PaginaDeViajes{}, dominio.ErrConsultaInvalida
	}
	viajes, err := m.lector.MisViajes(ctx, dominio.TitularDeCuenta(usuarioID), m.ahora(), cuales, viajesPorPagina+1, (pagina-1)*viajesPorPagina)
	if err != nil {
		return dominio.PaginaDeViajes{}, fmt.Errorf("leer los viajes de la cuenta: %w", err)
	}
	hayMas := len(viajes) > viajesPorPagina
	if hayMas {
		viajes = viajes[:viajesPorPagina]
	}
	if viajes == nil {
		// Una lista vacía sale como [] y no como null para quien la lee.
		viajes = []dominio.Viaje{}
	}
	return dominio.PaginaDeViajes{Viajes: viajes, HayMas: hayMas}, nil
}

// maximoDeCodigo es más largo que cualquier código de venta: uno mayor no puede existir.
const maximoDeCodigo = 64

// Ver lee un boleto de la cuenta. Uno vacío o enorme no existe y no llega a la base.
func (m *MisViajes) Ver(ctx context.Context, usuarioID, codigo string) (dominio.Viaje, error) {
	if codigo == "" || len(codigo) > maximoDeCodigo {
		return dominio.Viaje{}, dominio.ErrBoletoNoExiste
	}
	viaje, err := m.lector.MiViaje(ctx, dominio.TitularDeCuenta(usuarioID), codigo)
	if err != nil {
		return dominio.Viaje{}, fmt.Errorf("leer el viaje de la cuenta: %w", err)
	}
	return viaje, nil
}
