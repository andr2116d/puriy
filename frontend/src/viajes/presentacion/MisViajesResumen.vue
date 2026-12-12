<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import type { ResumenDeViajes } from '../dominio/resumen'

const { resumen } = defineProps<{ resumen: ResumenDeViajes }>()

const veces = computed(() => {
  const cuantas = resumen.rutaFrecuente?.veces ?? 0
  return `${cuantas} ${cuantas === 1 ? 'vez' : 'veces'}`
})
</script>

<template>
  <section
    data-test="resumen"
    aria-label="Resumen de 12 meses"
    class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-6"
  >
    <h2 class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
      RESUMEN DE 12 MESES
    </h2>
    <p
      v-if="resumen.viajes === 0"
      data-test="resumen-vacio"
      class="text-sm text-noche/70"
    >
      Cuando viajes, aquí verás tu resumen.
    </p>
    <dl
      v-else
      class="grid grid-cols-2 gap-x-4 gap-y-5 lg:grid-cols-4"
    >
      <div>
        <dt class="text-sm text-noche/60">
          Viajes
        </dt>
        <dd
          data-test="resumen-viajes"
          class="text-2xl font-semibold tabular-nums"
        >
          {{ resumen.viajes }}
        </dd>
      </div>
      <div>
        <dt class="text-sm text-noche/60">
          Total gastado
        </dt>
        <dd
          data-test="resumen-total"
          class="text-2xl font-semibold tabular-nums"
        >
          {{ formatearSoles(resumen.totalCentimos) }}
        </dd>
      </div>
      <div v-if="resumen.rutaFrecuente">
        <dt class="text-sm text-noche/60">
          Ruta frecuente
        </dt>
        <dd
          data-test="resumen-ruta"
          class="text-lg font-medium"
        >
          {{ resumen.rutaFrecuente.origen }} <span aria-hidden="true">&rarr;</span> {{ resumen.rutaFrecuente.destino }}
          <span class="block text-sm font-normal text-noche/60">{{ veces }}</span>
        </dd>
      </div>
      <div v-if="resumen.tipoMasUsado !== null">
        <dt class="text-sm text-noche/60">
          Asiento preferido
        </dt>
        <dd
          data-test="resumen-asiento"
          class="text-lg font-medium"
        >
          {{ resumen.tipoMasUsado }}
        </dd>
      </div>
    </dl>
  </section>
</template>