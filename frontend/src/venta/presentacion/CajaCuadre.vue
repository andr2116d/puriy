<script setup lang="ts">
import { computed } from 'vue'

import { formatearHora, formatearSoles } from '../../busqueda/dominio/viaje'
import BaseBoton from '../../ui/BaseBoton.vue'
import { nombreDeMedio, type Cierre } from '../dominio/caja'

const { cierre } = defineProps<{ cierre: Cierre }>()
const emit = defineEmits<{ abrirOtra: [] }>()

// Un sobrante en un medio puede tapar un faltante en otro, por eso cuadra solo si cuadran todos.
const cuadra = computed(() => cierre.cuentas.every(({ diferenciaCentimos }) => diferenciaCentimos === 0))

function textoDe(centimos: number): string {
  if (centimos === 0) return 'Cuadra'
  return `${centimos > 0 ? 'Sobran' : 'Faltan'} ${formatearSoles(Math.abs(centimos))}`
}
</script>

<template>
  <section aria-live="polite">
    <p class="text-sm text-noche/65">
      Caja cerrada a las {{ formatearHora(cierre.cerradaEn) }}
    </p>
    <h1
      data-test="cuadre"
      class="mt-2 text-4xl font-medium tracking-tighter sm:text-6xl"
    >
      {{ cuadra ? 'Tu caja cuadra.' : cierre.diferenciaCentimos === 0 ? 'Revisa tu caja.' : `${textoDe(cierre.diferenciaCentimos)}.` }}
    </h1>
    <ul class="mt-8 grid gap-4 md:grid-cols-3">
      <li
        v-for="cuenta in cierre.cuentas"
        :key="cuenta.medio"
        :data-test="`cuenta-${cuenta.medio}`"
        class="rounded-3xl border border-noche/10 bg-white p-6"
      >
        <h2 class="font-medium">
          {{ nombreDeMedio[cuenta.medio] }}
        </h2>
        <dl class="mt-4 grid gap-2 text-sm">
          <div class="flex justify-between gap-4">
            <dt class="text-noche/65">
              Vendido
            </dt>
            <dd class="tabular-nums">
              {{ formatearSoles(cuenta.vendidoCentimos) }}
            </dd>
          </div>
          <div
            v-if="cuenta.devueltoCentimos > 0"
            class="flex justify-between gap-4"
          >
            <dt class="text-noche/65">
              Devuelto de otros turnos
            </dt>
            <dd class="tabular-nums">
              −{{ formatearSoles(cuenta.devueltoCentimos) }}
            </dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="text-noche/65">
              Debe haber
            </dt>
            <dd class="tabular-nums">
              {{ formatearSoles(cuenta.esperadoCentimos) }}
            </dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="text-noche/65">
              Contaste
            </dt>
            <dd class="tabular-nums">
              {{ formatearSoles(cuenta.contadoCentimos) }}
            </dd>
          </div>
        </dl>
        <p
          class="mt-4 border-t border-dashed border-noche/15 pt-4 text-sm font-semibold tabular-nums"
          :class="cuenta.diferenciaCentimos === 0 ? 'text-[#4f7a2a]' : 'text-quemado'"
        >
          {{ textoDe(cuenta.diferenciaCentimos) }}
        </p>
      </li>
    </ul>
    <BaseBoton
      class="mt-8"
      variante="contorno"
      data-test="abrir-otra"
      @click="emit('abrirOtra')"
    >
      Abrir otra caja
    </BaseBoton>
  </section>
</template>
