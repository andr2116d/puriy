import { campo, fecha, numero, texto } from '../../compartido/leerJson'
import type { ApiBusqueda } from '../aplicacion/puertos'
import { BusquedaRechazadaError } from '../dominio/errores'
import type { FichaDelViaje, FotoDelBus, ParadaDelRecorrido, PisoDelBus, TerminalDeEmbarque } from '../dominio/ficha'
import type { DetalleViaje, ServicioDelViaje } from '../dominio/servicio'
import type { Conexion, Parada, Servicio, Viaje } from '../dominio/viaje'

async function pedir(ruta: string): Promise<unknown> {
  const respuesta = await fetch(ruta)
  const cuerpo: unknown = await respuesta.json().catch(() => null)
  // 400, 404 y 409 traen un mensaje para el pasajero: búsqueda inválida, viaje que no existe o que ya no se vende.
  if ([400, 404, 409].includes(respuesta.status)) {
    throw new BusquedaRechazadaError(texto(cuerpo, 'error') ?? 'La búsqueda no es válida.')
  }
  if (!respuesta.ok) throw new Error(`la API respondió ${respuesta.status} en ${ruta}`)
  return cuerpo
}

function viajeIncompleto(): Error {
  return new Error('la API devolvió un viaje incompleto')
}

function aParada(cuerpo: unknown): Parada {
  const orden = numero(cuerpo, 'orden')
  const ciudad = texto(cuerpo, 'ciudad')
  const terminal = texto(cuerpo, 'terminal')
  const hora = fecha(cuerpo, 'hora')
  if (orden === undefined || ciudad === undefined || terminal === undefined || hora === undefined) throw viajeIncompleto()
  return { orden, ciudad, terminal, hora }
}

function aServicio(cuerpo: unknown): Servicio {
  const tipoAsiento = texto(cuerpo, 'tipoAsiento')
  const precioCentimos = numero(cuerpo, 'precioCentimos')
  if (tipoAsiento === undefined || precioCentimos === undefined) throw viajeIncompleto()
  return { tipoAsiento, precioCentimos }
}

function aViaje(cuerpo: unknown): Viaje {
  const salidaId = numero(cuerpo, 'salidaId')
  const duracionMinutos = numero(cuerpo, 'duracionMinutos')
  const precioDesdeCentimos = numero(cuerpo, 'precioDesdeCentimos')
  const asientosLibres = numero(cuerpo, 'asientosLibres')
  const servicios = campo(cuerpo, 'servicios')
  if (
    salidaId === undefined ||
    duracionMinutos === undefined ||
    precioDesdeCentimos === undefined ||
    asientosLibres === undefined ||
    !Array.isArray(servicios)
  ) {
    throw viajeIncompleto()
  }
  return {
    salidaId,
    sube: aParada(campo(cuerpo, 'sube')),
    baja: aParada(campo(cuerpo, 'baja')),
    duracionMinutos,
    precioDesdeCentimos,
    servicios: servicios.map(aServicio),
    asientosLibres,
  }
}

function aConexion(cuerpo: unknown): Conexion {
  const esperaMinutos = numero(cuerpo, 'esperaMinutos')
  const duracionMinutos = numero(cuerpo, 'duracionMinutos')
  const precioDesdeCentimos = numero(cuerpo, 'precioDesdeCentimos')
  if (esperaMinutos === undefined || duracionMinutos === undefined || precioDesdeCentimos === undefined) {
    throw new Error('la API devolvió una conexión incompleta')
  }
  return {
    primero: aViaje(campo(cuerpo, 'primero')),
    segundo: aViaje(campo(cuerpo, 'segundo')),
    esperaMinutos,
    duracionMinutos,
    precioDesdeCentimos,
  }
}

function aServicioDelViaje(cuerpo: unknown): ServicioDelViaje {
  const tipoAsiento = texto(cuerpo, 'tipoAsiento')
  const pisos = campo(cuerpo, 'pisos')
  const precioCentimos = numero(cuerpo, 'precioCentimos')
  const asientosLibres = numero(cuerpo, 'asientosLibres')
  const agotado = campo(cuerpo, 'agotado')
  if (
    tipoAsiento === undefined ||
    !Array.isArray(pisos) ||
    !pisos.every((piso) => typeof piso === 'number') ||
    precioCentimos === undefined ||
    asientosLibres === undefined ||
    typeof agotado !== 'boolean'
  ) {
    throw viajeIncompleto()
  }
  return { tipoAsiento, pisos, precioCentimos, asientosLibres, agotado }
}

