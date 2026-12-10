import { campo, fecha, numero, texto } from '../../acceso/infraestructura/pedirConToken'
import type { ApiBusqueda } from '../aplicacion/puertos'
import { BusquedaRechazadaError } from '../dominio/errores'
import type { Conexion, Parada, Servicio, Viaje } from '../dominio/viaje'

async function pedir(ruta: string): Promise<unknown> {
  const respuesta = await fetch(ruta)
  const cuerpo: unknown = await respuesta.json().catch(() => null)
  if (respuesta.status === 400) throw new BusquedaRechazadaError(texto(cuerpo, 'error') ?? 'La búsqueda no es válida.')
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
  }
}
