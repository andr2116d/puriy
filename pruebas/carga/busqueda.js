// Un feriado con 1 800 personas buscando viajes a la vez. Pasa si el 95 % de las
// búsquedas responde en menos de 2 segundos y ninguna falla.
//
// Corre en qa, que tiene la API en dos tareas como prod y un WAF que deja pasar a k6, porque
// LocalStack no simula el rendimiento de AWS. Las rutas se crean antes desde administración:
//   k6 run -e PURIY_URL=https://qa.puriy.andr2116d.online pruebas/carga/busqueda.js
// Para revisar el escenario contra la API local, con menos gente y menos tiempo:
//   k6 run -e PURIY_URL=http://localhost:8080 -e PERSONAS=20 -e PICO=30s pruebas/carga/busqueda.js
import http from 'k6/http'
import { check, sleep } from 'k6'

import { consultaDeFeriado, leerCiudades } from './comun.js'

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
    'http_req_duration{nombre:busqueda}': ['p(95)<2000'],
    'http_req_failed{nombre:busqueda}': ['rate==0'],
    checks: ['rate==1'],
  },
}

export function setup() {
  return { ciudades: leerCiudades(url) }
}

export default function ({ ciudades }) {
  const respuesta = http.get(`${url}/api/viajes?${consultaDeFeriado(ciudades)}`, { tags: { nombre: 'busqueda' } })
  check(respuesta, {
    'responde 200': (r) => r.status === 200,
    'trae viajes y conexiones': (r) => r.status === 200 && Array.isArray(r.json('viajes')) && Array.isArray(r.json('conexiones')),
  })
  // Una persona mira los resultados antes de cambiar la fecha o la ruta.
  sleep(1 + Math.random() * 4)
}
