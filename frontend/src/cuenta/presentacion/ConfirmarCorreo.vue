<script setup lang="ts">
import { ref } from 'vue'

import MensajeError from '@/acceso/presentacion/MensajeError.vue'
import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'

const { correo, enviando, error, aviso = '', recienEnviado = true } = defineProps<{
  correo: string
  enviando: boolean
  error: string
  aviso?: string
  // Falso cuando la persona vuelve desde el inicio de sesión: su código pudo vencer.
  recienEnviado?: boolean
}>()
const emit = defineEmits<{ confirmar: [codigo: string]; reenviar: [] }>()

const codigo = ref('')
</script>

<template>
  <form
    class="grid gap-5"
    @submit.prevent="emit('confirmar', codigo.trim())"
  >
    <p
      v-if="recienEnviado"
      class="text-sm leading-relaxed text-noche/70"
    >
      Te enviamos un código de 6 dígitos a <strong class="font-medium text-noche">{{ correo }}</strong>. Vence en
      15 minutos.
    </p>
    <p
      v-else
      class="text-sm leading-relaxed text-noche/70"
    >
      Escribe el código que te enviamos a <strong class="font-medium text-noche">{{ correo }}</strong>, o pide otro si
      ya pasaron 15 minutos.
    </p>
    <BaseCampo
      v-model="codigo"
      etiqueta="Código"
      data-test="codigo"
      inputmode="numeric"
      maxlength="6"
      autocomplete="one-time-code"
      required
    />
    <p
      v-if="aviso"
      role="status"
      class="text-sm text-noche/70"
    >
      {{ aviso }}
    </p>
    <MensajeError :mensaje="error" />
    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      Confirmar correo
    </BaseBoton>
    <BaseBoton
      variante="texto"
      data-test="reenviar"
      :cargando="enviando"
      @click="emit('reenviar')"
    >
      Enviar otro código
    </BaseBoton>
  </form>
</template>
