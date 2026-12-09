<script setup lang="ts">
import { ref } from 'vue'

import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'
import MensajeError from './MensajeError.vue'

const { correo, enviando, error } = defineProps<{
  correo: string
  enviando: boolean
  error: string
}>()
const emit = defineEmits<{ cambiar: [codigo: string, nueva: string] }>()

const codigo = ref('')
const nueva = ref('')
</script>

<template>
  <form
    class="grid gap-5"
    @submit.prevent="emit('cambiar', codigo.trim(), nueva)"
  >
    <p class="rounded-md bg-noche/5 px-4 py-3 text-sm text-noche/80">
      Si {{ correo }} tiene una cuenta, te enviamos un código.
    </p>
    <BaseCampo
      v-model="codigo"
      etiqueta="Código del correo"
      data-test="codigo-correo"
      inputmode="numeric"
      autocomplete="one-time-code"
      required
    />
    <BaseCampo
      v-model="nueva"
      etiqueta="Contraseña nueva"
      ayuda="Al menos 8 caracteres y un número."
      data-test="contrasena-nueva"
      type="password"
      autocomplete="new-password"
      minlength="8"
      required
    />
    <MensajeError :mensaje="error" />
    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      Cambiar contraseña
    </BaseBoton>
  </form>
</template>
