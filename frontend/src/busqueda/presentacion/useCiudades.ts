import { computed, onMounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useBusqueda } from './llaveBusqueda'

export function useCiudades() {
  const busqueda = useBusqueda()
  const ciudades = ref<string[]>([])
  const cargadas = ref(false)
  const errorCiudades = ref('')
  // Una lista que llegó vacía quiere decir que todavía no hay rutas, no que falló la lectura.
  const sinCiudades = computed(() => cargadas.value && ciudades.value.length === 0)

  onMounted(async () => {
    try {
      ciudades.value = await busqueda.ciudades()
      cargadas.value = true
    } catch (causa) {
      errorCiudades.value = mensajeDeError(causa)
    }
  })

  return { ciudades, errorCiudades, sinCiudades }
}
