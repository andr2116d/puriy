// Package valkey guarda unos segundos en Valkey lo que la búsqueda lee de la base, para que un
// feriado con miles de personas buscando la misma ruta no llegue entero a PostgreSQL.
package valkey

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"sync/atomic"
	"time"

	valkeygo "github.com/valkey-io/valkey-go"
	"golang.org/x/sync/singleflight"

	"github.com/andr2116d/puriy/backend/internal/busqueda/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// vigencia es cuánto vale lo guardado. Los asientos libres pueden mostrarse con esa demora, pero al
// comprar se revisan de nuevo en la base.
const vigencia = 15 * time.Second

// espera es lo más que se espera a Valkey: si tarda más, se busca en la base.
const espera = 200 * time.Millisecond

// esperaBase es lo más que dura una lectura de la base que comparten varias búsquedas.
const esperaBase = 10 * time.Second

// version va en cada llave: si cambia la forma de lo guardado, se sube y lo viejo deja de leerse.
const version = "v1"

var _ aplicacion.Viajes = (*Cache)(nil)

// Configuracion dice cómo llegar a Valkey. Sin TLS solo sirve en local.
type Configuracion struct {
	Direccion  string
	Contrasena string
	TLS        bool
}

// Conectar abre el cliente de Valkey. ElastiCache sin modo clúster tiene un solo nodo que escribe.
func Conectar(c Configuracion) (valkeygo.Client, error) {
	opciones := valkeygo.ClientOption{
		InitAddress:       []string{c.Direccion},
		Password:          c.Contrasena,
		ForceSingleClient: true,
		DisableCache:      true,
	}
	if c.TLS {
		opciones.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	cliente, err := valkeygo.NewClient(opciones)
	if err != nil {
		return nil, fmt.Errorf("conectar a Valkey en %s: %w", c.Direccion, err)
	}
	return cliente, nil
}

// Cache lee primero en Valkey y, si no está o Valkey falla, en la base. Un error de Valkey nunca
// llega a quien busca: solo se registra. Hasta que Conectar lo logra, todo va a la base.
type Cache struct {
	cliente atomic.Pointer[valkeygo.Client]
	base    aplicacion.Viajes
	// lecturas junta las búsquedas iguales que llegan a la vez: cuando vence una llave en pleno
	// feriado, solo una va a la base y las demás esperan esa misma respuesta.
	lecturas singleflight.Group
}

func NuevaCache(base aplicacion.Viajes) *Cache {
	return &Cache{base: base}
}

// Conectar intenta abrir el cliente de Valkey, con una pausa entre intentos, hasta lograrlo o hasta
// que ctx termine. Así una tarea que arranca justo cuando Valkey tarda, como las que suma el
// autoescalado en un pico, empieza a usar la caché en cuanto responde.
func (c *Cache) Conectar(ctx context.Context, abrir func() (valkeygo.Client, error), pausa time.Duration) {
	for {
		cliente, err := abrir()
		if err == nil {
			c.cliente.Store(&cliente)
			slog.InfoContext(ctx, "la búsqueda ya usa la caché de Valkey")
			return
		}
		slog.WarnContext(ctx, "Valkey no responde; la búsqueda va a la base mientras se vuelve a intentar", "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(pausa):
		}
	}
}

// Cerrar cierra el cliente de Valkey, si llegó a abrirse. Se llama después de que Conectar terminó.
func (c *Cache) Cerrar() {
	if cliente := c.Cliente(); cliente != nil {
		cliente.Close()
	}
}

// Cliente devuelve el cliente de Valkey, o nil mientras Conectar no lo logra. Las cuentas lo usan
// para no abrir otra conexión al mismo Valkey.
func (c *Cache) Cliente() valkeygo.Client {
	if cliente := c.cliente.Load(); cliente != nil {
		return *cliente
	}
	return nil
}

// La lista de ciudades la guarda CloudFront, así que aquí pasa directo.
func (c *Cache) Ciudades(ctx context.Context) ([]string, error) {
	return c.base.Ciudades(ctx)
}

func (c *Cache) Viajes(ctx context.Context, origen, destino string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	return c.leer(ctx, llave("viajes", origen, destino, desde, hasta), func(ctx context.Context) ([]dominio.Viaje, error) {
		return c.base.Viajes(ctx, origen, destino, desde, hasta)
	})
}

func (c *Cache) ViajesDesde(ctx context.Context, origen string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	return c.leer(ctx, llave("desde", origen, "", desde, hasta), func(ctx context.Context) ([]dominio.Viaje, error) {
		return c.base.ViajesDesde(ctx, origen, desde, hasta)
	})
}

func (c *Cache) ViajesHacia(ctx context.Context, destino string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	return c.leer(ctx, llave("hacia", "", destino, desde, hasta), func(ctx context.Context) ([]dominio.Viaje, error) {
		return c.base.ViajesHacia(ctx, destino, desde, hasta)
	})
}

// Las ciudades van con strconv.Quote para que ninguna, aunque tenga dos puntos, se confunda con otra.
func llave(tipo, origen, destino string, desde, hasta time.Time) string {
	return fmt.Sprintf("busqueda:%s:%s:%s:%s:%d:%d", version, tipo, strconv.Quote(origen), strconv.Quote(destino), desde.Unix(), hasta.Unix())
}

// Lo que devuelve lo comparten todas las búsquedas que se juntaron: quien lo recibe no lo modifica.
// La lectura no usa el plazo de quien la empezó, porque si esa persona se va, las que se juntaron a
// esperarla recibirían su error; cada una deja de esperar cuando termina su propio plazo.
func (c *Cache) leer(ctx context.Context, llave string, deLaBase func(context.Context) ([]dominio.Viaje, error)) ([]dominio.Viaje, error) {
	cliente := c.Cliente()
	if cliente != nil {
		if viajes, ok := guardados(ctx, cliente, llave); ok {
			return viajes, nil
		}
	}
	lectura := c.lecturas.DoChan(llave, func() (any, error) {
		ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), esperaBase)
		defer cancelar()
		viajes, err := deLaBase(ctx)
		if err != nil {
			return nil, err
		}
		if cliente != nil {
			guardar(ctx, cliente, llave, viajes)
		}
		return viajes, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case leido := <-lectura:
		if leido.Err != nil {
			return nil, leido.Err
		}
		viajes, _ := leido.Val.([]dominio.Viaje)
		return viajes, nil
	}
}

