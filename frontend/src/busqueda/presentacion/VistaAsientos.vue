<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { BusquedaRechazadaError } from '../dominio/errores'
import { textoDePisos, totalDeLaCompra, type DetalleViaje, type ServicioDelViaje } from '../dominio/servicio'
import { formatearHora, formatearSoles } from '../dominio/viaje'
import { useBusqueda } from './llaveBusqueda'
import { consultaSinElegido, elegidoDeConsulta, idaDeConsulta, tramoDeConsulta } from './rutaBusqueda'
import { mensajeDeLectura, sinTramo } from './useDetalleDelViaje'

// Página mínima: muestra lo elegido con el precio vigente hasta que llegue el mapa de asientos (HU06).
interface TramoPedido {
  titulo: string
  salidaId: number
  sube: number
  baja: number
  tipoAsiento: string
}

interface TramoLeido {
  titulo: string
  detalle: DetalleViaje
  servicio: ServicioDelViaje
}

const ruta = useRoute()
const busqueda = useBusqueda()

const pedidos = computed<TramoPedido[] | null>(() => {
  const actual = tramoDeConsulta(ruta.query)
  const tipoAsiento = elegidoDeConsulta(ruta.query)
  if (!actual || !tipoAsiento) return null
  const este = { salidaId: Number(ruta.params.salida), sube: actual.sube, baja: actual.baja, tipoAsiento }
  const ida = actual.tramo === 'vuelta' ? idaDeConsulta(ruta.query) : null
  return ida ? [{ titulo: 'Ida', ...ida }, { titulo: 'Vuelta', ...este }] : [{ titulo: 'Tu viaje', ...este }]
})

const leidos = ref<TramoLeido[]>([])
const cargando = ref(true)
const error = ref('')

const total = computed(() => totalDeLaCompra(leidos.value.map((tramo) => tramo.servicio.precioCentimos)))
const volver = computed(() => ({ name: 'viaje', params: { salida: ruta.params.salida }, query: consultaSinElegido(ruta.query) }))

async function leerTramo(pedido: TramoPedido): Promise<TramoLeido> {
  const detalle = await busqueda.servicios(pedido.salidaId, pedido.sube, pedido.baja)
  const servicio = detalle.servicios.find((s) => s.tipoAsiento === pedido.tipoAsiento)
  if (!servicio || servicio.agotado) {
    throw new BusquedaRechazadaError(`${pedido.tipoAsiento} ya no tiene asientos libres en tu tramo. Vuelve y elige otro servicio.`)
  }
  return { titulo: pedido.titulo, detalle, servicio }
}

async function cargar() {
  cargando.value = true
  error.value = ''
  leidos.value = []
  try {
    if (!pedidos.value) throw new BusquedaRechazadaError(sinTramo)
    leidos.value = await Promise.all(pedidos.value.map(leerTramo))
  } catch (causa) {
    error.value = mensajeDeLectura(causa)
  } finally {
    cargando.value = false
  }
}

watch(() => ruta.fullPath, cargar, { immediate: true })
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(760px,calc(100%-2rem))] pt-8 pb-20 sm:pt-12">
    <RouterLink
      :to="volver"
      data-test="volver"
      class="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-noche/70 transition hover:text-noche"
    >
      <svg
        viewBox="0 0 24 24"
        class="size-4"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        aria-hidden="true"
      ><path d="M19 12H5m6 6-6-6 6-6" /></svg>
      Volver al viaje
    </RouterLink>

    <h1 class="mt-6 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      Elige tu asiento
    </h1>

    <p
      class="sr-only"
      role="status"
    >
      {{ cargando ? 'Revisando tu elección…' : '' }}
    </p>

    <div
      v-if="error"
      class="mt-6"
    >
      <MensajeError :mensaje="error" />
    </div>

    <template v-else-if="!cargando">
      <ol class="mt-8 grid gap-4">
        <li
          v-for="(tramo, indice) in leidos"
          :key="tramo.titulo"
          data-test="eleccion"
          class="entrada-escalonada grid gap-3 rounded-2xl border border-noche/10 bg-white p-5 sm:grid-cols-[1fr_auto] sm:items-center sm:p-6"
          :style="{ '--sibling-index': indice + 1 }"
        >
          <div>
            <p class="text-sm text-noche/60">
              {{ tramo.titulo }}
            </p>
            <p class="text-lg font-medium tracking-tight">
              {{ tramo.detalle.sube.ciudad }} a {{ tramo.detalle.baja.ciudad }} · {{ formatearHora(tramo.detalle.sube.hora) }}
            </p>
            <p class="text-sm text-noche/65">
              {{ tramo.servicio.tipoAsiento }} · {{ textoDePisos(tramo.servicio.pisos) }}
            </p>
          </div>
          <p class="text-2xl font-medium tracking-tighter tabular-nums">
            {{ formatearSoles(tramo.servicio.precioCentimos) }}
          </p>
        </li>
      </ol>

      <p
        data-test="total"
        class="mt-6 flex items-baseline justify-between border-t border-dashed border-noche/20 pt-5 text-lg"
      >
        Total
        <strong class="text-3xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(total) }}</strong>
      </p>

      <p class="mt-10 rounded-2xl border border-dashed border-noche/20 px-6 py-10 text-center text-noche/70">
        Aquí verás el mapa del bus para elegir tu asiento.
      </p>
    </template>
  </main>
</template>
