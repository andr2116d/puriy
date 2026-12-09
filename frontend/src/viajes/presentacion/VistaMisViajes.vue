<script setup lang="ts">
import { ref } from 'vue'

import EncabezadoSitio from '@/acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '@/acceso/presentacion/MensajeError.vue'
import { usePanel } from '@/acceso/presentacion/usePanel'
import MisViajesPestanas, { type Pestana } from './MisViajesPestanas.vue'
import MisViajesVacio from './MisViajesVacio.vue'

const { cargando, error } = usePanel('mis-viajes')
const pestana = ref<Pestana>('todos')
</script>

<template>
  <EncabezadoSitio />
  <section class="overflow-hidden bg-noche text-arena">
    <div class="relative mx-auto w-[min(1280px,calc(100%-3rem))] pt-12 pb-16 sm:pt-16 sm:pb-20">
      <div
        class="pointer-events-none absolute -top-14 -right-20 size-40 animate-amanecer rounded-full bg-amanecer sm:top-4 sm:right-0 sm:size-80"
        aria-hidden="true"
      />
      <div
        class="pointer-events-none absolute -top-10 -right-40 size-[460px] rounded-full border border-white/5 sm:-right-16"
        aria-hidden="true"
      />
      <div class="relative max-w-xl">
        <p class="mb-6 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-arena/80">
          <span class="size-1.5 rounded-full bg-amanecer" />
          CADA BOLETO, UNA HISTORIA
        </p>
        <h1 class="text-5xl leading-[1.08] font-medium tracking-tighter sm:text-7xl">
          Tus próximos <span class="text-amanecer sm:block">buenos recuerdos.</span>
        </h1>
        <p class="mt-6 max-w-sm text-sm leading-relaxed text-niebla">
          Tus boletos viven aquí: los que vienen, los que pasaron y los que dejaste en pausa.
        </p>
      </div>
    </div>
  </section>
  <main class="mx-auto grid w-[min(1280px,calc(100%-3rem))] gap-8 py-10 sm:py-14">
    <p
      v-if="cargando"
      class="text-sm text-noche/60"
    >
      Buscando tus boletos…
    </p>
    <MensajeError
      v-else-if="error"
      :mensaje="error"
    />
    <template v-else>
      <MisViajesPestanas v-model="pestana" />
      <MisViajesVacio :pestana="pestana" />
    </template>
  </main>
</template>
