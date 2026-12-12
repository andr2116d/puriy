import { onMounted, ref, toValue, type MaybeRefOrGetter } from 'vue'

import type { Panel } from '../dominio/rol'
import { useAcceso } from './llaveAcceso'
import { mensajeDeError } from './mensajes'
import { useSesionVencida } from './useSesionVencida'

export function usePanel(panel: MaybeRefOrGetter<Panel>) {
  const acceso = useAcceso()
  const volverSiVencio = useSesionVencida()

  const nombre = ref('')
  const cargando = ref(true)
  const error = ref('')

  async function cargar() {
    cargando.value = true
    error.value = ''
    try {
      nombre.value = await acceso.abrirPanel(toValue(panel))
    } catch (causa) {
      if (await volverSiVencio(causa)) return
      error.value = mensajeDeError(causa)
    } finally {
      cargando.value = false
    }
  }

  onMounted(cargar)

  return { nombre, cargando, error, cargar }
}
