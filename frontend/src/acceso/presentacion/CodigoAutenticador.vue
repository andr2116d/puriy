<script setup lang="ts">
import { ref } from 'vue'

import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'
import MensajeError from './MensajeError.vue'

const { enviando, error } = defineProps<{
  enviando: boolean
  error: string
}>()
const emit = defineEmits<{
  confirmar: [codigo: string]
  volver: []
}>()

const codigo = ref('')
</script>

<template>
  <form
    class="grid gap-5"
    @submit.prevent="emit('confirmar', codigo.trim())"
  >
    <BaseCampo
      v-model="codigo"
      etiqueta="Código de 6 dígitos"
      ayuda="Lo encuentras en tu aplicación autenticadora, junto a Puriy."
      data-test="codigo"
      inputmode="numeric"
      autocomplete="one-time-code"
      pattern="[0-9]{6}"
      maxlength="6"
      required
      class="text-center text-2xl tracking-[0.5em]"
    />
    <MensajeError :mensaje="error" />
    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      Confirmar código
    </BaseBoton>
    <BaseBoton
      variante="texto"
      @click="emit('volver')"
    >
      Usar otra cuenta
    </BaseBoton>
  </form>
</template>
