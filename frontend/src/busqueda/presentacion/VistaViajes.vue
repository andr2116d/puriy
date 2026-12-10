<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { sumarDias, type PedidoBusqueda } from '../dominio/busqueda'
import { formatearHora, formatearSoles, type Viaje } from '../dominio/viaje'
import BuscadorViajes from './BuscadorViajes.vue'
import ResultadosViajes from './ResultadosViajes.vue'
import ResultadosViajesCargando from './ResultadosViajesCargando.vue'
import ResultadosViajesConexion from './ResultadosViajesConexion.vue'
import { useBusqueda } from './llaveBusqueda'
import {
  claveDePedido,
  consultaConFiltros,
  consultaDePedido,
  consultaDelViaje,
  consultaSinIda,
  filtrosDeConsulta,
  idaDeConsulta,
  pedidoDeConsulta,
  type ClaveTramo,
  type FiltrosVista,
} from './rutaBusqueda'
import { useCiudades } from './useCiudades'
import { useViajesBuscados } from './useViajesBuscados'

const ruta = useRoute()
const ruteador = useRouter()
const hoy = useBusqueda().hoy()
const { ciudades } = useCiudades()

const pedido = computed(() => pedidoDeConsulta(ruta.query))
const { resultado, cargando, error, sePuedeReintentar, buscar } = useViajesBuscados(pedido)

const formatoFecha = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'UTC',
  weekday: 'long',
  day: 'numeric',
  month: 'long',
})

function fechaLegible(fecha: string): string {
  const dia = new Date(`${fecha}T00:00:00Z`)
  return Number.isNaN(dia.getTime()) ? '' : formatoFecha.format(dia)
}

const tramos = computed(() => {
  if (!resultado.value) return []
  const { origen, destino, fecha, regreso } = pedido.value
  const ida = { clave: 'ida' as ClaveTramo, titulo: 'Ida', origen, destino, fecha, oferta: resultado.value.ida }
  if (!resultado.value.vuelta || regreso === undefined) return [ida]
  const vuelta = { clave: 'vuelta' as ClaveTramo, titulo: 'Vuelta', origen: destino, destino: origen, fecha: regreso }
  return [ida, { ...vuelta, oferta: resultado.value.vuelta }]
})

const filtros = computed(() => ({ ida: filtrosDeConsulta(ruta.query, 'ida'), vuelta: filtrosDeConsulta(ruta.query, 'vuelta') }))

// replace y no push: ordenar o filtrar no es un paso más al que volver con el botón atrás.
// En ida y vuelta se elige primero la ida; mientras tanto la vuelta solo se mira.
const ida = computed(() => (pedido.value.regreso === undefined ? null : idaDeConsulta(ruta.query)))
const idaElegida = computed(() => {
  if (!ida.value) return null
  const viaje = resultado.value?.ida.viajes.find((v) => v.salidaId === ida.value?.salidaId)
  const precio = viaje?.servicios.find((s) => s.tipoAsiento === ida.value?.tipoAsiento)?.precioCentimos
  return { tipoAsiento: ida.value.tipoAsiento, viaje, precio }
})

function cambiarIda() {
  return ruteador.push({ query: consultaSinIda(ruta.query) })
}

function enlaceDelViaje(tramo: ClaveTramo) {
  if (tramo === 'vuelta' && !ida.value) return undefined
  return (viaje: Viaje) => ({
    name: 'viaje',
    params: { salida: viaje.salidaId },
    query: consultaDelViaje(ruta.query, tramo, { sube: viaje.sube.orden, baja: viaje.baja.orden }),
  })
}

function filtrar(tramo: ClaveTramo, nuevos: FiltrosVista) {
  return ruteador.replace({ query: consultaConFiltros(ruta.query, tramo, nuevos) })
}

function nuevaBusqueda(nuevo: PedidoBusqueda) {
  return ruteador.push({ name: 'viajes', query: consultaDePedido(nuevo) })
}

