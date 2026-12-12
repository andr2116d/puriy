// Integridad de las ventas: 300 personas intentan comprar a la vez los mismos 40 asientos de
// un viaje. Pasa si se venden exactamente 40, ninguno se vende dos veces y ningún pago aprobado
// queda sin su asiento; quien llega tarde recibe «asiento ocupado» y no un error.
//
// Corre en qa: la integridad se prueba contra la base real, no contra LocalStack. Las rutas se
// crean antes desde administración, con un viaje que tenga los asientos libres.
//   k6 run -e PURIY_URL=https://qa.puriy.andr2116d.online pruebas/carga/integridad-ventas.js
// Para revisar el escenario contra la API local, con menos gente y menos asientos:
//   k6 run -e PURIY_URL=http://localhost:8080 -e PERSONAS=10 -e ASIENTOS=4 pruebas/carga/integridad-ventas.js
import http from 'k6/http'
import { check, fail } from 'k6'
import { Counter } from 'k6/metrics'

import { alAzarHasta, consultaDeFeriado, leerCiudades } from './comun.js'

const url = __ENV.PURIY_URL
const personas = Number(__ENV.PERSONAS || 300)
const asientos = Number(__ENV.ASIENTOS || 40)
const intentosDeBusqueda = 20
// Si hay menos personas que asientos, solo se venden tantos como personas.
const esperados = Math.min(personas, asientos)

// k6 solo deja crear métricas al cargar el script, no mientras corre cada persona.
const apartadosLogrados = new Counter('apartados_logrados')
const rechazosPorAsientoOcupado = new Counter('rechazos_por_asiento_ocupado')
const pagosAprobados = new Counter('pagos_aprobados')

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
  thresholds: {
    // Se aparta y se vende exactamente un asiento por cada uno de los disputados: ni uno más, que
    // sería una venta doble, ni uno menos, que sería un asiento perdido.
    apartados_logrados: [`count==${esperados}`],
    // Cada asiento apartado termina con un pago aprobado, y cada pago aprobado con su asiento: así
    // no hay pago sin boleto ni boleto sin pago.
    pagos_aprobados: [`count==${esperados}`],
    // Todas las respuestas fueron las esperadas: apartar, asiento ocupado, datos, pago y mapa.
    checks: ['rate==1'],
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
    // Un asiento preferencial pide decir que el pasajero lo necesita; se disputan solo los comunes.
    .filter((asiento) => asiento.estado === 'libre' && !asiento.preferencial)
    .map((asiento) => asiento.numero)
}

// Cada persona usa su propia sesión de navegador, como en la web: el límite de dos compras
// apartadas es por titular y no debe frenar a las demás.
export default function (viaje) {
  const sesion = `k6-integridad-${String(__VU).padStart(6, '0')}-${Date.now()}`
  const apartado = intentarApartar(viaje, sesion)
  if (apartado === null) return
  comprar(apartado, sesion)
}

// Prueba los asientos en orden al azar hasta que uno se aparta o todos están ocupados. Devuelve el
// asiento y la compra, o null si no quedó ninguno.
function intentarApartar(viaje, sesion) {
  for (const asiento of barajar(viaje.asientos)) {
    const respuesta = http.post(
      `${url}/api/salidas/${viaje.salidaId}/apartados`,
      JSON.stringify({ origen: viaje.origen, destino: viaje.destino, asiento }),
      { headers: { 'Content-Type': 'application/json', 'X-Sesion-Compra': sesion }, tags: { nombre: 'apartar' } },
    )
    // Perder la carrera por un asiento es una respuesta correcta: la API dice «asiento ocupado».
    const respondioBien = check(respuesta, {
      'aparta o responde asiento ocupado': (r) => r.status === 201 || (r.status === 409 && r.json('codigo') === 'asiento-ocupado'),
    })
    if (!respondioBien) return null

    if (respuesta.status === 201) {
      apartadosLogrados.add(1)
      return { asiento, compra: respuesta.json('id') }
    }
    rechazosPorAsientoOcupado.add(1)
  }
  return null
}

function barajar(lista) {
  const copia = [...lista]
  for (let i = copia.length - 1; i > 0; i--) {
    const j = alAzarHasta(i + 1)
    ;[copia[i], copia[j]] = [copia[j], copia[i]]
  }
  return copia
}

// Quien consiguió su asiento llena los datos del pasajero y paga con la tarjeta de prueba aprobada.
// El documento sale del número de la persona virtual para que ninguna repita pasajero en el viaje.
function comprar({ asiento, compra }, sesion) {
  const cabeceras = { 'Content-Type': 'application/json', 'X-Sesion-Compra': sesion }
  const documento = String(10000000 + __VU)
  const datos = http.put(
    `${url}/api/compras/${compra}/pasajeros`,
    JSON.stringify({
      pasajeros: [
        { asiento, tipoDocumento: 'DNI', numeroDocumento: documento, nombres: 'Prueba', apellidos: `Carga ${__VU}`, fechaNacimiento: '1990-05-17' },
      ],
      contacto: { correo: `carga${__VU}@example.com`, celular: `9${documento}`, tipoDocumento: 'DNI', numeroDocumento: documento },
    }),
    { headers: cabeceras, tags: { nombre: 'datos' } },
  )
  if (!check(datos, { 'guarda los datos del pasajero': (r) => r.status === 204 })) return

  const pago = http.post(`${url}/api/compras/${compra}/pago`, JSON.stringify({ token: 'tkn_prueba_aprobada' }), {
    headers: cabeceras,
    tags: { nombre: 'pago' },
  })
  const aprobado = check(pago, { 'el pago se aprueba': (r) => r.status === 201 && r.json('estado') === 'aprobado' })
  if (aprobado) pagosAprobados.add(1)
}

// Cuando todas terminaron, el mapa dice la verdad: cada asiento disputado se vendió una vez, y
// ninguno quedó apartado a medias con un pago aprobado o sin él.
export function teardown(viaje) {
  const consulta = `origen=${viaje.origen}&destino=${viaje.destino}`
  const mapa = http.get(`${url}/api/salidas/${viaje.salidaId}/asientos?${consulta}`, { tags: { nombre: 'mapa' } })
  const estados = mapa.status === 200 ? mapa.json('asientos').filter((asiento) => viaje.asientos.includes(asiento.numero)).map((asiento) => asiento.estado) : []

  check(estados, {
    'el mapa responde con todos los asientos disputados': (e) => e.length === viaje.asientos.length,
    'se vendieron exactamente los asientos esperados': (e) => e.filter((estado) => estado === 'vendido').length === esperados,
    'ningún asiento quedó apartado sin vender': (e) => !e.includes('apartado'),
  })
}