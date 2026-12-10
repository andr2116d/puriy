package aplicacion

import (
	"fmt"
	"slices"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

// parada del catálogo: la ciudad y los minutos desde la anterior.
type paradaCatalogo struct {
	ciudad  string
	minutos int
}

// corredores son los viajes que se cargan de ida y de vuelta, con tiempos aproximados de bus.
// Todos duran menos de un día, así cada bus puede salir todas las noches.
func corredores() [][]paradaCatalogo {
	return [][]paradaCatalogo{
		{{"Lima", 0}, {"Ica", 300}},
		{{"Lima", 0}, {"Ica", 300}, {"Nasca", 150}},
		{{"Lima", 0}, {"Nasca", 450}, {"Arequipa", 540}},
		{{"Arequipa", 0}, {"Moquegua", 210}, {"Tacna", 150}},
		{{"Lima", 0}, {"Chimbote", 360}},
		{{"Lima", 0}, {"Trujillo", 540}},
		{{"Lima", 0}, {"Trujillo", 540}, {"Chiclayo", 240}},
		{{"Lima", 0}, {"Trujillo", 540}, {"Chiclayo", 240}, {"Piura", 210}, {"Tumbes", 300}},
		{{"Lima", 0}, {"Huaraz", 480}},
		{{"Trujillo", 0}, {"Cajamarca", 360}},
		{{"Chiclayo", 0}, {"Cajamarca", 360}},
		{{"Chiclayo", 0}, {"Jaén", 360}},
		{{"Chiclayo", 0}, {"Chachapoyas", 540}},
		{{"Chiclayo", 0}, {"Tarapoto", 840}},
		{{"Lima", 0}, {"Huancayo", 420}},
		{{"Huancayo", 0}, {"Ayacucho", 480}},
		{{"Lima", 0}, {"Ayacucho", 540}},
		{{"Lima", 0}, {"Nasca", 450}, {"Abancay", 480}, {"Cusco", 270}},
		{{"Arequipa", 0}, {"Puno", 330}},
		{{"Arequipa", 0}, {"Cusco", 600}},
		{{"Cusco", 0}, {"Juliaca", 330}, {"Puno", 60}},
		{{"Lima", 0}, {"Huánuco", 480}, {"Tingo María", 150}},
		{{"Lima", 0}, {"Cerro de Pasco", 420}},
		{{"Piura", 0}, {"Sullana", 60}, {"Máncora", 120}, {"Tumbes", 90}},
		{{"Trujillo", 0}, {"Chiclayo", 240}, {"Piura", 210}},
	}
}

// Céntimos por minuto de viaje en cada tipo de asiento.
func tarifaPorMinuto() map[string]int64 {
	return map[string]int64{"Semicama": 10, "Cama 140°": 14, "Cama 160°": 18}
}

func nombreTerminal(ciudad string) string {
	return "Terminal " + ciudad
}

// terminalDelCatalogo pone una dirección inventada, que lo dice en la referencia: es para probar la
// página del viaje, no para que alguien vaya a embarcar ahí.
func terminalDelCatalogo(nombre, ciudad string, numero int) dominio.Terminal {
	return dominio.Terminal{
		Nombre:     nombre,
		Ciudad:     ciudad,
		Direccion:  fmt.Sprintf("Av. de los Viajeros %d, %s", 100+numero*10, ciudad),
		Referencia: "Dirección de ejemplo: a una cuadra de la plaza principal",
	}
}

// terminalesAlternas son las otras terminales de una ciudad, donde una salida puede embarcar en
// lugar de la terminal principal.
func terminalesAlternas() map[string][]string {
	return map[string][]string{"Lima": {"Terminal Lima Norte"}}
}

// rutasDelCatalogo arma cada corredor de ida y de vuelta.
func rutasDelCatalogo() ([]dominio.Ruta, error) {
	var rutas []dominio.Ruta
	for _, corredor := range corredores() {
		vuelta := slices.Clone(corredor)
		slices.Reverse(vuelta)
		for i := range vuelta {
			vuelta[i].minutos = 0
			if i > 0 {
				vuelta[i].minutos = corredor[len(corredor)-i].minutos
			}
		}
		for _, sentido := range [][]paradaCatalogo{corredor, vuelta} {
			paradas := make([]dominio.Parada, len(sentido))
			for i, p := range sentido {
				paradas[i] = dominio.Parada{Terminal: nombreTerminal(p.ciudad), MinutosDesdeAnterior: p.minutos}
			}
			nombre := sentido[0].ciudad + " - " + sentido[len(sentido)-1].ciudad
			ruta, err := dominio.NuevaRuta(nombre, paradas)
			if err != nil {
				return nil, err
			}
			rutas = append(rutas, ruta)
		}
	}
	return rutas, nil
}

func ciudadesDelCatalogo() []string {
	var ciudades []string
	for _, corredor := range corredores() {
		for _, p := range corredor {
			if !slices.Contains(ciudades, p.ciudad) {
				ciudades = append(ciudades, p.ciudad)
			}
		}
	}
	return ciudades
}

// busDelCatalogo da a cada ruta de ida un bus de dos pisos, con 12 camas de 160° abajo y 40 de 140°
// arriba, y a cada vuelta uno de un piso con 36 semicamas.
func busDelCatalogo(i int) dominio.Bus {
	placa := fmt.Sprintf("PRY-%03d", i+1)
	if i%2 == 1 {
		return dominio.Bus{
			Placa:       placa,
			Comodidades: []string{"wifi", "baño", "cargador USB"},
			Pisos:       []dominio.Piso{{Numero: 1, TipoAsiento: "Semicama"}},
			Asientos:    mapaDeAsientos(1, 1, 9, []int{1, 2, 4, 5}),
		}
	}
	return dominio.Bus{
		Placa:       placa,
		Comodidades: []string{"wifi", "baño", "cargador USB", "pantalla individual"},
		Pisos:       []dominio.Piso{{Numero: 1, TipoAsiento: "Cama 160°"}, {Numero: 2, TipoAsiento: "Cama 140°"}},
		Asientos:    append(mapaDeAsientos(1, 1, 4, []int{1, 2, 4}), mapaDeAsientos(2, 13, 10, []int{1, 2, 4, 5})...),
	}
}

// mapaDeAsientos numera las filas de un piso de adelante hacia atrás, dejando el pasillo en la
// columna que no está en columnas.
func mapaDeAsientos(piso, primerNumero, filas int, columnas []int) []dominio.Asiento {
	asientos := make([]dominio.Asiento, 0, filas*len(columnas))
	for fila := 1; fila <= filas; fila++ {
		for _, columna := range columnas {
			asientos = append(asientos, dominio.Asiento{Numero: primerNumero + len(asientos), Piso: piso, Fila: fila, Columna: columna})
		}
	}
	return asientos
}

// tarifasDelCatalogo pone precio a cada par de paradas según los minutos entre ellas, redondeado a
// soles enteros.
func tarifasDelCatalogo(ruta dominio.Ruta, bus dominio.Bus) []dominio.Tarifa {
	var tarifas []dominio.Tarifa
	porMinuto := tarifaPorMinuto()
	for origen := 1; origen < len(ruta.Paradas); origen++ {
		minutos := 0
		for destino := origen + 1; destino <= len(ruta.Paradas); destino++ {
			minutos += ruta.Paradas[destino-1].MinutosDesdeAnterior
			for _, piso := range bus.Pisos {
				precio := max((int64(minutos)*porMinuto[piso.TipoAsiento]+50)/100*100, 100)
				tarifas = append(tarifas, dominio.Tarifa{Tramo: dominio.Tramo{Origen: origen, Destino: destino}, TipoAsiento: piso.TipoAsiento, PrecioCentimos: precio})
			}
		}
	}
	return tarifas
}
