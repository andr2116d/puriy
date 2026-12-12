import { onMounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import type { CualesViajes, Viaje } from '../dominio/viaje'
import { useViajes } from './llaveViajes'

export function useMisViajes() {
  const viajes = useViajes()
  const volverSiVencio = useSesionVencida()

  const cuales = ref<CualesViajes>('proximos')
  const lista = ref<Viaje[]>([])
  const hayMas = ref(false)
  const pagina = ref(1)
  const cargando = ref(true)
  const cargandoMas = ref(false)
  const error = ref('')
  // Solo vale la última petición: si se cambia de lista, la respuesta que llega tarde se descarta.
  let peticion = 0

  async function cargar(pedida: CualesViajes, numero: number) {
    const mia = ++peticion
    error.value = ''
    try {
      const resultado = await viajes.misViajes(pedida, numero)
      if (mia !== peticion) return
      lista.value = numero === 1 ? resultado.viajes : [...lista.value, ...resultado.viajes]
      hayMas.value = resultado.hayMas
      pagina.value = numero
    } catch (causa) {
      if (mia !== peticion) return
      if (await volverSiVencio(causa)) return
      error.value = mensajeDeError(causa)
    } finally {
      if (mia === peticion) {
        cargando.value = false
        cargandoMas.value = false
      }
    }
  }

  function elegir(nueva: CualesViajes) {
    cuales.value = nueva
    lista.value = []
    hayMas.value = false
    cargando.value = true
    return cargar(nueva, 1)
  }

  function cargarMas() {
    if (!hayMas.value || cargandoMas.value) return Promise.resolve()
    cargandoMas.value = true
    return cargar(cuales.value, pagina.value + 1)
  }

  onMounted(() => cargar(cuales.value, 1))

  return { cuales, viajes: lista, hayMas, cargando, cargandoMas, error, elegir, cargarMas }
}
