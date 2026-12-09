package dominio

import "time"

// esperaMinima deja tiempo para bajar, recoger el equipaje y llegar al otro bus aunque el primero
// llegue un poco tarde.
const esperaMinima = 60 * time.Minute

// Conexion es un viaje con un cambio de bus en una ciudad intermedia.
type Conexion struct {
	Primero, Segundo Viaje
}

func (c Conexion) Espera() time.Duration {
	return c.Segundo.Sube.Hora.Sub(c.Primero.Baja.Hora)
}

func (c Conexion) Duracion() time.Duration {
	return c.Segundo.Baja.Hora.Sub(c.Primero.Sube.Hora)
}

func (c Conexion) PrecioDesde() int64 {
	return c.Primero.PrecioDesde() + c.Segundo.PrecioDesde()
}

// Conexiones une cada primer tramo con el bus que sale antes de la ciudad donde termina, siempre
// que deje al menos la espera mínima. Ofrecer solo ese bus evita listar el mismo cambio varias
// veces con esperas cada vez más largas.
func Conexiones(primeros, segundos []Viaje) []Conexion {
	var conexiones []Conexion
	for _, primero := range primeros {
		var elegido *Viaje
		for i := range segundos {
			segundo := &segundos[i]
			if segundo.SalidaID == primero.SalidaID || segundo.Sube.Ciudad != primero.Baja.Ciudad {
				continue
			}
			if segundo.Sube.Hora.Sub(primero.Baja.Hora) < esperaMinima {
				continue
			}
			if elegido == nil || segundo.Sube.Hora.Before(elegido.Sube.Hora) {
				elegido = segundo
			}
		}
		if elegido != nil {
			conexiones = append(conexiones, Conexion{Primero: primero, Segundo: *elegido})
		}
	}
	return conexiones
}

// Resultado trae los viajes directos o, si no hay ninguno, las conexiones con un cambio.
type Resultado struct {
	Viajes     []Viaje
	Conexiones []Conexion
}
