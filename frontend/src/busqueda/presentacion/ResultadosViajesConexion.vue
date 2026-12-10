<script setup lang="ts">
import { computed } from 'vue'

import { diasDespues, formatearDuracion, formatearHora, formatearSoles, textoDiasDespues, type Conexion } from '../dominio/viaje'

const { conexion } = defineProps<{ conexion: Conexion }>()

const tramos = computed(() => [conexion.primero, conexion.segundo])
const llegaDespues = computed(() => textoDiasDespues(diasDespues(conexion.primero.sube.hora, conexion.segundo.baja.hora)))
</script>

<template>
  <article class="overflow-hidden rounded-2xl border border-noche/10 bg-white transition duration-300 hover:-translate-y-0.5 hover:shadow-xl hover:shadow-noche/8 motion-reduce:transition-none">
    <div class="grid gap-5 p-5 sm:p-6 md:grid-cols-[1fr_auto] md:items-center md:gap-8">
      <div class="grid grid-cols-[auto_1fr_auto] items-center gap-4 sm:gap-6">
        <div>
          <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
            {{ formatearHora(conexion.primero.sube.hora) }}
          </p>
          <p class="mt-1 text-sm text-noche/65">
            {{ conexion.primero.sube.ciudad }}
          </p>
        </div>
        <div class="flex flex-col items-center gap-1.5 text-center text-xs text-noche/60">
          <span>{{ formatearDuracion(conexion.duracionMinutos) }}</span>
          <span
            class="relative h-px w-full border-t border-dashed border-noche/25"
            aria-hidden="true"
          >
            <span class="absolute top-[-5px] left-1/2 size-2.5 -translate-x-1/2 rounded-full border-2 border-amanecer bg-white" />
          </span>
          <span class="font-medium text-quemado">Cambio en {{ conexion.primero.baja.ciudad }}</span>
        </div>
        <div class="text-right">
          <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
            {{ formatearHora(conexion.segundo.baja.hora) }}<sup
              v-if="llegaDespues"
              class="ml-1 align-super text-xs font-semibold text-quemado"
            >{{ llegaDespues }}</sup>
          </p>
          <p class="mt-1 text-sm text-noche/65">
            {{ conexion.segundo.baja.ciudad }}
          </p>
        </div>
      </div>

      <p class="border-t border-dashed border-noche/15 pt-4 text-sm text-noche/60 md:border-t-0 md:border-l md:pt-0 md:pl-8 md:text-right">
        Desde
        <strong class="block text-3xl font-medium tracking-tighter text-noche tabular-nums">{{ formatearSoles(conexion.precioDesdeCentimos) }}</strong>
      </p>
    </div>

    <ol class="grid gap-3 border-t border-noche/5 bg-arena/60 px-5 py-4 text-sm sm:px-6">
      <li
        v-for="(tramo, indice) in tramos"
        :key="tramo.salidaId"
        class="flex flex-wrap items-baseline gap-x-3 gap-y-1"
      >
        <span class="font-semibold tabular-nums">{{ formatearHora(tramo.sube.hora) }} – {{ formatearHora(tramo.baja.hora) }}</span>
        <span class="text-noche/75">{{ tramo.sube.ciudad }} a {{ tramo.baja.ciudad }}, embarque en <strong class="font-medium text-noche">{{ tramo.sube.terminal }}</strong></span>
        <span
          v-if="indice === 0"
          class="w-full text-xs text-noche/60"
        >{{ formatearDuracion(conexion.esperaMinutos) }} de espera en {{ tramo.baja.ciudad }}</span>
      </li>
    </ol>
  </article>
</template>
