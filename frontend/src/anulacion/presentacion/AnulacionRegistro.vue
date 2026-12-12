<script setup lang="ts">
import { computed } from 'vue'

import { formatearSalida } from '../../reserva/dominio/consulta'
import { resultadoDe, type Anulacion, type VentaPorAnular } from '../dominio/anulacion'

const { venta, anulacion } = defineProps<{ venta: VentaPorAnular; anulacion: Anulacion }>()

const resultado = computed(() => resultadoDe(venta, anulacion.devolucion))
const hecha = computed(() => formatearSalida(anulacion.hechaEn))
</script>

<template>
  <section
    role="status"
    data-test="registro"
    class="rounded-3xl border border-noche/10 bg-white p-6 sm:p-8"
  >
    <p class="flex items-center gap-2 text-xs font-medium text-noche/65">
      <span
        class="size-2 rounded-full"
        :class="{
          'bg-[#4f7a2a]': anulacion.devolucion === 'devuelta' || anulacion.devolucion === 'en_caja',
          'bg-ambar motion-safe:animate-pulse': anulacion.devolucion === 'pendiente',
          'bg-amanecer': anulacion.devolucion === 'en_terminal',
        }"
        aria-hidden="true"
      />
      Venta anulada
    </p>
    <h2 class="mt-3 text-2xl font-medium tracking-tight sm:text-3xl">
      {{ resultado.titulo }}
    </h2>
    <p class="mt-2 max-w-prose text-sm leading-relaxed text-noche/70">
      {{ resultado.detalle }}
    </p>
    <dl class="mt-6 grid gap-5 border-t border-noche/10 pt-5 text-sm sm:grid-cols-[minmax(0,1fr)_auto]">
      <div>
        <dt class="text-xs text-noche/60">
          Motivo
        </dt>
        <dd class="mt-1 font-medium break-words">
          {{ anulacion.motivo }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-noche/60">
          Se anuló
        </dt>
        <dd class="mt-1 font-medium first-letter:uppercase">
          {{ hecha.dia }}, {{ hecha.hora }}
        </dd>
      </div>
    </dl>
  </section>
</template>
