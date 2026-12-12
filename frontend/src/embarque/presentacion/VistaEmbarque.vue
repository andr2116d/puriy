<script setup lang="ts">
import { useTemplateRef } from 'vue'

import EncabezadoSitio from '@/acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '@/acceso/presentacion/MensajeError.vue'
import { usePanel } from '@/acceso/presentacion/usePanel'
import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'
import { useEmbarcar } from './useEmbarcar'

// El QR lleva la venta, el asiento y una firma de curva elíptica: nunca pasa de 256 caracteres.
const largoMaximoDelQR = 256

const panel = usePanel('embarque')
const { salida, codigo, enviando, error, resultado, embarcar } = useEmbarcar()
const campoCodigo = useTemplateRef<InstanceType<typeof BaseCampo>>('campoCodigo')

async function embarcarYSeguir() {
  await embarcar()
  campoCodigo.value?.enfocar()
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(640px,calc(100%-3rem))] py-14 sm:py-20">
    <p class="mb-5 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
      <span class="size-1.5 rounded-full bg-amanecer" />
      PANEL DEL PERSONAL
    </p>
    <p
      v-if="panel.cargando.value"
      class="text-sm text-noche/60"
    >
      Abriendo tu panel&hellip;
    </p>
    <MensajeError
      v-else-if="panel.error.value"
      :mensaje="panel.error.value"
    />
    <template v-else>
      <h1 class="mb-8 text-4xl font-medium tracking-tighter sm:text-6xl">
        {{ panel.nombre.value }}
      </h1>
      <form
        class="grid gap-5"
        data-test="formulario-embarque"
        @submit.prevent="embarcarYSeguir"
      >
        <BaseCampo
          v-model="salida"
          etiqueta="Número de salida"
          data-test="salida"
          inputmode="numeric"
          autocomplete="off"
        />
        <BaseCampo
          ref="campoCodigo"
          v-model="codigo"
          etiqueta="Código del boleto"
          ayuda="Escanea el QR del boleto con el lector: el código se escribe solo y se envía."
          data-test="codigo"
          autocomplete="off"
          :maxlength="largoMaximoDelQR"
          enterkeyhint="send"
        />
        <MensajeError :mensaje="error" />
        <p
          v-if="resultado"
          data-test="embarque-resultado"
          role="status"
          class="rounded-md border border-noche/10 bg-white px-4 py-3 text-sm text-noche"
        >
          {{ resultado }}
        </p>
        <BaseBoton
          tipo="submit"
          :cargando="enviando"
        >
          Embarcar
        </BaseBoton>
      </form>
    </template>
  </main>
</template>