<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { formatearSalida } from '../../reserva/dominio/consulta'
import { conQueSePago, dondeSeVendio, type VentaPorAnular } from '../dominio/anulacion'

const { venta } = defineProps<{ venta: VentaPorAnular }>()

const salida = computed(() => formatearSalida(venta.saleEn))
const vendida = computed(() => formatearSalida(venta.vendidaEn))
</script>

<template>
  <section
    aria-label="Venta encontrada"
    data-test="venta"
    class="overflow-hidden rounded-3xl bg-noche text-arena"
  >
    <div class="px-6 py-6 sm:px-8 sm:py-7">
      <div class="flex items-center justify-between gap-4">
        <p class="text-sm font-semibold tracking-[0.2em] text-ambar">
          {{ venta.codigo }}
        </p>
        <p
          data-test="estado"
          class="rounded-full border px-3 py-1 text-xs font-medium"
          :class="venta.anulacion ? 'border-amanecer/50 text-ambar' : 'border-white/20 text-arena/80'"
        >
          {{ venta.anulacion ? 'Anulada' : venta.embarcada ? 'Embarcada' : 'Vigente' }}
        </p>
      </div>
      <h2 class="mt-5 text-3xl font-medium tracking-tighter sm:text-4xl">
        {{ venta.origen }} <span
          class="text-arena/50"
          aria-hidden="true"
        >→</span><span class="sr-only"> a </span> {{ venta.destino }}
      </h2>
      <p class="mt-2 text-sm text-arena/75 first-letter:uppercase">
        {{ salida.dia }}, {{ salida.hora }}
      </p>
    </div>
    <dl class="grid grid-cols-2 gap-x-8 gap-y-5 border-t border-dashed border-white/20 px-6 py-6 text-sm sm:grid-cols-[auto_auto_auto_minmax(0,1fr)] sm:px-8">
      <div>
        <dt class="text-xs text-arena/60">
          {{ venta.asientos.length > 1 ? 'Asientos' : 'Asiento' }}
        </dt>
        <dd class="mt-1 font-medium tabular-nums">
          {{ venta.asientos.join(', ') }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-arena/60">
          Total
        </dt>
        <dd class="mt-1 font-medium tabular-nums">
          {{ formatearSoles(venta.totalCentimos) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-arena/60">
          Se pagó con
        </dt>
        <dd class="mt-1 font-medium">
          {{ conQueSePago(venta) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-arena/60">
          Se vendió
        </dt>
        <dd class="mt-1 font-medium">
          {{ dondeSeVendio(venta) }}
          <span class="mt-0.5 block text-xs font-normal text-arena/60 first-letter:uppercase">{{ vendida.dia }}, {{ vendida.hora }}</span>
        </dd>
      </div>
    </dl>
  </section>
</template>
