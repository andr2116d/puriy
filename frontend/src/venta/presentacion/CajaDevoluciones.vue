<script setup lang="ts">
import { formatearHora, formatearSoles } from '../../busqueda/dominio/viaje'
import type { DevolucionDeCaja } from '../dominio/caja'

const { devoluciones } = defineProps<{ devoluciones: DevolucionDeCaja[] }>()
</script>

<template>
  <section aria-labelledby="titulo-devoluciones">
    <h2
      id="titulo-devoluciones"
      class="text-xl font-medium tracking-tight"
    >
      Devoluciones de otros turnos
    </h2>
    <p class="mt-1 text-sm text-noche/65">
      Un supervisor anuló estas ventas y su efectivo sale de tu caja.
    </p>
    <ul class="mt-3 divide-y divide-noche/10 rounded-2xl border border-noche/10 bg-white">
      <li
        v-for="devolucion in devoluciones"
        :key="devolucion.codigo"
        data-test="devolucion"
        class="flex items-center justify-between gap-4 px-5 py-4"
      >
        <div>
          <p class="font-semibold tracking-[0.12em]">
            {{ devolucion.codigo }}
          </p>
          <p class="mt-0.5 text-xs text-noche/60">
            {{ formatearHora(devolucion.hechaEn) }}
          </p>
        </div>
        <p class="shrink-0 font-medium text-quemado tabular-nums">
          −{{ formatearSoles(devolucion.montoCentimos) }}
        </p>
      </li>
    </ul>
  </section>
</template>
