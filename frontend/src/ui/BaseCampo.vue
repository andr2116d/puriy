<script setup lang="ts">
import { useId, useTemplateRef } from 'vue'

defineOptions({ inheritAttrs: false })

const modelo = defineModel<string>({ required: true })
const { etiqueta, ayuda = '', error = '' } = defineProps<{
  etiqueta: string
  ayuda?: string
  error?: string
}>()

const id = useId()
const idAyuda = `${id}-ayuda`
const idError = `${id}-error`
const entrada = useTemplateRef<HTMLInputElement>('entrada')

// Quien usa un lector de QR necesita el cursor de vuelta en el campo después de cada lectura.
defineExpose({ enfocar: () => entrada.value?.focus() })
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
        ref="entrada"
        v-model="modelo"
        v-bind="$attrs"
        :aria-describedby="error ? idError : ayuda ? idAyuda : undefined"
        :aria-invalid="error ? true : undefined"
        class="h-12 w-full rounded-md border border-noche/15 bg-white px-4 text-base text-noche transition-colors placeholder:text-noche/35 hover:border-noche/30 focus:border-amanecer"
        :class="{ 'pr-24': $slots.accion, 'border-quemado': error }"
      >
      <div
        v-if="$slots.accion"
        class="absolute inset-y-0 right-2 flex items-center"
      >
        <slot name="accion" />
      </div>
    </div>
    <p
      v-if="error"
      :id="idError"
      class="text-xs font-medium text-quemado"
    >
      {{ error }}
    </p>
    <p
      v-if="ayuda"
      :id="idAyuda"
      class="text-xs text-noche/60"
    >
      {{ ayuda }}
    </p>
  </div>
</template>
