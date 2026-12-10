import { onMounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useBusqueda } from './llaveBusqueda'

export function useCiudades() {
  const busqueda = useBusqueda()
  const ciudades = ref<string[]>([])
  const errorCiudades = ref('')

  onMounted(async () => {
    try {
      ciudades.value = await busqueda.ciudades()
    } catch (causa) {
      errorCiudades.value = mensajeDeError(causa)
    }
  })

  return { ciudades, errorCiudades }
}
