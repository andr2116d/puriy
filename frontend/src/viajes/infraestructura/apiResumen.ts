import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { campo, numero, texto } from '../../compartido/leerJson'
import type { ApiResumen } from '../aplicacion/puertosResumen'
import type { RutaFrecuente } from '../dominio/resumen'

// null es una ruta que no hay (sin viajes); undefined es una ruta mal formada.
function aRuta(cuerpo: unknown): RutaFrecuente | null | undefined {
  if (cuerpo === null) return null
  const origen = texto(cuerpo, 'origen')
  const destino = texto(cuerpo, 'destino')
  const veces = numero(cuerpo, 'veces')
  return origen === undefined || destino === undefined || veces === undefined ? undefined : { origen, destino, veces }
}

export function crearApiResumen(): ApiResumen {
  return {
    async miResumen(tokenAcceso) {
      const ruta = '/api/mis-viajes/resumen'
      const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso)
      if (estado !== 200) throw new Error(`la API respondio ${estado} en ${ruta}`)
      const viajes = numero(cuerpo, 'viajes')
      const totalCentimos = numero(cuerpo, 'totalCentimos')
      const rutaFrecuente = aRuta(campo(cuerpo, 'rutaFrecuente'))
      const asientoMasUsado = campo(cuerpo, 'asientoMasUsado')
      if (
        viajes === undefined ||
        totalCentimos === undefined ||
        rutaFrecuente === undefined ||
        (asientoMasUsado !== null && typeof asientoMasUsado !== 'number')
      ) {
        throw new Error('la API no devolvio el resumen de viajes')
      }
      return { viajes, totalCentimos, rutaFrecuente, asientoMasUsado }
    },
  }
}