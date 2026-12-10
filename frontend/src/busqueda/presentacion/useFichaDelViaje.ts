import { ref, watch, type Ref } from 'vue'

import type { FichaDelViaje } from '../dominio/ficha'
import { useBusqueda } from './llaveBusqueda'
import type { TramoElegido } from './rutaBusqueda'

export const fichaQueNoCarga = 'No pudimos cargar el recorrido ni las fotos del bus. Igual puedes elegir tu servicio.'

// La ficha se pide junto con los servicios, pero aparte: si falla, el pasajero igual puede elegir.
export function useFichaDelViaje(salidaId: Ref<number>, tramo: Ref<TramoElegido | null>) {
  const busqueda = useBusqueda()
  const ficha = ref<FichaDelViaje | null>(null)
  const cargando = ref(false)
  const error = ref('')
  let vigente = 0

  async function cargar() {
    const elegido = tramo.value
    const esta = ++vigente
    ficha.value = null
    error.value = ''
    if (!elegido) {
      cargando.value = false
      return
    }
    cargando.value = true
    try {
      const leida = await busqueda.ficha(salidaId.value, elegido.sube, elegido.baja)
      if (esta === vigente) ficha.value = leida
    } catch {
      if (esta === vigente) error.value = fichaQueNoCarga
    } finally {
      if (esta === vigente) cargando.value = false
    }
  }

  watch(() => [salidaId.value, tramo.value?.sube, tramo.value?.baja], cargar, { immediate: true })

  return { ficha, cargando, error, cargar }
}
