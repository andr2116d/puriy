<script setup lang="ts">
import { formatearSoles } from '../../busqueda/dominio/viaje'
import type { Pago } from '../dominio/pago'

defineProps<{ tramos: { nombre: string; pago: Pago }[]; total: number }>()
</script>

<template>
  <section
    aria-label="Resumen del pago"
    class="rounded-2xl border border-noche/10 bg-white p-5"
  >
    <template
      v-for="tramo in tramos"
      :key="tramo.nombre"
    >
      <h2 class="mt-3 text-sm font-medium first:mt-0">
        {{ tramo.nombre }}
      </h2>
      <ul class="mt-2 grid gap-1.5 text-sm">
        <li
          v-for="asiento in tramo.pago.asientos"
          :key="asiento.numero"
          class="flex justify-between gap-4"
        >
          <span class="text-noche/70">Asiento {{ asiento.numero }}</span>
          <span class="tabular-nums">{{ formatearSoles(asiento.precioCentimos) }}</span>
        </li>
      </ul>
    </template>
    <p class="mt-4 flex items-baseline justify-between border-t border-dashed border-noche/15 pt-4 text-sm">
      Total <strong class="text-3xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(total) }}</strong>
    </p>
  </section>
</template>
