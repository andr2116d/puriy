<script setup lang="ts">
import type { PisoDelBus } from '../dominio/ficha'

const { pisos } = defineProps<{ pisos: PisoDelBus[] }>()

const plural = (cantidad: number, palabra: string) => `${cantidad} ${palabra}${cantidad === 1 ? '' : 's'}`
</script>

<template>
  <div class="grid gap-3 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <p
      data-test="cuantos"
      class="font-medium"
    >
      Bus de {{ plural(pisos.length, 'piso') }}
    </p>
    <ul class="grid gap-2">
      <li
        v-for="piso in pisos"
        :key="piso.numero"
        class="flex items-center gap-3 rounded-xl bg-arena px-4 py-3"
      >
        <span
          data-test="numero"
          class="grid size-9 shrink-0 place-items-center rounded-lg bg-ruta text-sm font-semibold text-white"
        ><span class="sr-only">Piso </span>{{ piso.numero }}</span>
        <span
          data-test="tipo"
          class="min-w-0 flex-1 font-medium"
        >{{ piso.tipoAsiento }}</span>
        <span
          data-test="asientos"
          class="text-sm text-noche/65 tabular-nums"
        >{{ plural(piso.asientos, 'asiento') }}</span>
      </li>
    </ul>
  </div>
</template>
