// CP07 de HU03: un feriado con 1 800 personas buscando viajes a la vez. Pasa si el 95 % de las
// búsquedas responde en menos de 2 segundos y ninguna falla.
//
// Corre en qa, con los tamaños de prod, porque LocalStack no simula el rendimiento de AWS:
//   k6 run -e PURIY_URL=https://qa.puriy.example pruebas/carga/busqueda.js
// Para revisar el escenario contra la API local, con menos gente y menos tiempo:
//   k6 run -e PURIY_URL=http://localhost:8080 -e PERSONAS=20 -e PICO=30s pruebas/carga/busqueda.js
import http from 'k6/http'
import { check, fail, sleep } from 'k6'

const url = __ENV.PURIY_URL
const personas = Number(__ENV.PERSONAS || 1800)
const subida = __ENV.SUBIDA || '3m'
const pico = __ENV.PICO || '10m'

// En un feriado casi todos buscan las mismas rutas: es lo que la caché de 15 segundos aprovecha.
const rutasDeFeriado = [
  ['Lima', 'Trujillo'],
  ['Lima', 'Chiclayo'],
  ['Lima', 'Huaraz'],
  ['Trujillo', 'Lima'],
  ['Lima', 'Piura'],
]
const parteDeFeriado = 0.8
const diasHaciaAdelante = 7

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
  if (!url) fail('Falta PURIY_URL, la dirección de la web o de la API que se va a medir.')
  const respuesta = http.get(`${url}/api/ciudades`, { tags: { nombre: 'ciudades' } })
  const ciudades = respuesta.status === 200 ? respuesta.json() : null
  if (!Array.isArray(ciudades) || ciudades.length < 2) {
    fail(`La API no devolvió las ciudades: ${respuesta.status} ${respuesta.body}`)
  }
  return { ciudades }
}

export default function ({ ciudades }) {
  const [origen, destino] = Math.random() < parteDeFeriado ? alAzar(rutasDeFeriado) : dosCiudades(ciudades)
  const consulta = `origen=${encodeURIComponent(origen)}&destino=${encodeURIComponent(destino)}&fecha=${fechaEnLima(alAzarHasta(diasHaciaAdelante))}`
  const respuesta = http.get(`${url}/api/viajes?${consulta}`, { tags: { nombre: 'busqueda' } })
  check(respuesta, {
    'responde 200': (r) => r.status === 200,
    'trae viajes y conexiones': (r) => r.status === 200 && Array.isArray(r.json('viajes')) && Array.isArray(r.json('conexiones')),
  })
  // Una persona mira los resultados antes de cambiar la fecha o la ruta.
  sleep(1 + Math.random() * 4)
}

function alAzar(lista) {
  return lista[alAzarHasta(lista.length)]
}

function alAzarHasta(limite) {
  return Math.floor(Math.random() * limite)
}

function dosCiudades(ciudades) {
  const origen = alAzar(ciudades)
  const destinos = ciudades.filter((c) => c !== origen)
  return [origen, alAzar(destinos)]
}

// Perú no cambia de hora: Lima siempre está a UTC-5.
function fechaEnLima(diasDespues) {
  const enLima = new Date(Date.now() - 5 * 60 * 60 * 1000)
  enLima.setUTCDate(enLima.getUTCDate() + diasDespues)
  return enLima.toISOString().slice(0, 10)
}
