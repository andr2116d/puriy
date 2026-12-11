package aplicacion_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type pedidoDeViajes struct {
	titular        string
	ahora          time.Time
	cuales         dominio.CualesViajes
	limite, saltar int
}

type lectorDeViajesFalso struct {
	viajes  []dominio.Viaje
	pedidos []pedidoDeViajes
	falla   error
	unViaje dominio.Viaje
	codigos []string
	titular string
}

func (l *lectorDeViajesFalso) MisViajes(_ context.Context, titular string, ahora time.Time, cuales dominio.CualesViajes, limite, saltar int) ([]dominio.Viaje, error) {
	l.pedidos = append(l.pedidos, pedidoDeViajes{titular, ahora, cuales, limite, saltar})
	if l.falla != nil {
		return nil, l.falla
	}
	desde := min(saltar, len(l.viajes))
	return l.viajes[desde:min(desde+limite, len(l.viajes))], nil
}

func (l *lectorDeViajesFalso) MiViaje(_ context.Context, titular, codigo string) (dominio.Viaje, error) {
	l.titular = titular
	l.codigos = append(l.codigos, codigo)
	return l.unViaje, l.falla
}

func viajesDePrueba(n int) []dominio.Viaje {
	viajes := make([]dominio.Viaje, n)
	for i := range viajes {
		viajes[i] = dominio.Viaje{Codigo: fmt.Sprintf("V%05d", i)}
	}
	return viajes
}

func TestMisViajes(t *testing.T) {
	enEsteMomento := time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)
	servicio := func(lector *lectorDeViajesFalso) *aplicacion.MisViajes {
		return aplicacion.NuevosMisViajes(lector, func() time.Time { return enEsteMomento })
	}

	t.Run("lee diez y pide uno más para saber si hay otra página", func(t *testing.T) {
		lector := &lectorDeViajesFalso{viajes: viajesDePrueba(15)}

		pagina, err := servicio(lector).Listar(t.Context(), "ana", dominio.ViajesProximos, 1)

		quiere := pedidoDeViajes{dominio.TitularDeCuenta("ana"), enEsteMomento, dominio.ViajesProximos, 11, 0}
		if err != nil || len(pagina.Viajes) != 10 || !pagina.HayMas || len(lector.pedidos) != 1 || lector.pedidos[0] != quiere {
			t.Errorf("Listar() = %d viajes, hay más = %v, %v; pedidos = %+v", len(pagina.Viajes), pagina.HayMas, err, lector.pedidos)
		}
	})

	t.Run("la segunda página salta los diez primeros y es la última", func(t *testing.T) {
		lector := &lectorDeViajesFalso{viajes: viajesDePrueba(15)}

		pagina, err := servicio(lector).Listar(t.Context(), "ana", dominio.ViajesAnteriores, 2)

		if err != nil || len(pagina.Viajes) != 5 || pagina.HayMas || pagina.Viajes[0].Codigo != "V00010" || lector.pedidos[0].saltar != 10 {
			t.Errorf("Listar() = %d viajes, hay más = %v, %v", len(pagina.Viajes), pagina.HayMas, err)
		}
	})

	t.Run("sin viajes devuelve una lista vacía y no nula", func(t *testing.T) {
		pagina, err := servicio(&lectorDeViajesFalso{}).Listar(t.Context(), "ana", dominio.ViajesProximos, 1)

		if err != nil || pagina.Viajes == nil || len(pagina.Viajes) != 0 || pagina.HayMas {
			t.Errorf("Listar() = %+v, %v", pagina, err)
		}
	})

	t.Run("una página o unos viajes que no existen no llegan a la base", func(t *testing.T) {
		lector := &lectorDeViajesFalso{viajes: viajesDePrueba(3)}
		for _, malo := range []struct {
			cuales dominio.CualesViajes
			pagina int
		}{{dominio.ViajesProximos, 0}, {dominio.ViajesProximos, -1}, {dominio.ViajesProximos, 1001}, {"todos", 1}} {
			if _, err := servicio(lector).Listar(t.Context(), "ana", malo.cuales, malo.pagina); !errors.Is(err, dominio.ErrConsultaInvalida) {
				t.Errorf("Listar(%q, %d) = %v, quiere %v", malo.cuales, malo.pagina, err, dominio.ErrConsultaInvalida)
			}
		}
		if len(lector.pedidos) != 0 {
			t.Errorf("pedidos a la base = %d, quiere 0", len(lector.pedidos))
		}
	})

	t.Run("un fallo de la base se devuelve", func(t *testing.T) {
		caida := errors.New("sin conexión")

		_, err := servicio(&lectorDeViajesFalso{falla: caida}).Listar(t.Context(), "ana", dominio.ViajesProximos, 1)

		if !errors.Is(err, caida) {
			t.Errorf("Listar() = %v, quiere %v", err, caida)
		}
	})
}

func TestVerUnViaje(t *testing.T) {
	servicio := func(lector *lectorDeViajesFalso) *aplicacion.MisViajes {
		return aplicacion.NuevosMisViajes(lector, time.Now)
	}

	t.Run("lee el boleto a nombre de la cuenta", func(t *testing.T) {
		lector := &lectorDeViajesFalso{unViaje: dominio.Viaje{Codigo: "ABC123"}}

		viaje, err := servicio(lector).Ver(t.Context(), "ana", "ABC123")

		if err != nil || viaje.Codigo != "ABC123" || lector.titular != dominio.TitularDeCuenta("ana") || len(lector.codigos) != 1 || lector.codigos[0] != "ABC123" {
			t.Errorf("Ver() = %+v, %v; titular = %q, códigos = %v", viaje, err, lector.titular, lector.codigos)
		}
	})

	t.Run("un código vacío o enorme no llega a la base", func(t *testing.T) {
		lector := &lectorDeViajesFalso{}
		for _, malo := range []string{"", strings.Repeat("a", 65)} {
			if _, err := servicio(lector).Ver(t.Context(), "ana", malo); !errors.Is(err, dominio.ErrBoletoNoExiste) {
				t.Errorf("Ver(%d letras) = %v, quiere %v", len(malo), err, dominio.ErrBoletoNoExiste)
			}
		}
		if len(lector.codigos) != 0 {
			t.Errorf("pedidos a la base = %d, quiere 0", len(lector.codigos))
		}
	})

	t.Run("un boleto que no existe se devuelve tal cual", func(t *testing.T) {
		_, err := servicio(&lectorDeViajesFalso{falla: dominio.ErrBoletoNoExiste}).Ver(t.Context(), "ana", "ABC123")

		if !errors.Is(err, dominio.ErrBoletoNoExiste) {
			t.Errorf("Ver() = %v, quiere %v", err, dominio.ErrBoletoNoExiste)
		}
	})

	t.Run("un fallo de la base se devuelve", func(t *testing.T) {
		caida := errors.New("sin conexión")

		_, err := servicio(&lectorDeViajesFalso{falla: caida}).Ver(t.Context(), "ana", "ABC123")

		if !errors.Is(err, caida) {
			t.Errorf("Ver() = %v, quiere %v", err, caida)
		}
	})
}
