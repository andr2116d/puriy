import { useRoute, useRouter } from 'vue-router'

import { SesionVencidaError } from '../dominio/errores'

// useSesionVencida devuelve una función que manda a iniciar sesión, con la dirección de vuelta,
// cuando la causa es una sesión vencida. Dice si lo hizo, para que la pantalla no muestre el error.
export function useSesionVencida() {
  const ruta = useRoute()
  const ruteador = useRouter()

  return async function volverSiVencio(causa: unknown): Promise<boolean> {
    if (!(causa instanceof SesionVencidaError)) return false
    await ruteador.replace({ name: 'iniciar-sesion', query: { volver: ruta.fullPath } })
    return true
  }
}
