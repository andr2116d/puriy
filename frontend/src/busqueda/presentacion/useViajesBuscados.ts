import { ref, watch, type Ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import type { Resultado } from '../aplicacion/busqueda'
import type { PedidoBusqueda } from '../dominio/busqueda'
import { BusquedaInvalidaError, BusquedaRechazadaError } from '../dominio/errores'
import { useBusqueda } from './llaveBusqueda'
import { mensajeDeRechazo } from './mensajes'
import { claveDePedido } from './rutaBusqueda'

export function useViajesBuscados(pedido: Ref<PedidoBusqueda>) {
  const busqueda = useBusqueda()
  const resultado = ref<Resultado | null>(null)
  const cargando = ref(true)
  const error = ref('')
  const sePuedeReintentar = ref(false)
  let vigente = 0

  async function buscar() {
    // Si la persona cambia la búsqueda antes de que llegue la respuesta anterior, esa respuesta se descarta.
    const esta = ++vigente
    cargando.value = true
    error.value = ''
    sePuedeReintentar.value = false
    try {
      const encontrado = await busqueda.buscar(pedido.value)
      if (esta === vigente) resultado.value = encontrado
    } catch (causa) {
      if (esta !== vigente) return
      resultado.value = null
      if (causa instanceof BusquedaInvalidaError) error.value = mensajeDeRechazo[causa.motivo]
      else if (causa instanceof BusquedaRechazadaError) error.value = causa.message
      else {
        error.value = mensajeDeError(causa)
        sePuedeReintentar.value = true
      }
    } finally {
      if (esta === vigente) cargando.value = false
    }
  }

  // Cambiar el orden o los filtros cambia la dirección, pero no la búsqueda: no se vuelve a pedir.
  watch(() => claveDePedido(pedido.value), buscar, { immediate: true })

  return { resultado, cargando, error, sePuedeReintentar, buscar }
}
