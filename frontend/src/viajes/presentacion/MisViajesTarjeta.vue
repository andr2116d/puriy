<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { formatearSalida } from '../../reserva/dominio/consulta'
import type { EstadoDeViaje, Viaje } from '../dominio/viaje'

const { viaje } = defineProps<{ viaje: Viaje }>()

const estados: Record<EstadoDeViaje, string> = {
  pagado: 'Confirmado',
  embarcado: 'Embarcado',
  anulado: 'Anulado',
}
const listaEnEspanol = new Intl.ListFormat('es', { type: 'conjunction' })
const salida = computed(() => formatearSalida(viaje.saleEn))
const asientos = computed(
  () => `${viaje.asientos.length === 1 ? 'Asiento' : 'Asientos'} ${listaEnEspanol.format(viaje.asientos.map(String))}`,
)
</script>

<template>
  <article
    data-test="viaje"
    class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-6 sm:grid-cols-[1fr_auto] sm:items-center"
    :aria-label="`Viaje ${viaje.codigo}`"
  >
    <div>
      <p class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
        {{ viaje.codigo }}
      </p>
      <h3 class="mt-1 text-2xl font-medium tracking-tighter">
        {{ viaje.origen }} <span aria-hidden="true">→</span> {{ viaje.destino }}
      </h3>
      <p class="mt-2 text-sm text-noche/70">
        {{ salida.dia }} · {{ salida.hora }}
      </p>
      <p class="text-sm text-noche/70">
        {{ asientos }}
      </p>
    </div>
    <div class="flex items-center gap-4 sm:flex-col sm:items-end">
      <span
        data-test="estado"
        class="rounded-full px-3.5 py-1.5 text-xs font-semibold"
        :class="viaje.estado === 'anulado' ? 'bg-noche/10 text-noche/70' : 'bg-amanecer text-noche'"
      >{{ estados[viaje.estado] }}</span>
      <p class="text-lg font-semibold tabular-nums">
        {{ formatearSoles(viaje.totalCentimos) }}
      </p>
    </div>
    <div
      v-if="$slots.default"
      class="border-t border-noche/10 pt-5 sm:col-span-2"
    >
      <slot />
    </div>
  </article>
</template>