func guardados(ctx context.Context, cliente valkeygo.Client, llave string) ([]dominio.Viaje, bool) {
	ctx, cancelar := context.WithTimeout(ctx, espera)
	defer cancelar()
	datos, err := cliente.Do(ctx, cliente.B().Get().Key(llave).Build()).AsBytes()
	if valkeygo.IsValkeyNil(err) {
		return nil, false
	}
	if err != nil {
		slog.WarnContext(ctx, "no se pudo leer la búsqueda guardada; se busca en la base", "llave", llave, "error", err)
		return nil, false
	}
	var guardados []viajeGuardado
	if err := json.Unmarshal(datos, &guardados); err != nil {
		slog.WarnContext(ctx, "la búsqueda guardada no se pudo leer; se busca en la base", "llave", llave, "error", err)
		return nil, false
	}
	return aViajes(guardados), true
}

func guardar(ctx context.Context, cliente valkeygo.Client, llave string, viajes []dominio.Viaje) {
	datos, err := json.Marshal(deViajes(viajes))
	if err != nil {
		slog.WarnContext(ctx, "no se pudo preparar la búsqueda para guardarla", "llave", llave, "error", err)
		return
	}
	ctx, cancelar := context.WithTimeout(ctx, espera)
	defer cancelar()
	comando := cliente.B().Set().Key(llave).Value(valkeygo.BinaryString(datos)).Px(vigencia).Build()
	if err := cliente.Do(ctx, comando).Error(); err != nil {
		slog.WarnContext(ctx, "no se pudo guardar la búsqueda", "llave", llave, "error", err)
	}
}

// Lo guardado tiene su propia forma para que el dominio no lleve etiquetas de JSON.
type viajeGuardado struct {
	SalidaID       int64              `json:"salidaId"`
	Sube           paradaGuardada     `json:"sube"`
	Baja           paradaGuardada     `json:"baja"`
	Servicios      []servicioGuardado `json:"servicios"`
	AsientosLibres int                `json:"asientosLibres"`
}

type paradaGuardada struct {
	Orden    int       `json:"orden"`
	Ciudad   string    `json:"ciudad"`
	Terminal string    `json:"terminal"`
	Hora     time.Time `json:"hora"`
}

type servicioGuardado struct {
	TipoAsiento    string `json:"tipoAsiento"`
	PrecioCentimos int64  `json:"precioCentimos"`
}

func deViajes(viajes []dominio.Viaje) []viajeGuardado {
	guardados := make([]viajeGuardado, len(viajes))
	for i, v := range viajes {
		servicios := make([]servicioGuardado, len(v.Servicios))
		for j, s := range v.Servicios {
			servicios[j] = servicioGuardado{TipoAsiento: s.TipoAsiento, PrecioCentimos: s.PrecioCentimos}
		}
		guardados[i] = viajeGuardado{
			SalidaID:       v.SalidaID,
			Sube:           paradaGuardada(v.Sube),
			Baja:           paradaGuardada(v.Baja),
			Servicios:      servicios,
			AsientosLibres: v.AsientosLibres,
		}
	}
	return guardados
}

// Las horas vuelven en la zona de Lima, como las da la base.
func aViajes(guardados []viajeGuardado) []dominio.Viaje {
	if len(guardados) == 0 {
		return nil
	}
	viajes := make([]dominio.Viaje, len(guardados))
	for i, g := range guardados {
		servicios := make([]dominio.Servicio, len(g.Servicios))
		for j, s := range g.Servicios {
			servicios[j] = dominio.Servicio{TipoAsiento: s.TipoAsiento, PrecioCentimos: s.PrecioCentimos}
		}
		viajes[i] = dominio.Viaje{
			SalidaID:       g.SalidaID,
			Sube:           aParada(g.Sube),
			Baja:           aParada(g.Baja),
			Servicios:      servicios,
			AsientosLibres: g.AsientosLibres,
		}
	}
	return viajes
}

func aParada(p paradaGuardada) dominio.Parada {
	return dominio.Parada{Orden: p.Orden, Ciudad: p.Ciudad, Terminal: p.Terminal, Hora: p.Hora.In(dominio.ZonaLima())}
}
