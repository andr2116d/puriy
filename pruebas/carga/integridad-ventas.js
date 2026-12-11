// HU06 y HU08: integridad de ventas. 300 personas intentan comprar a la vez los mismos 40 asientos de
// un viaje. Pasa si se venden exactamente 40, ninguno se vende dos veces y ningún pago aprobado
// queda sin su asiento; quien llega tarde recibe «asiento ocupado» y no un error.
//
// Corre en qa: la integridad se prueba contra la base real, no contra LocalStack.
//   k6 run -e PURIY_URL=https://qa.puriy.example pruebas/carga/integridad-ventas.js
// Para revisar el escenario contra la API local, con menos gente y menos asientos:
//   k6 run -e PURIY_URL=http://localhost:8080 -e PERSONAS=10 -e ASIENTOS=4 pruebas/carga/integridad-ventas.js
import http from 'k6/http'
import { fail } from 'k6'

import { consultaDeFeriado, leerCiudades } from './comun.js'

const url = __ENV.PURIY_URL
const personas = Number(__ENV.PERSONAS || 300)
const asientos = Number(__ENV.ASIENTOS || 40)
const intentosDeBusqueda = 20

export const options = {
  scenarios: {
    carrera: {
      // Cada persona intenta una sola vez y todas salen a la vez: así se disputan los mismos asientos.
      executor: 'per-vu-iterations',
      vus: personas,
      iterations: 1,
      maxDuration: '5m',
    },
  },
}

// El viaje y los asientos se eligen una sola vez, para que todas las personas disputen los mismos.
export function setup() {
  const ciudades = leerCiudades(url)
  for (let intento = 0; intento < intentosDeBusqueda; intento++) {
    const busqueda = http.get(`${url}/api/viajes?${consultaDeFeriado(ciudades)}`, { tags: { nombre: 'busqueda' } })
    const viajes = busqueda.status === 200 ? busqueda.json('viajes') : []
    if (!Array.isArray(viajes)) continue

    for (const viaje of viajes) {
      const libres = asientosLibres(viaje)
      if (libres.length >= asientos) {
        return {
          salidaId: viaje.salidaId,
          origen: viaje.sube.orden,
          destino: viaje.baja.orden,
          asientos: libres.slice(0, asientos),
        }
      }
    }
  }
  fail(`No se encontró ningún viaje con ${asientos} asientos libres. Cambia ASIENTOS o prueba en otra fecha.`)
}

function asientosLibres(viaje) {
  const consulta = `origen=${viaje.sube.orden}&destino=${viaje.baja.orden}`
  const mapa = http.get(`${url}/api/salidas/${viaje.salidaId}/asientos?${consulta}`, { tags: { nombre: 'mapa' } })
  if (mapa.status !== 200) return []
  return mapa
    .json('asientos')
    .filter((asiento) => asiento.estado === 'libre')
    .map((asiento) => asiento.numero)
}

// La compra se agrega en el siguiente paso.
export default function () {}