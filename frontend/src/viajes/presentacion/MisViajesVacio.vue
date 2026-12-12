<script setup lang="ts">
import { computed } from 'vue'

import type { Pestana } from './MisViajesPestanas.vue'

const { pestana } = defineProps<{ pestana: Pestana }>()

const detalle = computed(() =>
  pestana === 'proximos'
    ? 'Cuando compres tu primer pasaje, aquí lo tendrás a la mano: tu asiento, tu hora de embarque y tu boleto.'
    : 'Aquí verás los viajes que hiciste durante el último año.',
)
</script>

<template>
  <section class="relative overflow-hidden rounded-2xl border border-noche/10 bg-white px-6 py-12 sm:px-12 sm:py-16">
    <div
      class="pointer-events-none absolute -right-16 -bottom-24 size-72 rounded-full bg-amanecer/10"
      aria-hidden="true"
    />
    <div class="relative grid items-center gap-10 md:grid-cols-[1fr_auto]">
      <div class="max-w-md">
        <h2 class="text-2xl font-medium tracking-tighter sm:text-3xl">
          El próximo recuerdo empieza aquí.
        </h2>
        <p class="mt-3 text-sm leading-relaxed text-noche/70">
          {{ detalle }}
        </p>
        <RouterLink
          to="/"
          data-test="buscar-pasaje"
          class="mt-8 inline-flex min-h-12 items-center gap-3 rounded-md bg-amanecer px-6 text-sm font-semibold text-noche transition-colors hover:bg-ambar"
        >
          Buscar mi pasaje <span aria-hidden="true">→</span>
        </RouterLink>
      </div>
      <div
        class="relative mx-auto h-44 w-64 animate-flotar"
        aria-hidden="true"
      >
        <div class="absolute top-2 left-1/2 size-24 -translate-x-1/2 animate-amanecer rounded-full bg-amanecer" />
        <div class="absolute inset-x-0 bottom-0 flex h-32 -rotate-3 flex-col justify-between rounded-xl border-2 border-dashed border-noche/25 bg-arena/90 p-5 backdrop-blur">
          <div class="flex justify-between text-[8px] tracking-[0.18em] text-noche/50">
            <span>ORIGEN</span><span>DESTINO</span>
          </div>
          <div class="flex items-center justify-between text-xl font-semibold tracking-tighter text-noche/30">
            <span>¿?</span><span class="text-base">→</span><span>¿?</span>
          </div>
          <span class="text-[8px] tracking-[0.18em] text-quemado">TU PRÓXIMO VIAJE</span>
        </div>
      </div>
    </div>
  </section>
</template>
