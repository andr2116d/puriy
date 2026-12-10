import type { ApiAcceso } from '../aplicacion/puertos'
import { esRol, type Panel } from '../dominio/rol'
import { campo } from '../../compartido/leerJson'
import { pedirConToken } from './pedirConToken'

async function pedir(ruta: string, tokenAcceso: string): Promise<unknown> {
  const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso)
  if (estado !== 200) throw new Error(`la API respondió ${estado} en ${ruta}`)
  return cuerpo
}

export function crearApiAcceso(): ApiAcceso {
  return {
    async rolDe(tokenAcceso) {
      const rol = campo(await pedir('/api/sesion', tokenAcceso), 'rol')
      if (!esRol(rol)) throw new Error(`la API devolvió un rol desconocido: ${String(rol)}`)
      return rol
    },

    async nombrePanel(panel: Panel, tokenAcceso) {
      const nombre = campo(await pedir(`/api/paneles/${panel}`, tokenAcceso), 'panel')
      if (typeof nombre !== 'string') throw new Error('la API no devolvió el nombre del panel')
      return nombre
    },
  }
}