function aDetalleViaje(cuerpo: unknown): DetalleViaje {
  const salidaId = numero(cuerpo, 'salidaId')
  const duracionMinutos = numero(cuerpo, 'duracionMinutos')
  const comodidades = campo(cuerpo, 'comodidades')
  const servicios = campo(cuerpo, 'servicios')
  if (
    salidaId === undefined ||
    duracionMinutos === undefined ||
    !Array.isArray(comodidades) ||
    !comodidades.every((comodidad) => typeof comodidad === 'string') ||
    !Array.isArray(servicios)
  ) {
    throw viajeIncompleto()
  }
  return {
    salidaId,
    sube: aParada(campo(cuerpo, 'sube')),
    baja: aParada(campo(cuerpo, 'baja')),
    duracionMinutos,
    comodidades,
    servicios: servicios.map(aServicioDelViaje),
  }
}

function fichaIncompleta(): Error {
  return new Error('la API devolvió una ficha incompleta')
}

// Las partes de la ficha usan el mismo error, así una respuesta rota se reconoce sin importar dónde.
function comoFicha<T>(leer: () => T): T {
  try {
    return leer()
  } catch {
    throw fichaIncompleta()
  }
}

function aParadaDelRecorrido(cuerpo: unknown): ParadaDelRecorrido {
  const sube = campo(cuerpo, 'sube')
  const baja = campo(cuerpo, 'baja')
  if (typeof sube !== 'boolean' || typeof baja !== 'boolean') throw fichaIncompleta()
  return { ...comoFicha(() => aParada(cuerpo)), sube, baja }
}

function aTerminalDeEmbarque(cuerpo: unknown): TerminalDeEmbarque {
  const nombre = texto(cuerpo, 'nombre')
  const ciudad = texto(cuerpo, 'ciudad')
  const direccion = texto(cuerpo, 'direccion')
  const referencia = texto(cuerpo, 'referencia')
  if (nombre === undefined || ciudad === undefined || direccion === undefined || referencia === undefined) throw fichaIncompleta()
  return { nombre, ciudad, direccion, referencia }
}

function aPisoDelBus(cuerpo: unknown): PisoDelBus {
  const numeroDePiso = numero(cuerpo, 'numero')
  const tipoAsiento = texto(cuerpo, 'tipoAsiento')
  const asientos = numero(cuerpo, 'asientos')
  if (numeroDePiso === undefined || tipoAsiento === undefined || asientos === undefined) throw fichaIncompleta()
  return { numero: numeroDePiso, tipoAsiento, asientos }
}

function aFotoDelBus(cuerpo: unknown): FotoDelBus {
  const versiones = campo(cuerpo, 'versiones')
  if (!Array.isArray(versiones)) throw fichaIncompleta()
  return {
    versiones: versiones.map((version: unknown) => {
      const ancho = numero(version, 'ancho')
      const url = texto(version, 'url')
      if (ancho === undefined || url === undefined) throw fichaIncompleta()
      return { ancho, url }
    }),
  }
}

function aFicha(cuerpo: unknown): FichaDelViaje {
  const salidaId = numero(cuerpo, 'salidaId')
  const recorrido = campo(cuerpo, 'recorrido')
  const presentarse = fecha(cuerpo, 'presentarse')
  const pisos = campo(cuerpo, 'pisos')
  const fotos = campo(cuerpo, 'fotos')
  if (salidaId === undefined || !Array.isArray(recorrido) || presentarse === undefined || !Array.isArray(pisos) || !Array.isArray(fotos)) {
    throw fichaIncompleta()
  }
  return {
    salidaId,
    recorrido: recorrido.map(aParadaDelRecorrido),
    embarque: aTerminalDeEmbarque(campo(cuerpo, 'embarque')),
    presentarse,
    pisos: pisos.map(aPisoDelBus),
    fotos: fotos.map(aFotoDelBus),
  }
}

export function crearApiBusqueda(): ApiBusqueda {
  return {
    async ciudades() {
      const cuerpo = await pedir('/api/ciudades')
      if (!Array.isArray(cuerpo) || !cuerpo.every((ciudad) => typeof ciudad === 'string')) {
        throw new Error('la API no devolvió la lista de ciudades')
      }
      return cuerpo
    },

    async viajes(origen, destino, fecha) {
      const cuerpo = await pedir(`/api/viajes?${new URLSearchParams({ origen, destino, fecha })}`)
      const viajes = campo(cuerpo, 'viajes')
      const conexiones = campo(cuerpo, 'conexiones')
      if (!Array.isArray(viajes) || !Array.isArray(conexiones)) throw new Error('la API no devolvió la lista de viajes')
      return { viajes: viajes.map(aViaje), conexiones: conexiones.map(aConexion) }
    },

    async servicios(salidaId, sube, baja) {
      const consulta = new URLSearchParams({ sube: String(sube), baja: String(baja) })
      return aDetalleViaje(await pedir(`/api/viajes/${salidaId}/servicios?${consulta}`))
    },

    async ficha(salidaId, sube, baja) {
      const consulta = new URLSearchParams({ sube: String(sube), baja: String(baja) })
      return aFicha(await pedir(`/api/viajes/${salidaId}/ficha?${consulta}`))
    },
  }
}
