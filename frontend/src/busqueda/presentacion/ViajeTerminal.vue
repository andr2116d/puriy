<script setup lang="ts">
import { computed } from 'vue'

import { enlaceAlMapa, textoParaPresentarse, type TerminalDeEmbarque } from '../dominio/ficha'

const { embarque, presentarse } = defineProps<{ embarque: TerminalDeEmbarque; presentarse: Date }>()

const mapa = computed(() => enlaceAlMapa(embarque))
const direccion = computed(() => (embarque.direccion.trim() ? `${embarque.direccion.trim()}, ${embarque.ciudad}` : ''))
</script>

<template>
  <div class="grid gap-5 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <div class="flex gap-4">
      <span class="grid size-11 shrink-0 place-items-center rounded-xl bg-ruta text-white">
        <svg
          viewBox="0 0 24 24"
          class="size-5"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        ><path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0zM12 7a3 3 0 1 0 0 6a3 3 0 1 0 0-6z" /></svg>
      </span>
      <div class="min-w-0">
        <p class="font-medium">
          {{ embarque.nombre }}
        </p>
        <p
          v-if="direccion"
          data-test="direccion"
          class="text-sm text-noche/70"
        >
          {{ direccion }}
        </p>
        <p
          v-if="embarque.referencia.trim()"
          data-test="referencia"
          class="mt-1 text-sm text-noche/60"
        >
          {{ embarque.referencia }}
        </p>
      </div>
    </div>

    <p
      data-test="presentarse"
      class="flex items-center gap-3 rounded-xl bg-amanecer/10 px-4 py-3"
    >
      <svg
        viewBox="0 0 24 24"
        class="size-5 shrink-0 text-quemado"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        aria-hidden="true"
      ><path d="M12 2a10 10 0 1 0 0 20a10 10 0 1 0 0-20zM12 6v6l4 2" /></svg>
      <span>
        <strong class="font-semibold">{{ textoParaPresentarse(presentarse) }}</strong>
        <span class="block text-sm text-noche/70">30 minutos antes de que pase el bus.</span>
      </span>
    </p>

    <a
      v-if="mapa"
      :href="mapa"
      data-test="mapa"
      target="_blank"
      rel="noopener noreferrer"
      class="group inline-flex min-h-11 items-center gap-2 justify-self-start rounded-lg border border-noche/15 px-4 text-sm font-medium transition hover:border-noche/40"
    >
      Ver en el mapa
      <svg
        viewBox="0 0 24 24"
        class="size-4 transition group-hover:translate-x-0.5 group-hover:-translate-y-0.5 motion-reduce:transition-none"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        aria-hidden="true"
      ><path d="M7 17 17 7M8 7h9v9" /></svg>
      <span class="sr-only">(se abre en otra pestaña)</span>
    </a>
  </div>
</template>
