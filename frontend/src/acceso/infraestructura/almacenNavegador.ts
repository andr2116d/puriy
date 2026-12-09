import type { AlmacenSesion } from '../aplicacion/puertos'
import { esRol } from '../dominio/rol'
import type { Sesion } from '../dominio/sesion'

const llave = 'puriy.sesion'

function esSesion(valor: unknown): valor is Sesion {
  if (typeof valor !== 'object' || valor === null) return false
  const sesion = valor as Record<string, unknown>
  return (
    (sesion.grupo === 'pasajeros' || sesion.grupo === 'personal') &&
    esRol(sesion.rol) &&
    typeof sesion.acceso === 'string' &&
    typeof sesion.renovacion === 'string' &&
    typeof sesion.venceEn === 'number'
  )
}

export function crearAlmacenNavegador(almacenamiento: Storage): AlmacenSesion {
  function borrar() {
    almacenamiento.removeItem(llave)
  }

  return {
    leer() {
      const guardado = almacenamiento.getItem(llave)
      if (guardado === null) return null
      try {
        const sesion: unknown = JSON.parse(guardado)
        if (esSesion(sesion)) return sesion
      } catch {
        // Un valor roto se trata igual que uno con otra forma: se descarta.
      }
      borrar()
      return null
    },
    guardar(sesion) {
      almacenamiento.setItem(llave, JSON.stringify(sesion))
    },
    borrar,
  }
}
