<script setup lang="ts">
import { formatearHora, formatearSoles } from '../../busqueda/dominio/viaje'
import { nombreDeCanal, nombreDeMedio, type VentaDeCaja } from '../dominio/caja'

const { ventas } = defineProps<{ ventas: VentaDeCaja[] }>()
</script>

<template>
  <section aria-labelledby="titulo-ventas">
    <h2
      id="titulo-ventas"
      class="text-xl font-medium tracking-tight"
    >
      Ventas del turno
    </h2>
    <p
      v-if="ventas.length === 0"
      class="mt-3 rounded-2xl border border-dashed border-noche/15 px-5 py-8 text-center text-sm text-noche/60"
    >
      Todavía no hay ventas. Aparecen aquí apenas cobras.
    </p>
    <ul
      v-else
      class="mt-3 divide-y divide-noche/10 rounded-2xl border border-noche/10 bg-white"
    >
      <li
        v-for="venta in ventas"
        :key="venta.codigo"
        data-test="venta"
        class="flex items-center justify-between gap-4 px-5 py-4"
      >
        <div class="min-w-0">
          <p class="font-semibold tracking-[0.12em]">
            {{ venta.codigo }}
            <span
              v-if="venta.anulada"
              class="ml-1 rounded-full bg-amanecer/15 px-2 py-0.5 text-[11px] font-medium tracking-normal text-quemado"
            >Anulada</span>
          </p>
          <p class="mt-0.5 text-xs text-noche/60">
            {{ formatearHora(venta.hechaEn) }} · {{ nombreDeCanal[venta.canal] }}<template v-if="venta.canal === 'terminal'">
              · {{ nombreDeMedio[venta.medio] }}
            </template>
          </p>
        </div>
        <p
          class="shrink-0 font-medium tabular-nums"
          :class="{ 'text-noche/45 line-through': venta.anulada }"
        >
          {{ formatearSoles(venta.montoCentimos) }}
        </p>
      </li>
    </ul>
  </section>
</template>
