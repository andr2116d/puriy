<script setup lang="ts">
import BaseBoton from '../../ui/BaseBoton.vue'
import BaseCampo from '../../ui/BaseCampo.vue'
import type { Consulta } from '../dominio/consulta'
import CampoDocumento from './CampoDocumento.vue'

const { errores, buscando } = defineProps<{ errores: Record<string, string>; buscando: boolean }>()
const consulta = defineModel<Consulta>({ required: true })
const emit = defineEmits<{ buscar: [] }>()
</script>

<template>
  <form
    class="grid gap-5 rounded-2xl border border-noche/10 bg-white p-5 shadow-[0_24px_60px_-40px_rgb(11_31_58/0.45)] sm:p-7"
    novalidate
    @submit.prevent="emit('buscar')"
  >
    <div>
      <h2 class="text-xl font-medium tracking-tight">
        Busca tu compra
      </h2>
      <p class="mt-1 text-sm leading-relaxed text-noche/65">
        Usa el código de reserva que te dimos al pagar y el documento de quien compró.
      </p>
    </div>
    <BaseCampo
      v-model="consulta.codigo"
      etiqueta="Código de reserva"
      name="codigo"
      :error="errores.codigo"
      maxlength="6"
      placeholder="K7Q2MP"
      autocomplete="off"
      autocapitalize="characters"
      spellcheck="false"
      class="font-semibold tracking-[0.3em] uppercase placeholder:tracking-[0.3em]"
    />
    <div class="grid gap-4 sm:max-lg:grid-cols-[auto_minmax(0,1fr)]">
      <CampoDocumento
        v-model:tipo="consulta.tipoDocumento"
        v-model:numero="consulta.numeroDocumento"
        campo="consulta"
        :error="errores.numeroDocumento"
      />
    </div>
    <BaseBoton
      tipo="submit"
      :cargando="buscando"
      class="w-full"
    >
      {{ buscando ? 'Buscando tu compra…' : 'Ver mi compra' }}
    </BaseBoton>
    <p class="text-xs leading-relaxed text-noche/55">
      ¿Tienes cuenta?
      <RouterLink
        :to="{ name: 'iniciar-sesion', query: { volver: '/mis-viajes' } }"
        class="font-medium text-quemado underline-offset-4 hover:underline"
      >
        Inicia sesión
      </RouterLink>
      y ve todos tus viajes juntos.
    </p>
  </form>
</template>
