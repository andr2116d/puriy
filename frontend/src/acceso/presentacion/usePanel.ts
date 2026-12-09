import { onMounted, ref, toValue, type MaybeRefOrGetter } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { SesionVencidaError } from '../dominio/errores'
import type { Panel } from '../dominio/rol'
import { useAcceso } from './llaveAcceso'
import { mensajeDeError } from './mensajes'

export function usePanel(panel: MaybeRefOrGetter<Panel>) {
  const acceso = useAcceso()
  const ruta = useRoute()
  const ruteador = useRouter()

  const nombre = ref('')
  const cargando = ref(true)
  const error = ref('')

  async function cargar() {
    cargando.value = true
    error.value = ''
    try {
      nombre.value = await acceso.abrirPanel(toValue(panel))
    } catch (causa) {
      if (causa instanceof SesionVencidaError) {
        await ruteador.replace({ name: 'iniciar-sesion', query: { volver: ruta.fullPath } })
        return
      }
      error.value = mensajeDeError(causa)
    } finally {
      cargando.value = false
    }
  }

  onMounted(cargar)

  return { nombre, cargando, error, cargar }
}
