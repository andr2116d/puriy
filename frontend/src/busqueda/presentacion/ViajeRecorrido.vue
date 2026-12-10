<script setup lang="ts">
import { computed } from 'vue'

import { etapasDelRecorrido, type ParadaDelRecorrido } from '../dominio/ficha'
import { formatearHora } from '../dominio/viaje'

const { recorrido } = defineProps<{ recorrido: ParadaDelRecorrido[] }>()

const paradas = computed(() => etapasDelRecorrido(recorrido))
</script>

<template>
  <ol class="relative grid">
    <li
      v-for="(parada, indice) in paradas"
      :key="parada.orden"
      :data-etapa="parada.etapa"
      class="parada entrada-escalonada relative grid grid-cols-[3.5rem_1.5rem_minmax(0,1fr)] items-start gap-x-3 pb-5 last:pb-0"
      :style="{ '--sibling-index': indice + 1 }"
    >
      <time
        :datetime="parada.hora.toISOString()"
        class="pt-0.5 text-right text-sm tabular-nums"
        :class="parada.etapa === 'sube' || parada.etapa === 'baja' ? 'font-semibold text-noche' : 'text-noche/60'"
      >
        {{ formatearHora(parada.hora) }}
      </time>

      <span
        class="relative flex h-full justify-center"
        aria-hidden="true"
      >
        <span
          v-if="indice < paradas.length - 1"
          class="tramo absolute top-4 -bottom-5 w-0.5"
        />
        <span class="punto relative mt-1.5 size-3 rounded-full border-2" />
      </span>

      <div class="min-w-0">
        <p class="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span
            class="font-medium"
            :class="{ 'text-noche/55': parada.etapa === 'antes' || parada.etapa === 'despues' }"
          >{{ parada.ciudad }}</span>
          <strong
            v-if="parada.marca"
            data-test="marca"
            class="inline-flex min-h-6 items-center rounded-full px-2.5 text-xs font-semibold"
            :class="parada.etapa === 'sube' ? 'bg-amanecer text-noche' : 'bg-noche text-white'"
          >{{ parada.marca }}</strong>
        </p>
        <p class="truncate text-sm text-noche/60">
          {{ parada.terminal }}
        </p>
      </div>
    </li>
  </ol>
</template>

<style scoped>
/* El tramo del pasajero va en color; lo que el bus recorre antes y después queda punteado. */
.tramo {
  background: repeating-linear-gradient(to bottom, var(--color-niebla) 0 4px, transparent 4px 8px);
}

.parada:is([data-etapa='sube'], [data-etapa='viaja']) .tramo {
  background: var(--color-amanecer);
}

.punto {
  border-color: var(--color-niebla);
  background: var(--color-arena);
}

.parada:is([data-etapa='viaja']) .punto {
  border-color: var(--color-amanecer);
  background: white;
}

.parada:is([data-etapa='sube'], [data-etapa='baja']) .punto {
  border-color: var(--color-amanecer);
  background: var(--color-amanecer);
  box-shadow: 0 0 0 4px color-mix(in oklab, var(--color-amanecer) 25%, transparent);
}
</style>
