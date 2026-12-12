<script setup lang="ts">
import { ref } from 'vue'

import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'
import MensajeError from './MensajeError.vue'

const { enviando, error } = defineProps<{
  enviando: boolean
  error: string
}>()
const emit = defineEmits<{ enviar: [correo: string] }>()

const correo = ref('')
</script>

<template>
  <form
    class="grid gap-5"
    @submit.prevent="emit('enviar', correo.trim())"
  >
    <BaseCampo
      v-model="correo"
      etiqueta="Correo de tu cuenta"
      data-test="correo"
      type="email"
      autocomplete="username"
      required
    />
    <MensajeError :mensaje="error" />
    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      Enviarme un código
    </BaseBoton>
    <RouterLink
      :to="{ name: 'iniciar-sesion' }"
      class="justify-self-center text-xs font-medium text-quemado underline-offset-4 hover:underline"
    >
      Volver a iniciar sesión
    </RouterLink>
  </form>
</template>
