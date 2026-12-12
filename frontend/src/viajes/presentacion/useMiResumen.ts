import { onMounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import type { ResumenDeViajes } from '../dominio/resumen'
import { useResumen } from './llaveResumen'

export function useMiResumen() {
  const servicio = useResumen()
  const volverSiVencio = useSesionVencida()

  const resumen = ref<ResumenDeViajes | null>(null)
  const cargando = ref(true)
  const error = ref('')

  async function cargar() {
    try {
      resumen.value = await servicio.miResumen()
    } catch (causa) {
      if (await volverSiVencio(causa)) return
      error.value = mensajeDeError(causa)
    } finally {
      cargando.value = false
    }
  }

  onMounted(cargar)

  return { resumen, cargando, error }
}