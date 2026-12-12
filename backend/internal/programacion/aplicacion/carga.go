package aplicacion

import (
	"context"
	"fmt"
	"time"

	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

const (
	diasDeSalidasIniciales = 7
	horaDeSalidaInicial    = 20
)

// BaseDeCarga corre la carga inicial en una sola transacción. Dos cargas a la vez se esperan, así
// la segunda ve lo que dejó la primera.
type BaseDeCarga interface {
	EnTransaccionDeCarga(ctx context.Context, hacer func(TransaccionDeCarga) error) error
}

type TransaccionDeCarga interface {
	HayRutas(ctx context.Context) (bool, error)
	GuardarTerminal(ctx context.Context, terminal dominio.Terminal) error
	GuardarRuta(ctx context.Context, ruta dominio.Ruta) (int64, error)
	GuardarBus(ctx context.Context, bus dominio.Bus) (int64, error)
	CrearSalidas(ctx context.Context, salidas []NuevaSalida) ([]int64, error)
	RegistrarCambio(ctx context.Context, cambio Cambio) error
}

type ResumenCarga struct {
	Rutas     int
	Buses     int
	Salidas   int
	YaEstaban bool
}

// CargaInicial llena una base vacía con rutas, buses y salidas ya escritos, para tener con qué
// vender sin cargarlos uno por uno.
type CargaInicial struct {
	base  BaseDeCarga
	ahora func() time.Time
}

func NuevaCargaInicial(base BaseDeCarga, ahora func() time.Time) *CargaInicial {
	return &CargaInicial{base: base, ahora: ahora}
}

// Cargar no repite rutas, buses ni salidas si ya hay rutas: solo completa la dirección de las
// terminales que no la tienen.
func (c *CargaInicial) Cargar(ctx context.Context, quien string) (ResumenCarga, error) {
	rutas, err := rutasDelCatalogo()
	if err != nil {
		return ResumenCarga{}, fmt.Errorf("armar las rutas iniciales: %w", err)
	}
	lima := peru.Lima()
	hoy := c.ahora().In(lima)
	primera := time.Date(hoy.Year(), hoy.Month(), hoy.Day()+1, horaDeSalidaInicial, 0, 0, 0, lima)

	var resumen ResumenCarga
	err = c.base.EnTransaccionDeCarga(ctx, func(tx TransaccionDeCarga) error {
		hay, err := tx.HayRutas(ctx)
		if err != nil {
			return fmt.Errorf("revisar si ya hay rutas: %w", err)
		}
		if hay {
			// Las rutas no se repiten, pero las terminales cargadas antes de tener dirección la reciben.
			resumen = ResumenCarga{YaEstaban: true}
			return guardarTerminales(ctx, tx)
		}
		if err := guardarTerminales(ctx, tx); err != nil {
			return err
		}
		var salidas []NuevaSalida
		for i, ruta := range rutas {
			rutaID, err := tx.GuardarRuta(ctx, ruta)
			if err != nil {
				return fmt.Errorf("guardar la ruta %s: %w", ruta.Nombre, err)
			}
			bus := busDelCatalogo(i)
			busID, err := tx.GuardarBus(ctx, bus)
			if err != nil {
				return fmt.Errorf("guardar el bus %s: %w", bus.Placa, err)
			}
			tarifas := tarifasDelCatalogo(ruta, bus)
			for dia := range diasDeSalidasIniciales {
				sale := primera.AddDate(0, 0, dia)
				salidas = append(salidas, NuevaSalida{RutaID: rutaID, BusID: busID, SaleEn: sale, LlegaEn: sale.Add(ruta.Duracion()), Tarifas: tarifas})
			}
		}
		if _, err := tx.CrearSalidas(ctx, salidas); err != nil {
			return fmt.Errorf("crear las salidas iniciales: %w", err)
		}
		resumen = ResumenCarga{Rutas: len(rutas), Buses: len(rutas), Salidas: len(salidas)}
		return tx.RegistrarCambio(ctx, Cambio{
			Entidad: "datos_iniciales", Accion: "cargar", HechoPor: quien,
			Detalle: map[string]any{"rutas": resumen.Rutas, "buses": resumen.Buses, "salidas": resumen.Salidas},
		})
	})
	if err != nil {
		return ResumenCarga{}, err
	}
	return resumen, nil
}

// guardarTerminales guarda las terminales del catálogo, numeradas siempre en el mismo orden para que
// cada una reciba la misma dirección de ejemplo en cada carga.
func guardarTerminales(ctx context.Context, tx TransaccionDeCarga) error {
	numero := 0
	for _, ciudad := range ciudadesDelCatalogo() {
		for _, nombre := range append([]string{nombreTerminal(ciudad)}, terminalesAlternas()[ciudad]...) {
			numero++
			if err := tx.GuardarTerminal(ctx, terminalDelCatalogo(nombre, ciudad, numero)); err != nil {
				return fmt.Errorf("guardar la terminal %s: %w", nombre, err)
			}
		}
	}
	return nil
}