function diaSiguiente(clave: ClaveTramo) {
  const actual = pedido.value
  if (clave === 'vuelta' && actual.regreso !== undefined) {
    return nuevaBusqueda({ ...actual, regreso: sumarDias(actual.regreso, 1) })
  }
  return nuevaBusqueda({ ...actual, fecha: sumarDias(actual.fecha, 1) })
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1280px,calc(100%-2rem))] pt-8 pb-20 sm:pt-12">
    <h1 class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      {{ pedido.origen }}
      <svg
        viewBox="0 0 24 24"
        class="size-7 text-amanecer"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        aria-label="a"
        role="img"
      ><path d="M5 12h14m-6-6 6 6-6 6" /></svg>
      {{ pedido.destino }}
    </h1>
    <p class="mt-2 text-sm text-noche/65 first-letter:uppercase">
      {{ fechaLegible(pedido.fecha) }}<template v-if="pedido.regreso">
        · regreso el {{ fechaLegible(pedido.regreso) }}
      </template>
    </p>

    <div class="mt-8">
      <BuscadorViajes
        :key="claveDePedido(pedido)"
        compacto
        :ciudades="ciudades"
        :hoy="hoy"
        :inicial="pedido"
        @buscar="nuevaBusqueda"
      />
    </div>

    <p
      class="sr-only"
      role="status"
    >
      {{ cargando ? 'Buscando viajes…' : '' }}
    </p>

    <div class="mt-10">
      <ResultadosViajesCargando v-if="cargando" />
      <div
        v-else-if="error"
        class="grid justify-items-start gap-4"
      >
        <MensajeError :mensaje="error" />
        <button
          v-if="sePuedeReintentar"
          type="button"
          data-test="reintentar"
          class="min-h-11 rounded-lg border border-noche/15 px-5 font-medium transition hover:border-noche/40"
          @click="buscar"
        >
          Volver a intentar
        </button>
      </div>
      <div
        v-else
        class="grid gap-14"
      >
        <section
          v-for="tramo in tramos"
          :key="tramo.clave"
          :aria-labelledby="`tramo-${tramo.clave}`"
        >
          <h2
            v-if="tramos.length > 1"
            :id="`tramo-${tramo.clave}`"
            class="mb-5 flex items-baseline gap-3 text-2xl font-medium tracking-tight"
          >
            {{ tramo.titulo }}
            <span class="text-sm font-normal text-noche/60">{{ tramo.origen }} a {{ tramo.destino }}, {{ fechaLegible(tramo.fecha) }}</span>
          </h2>
          <p
            v-if="tramo.clave === 'vuelta' && !ida && tramo.oferta.viajes.length > 0"
            class="mb-4 text-sm text-noche/70"
          >
            Primero elige tu ida; después eliges aquí tu vuelta.
          </p>
          <div
            v-if="tramo.clave === 'ida' && idaElegida"
            data-test="ida-elegida"
            class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-ruta/25 bg-white px-5 py-4 sm:px-6"
          >
            <p class="flex items-center gap-3">
              <svg
                viewBox="0 0 24 24"
                class="size-5 shrink-0 text-ruta"
                fill="none"
                stroke="currentColor"
                stroke-width="2.5"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              ><path d="M20 6 9 17l-5-5" /></svg>
              <span>
                <span class="block text-sm text-noche/65">Ida elegida</span>
                <strong class="font-medium">
                  <template v-if="idaElegida.viaje">{{ formatearHora(idaElegida.viaje.sube.hora) }} · </template>{{ idaElegida.tipoAsiento }}<template v-if="idaElegida.precio !== undefined"> · {{ formatearSoles(idaElegida.precio) }}</template>
                </strong>
              </span>
            </p>
            <button
              type="button"
              data-test="cambiar-ida"
              class="min-h-11 font-medium text-quemado underline underline-offset-4"
              @click="cambiarIda"
            >
              Cambiar la ida
            </button>
          </div>
          <ResultadosViajes
            v-else-if="tramo.oferta.viajes.length > 0"
            :viajes="tramo.oferta.viajes"
            :filtros="filtros[tramo.clave]"
            :enlace-de="enlaceDelViaje(tramo.clave)"
            @update:filtros="filtrar(tramo.clave, $event)"
          />
          <div v-else-if="tramo.oferta.conexiones.length > 0">
            <p class="mb-4 text-sm text-noche/70">
              No hay bus directo de {{ tramo.origen }} a {{ tramo.destino }} este día. Puedes llegar con un cambio:
            </p>
            <ol class="grid gap-4">
              <li
                v-for="(conexion, indice) in tramo.oferta.conexiones"
                :key="`${conexion.primero.salidaId}-${conexion.segundo.salidaId}`"
                class="entrada-escalonada"
                :style="{ '--sibling-index': indice + 1 }"
              >
                <ResultadosViajesConexion :conexion="conexion" />
              </li>
            </ol>
          </div>
          <div
            v-else
            class="rounded-2xl border border-dashed border-noche/20 px-6 py-14 text-center"
          >
            <p class="text-lg font-medium">
              No hay viajes de {{ tramo.origen }} a {{ tramo.destino }} para esta fecha.
            </p>
            <p class="mt-2 text-sm text-noche/65">
              Las salidas de hoy dejan de venderse 30 minutos antes de partir.
            </p>
            <button
              type="button"
              data-test="dia-siguiente"
              class="mt-5 inline-flex min-h-11 items-center gap-2 rounded-lg bg-noche px-5 font-medium text-arena transition hover:bg-ruta active:scale-[0.98]"
              @click="diaSiguiente(tramo.clave)"
            >
              Ver el día siguiente
              <svg
                viewBox="0 0 24 24"
                class="size-4"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                aria-hidden="true"
              ><path d="M5 12h14m-6-6 6 6-6 6" /></svg>
            </button>
          </div>
        </section>
      </div>
    </div>
  </main>
</template>
