<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { formatearRestante } from '../../reserva/dominio/mapa'
import type { EnlaceDeCaja, EstadoEnlace } from '../dominio/caja'
import CopiarEnlace from './CopiarEnlace.vue'

const { enlaces } = defineProps<{ enlaces: EnlaceDeCaja[] }>()

const nombres: Record<EstadoEnlace, string> = {
  pendiente: 'Esperando el pago',
  pagado: 'Pagado',
  en_revision: 'El banco no responde',
  vencido: 'Venció sin pagarse',
}

const leidos = ref(Date.now())
const ahora = ref(Date.now())
watch(
  () => enlaces,
  () => (leidos.value = ahora.value = Date.now()),
)

const filas = computed(() =>
  enlaces.map((enlace, i) => {
    const restantes = Math.max(0, enlace.segundosRestantes - Math.floor((ahora.value - leidos.value) / 1000))
    const estado: EstadoEnlace = enlace.estado === 'pendiente' && restantes === 0 ? 'vencido' : enlace.estado
    return { ...enlace, clave: enlace.codigo ?? enlace.direccion ?? `${enlace.estado}-${i}`, estado, restantes }
  }),
)

let reloj: ReturnType<typeof setInterval> | undefined
onMounted(() => (reloj = setInterval(() => (ahora.value = Date.now()), 1000)))
onUnmounted(() => clearInterval(reloj))
</script>

<template>
  <section aria-labelledby="titulo-enlaces">
    <h2
      id="titulo-enlaces"
      class="text-xl font-medium tracking-tight"
    >
      Enlaces de pago
    </h2>
    <p
      v-if="filas.length === 0"
      class="mt-3 rounded-2xl border border-dashed border-noche/15 px-5 py-8 text-center text-sm text-noche/60"
    >
      Para vender por teléfono, elige los asientos y manda un enlace en lugar de cobrar.
    </p>
    <ul
      v-else
      class="mt-3 grid gap-3"
    >
      <li
        v-for="fila in filas"
        :key="fila.clave"
        data-test="enlace"
        class="rounded-2xl border border-noche/10 bg-white px-5 py-4"
      >
        <div class="flex items-baseline justify-between gap-4">
          <p class="flex items-center gap-2 text-sm font-medium">
            <span
              class="size-2 rounded-full"
              :class="{
                'bg-ambar motion-safe:animate-pulse': fila.estado === 'pendiente',
                'bg-[#4f7a2a]': fila.estado === 'pagado',
                'bg-amanecer': fila.estado === 'en_revision',
                'bg-noche/25': fila.estado === 'vencido',
              }"
              aria-hidden="true"
            />
            {{ nombres[fila.estado] }}
          </p>
          <p class="font-medium tabular-nums">
            {{ formatearSoles(fila.montoCentimos) }}
          </p>
        </div>
        <p
          v-if="fila.codigo"
          class="mt-1 text-sm font-semibold tracking-[0.12em]"
        >
          {{ fila.codigo }}
        </p>
        <div
          v-if="fila.estado === 'pendiente'"
          class="mt-3 flex flex-wrap items-center justify-between gap-3"
        >
          <p class="text-xs text-noche/65">
            Vence en <span class="font-medium text-noche tabular-nums">{{ formatearRestante(fila.restantes) }}</span>
          </p>
          <CopiarEnlace
            v-if="fila.direccion"
            :direccion="fila.direccion"
          />
        </div>
      </li>
    </ul>
  </section>
</template>
