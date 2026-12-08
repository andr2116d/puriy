<script setup lang="ts">
import { useId } from 'vue'

defineOptions({ inheritAttrs: false })

const modelo = defineModel<string>({ required: true })
const { etiqueta, ayuda = '' } = defineProps<{
  etiqueta: string
  ayuda?: string
}>()

const id = useId()
const idAyuda = `${id}-ayuda`
</script>

<template>
  <div class="grid gap-2">
    <label
      :for="id"
      class="text-xs font-medium tracking-wide text-noche/80"
    >{{ etiqueta }}</label>
    <div class="relative">
      <input
        :id="id"
        v-model="modelo"
        v-bind="$attrs"
        :aria-describedby="ayuda ? idAyuda : undefined"
        class="h-12 w-full rounded-md border border-noche/15 bg-white px-4 text-base text-noche transition-colors placeholder:text-noche/35 hover:border-noche/30 focus:border-amanecer"
        :class="{ 'pr-24': $slots.accion }"
      >
      <div
        v-if="$slots.accion"
        class="absolute inset-y-0 right-2 flex items-center"
      >
        <slot name="accion" />
      </div>
    </div>
    <p
      v-if="ayuda"
      :id="idAyuda"
      class="text-xs text-noche/60"
    >
      {{ ayuda }}
    </p>
  </div>
</template>
