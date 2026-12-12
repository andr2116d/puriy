<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { formatearSalida } from '../../reserva/dominio/consulta'
import type { AsientoDeViaje, EstadoDeViaje, Viaje } from '../dominio/viaje'

const { viaje } = defineProps<{ viaje: Viaje }>()

const estados: Record<EstadoDeViaje, { texto: string; clases: string }> = {
  pagado: { texto: 'Pagado', clases: 'bg-amanecer text-noche' },
  en_revision: { texto: 'Pago en revisión', clases: 'bg-ambar/25 text-noche ring-1 ring-inset ring-amanecer/50' },
  embarcado: { texto: 'Embarcado', clases: 'bg-noche text-arena' },
  anulado: { texto: 'Anulado', clases: 'bg-noche/10 text-noche/70' },
}
const salida = computed(() => formatearSalida(viaje.saleEn))
const estado = computed(() => estados[viaje.estado])
const nombre = computed(() => (viaje.codigo ? `Viaje ${viaje.codigo}` : `Viaje de ${viaje.origen} a ${viaje.destino}`))

function describir({ numero, piso, tipo }: AsientoDeViaje): string {
  return [`Asiento ${numero}`, piso > 0 && `Piso ${piso}`, tipo].filter(Boolean).join(' · ')
}
</script>

<template>
  <article
    data-test="viaje"
    class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-6 sm:grid-cols-[1fr_auto] sm:items-center"
    :aria-label="nombre"
  >
    <div>
      <p
        v-if="viaje.codigo"
        class="text-[10px] font-medium tracking-[0.2em] text-noche/50"
      >
        {{ viaje.codigo }}
      </p>
      <h3 class="mt-1 text-2xl font-medium tracking-tighter">
        {{ viaje.origen }} <span aria-hidden="true">→</span> {{ viaje.destino }}
      </h3>
      <p class="mt-2 text-sm text-noche/70">
        {{ salida.dia }} · {{ salida.hora }}
      </p>
      <p
        data-test="terminal"
        class="text-sm text-noche/70"
      >
        Embarcas en {{ viaje.terminal }}
      </p>
      <ul
        class="mt-3 flex flex-wrap gap-2"
        aria-label="Asientos"
      >
        <li
          v-for="asiento in viaje.asientos"
          :key="asiento.numero"
          data-test="asiento"
          class="rounded-full bg-arena px-3 py-1 text-xs font-medium text-noche/80 tabular-nums"
        >
          {{ describir(asiento) }}
        </li>
      </ul>
    </div>
    <div class="flex items-center gap-4 sm:flex-col sm:items-end">
      <span
        data-test="estado"
        class="rounded-full px-3.5 py-1.5 text-xs font-semibold"
        :class="estado.clases"
      >{{ estado.texto }}</span>
      <p class="text-lg font-semibold tabular-nums">
        {{ formatearSoles(viaje.totalCentimos) }}
      </p>
    </div>
    <p
      v-if="viaje.estado === 'en_revision'"
      data-test="en-revision"
      class="border-t border-noche/10 pt-5 text-sm text-noche/75 sm:col-span-2"
    >
      Estamos confirmando tu pago con el banco. Tus asientos siguen guardados y tu boleto aparecerá aquí en unos minutos.
    </p>
    <div
      v-else-if="$slots.default"
      class="border-t border-noche/10 pt-5 sm:col-span-2"
    >
      <slot />
    </div>
  </article>
</template>
