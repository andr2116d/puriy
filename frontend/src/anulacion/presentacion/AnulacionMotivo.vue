<script setup lang="ts">
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { formatearSoles } from '../../busqueda/dominio/viaje'
import BaseBoton from '../../ui/BaseBoton.vue'
import BaseCampo from '../../ui/BaseCampo.vue'
import { comoSeDevuelve, maximoMotivo, motivosFrecuentes, type VentaPorAnular } from '../dominio/anulacion'

const { venta, error, aviso, anulando } = defineProps<{ venta: VentaPorAnular; error: string; aviso: string; anulando: boolean }>()
const motivo = defineModel<string>({ required: true })
const emit = defineEmits<{ anular: [] }>()
</script>

<template>
  <form
    data-test="anular"
    class="grid gap-5 rounded-3xl border border-noche/10 bg-white p-6 sm:p-8"
    novalidate
    @submit.prevent="emit('anular')"
  >
    <div>
      <h2 class="text-xl font-medium tracking-tight">
        ¿Por qué se anula?
      </h2>
      <p class="mt-1 text-sm leading-relaxed text-noche/65">
        Queda en el registro junto a tu usuario y la hora, y va en la nota de crédito.
      </p>
    </div>
    <div
      role="group"
      aria-label="Motivos frecuentes"
      class="flex flex-wrap gap-2"
    >
      <button
        v-for="frecuente in motivosFrecuentes"
        :key="frecuente"
        type="button"
        data-test="motivo-frecuente"
        :aria-pressed="motivo === frecuente"
        class="min-h-11 rounded-full border px-4 text-sm transition-colors"
        :class="motivo === frecuente ? 'border-noche bg-noche text-arena' : 'border-noche/15 hover:border-noche/40'"
        @click="motivo = frecuente"
      >
        {{ frecuente }}
      </button>
    </div>
    <BaseCampo
      v-model="motivo"
      etiqueta="Motivo"
      data-test="motivo"
      name="motivo"
      autocomplete="off"
      :maxlength="maximoMotivo"
      :error="error"
      :ayuda="`${motivo.length} de ${maximoMotivo} caracteres`"
    />
    <p class="rounded-2xl bg-arena px-5 py-4 text-sm leading-relaxed text-noche/80">
      {{ comoSeDevuelve(venta) }}
      {{ venta.asientos.length > 1 ? 'Los asientos quedan libres' : 'El asiento queda libre' }} al instante. Una venta anulada no se puede recuperar.
    </p>
    <MensajeError :mensaje="aviso" />
    <BaseBoton
      tipo="submit"
      data-test="confirmar"
      :cargando="anulando"
      class="w-full sm:w-auto sm:justify-self-start"
    >
      {{ anulando ? 'Anulando…' : `Anular y devolver ${formatearSoles(venta.totalCentimos)}` }}
    </BaseBoton>
  </form>
</template>
