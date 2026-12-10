<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { cambioDePrecio, type ServicioDelViaje } from '../dominio/servicio'
import { diasDespues, formatearDuracion, formatearHora, formatearSoles, textoDiasDespues } from '../dominio/viaje'
import ResultadosViajesCargando from './ResultadosViajesCargando.vue'
import ViajeComodidades from './ViajeComodidades.vue'
import ViajeEquipaje from './ViajeEquipaje.vue'
import ViajeFichaCargando from './ViajeFichaCargando.vue'
import ViajeFotos from './ViajeFotos.vue'
import ViajePisos from './ViajePisos.vue'
import ViajePolitica from './ViajePolitica.vue'
import ViajePreferenciales from './ViajePreferenciales.vue'
import ViajeRecorrido from './ViajeRecorrido.vue'
import ViajeServicio from './ViajeServicio.vue'
import ViajeTerminal from './ViajeTerminal.vue'
import { usePreciosVistos } from './preciosVistos'
import { consultaDeResultados, pedidoDeConsulta, tramoDeConsulta } from './rutaBusqueda'
import { mensajeDeLectura, sinTramo, useDetalleDelViaje } from './useDetalleDelViaje'
import { useFichaDelViaje } from './useFichaDelViaje'

const ruta = useRoute()
const ruteador = useRouter()
const preciosVistos = usePreciosVistos()

const salidaId = computed(() => Number(ruta.params.salida))
const tramo = computed(() => tramoDeConsulta(ruta.query))
const pedido = computed(() => pedidoDeConsulta(ruta.query))
const { detalle, cargando, error, sePuedeReintentar, cargar, releer } = useDetalleDelViaje(salidaId, tramo)
const ficha = useFichaDelViaje(salidaId, tramo)

const volver = computed(() => ({ name: 'viajes', query: consultaDeResultados(ruta.query) }))
const eligeLaIda = computed(() => tramo.value?.tramo === 'ida' && pedido.value.regreso !== undefined)
const accion = computed(() => (eligeLaIda.value ? 'Elegir y ver la vuelta' : 'Elegir asientos'))
const titulo = computed(() => (tramo.value?.tramo === 'vuelta' ? 'Elige el servicio de tu vuelta' : 'Elige tu servicio'))
const llegaDespues = computed(() => (detalle.value ? textoDiasDespues(diasDespues(detalle.value.sube.hora, detalle.value.baja.hora)) : ''))

// Lo que cambió desde la búsqueda, para que el pasajero lo vea antes de elegir asientos.
const cambios = computed(() => {
  const actual = detalle.value
  const elegido = tramo.value
  if (!actual || !elegido) return []
  return actual.servicios.flatMap((servicio) => {
    const visto = preciosVistos.visto(actual.salidaId, elegido.sube, elegido.baja, servicio.tipoAsiento)
    const cambio = cambioDePrecio(visto, servicio.precioCentimos)
    return cambio ? [{ tipoAsiento: servicio.tipoAsiento, ...cambio }] : []
  })
})

const eligiendo = ref('')
const aviso = ref('')

function destinoAlElegir(tipoAsiento: string): RouteLocationRaw {
  const elegido = tramo.value
  if (eligeLaIda.value && elegido) {
    // En ida y vuelta, la ida elegida viaja en la dirección mientras se elige la vuelta.
    const ida = `${salidaId.value}-${elegido.sube}-${elegido.baja}`
    return { name: 'viajes', query: { ...consultaDeResultados(ruta.query), ida, ida_servicio: tipoAsiento } }
  }
  return { name: 'asientos', params: { salida: salidaId.value }, query: { ...ruta.query, elegido: tipoAsiento } }
}

