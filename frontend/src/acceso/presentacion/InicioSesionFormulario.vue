<script setup lang="ts">
import { ref } from 'vue'

import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'
import MensajeError from './MensajeError.vue'

const { enviando, error } = defineProps<{
  enviando: boolean
  error: string
}>()
const emit = defineEmits<{ enviar: [correo: string, contrasena: string] }>()

const correo = ref('')
const contrasena = ref('')
const muestraContrasena = ref(false)

function enviar() {
  emit('enviar', correo.value.trim(), contrasena.value)
}
</script>

<template>
  <form
    class="grid gap-5"
    @submit.prevent="enviar"
  >
    <BaseCampo
      v-model="correo"
      etiqueta="Correo"
      data-test="correo"
      type="email"
      autocomplete="username"
      required
    />
    <BaseCampo
      v-model="contrasena"
      etiqueta="Contraseña"
      data-test="contrasena"
      :type="muestraContrasena ? 'text' : 'password'"
      autocomplete="current-password"
      required
    >
      <template #accion>
        <button
          type="button"
          class="rounded px-3 py-2 text-xs font-medium text-noche/70 hover:text-noche"
          :aria-pressed="muestraContrasena"
          @click="muestraContrasena = !muestraContrasena"
        >
          {{ muestraContrasena ? 'Ocultar' : 'Mostrar' }}
        </button>
      </template>
    </BaseCampo>
    <RouterLink
      :to="{ name: 'recuperar-acceso' }"
      class="justify-self-end text-xs font-medium text-quemado underline-offset-4 hover:underline"
    >
      ¿Olvidaste tu contraseña?
    </RouterLink>
    <MensajeError :mensaje="error" />
    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      Iniciar sesión
    </BaseBoton>
    <p class="text-center text-sm text-noche/70">
      ¿No tienes cuenta?
      <RouterLink
        :to="{ name: 'crear-cuenta' }"
        class="font-medium text-quemado underline-offset-4 hover:underline"
      >
        Crear cuenta
      </RouterLink>
    </p>
  </form>
</template>
