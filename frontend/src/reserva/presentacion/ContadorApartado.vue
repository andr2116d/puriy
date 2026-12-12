<script setup lang="ts">
import { computed } from 'vue'

import { formatearRestante } from '../dominio/mapa'

const { segundos, duracion = 600 } = defineProps<{ segundos: number; duracion?: number }>()

const porTerminar = computed(() => segundos <= 120)
const avance = computed(() => `${Math.min(100, (segundos / duracion) * 100)}%`)
</script>

<template>
  <div
    class="overflow-hidden rounded-2xl transition-colors duration-500"
    :class="porTerminar ? 'bg-amanecer/15 text-quemado' : 'bg-noche text-arena'"
  >
    <div class="flex items-center justify-between gap-4 px-5 py-4">
      <p class="text-sm">
        {{ porTerminar ? 'Tu apartado está por vencer' : 'Tus asientos te esperan' }}
      </p>
      <p
        class="text-2xl font-medium tracking-tight tabular-nums"
        role="timer"
      >
        {{ formatearRestante(segundos) }}
      </p>
    </div>
    <div
      class="h-1 bg-current/20"
      aria-hidden="true"
    >
      <div
        class="h-full bg-amanecer transition-[width] duration-1000 ease-linear"
        :style="{ width: avance }"
      />
    </div>
  </div>
</template>
