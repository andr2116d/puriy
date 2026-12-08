<script setup lang="ts">
import type { Panel } from '../dominio/rol'
import EncabezadoSitio from './EncabezadoSitio.vue'
import MensajeError from './MensajeError.vue'
import { usePanel } from './usePanel'

const { panel } = defineProps<{ panel: Panel }>()

const { nombre, cargando, error } = usePanel(() => panel)
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1280px,calc(100%-3rem))] py-14 sm:py-20">
    <p class="mb-5 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
      <span class="size-1.5 rounded-full bg-amanecer" />
      PANEL DEL PERSONAL
    </p>
    <p
      v-if="cargando"
      class="text-sm text-noche/60"
    >
      Abriendo tu panel…
    </p>
    <MensajeError
      v-else-if="error"
      :mensaje="error"
    />
    <h1
      v-else
      class="text-4xl font-medium tracking-tighter sm:text-6xl"
    >
      {{ nombre }}
    </h1>
  </main>
</template>
