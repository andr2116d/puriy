<script setup lang="ts">
import { computed } from 'vue'

const {
  variante = 'primaria',
  tipo = 'button',
  cargando = false,
} = defineProps<{
  variante?: 'primaria' | 'contorno' | 'texto'
  tipo?: 'button' | 'submit'
  cargando?: boolean
}>()

const clasesVariante = computed(
  () =>
    ({
      primaria: 'bg-amanecer text-noche hover:bg-ambar',
      contorno: 'border border-noche/20 text-noche hover:bg-noche/5',
      texto: 'text-noche underline-offset-4 hover:underline',
    })[variante],
)
</script>

<template>
  <button
    :type="tipo"
    :disabled="cargando"
    :aria-busy="cargando"
    class="inline-flex min-h-12 items-center justify-center gap-3 rounded-md px-6 text-sm font-semibold tracking-tight transition-colors disabled:cursor-wait disabled:opacity-70"
    :class="clasesVariante"
  >
    <span
      v-if="cargando"
      class="size-4 animate-spin rounded-full border-2 border-current border-t-transparent"
      aria-hidden="true"
    />
    <slot />
  </button>
</template>
