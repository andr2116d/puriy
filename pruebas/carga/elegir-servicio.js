// Elegir un servicio lee el precio y los asientos libres sin caché, así que cada pasajero que
// entra a un viaje llega a la base. Este escenario repite el feriado de la búsqueda (1 800
// personas), pero cada una, después de buscar, entra a uno de los viajes. Pasa si el 95 % de las
// elecciones responde en menos de 2 segundos y ninguna falla; mientras corre, en CloudWatch se mira
// que la CPU y las conexiones de la base no lleguen a su tope.
//
// Corre en qa, que tiene la API en dos tareas como prod y un WAF que deja pasar a k6, porque
// LocalStack no simula el rendimiento de AWS. Las rutas se crean antes desde administración:
//   k6 run -e PURIY_URL=https://qa.puriy.andr2116d.online pruebas/carga/elegir-servicio.js
// Para revisar el escenario contra la API local, con menos gente y menos tiempo:
//   k6 run -e PURIY_URL=http://localhost:8080 -e PERSONAS=20 -e PICO=30s pruebas/carga/elegir-servicio.js
import http from 'k6/http'
import { check, sleep } from 'k6'

import { alAzar, consultaDeFeriado, leerCiudades } from './comun.js'

const url = __ENV.PURIY_URL
const personas = Number(__ENV.PERSONAS || 1800)
const subida = __ENV.SUBIDA || '3m'
const pico = __ENV.PICO || '10m'

export const options = {
  scenarios: {
    feriado: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: subida, target: personas },
        { duration: pico, target: personas },
        { duration: '1m', target: 0 },
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    'http_req_duration{nombre:servicios}': ['p(95)<2000'],
    'http_req_failed{nombre:servicios}': ['rate==0'],
    checks: ['rate==1'],
  },
}

export function setup() {
  return { ciudades: leerCiudades(url) }
}

export default function ({ ciudades }) {
  const busqueda = http.get(`${url}/api/viajes?${consultaDeFeriado(ciudades)}`, { tags: { nombre: 'busqueda' } })
  const viajes = busqueda.status === 200 ? busqueda.json('viajes') : []
  // Una persona mira los resultados antes de entrar a un viaje.
  sleep(1 + Math.random() * 4)
  if (!Array.isArray(viajes) || viajes.length === 0) return

  const viaje = alAzar(viajes)
  const consulta = `sube=${viaje.sube.orden}&baja=${viaje.baja.orden}`
  const respuesta = http.get(`${url}/api/viajes/${viaje.salidaId}/servicios?${consulta}`, { tags: { nombre: 'servicios' } })
  // 409 también es una respuesta correcta: el viaje dejó de venderse entre la búsqueda y la elección.
  check(respuesta, {
    'responde 200 o 409': (r) => r.status === 200 || r.status === 409,
    'trae los servicios con su precio': (r) => r.status !== 200 || (Array.isArray(r.json('servicios')) && r.json('servicios').length > 0),
  })
  // Compara los servicios antes de elegir o de volver a buscar.
  sleep(2 + Math.random() * 6)
}
