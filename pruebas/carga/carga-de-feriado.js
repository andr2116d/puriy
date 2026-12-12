// Feriado de 30 minutos: la gente llega de a poco, se mantiene en el pico y se va. Mide lo que
// vive una persona real, que primero busca viajes y luego entra a uno.
//
// Corre en qa, que tiene la API en dos tareas como prod y un WAF que deja pasar a k6, porque
// LocalStack no simula el rendimiento de AWS. Las rutas se crean antes desde administración:
//   k6 run -e PURIY_URL=https://qa.puriy.andr2116d.online pruebas/carga/carga-de-feriado.js
// Para revisarlo contra la API local, con menos gente y menos tiempo:
//   k6 run -e PURIY_URL=http://localhost:8080 -e PERSONAS=20 -e SUBIDA=10s -e PICO=30s -e BAJADA=10s pruebas/carga/carga-de-feriado.js
import http from 'k6/http'
import { check, sleep } from 'k6'

import { alAzar, consultaDeFeriado, leerCiudades } from './comun.js'

const url = __ENV.PURIY_URL
const personas = Number(__ENV.PERSONAS || 1800)
const subida = __ENV.SUBIDA || '5m'
const pico = __ENV.PICO || '20m'
const bajada = __ENV.BAJADA || '5m'

export const options = {
  scenarios: {
    feriado: {
      executor: 'ramping-vus',
      startVUs: 0,
      // Por defecto: 5 min de subida + 20 min de pico + 5 min de bajada = 30 minutos.
      stages: [
        { duration: subida, target: personas },
        { duration: pico, target: personas },
        { duration: bajada, target: 0 },
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    'http_req_duration{nombre:busqueda}': ['p(95)<800'],
    'http_req_duration{nombre:servicios}': ['p(95)<800'],
    http_req_failed: ['rate<0.01'],
    checks: ['rate>0.99'],
  },
}

export function setup() {
  return { ciudades: leerCiudades(url) }
}

export default function ({ ciudades }) {
  const busqueda = http.get(`${url}/api/viajes?${consultaDeFeriado(ciudades)}`, { tags: { nombre: 'busqueda' } })
  check(busqueda, {
    'la búsqueda responde 200': (r) => r.status === 200,
    'trae viajes y conexiones': (r) => r.status === 200 && Array.isArray(r.json('viajes')) && Array.isArray(r.json('conexiones')),
  })
  const viajes = busqueda.status === 200 ? busqueda.json('viajes') : []
  // Una persona mira los resultados antes de entrar a un viaje.
  sleep(1 + Math.random() * 4)
  if (!Array.isArray(viajes) || viajes.length === 0) return

  const viaje = alAzar(viajes)
  const consulta = `sube=${viaje.sube.orden}&baja=${viaje.baja.orden}`
  // 409 también es correcto: el viaje dejó de venderse entre la búsqueda y la elección.
  const servicios = http.get(`${url}/api/viajes/${viaje.salidaId}/servicios?${consulta}`, {
    tags: { nombre: 'servicios' },
    responseCallback: http.expectedStatuses(200, 409),
  })
  check(servicios, {
    'los servicios responden 200 o 409': (r) => r.status === 200 || r.status === 409,
    'traen el precio': (r) => r.status !== 200 || (Array.isArray(r.json('servicios')) && r.json('servicios').length > 0),
  })
  // Compara los servicios antes de volver a buscar.
  sleep(2 + Math.random() * 6)
}