import { onMounted, ref } from 'vue'

import type { Persona } from '../dominio/viajeros'
import { usePasajeros } from './llavePasajeros'

export function usePasajerosFrecuentes() {
  const pasajeros = usePasajeros()
  const frecuentes = ref<Persona[]>([])

  onMounted(async () => {
    try {
      frecuentes.value = await pasajeros.frecuentes()
    } catch {
      // Son solo un atajo: si no cargan, los datos se escriben a mano como siempre.
      frecuentes.value = []
    }
  })

  return frecuentes
}
