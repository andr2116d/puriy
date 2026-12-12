// Lo que comparten los escenarios de carga: ciudades, rutas de feriado y fechas de Lima.
import http from 'k6/http'
import { fail } from 'k6'

// En un feriado casi todos buscan las mismas rutas: es lo que la caché de 15 segundos aprovecha.
export const rutasDeFeriado = [
  ['Lima', 'Trujillo'],
  ['Lima', 'Chiclayo'],
  ['Lima', 'Huaraz'],
  ['Trujillo', 'Lima'],
  ['Lima', 'Piura'],
]
export const parteDeFeriado = 0.8
export const diasHaciaAdelante = 7

// Las pruebas de carga llenan la API de gente y algunas compran asientos de verdad, por eso solo
// corren contra la API local, dev o qa. Se nombra lo permitido y no lo prohibido: así una dirección
// nueva de prod, o la de prod escrita de otra forma, queda afuera sin que nadie se acuerde de agregarla.
const destinosPermitidos =
  /^https?:\/\/(localhost|127\.0\.0\.1|host\.docker\.internal|api|(dev|qa)\.puriy\.andr2116d\.online)(:\d+)?\/?$/

export function revisarDestino(url) {
  if (!url) fail('Falta PURIY_URL, la dirección de la web o de la API que se va a medir.')
  if (!destinosPermitidos.test(url)) {
    fail(`Las pruebas de carga solo corren contra la API local, dev o qa, nunca contra prod: ${url}`)
  }
}

export function leerCiudades(url) {
  revisarDestino(url)
  const respuesta = http.get(`${url}/api/ciudades`, { tags: { nombre: 'ciudades' } })
  const ciudades = respuesta.status === 200 ? respuesta.json() : null
  if (!Array.isArray(ciudades)) {
    fail(`La API no devolvió las ciudades: ${respuesta.status} ${respuesta.body}`)
  }
  if (ciudades.length < 2) {
    fail('El entorno no tiene rutas: se crean antes desde administración, con un viaje que tenga asientos libres.')
  }
  return ciudades
}

export function consultaDeFeriado(ciudades) {
  const [origen, destino] = Math.random() < parteDeFeriado ? alAzar(rutasDeFeriado) : dosCiudades(ciudades)
  return `origen=${encodeURIComponent(origen)}&destino=${encodeURIComponent(destino)}&fecha=${fechaEnLima(alAzarHasta(diasHaciaAdelante))}`
}

export function alAzar(lista) {
  return lista[alAzarHasta(lista.length)]
}

export function alAzarHasta(limite) {
  return Math.floor(Math.random() * limite)
}

export function dosCiudades(ciudades) {
  const origen = alAzar(ciudades)
  const destinos = ciudades.filter((c) => c !== origen)
  return [origen, alAzar(destinos)]
}

// Perú no cambia de hora: Lima siempre está a UTC-5.
export function fechaEnLima(diasDespues) {
  const enLima = new Date(Date.now() - 5 * 60 * 60 * 1000)
  enLima.setUTCDate(enLima.getUTCDate() + diasDespues)
  return enLima.toISOString().slice(0, 10)
}
