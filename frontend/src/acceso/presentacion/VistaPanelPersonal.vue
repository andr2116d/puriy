<script setup lang="ts">
import { storeToRefs } from 'pinia'

import type { Panel } from '../dominio/rol'
import EncabezadoSitio from './EncabezadoSitio.vue'
import MensajeError from './MensajeError.vue'
import { useSesionStore } from './sesionStore'
import { usePanel } from './usePanel'

const { panel } = defineProps<{ panel: Panel }>()

const { nombre, cargando, error } = usePanel(() => panel)
const { rol } = storeToRefs(useSesionStore())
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
    <template v-else>
      <h1 class="text-4xl font-medium tracking-tighter sm:text-6xl">
        {{ nombre }}
      </h1>
      <RouterLink
        v-if="rol === 'supervisor'"
        :to="{ name: 'anulaciones' }"
        data-test="abrir-anulaciones"
        class="group mt-10 flex max-w-md items-center justify-between gap-6 rounded-3xl border border-noche/10 bg-white p-6 transition-colors hover:border-noche/30"
      >
        <span>
          <span class="block text-xl font-medium tracking-tight">Anular una venta</span>
          <span class="mt-1 block text-sm leading-relaxed text-noche/65">Libera los asientos, devuelve el dinero y avisa al pasajero.</span>
        </span>
        <span
          class="text-xl text-quemado transition-transform group-hover:translate-x-1 motion-reduce:transition-none"
          aria-hidden="true"
        >→</span>
      </RouterLink>
    </template>
  </main>
</template>
