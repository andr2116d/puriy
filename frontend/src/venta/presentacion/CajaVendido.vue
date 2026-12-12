<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { mediosDeCaja, nombreDeMedio, type Medio } from '../dominio/caja'

const { vendido } = defineProps<{ vendido: Record<Medio, number> }>()

const medios: Medio[] = [...mediosDeCaja, 'en_linea']
const total = computed(() => medios.reduce((suma, medio) => suma + vendido[medio], 0))
const parte = (medio: Medio) => (total.value === 0 ? 0 : (vendido[medio] / total.value) * 100)
</script>

<template>
  <section
    aria-label="Vendido en este turno"
    class="rounded-3xl bg-noche p-6 text-arena sm:p-8"
  >
    <p class="text-xs text-arena/65">
      Vendido en este turno
    </p>
    <p
      data-test="total-vendido"
      class="mt-1 text-5xl font-medium tracking-tighter tabular-nums sm:text-6xl"
    >
      {{ formatearSoles(total) }}
    </p>
    <dl class="mt-8 grid gap-x-8 gap-y-5 sm:grid-cols-2 xl:grid-cols-4">
      <div
        v-for="medio in medios"
        :key="medio"
        :data-test="`vendido-${medio}`"
      >
        <dt class="text-xs text-arena/65">
          {{ nombreDeMedio[medio] }}
        </dt>
        <dd class="mt-1 text-xl font-medium tracking-tight tabular-nums">
          {{ formatearSoles(vendido[medio]) }}
        </dd>
        <div
          class="mt-3 h-1 overflow-hidden rounded-full bg-white/10"
          aria-hidden="true"
        >
          <div
            class="h-full rounded-full bg-amanecer transition-[width] duration-700 ease-out motion-reduce:transition-none"
            :style="{ width: `${parte(medio)}%` }"
          />
        </div>
      </div>
    </dl>
  </section>
</template>
