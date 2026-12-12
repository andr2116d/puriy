<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import type { TramoDeSalida } from '../../reserva/dominio/mapa'
import SeleccionAsientos from '../../reserva/presentacion/SeleccionAsientos.vue'
import { BusquedaRechazadaError } from '../dominio/errores'
import { textoDePisos, totalDeLaCompra, type DetalleViaje, type ServicioDelViaje } from '../dominio/servicio'
import { formatearHora, formatearSoles } from '../dominio/viaje'
import { useBusqueda } from './llaveBusqueda'
import { consultaSinElegido, elegidoDeConsulta, idaDeConsulta, tramoDeConsulta } from './rutaBusqueda'
import { mensajeDeLectura, sinTramo } from './useDetalleDelViaje'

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
  viaje: TramoDeSalida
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
// En ida y vuelta se ve un mapa a la vez; los dos siguen contando su tiempo.
const mapaActivo = ref(0)
const cargando = ref(true)
// Cuántos asientos tiene elegidos cada tramo; para continuar, todos necesitan al menos uno.
const elegidos = ref<number[]>([])
const puedeContinuar = computed(() => leidos.value.length > 0 && leidos.value.every((_, i) => (elegidos.value[i] ?? 0) > 0))
const pasajeros = computed(() => ({ name: 'pasajeros', params: { salida: ruta.params.salida }, query: ruta.query }))
const error = ref('')

const total = computed(() => totalDeLaCompra(leidos.value.map((tramo) => tramo.servicio.precioCentimos)))
const volver = computed(() => ({ name: 'viaje', params: { salida: ruta.params.salida }, query: consultaSinElegido(ruta.query) }))

async function leerTramo(pedido: TramoPedido): Promise<TramoLeido> {
  const detalle = await busqueda.servicios(pedido.salidaId, pedido.sube, pedido.baja)
  const servicio = detalle.servicios.find((s) => s.tipoAsiento === pedido.tipoAsiento)
  if (!servicio || servicio.agotado) {
    throw new BusquedaRechazadaError(`${pedido.tipoAsiento} ya no tiene asientos libres en tu tramo. Vuelve y elige otro servicio.`)
  }
  const viaje = { salidaId: pedido.salidaId, origen: pedido.sube, destino: pedido.baja }
  return { titulo: pedido.titulo, detalle, servicio, viaje }
}

async function cargar() {
  cargando.value = true
  error.value = ''
  leidos.value = []
  elegidos.value = []
  mapaActivo.value = 0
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
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-8 pb-40 sm:pt-12 lg:pb-20">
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
        Precio por pasajero
        <strong class="text-3xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(total) }}</strong>
      </p>

      <div
        v-if="leidos.length > 1"
        class="mt-10 inline-grid auto-cols-fr grid-flow-col gap-1 rounded-full bg-noche/5 p-1"
        role="group"
        aria-label="Mapa que se muestra"
      >
        <button
          v-for="(tramo, indice) in leidos"
          :key="tramo.titulo"
          type="button"
          :aria-pressed="indice === mapaActivo"
          class="min-h-11 rounded-full px-6 text-sm font-medium transition duration-300"
          :class="indice === mapaActivo ? 'bg-noche text-arena shadow-lg shadow-noche/20' : 'text-noche/70 hover:text-noche'"
          @click="mapaActivo = indice"
        >
          Asientos de {{ tramo.titulo.toLowerCase() }}
        </button>
      </div>

      <div class="mt-8">
        <SeleccionAsientos
          v-for="(tramo, indice) in leidos"
          v-show="indice === mapaActivo"
          :key="`${tramo.viaje.salidaId}-${tramo.viaje.origen}-${tramo.viaje.destino}`"
          :viaje="tramo.viaje"
          :tipo-asiento="tramo.servicio.tipoAsiento"
          @elegidos="elegidos[indice] = $event"
        />
      </div>

      <div
        v-if="puedeContinuar"
        class="mt-8 flex justify-end"
      >
        <RouterLink
          :to="pasajeros"
          data-test="continuar"
          class="inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-lg bg-amanecer px-8 font-semibold text-noche transition hover:bg-ambar active:scale-[0.98] sm:w-auto"
        >
          Continuar con los datos
        </RouterLink>
      </div>
    </template>
  </main>
</template>
