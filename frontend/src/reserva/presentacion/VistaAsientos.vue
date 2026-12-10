<script setup lang="ts">
import { ref } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import type { Asiento } from '../dominio/mapa'
import ContadorApartado from './ContadorApartado.vue'
import MapaAsientos from './MapaAsientos.vue'
import ResumenCompra from './ResumenCompra.vue'
import { useAsientos } from './useAsientos'

const ruta = useRoute()
const viaje = {
  salidaId: Number(ruta.params.salidaId),
  origen: Number(ruta.query.origen),
  destino: Number(ruta.query.destino),
}
const ciudades = [ruta.query.de, ruta.query.a].filter((ciudad) => typeof ciudad === 'string')

const { asientos, tuyos, total, segundosRestantes, cargando, errorDeCarga, aviso, enProceso, enVivo, elegir, cargar } = useAsientos(viaje)

const porConfirmar = ref<Asiento | null>(null)

function tocar(asiento: Asiento) {
  porConfirmar.value = null
  if (asiento.preferencial && asiento.estado === 'libre') porConfirmar.value = asiento
  else void elegir(asiento)
}

function confirmarPreferencial() {
  const asiento = porConfirmar.value
  porConfirmar.value = null
  if (asiento) void elegir(asiento, true)
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-6 pb-40 sm:pt-10 lg:pb-20">
    <button
      type="button"
      class="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-noche/70 transition hover:text-noche"
      @click="$router.back()"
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
      Volver a los viajes
    </button>
    <h1 class="mt-3 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      Elige tus asientos
    </h1>
    <p
      v-if="ciudades.length === 2"
      class="mt-1 text-sm text-noche/65"
    >
      De {{ ciudades[0] }} a {{ ciudades[1] }}
    </p>
    <p
      v-if="enVivo"
      class="mt-3 inline-flex items-center gap-2 text-xs font-medium text-noche/65"
    >
      <span
        class="size-2 rounded-full bg-[#4f7a2a] motion-safe:animate-pulse"
        aria-hidden="true"
      />
      Mapa en vivo
    </p>

    <p
      v-if="cargando"
      class="mt-12 text-center text-sm text-noche/65"
      role="status"
    >
      Cargando los asientos…
    </p>
    <div
      v-else-if="errorDeCarga"
      class="mt-8 grid justify-items-start gap-4"
    >
      <MensajeError :mensaje="errorDeCarga" />
      <button
        type="button"
        data-test="reintentar"
        class="min-h-11 rounded-lg border border-noche/15 px-5 font-medium transition hover:border-noche/40"
        @click="cargar"
      >
        Volver a intentar
      </button>
    </div>
    <div
      v-else
      class="mt-8 grid gap-8 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start"
    >
      <MapaAsientos
        :asientos="asientos"
        :en-proceso="enProceso"
        @elegir="tocar"
      />

      <aside class="grid gap-4 lg:sticky lg:top-6">
        <!-- En el celular va fijo abajo: junto al mapa quedaría fuera de la pantalla. -->
        <div class="fixed inset-x-3 bottom-3 z-20 grid gap-2 lg:static lg:gap-4">
          <MensajeError
            :mensaje="aviso"
            class="bg-white shadow-lg lg:shadow-none"
          />
          <Transition name="panel">
            <div
              v-if="porConfirmar"
              class="rounded-2xl border-2 border-dashed border-ruta bg-white p-5 text-sm"
            >
              <p class="font-medium">
                El asiento {{ porConfirmar.numero }} es preferencial
              </p>
              <p class="mt-1 text-noche/70">
                Es para personas con discapacidad, gestantes y adultos mayores. Se confirma en el embarque.
              </p>
              <div class="mt-4 flex flex-wrap gap-2">
                <button
                  type="button"
                  data-test="confirmar-preferencial"
                  class="min-h-11 rounded-lg bg-noche px-4 font-medium text-arena transition hover:bg-ruta active:scale-[0.98]"
                  @click="confirmarPreferencial"
                >
                  El pasajero lo necesita
                </button>
                <button
                  type="button"
                  class="min-h-11 rounded-lg px-4 font-medium text-noche/70 hover:text-noche"
                  @click="porConfirmar = null"
                >
                  Elegir otro
                </button>
              </div>
            </div>
          </Transition>
          <ContadorApartado
            v-if="segundosRestantes !== null"
            :segundos="segundosRestantes"
          />
        </div>
        <ResumenCompra
          :asientos="tuyos"
          :total="total"
          @soltar="tocar"
        />
      </aside>
    </div>
  </main>
</template>

<style scoped>
.panel-enter-active,
.panel-leave-active {
  transition:
    opacity 0.25s,
    transform 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}

.panel-enter-from,
.panel-leave-to {
  opacity: 0;
  transform: translateY(10px);
}

@media (prefers-reduced-motion: reduce) {
  .panel-enter-active,
  .panel-leave-active {
    transition: none;
  }
}
</style>
