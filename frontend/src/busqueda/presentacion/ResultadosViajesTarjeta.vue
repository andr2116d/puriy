<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

import { diasDespues, formatearDuracion, formatearHora, formatearSoles, textoDiasDespues, type Viaje } from '../dominio/viaje'

// Sin enlace la tarjeta solo informa, como en las conexiones, que todavía no se eligen.
const { viaje, enlace = undefined } = defineProps<{ viaje: Viaje; enlace?: RouteLocationRaw }>()

const llegaDespues = computed(() => textoDiasDespues(diasDespues(viaje.sube.hora, viaje.baja.hora)))
const agotado = computed(() => viaje.asientosLibres <= 0)
const pocosAsientos = computed(() => viaje.asientosLibres <= 5)
const asientos = computed(() => {
  if (agotado.value) return 'Agotado'
  return viaje.asientosLibres === 1 ? '1 asiento libre' : `${viaje.asientosLibres} asientos libres`
})
const puedeElegirse = computed(() => enlace !== undefined && !agotado.value)
</script>

<template>
  <article class="tarjeta group relative overflow-hidden rounded-2xl border border-noche/10 bg-white transition duration-300 hover:-translate-y-0.5 hover:border-noche/20 hover:shadow-xl hover:shadow-noche/8">
    <div class="grid gap-5 p-5 sm:p-6 md:grid-cols-[1fr_auto] md:items-center md:gap-8">
      <div class="grid grid-cols-[auto_1fr_auto] items-center gap-4 sm:gap-6">
        <div>
          <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
            {{ formatearHora(viaje.sube.hora) }}
          </p>
          <p class="mt-1 text-sm text-noche/65">
            {{ viaje.sube.ciudad }}
          </p>
        </div>
        <div class="flex flex-col items-center gap-1.5 text-xs text-noche/60">
          <span>{{ formatearDuracion(viaje.duracionMinutos) }}</span>
          <span
            class="recorrido relative h-px w-full border-t border-dashed border-noche/25"
            aria-hidden="true"
          />
          <span>Directo</span>
        </div>
        <div class="text-right">
          <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
            {{ formatearHora(viaje.baja.hora) }}<sup
              v-if="llegaDespues"
              class="ml-1 align-super text-xs font-semibold text-quemado"
            >{{ llegaDespues }}</sup>
          </p>
          <p class="mt-1 text-sm text-noche/65">
            {{ viaje.baja.ciudad }}
          </p>
        </div>
      </div>

      <div class="flex items-end justify-between gap-4 border-t border-dashed border-noche/15 pt-4 md:flex-col md:items-end md:border-t-0 md:border-l md:pt-0 md:pl-8">
        <p class="text-sm text-noche/60">
          Desde
          <strong class="block text-3xl font-medium tracking-tighter text-noche tabular-nums">{{ formatearSoles(viaje.precioDesdeCentimos) }}</strong>
        </p>
        <p
          class="inline-flex items-center gap-2 rounded-full px-3 py-1.5 text-xs font-medium"
          :class="pocosAsientos ? 'bg-amanecer/15 text-quemado' : 'bg-arena text-noche/70'"
        >
          <span
            class="size-1.5 rounded-full"
            :class="pocosAsientos ? 'bg-amanecer' : 'bg-[#4f7a2a]'"
            aria-hidden="true"
          />
          {{ asientos }}
        </p>
        <RouterLink
          v-if="puedeElegirse && enlace"
          :to="enlace"
          class="enlace-tarjeta inline-flex min-h-11 items-center gap-2 rounded-lg bg-noche px-4 text-sm font-medium text-arena transition group-hover:bg-ruta"
        >
          Ver servicios<span class="sr-only"> del viaje de las {{ formatearHora(viaje.sube.hora) }}</span>
          <svg
            viewBox="0 0 24 24"
            class="size-4 transition-transform duration-300 group-hover:translate-x-0.5"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"
          ><path d="M5 12h14m-6-6 6 6-6 6" /></svg>
        </RouterLink>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-x-6 gap-y-3 border-t border-noche/5 bg-arena/60 px-5 py-3.5 sm:px-6">
      <p class="text-sm text-noche/70">
        Embarque en <strong class="font-medium text-noche">{{ viaje.sube.terminal }}</strong>
      </p>
      <ul class="flex flex-wrap gap-2">
        <li
          v-for="servicio in viaje.servicios"
          :key="servicio.tipoAsiento"
          class="rounded-full border border-noche/10 bg-white px-3 py-1 text-xs text-noche/80"
        >
          {{ servicio.tipoAsiento }} <span class="font-semibold text-noche tabular-nums">{{ formatearSoles(servicio.precioCentimos) }}</span>
        </li>
      </ul>
    </div>
  </article>
</template>

<style scoped>
.recorrido::after {
  content: '';
  position: absolute;
  top: -4px;
  left: 0;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--color-amanecer);
  transition: left 0.9s cubic-bezier(0.16, 1, 0.3, 1);
}

/* Toda la tarjeta lleva al viaje, pero el enlace sigue siendo uno solo para el lector de pantalla. */
.enlace-tarjeta::after {
  content: '';
  position: absolute;
  inset: 0;
}

.enlace-tarjeta:focus-visible {
  outline: none;
}

.tarjeta:has(.enlace-tarjeta:focus-visible) {
  outline: 2px solid var(--color-amanecer);
  outline-offset: 3px;
}

.tarjeta:hover .recorrido::after {
  left: calc(100% - 7px);
}

@media (prefers-reduced-motion: reduce) {
  .tarjeta,
  .recorrido::after {
    transition: none;
  }
}
</style>
