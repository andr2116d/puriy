<script setup lang="ts">
import { computed } from 'vue'

import { textoDePisos, type ServicioDelViaje } from '../dominio/servicio'
import { formatearSoles } from '../dominio/viaje'

const { servicio, accion, eligiendo = false } = defineProps<{
  servicio: ServicioDelViaje
  accion: string
  eligiendo?: boolean
}>()
const emit = defineEmits<{ elegir: [] }>()

const pocosAsientos = computed(() => !servicio.agotado && servicio.asientosLibres <= 5)
const asientos = computed(() => (servicio.asientosLibres === 1 ? '1 asiento libre' : `${servicio.asientosLibres} asientos libres`))
</script>

<template>
  <article
    :data-servicio="servicio.tipoAsiento"
    class="servicio grid gap-4 rounded-2xl border border-noche/10 bg-white p-5 transition duration-300 sm:grid-cols-[1fr_auto] sm:items-center sm:gap-8 sm:p-6"
    :class="servicio.agotado ? 'bg-arena/50' : 'hover:-translate-y-0.5 hover:border-noche/20 hover:shadow-xl hover:shadow-noche/8'"
  >
    <header class="grid gap-1">
      <h3
        class="flex flex-wrap items-center gap-3 text-xl font-medium tracking-tight"
        :class="{ 'text-noche/55': servicio.agotado }"
      >
        {{ servicio.tipoAsiento }}
        <span
          v-if="servicio.agotado"
          class="rounded-full bg-noche px-2.5 py-0.5 text-xs font-semibold tracking-wide text-arena uppercase"
        >Agotado</span>
      </h3>
      <p class="text-sm text-noche/65">
        {{ textoDePisos(servicio.pisos) }}
        <template v-if="!servicio.agotado">
          ·
          <span :class="pocosAsientos ? 'font-medium text-quemado' : ''">{{ asientos }}</span>
        </template>
        <template v-else>
          · No quedan asientos en tu tramo
        </template>
      </p>
    </header>

    <div class="flex items-center justify-between gap-6 border-t border-dashed border-noche/15 pt-4 sm:border-t-0 sm:pt-0">
      <p
        class="text-3xl font-medium tracking-tighter tabular-nums"
        :class="{ 'text-noche/40 line-through decoration-1': servicio.agotado }"
      >
        {{ formatearSoles(servicio.precioCentimos) }}
      </p>
      <button
        type="button"
        class="inline-flex min-h-11 items-center gap-2 rounded-lg bg-noche px-5 font-medium text-arena transition hover:bg-ruta active:scale-[0.98] disabled:cursor-not-allowed disabled:bg-noche/15 disabled:text-noche/50"
        :disabled="servicio.agotado || eligiendo"
        :aria-busy="eligiendo"
        @click="emit('elegir')"
      >
        {{ eligiendo ? 'Revisando el precio…' : accion }}<span class="sr-only"> en {{ servicio.tipoAsiento }}</span>
      </button>
    </div>
  </article>
</template>

<style scoped>
@media (prefers-reduced-motion: reduce) {
  .servicio {
    transition: none;
  }
}
</style>
