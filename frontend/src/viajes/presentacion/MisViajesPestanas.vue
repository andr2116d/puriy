<script setup lang="ts">
import type { CualesViajes } from '../dominio/viaje'

export type Pestana = CualesViajes

const pestanaElegida = defineModel<Pestana>({ required: true })

const pestanas: { valor: Pestana; texto: string }[] = [
  { valor: 'proximos', texto: 'Próximos' },
  { valor: 'anteriores', texto: 'Anteriores' },
]
</script>

<template>
  <div
    role="group"
    aria-label="Qué viajes ver"
    class="-mx-6 flex gap-2 overflow-x-auto px-6 pb-1 sm:mx-0 sm:px-0"
  >
    <button
      v-for="pestana in pestanas"
      :key="pestana.valor"
      type="button"
      :data-test="`pestana-${pestana.valor}`"
      :aria-pressed="pestanaElegida === pestana.valor"
      class="min-h-11 shrink-0 rounded-full border px-5 text-xs font-medium transition-colors"
      :class="
        pestanaElegida === pestana.valor
          ? 'border-noche bg-noche text-arena'
          : 'border-noche/15 text-noche/70 hover:border-noche/40 hover:text-noche'
      "
      @click="pestanaElegida = pestana.valor"
    >
      {{ pestana.texto }}
    </button>
  </div>
</template>
