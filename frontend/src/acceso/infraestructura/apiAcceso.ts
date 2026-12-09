import type { ApiAcceso } from '../aplicacion/puertos'
import { SesionVencidaError, SinPermisoError } from '../dominio/errores'
import { esRol, type Panel } from '../dominio/rol'

async function pedir(ruta: string, tokenAcceso: string): Promise<unknown> {
  const respuesta = await fetch(ruta, { headers: { Authorization: `Bearer ${tokenAcceso}` } })
  if (respuesta.status === 401) throw new SesionVencidaError()
  if (respuesta.status === 403) throw new SinPermisoError()
  if (!respuesta.ok) throw new Error(`la API respondió ${respuesta.status} en ${ruta}`)
  return respuesta.json()
}

function campo(cuerpo: unknown, nombre: string): unknown {
  return typeof cuerpo === 'object' && cuerpo !== null ? (cuerpo as Record<string, unknown>)[nombre] : undefined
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