async function elegir(servicio: ServicioDelViaje) {
  eligiendo.value = servicio.tipoAsiento
  aviso.value = ''
  try {
    const actual = await releer()
    const vigente = actual.servicios.find((s) => s.tipoAsiento === servicio.tipoAsiento)
    if (!vigente || vigente.agotado) {
      aviso.value = `${servicio.tipoAsiento} se acaba de agotar en tu tramo. Elige otro servicio.`
      return
    }
    if (vigente.precioCentimos !== servicio.precioCentimos) {
      aviso.value = `El precio de ${servicio.tipoAsiento} cambió a ${formatearSoles(vigente.precioCentimos)}. Revísalo y vuelve a elegir.`
      return
    }
    await ruteador.push(destinoAlElegir(servicio.tipoAsiento))
  } catch (causa) {
    aviso.value = mensajeDeLectura(causa)
  } finally {
    eligiendo.value = ''
  }
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-8 pb-20 sm:pt-12">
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
      Volver a los resultados
    </RouterLink>

    <p
      class="sr-only"
      role="status"
    >
      {{ cargando ? 'Cargando el viaje…' : '' }}
    </p>
    <p
      class="sr-only"
      role="status"
    >
      {{ !cargando && ficha.cargando.value ? 'Cargando el recorrido y las fotos del bus…' : '' }}
    </p>

    <div
      v-if="!tramo"
      class="mt-6"
    >
      <MensajeError :mensaje="sinTramo" />
    </div>
    <div
      v-else-if="cargando"
      class="mt-6"
    >
      <ResultadosViajesCargando />
    </div>
    <div
      v-else-if="error || !detalle"
      class="mt-6 grid justify-items-start gap-4"
    >
      <MensajeError :mensaje="error" />
      <button
        v-if="sePuedeReintentar"
        type="button"
        class="min-h-11 rounded-lg border border-noche/15 px-5 font-medium transition hover:border-noche/40"
        @click="cargar"
      >
        Volver a intentar
      </button>
    </div>

    <template v-else>
      <header class="entrada mt-6 grid gap-6">
        <h1 class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
          {{ detalle.sube.ciudad }}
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
          {{ detalle.baja.ciudad }}
        </h1>

        <div class="grid grid-cols-[auto_1fr_auto] items-center gap-4 rounded-2xl border border-noche/10 bg-white p-5 sm:gap-8 sm:p-6">
          <div>
            <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
              {{ formatearHora(detalle.sube.hora) }}
            </p>
            <p class="mt-1 text-sm text-noche/65">
              {{ detalle.sube.terminal }}
            </p>
          </div>
          <div class="flex flex-col items-center gap-1.5 text-xs text-noche/60">
            <span>{{ formatearDuracion(detalle.duracionMinutos) }}</span>
            <span
              class="h-px w-full border-t border-dashed border-noche/25"
              aria-hidden="true"
            />
            <span>Directo</span>
          </div>
          <div class="text-right">
            <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
              {{ formatearHora(detalle.baja.hora) }}<sup
                v-if="llegaDespues"
                class="ml-1 align-super text-xs font-semibold text-quemado"
              >{{ llegaDespues }}</sup>
            </p>
            <p class="mt-1 text-sm text-noche/65">
              {{ detalle.baja.terminal }}
            </p>
          </div>
        </div>

        <section aria-labelledby="titulo-comodidades">
          <h2
            id="titulo-comodidades"
            class="mb-3 text-sm font-medium"
          >
            A bordo
          </h2>
          <ViajeComodidades :comodidades="detalle.comodidades" />
          <p
            v-if="detalle.comodidades.length === 0"
            class="text-sm text-noche/65"
          >
            Este bus no tiene comodidades registradas.
          </p>
        </section>
      </header>

      <section
        aria-labelledby="titulo-servicios"
        class="mt-12"
      >
        <h2
          id="titulo-servicios"
          class="mb-5 text-2xl font-medium tracking-tight"
        >
          {{ titulo }}
        </h2>

        <div
          v-if="cambios.length > 0"
          data-test="precio-cambio"
          role="status"
          class="mb-5 flex gap-3 rounded-xl border border-amanecer/40 bg-amanecer/10 px-4 py-3 text-sm text-noche"
        >
          <svg
            viewBox="0 0 24 24"
            class="mt-0.5 size-4 shrink-0 text-quemado"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"
          ><path d="M12 2a10 10 0 1 0 0 20a10 10 0 1 0 0-20zM12 8v4M12 16h.01" /></svg>
          <div>
            <p class="font-medium">
              El precio cambió desde que buscaste.
            </p>
            <p
              v-for="cambio in cambios"
              :key="cambio.tipoAsiento"
            >
              {{ cambio.tipoAsiento }} {{ cambio.subio ? 'subió' : 'bajó' }} de {{ formatearSoles(cambio.antes) }} a
              <strong class="font-semibold">{{ formatearSoles(cambio.ahora) }}</strong>.
            </p>
          </div>
        </div>

        <div
          v-if="aviso"
          class="mb-5"
        >
          <MensajeError :mensaje="aviso" />
        </div>

        <ol class="grid gap-4">
          <li
            v-for="(servicio, indice) in detalle.servicios"
            :key="servicio.tipoAsiento"
            class="entrada-escalonada"
            :style="{ '--sibling-index': indice + 1 }"
          >
            <ViajeServicio
              :servicio="servicio"
              :accion="accion"
              :eligiendo="eligiendo === servicio.tipoAsiento"
              @elegir="elegir(servicio)"
            />
          </li>
        </ol>
      </section>

      <section
        aria-labelledby="titulo-tu-viaje"
        class="mt-14"
      >
        <h2
          id="titulo-tu-viaje"
          class="mb-5 text-2xl font-medium tracking-tight"
        >
          Tu viaje
        </h2>
        <div
          v-if="ficha.error.value"
          data-test="ficha-error"
          class="grid justify-items-start gap-4"
        >
          <MensajeError :mensaje="ficha.error.value" />
          <button
            type="button"
            data-test="ficha-reintentar"
            class="min-h-11 rounded-lg border border-noche/15 px-5 font-medium transition hover:border-noche/40"
            @click="ficha.cargar"
          >
            Volver a intentar
          </button>
        </div>
        <ViajeFichaCargando v-else-if="ficha.cargando.value" />
        <div
          v-else-if="ficha.ficha.value"
          class="entrada grid gap-8 *:min-w-0"
        >
          <div class="grid gap-4 *:min-w-0 md:grid-cols-2 md:items-start">
            <section
              aria-labelledby="titulo-recorrido"
              class="rounded-2xl border border-noche/10 bg-white p-5 sm:p-6"
            >
              <h3
                id="titulo-recorrido"
                class="mb-4 font-medium"
              >
                Recorrido
              </h3>
              <ViajeRecorrido :recorrido="ficha.ficha.value.recorrido" />
            </section>
            <div class="grid gap-4">
              <section aria-labelledby="titulo-embarque">
                <h3
                  id="titulo-embarque"
                  class="mb-3 text-sm font-medium"
                >
                  Dónde subes
                </h3>
                <ViajeTerminal
                  :embarque="ficha.ficha.value.embarque"
                  :presentarse="ficha.ficha.value.presentarse"
                />
              </section>
              <section aria-labelledby="titulo-pisos">
                <h3
                  id="titulo-pisos"
                  class="mb-3 text-sm font-medium"
                >
                  El bus
                </h3>
                <ViajePisos :pisos="ficha.ficha.value.pisos" />
              </section>
            </div>
          </div>
          <section aria-labelledby="titulo-fotos">
            <h3
              id="titulo-fotos"
              class="mb-3 text-sm font-medium"
            >
              Fotos del bus
            </h3>
            <ViajeFotos :fotos="ficha.ficha.value.fotos" />
          </section>
        </div>
      </section>

      <section
        aria-labelledby="titulo-antes-de-pagar"
        class="mt-14"
      >
        <h2
          id="titulo-antes-de-pagar"
          class="mb-5 text-2xl font-medium tracking-tight"
        >
          Antes de pagar
        </h2>
        <div class="grid gap-4">
          <div class="grid gap-4 md:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] md:items-start">
            <ViajeEquipaje />
            <ViajePreferenciales />
          </div>
          <ViajePolitica />
        </div>
      </section>
    </template>
  </main>
</template>
