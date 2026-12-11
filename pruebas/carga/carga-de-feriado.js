// Feriado de 30 minutos: la gente llega de a poco, se mantiene en el pico y se va. Mide lo que
// vive una persona real, que primero busca viajes y luego entra a uno.
//
// Corre en qa, con los tamaños de prod, porque LocalStack no simula el rendimiento de AWS.
import http from 'k6/http'
import { check, sleep } from 'k6'

import { consultaDeFeriado, leerCiudades } from './comun.js'

const url = __ENV.PURIY_URL
const personas = Number(__ENV.PERSONAS || 1800)

export const options = {
  scenarios: {
    feriado: {
      executor: 'ramping-vus',
      startVUs: 0,
      // 5 min de subida + 20 min de pico + 5 min de bajada = 30 minutos.
      stages: [
        { duration: '5m', target: personas },
        { duration: '20m', target: personas },
        { duration: '5m', target: 0 },
      ],
      gracefulRampDown: '30s',
    },
  },
}

export function setup() {
  return { ciudades: leerCiudades(url) }
}

export default function ({ ciudades }) {
  const busqueda = http.get(`${url}/api/viajes?${consultaDeFeriado(ciudades)}`, { tags: { nombre: 'busqueda' } })
  check(busqueda, {
    'la búsqueda responde 200': (r) => r.status === 200,
  })
  // Una persona mira los resultados antes de hacer otra cosa.
  sleep(1 + Math.random() * 4)
}