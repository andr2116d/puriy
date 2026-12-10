import { ref, watch, type Ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { BusquedaRechazadaError } from '../dominio/errores'
import type { DetalleViaje } from '../dominio/servicio'
import { useBusqueda } from './llaveBusqueda'
import type { TramoElegido } from './rutaBusqueda'

export const sinTramo = 'No sabemos dónde subes ni dónde bajas en este viaje. Vuelve a buscar.'

// Lee el viaje cada vez, sin guardar nada: así el precio que se muestra es siempre el vigente.
export function useDetalleDelViaje(salidaId: Ref<number>, tramo: Ref<TramoElegido | null>) {
  const busqueda = useBusqueda()
  const detalle = ref<DetalleViaje | null>(null)
  const cargando = ref(true)
  const error = ref('')
  const sePuedeReintentar = ref(false)
  let vigente = 0

  async function leer(): Promise<DetalleViaje> {
    if (!tramo.value) throw new BusquedaRechazadaError(sinTramo)
    return busqueda.servicios(salidaId.value, tramo.value.sube, tramo.value.baja)
  }

  // Al elegir se vuelve a leer: la respuesta reemplaza lo que se mostraba y descarta una carga pendiente.
  async function releer(): Promise<DetalleViaje> {
    const leido = await leer()
    vigente++
    detalle.value = leido
    cargando.value = false
    return leido
  }

  async function cargar() {
    const esta = ++vigente
    cargando.value = true
    error.value = ''
    sePuedeReintentar.value = false
    try {
      const leido = await leer()
      if (esta !== vigente) return
      detalle.value = leido
    } catch (causa) {
      if (esta !== vigente) return
      detalle.value = null
      error.value = mensajeDeLectura(causa)
      sePuedeReintentar.value = !(causa instanceof BusquedaRechazadaError)
    } finally {
      if (esta === vigente) cargando.value = false
    }
  }

  watch(() => [salidaId.value, tramo.value?.sube, tramo.value?.baja], cargar, { immediate: true })

  return { detalle, cargando, error, sePuedeReintentar, cargar, releer }
}

export function mensajeDeLectura(causa: unknown): string {
  return causa instanceof BusquedaRechazadaError ? causa.message : mensajeDeError(causa)
}
