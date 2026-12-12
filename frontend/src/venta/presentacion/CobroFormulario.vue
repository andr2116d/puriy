<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import BaseBoton from '../../ui/BaseBoton.vue'
import BaseCampo from '../../ui/BaseCampo.vue'
import { mediosDeCaja, nombreDeMedio, revisarMonto, type MedioDeCaja } from '../dominio/caja'

const { total, enviando } = defineProps<{ total: number; enviando: boolean }>()
const emit = defineEmits<{ cobrar: [medio: MedioDeCaja, vueltoCentimos: number]; enlazar: [] }>()

const porTelefono = ref(false)
const medio = ref<MedioDeCaja>('efectivo')
const recibido = ref('')
const revisado = ref(false)

const etiquetas: Record<MedioDeCaja, { etiqueta: string; ayuda: string }> = {
  efectivo: { etiqueta: '¿Cuánto te entregó?', ayuda: 'El vuelto se calcula solo.' },
  tarjeta: { etiqueta: 'Monto cobrado en el POS', ayuda: 'Cóbralo primero en el POS y copia el monto del voucher.' },
  yape: { etiqueta: 'Monto recibido por Yape', ayuda: 'Confirma que el Yape llegó antes de registrar la venta.' },
}

const monto = computed(() => revisarMonto(medio.value, recibido.value, total))
watch(medio, () => {
  recibido.value = ''
  revisado.value = false
})

function enviar() {
  if (porTelefono.value) {
    emit('enlazar')
    return
  }
  revisado.value = true
  if (!monto.value.error) emit('cobrar', medio.value, monto.value.vueltoCentimos)
}

const claseDeOpcion = (elegida: boolean) =>
  elegida ? 'border-noche bg-noche text-arena shadow-lg shadow-noche/20' : 'border-noche/15 bg-white hover:border-noche/40'
</script>

<template>
  <form
    class="grid gap-6 rounded-3xl border border-noche/10 bg-white p-5 sm:p-8"
    data-test="cobro"
    novalidate
    @submit.prevent="enviar"
  >
    <fieldset class="grid grid-cols-2 gap-1 rounded-xl bg-noche/5 p-1">
      <legend class="sr-only">
        Cómo paga el cliente
      </legend>
      <label
        v-for="opcion in [{ valor: false, nombre: 'En la terminal' }, { valor: true, nombre: 'Por teléfono' }]"
        :key="opcion.nombre"
        class="grid min-h-11 cursor-pointer place-items-center rounded-lg px-2 text-center text-sm font-medium transition-colors duration-300 has-focus-visible:outline-3 has-focus-visible:outline-offset-2 has-focus-visible:outline-amanecer"
        :class="porTelefono === opcion.valor ? 'bg-white shadow-sm' : 'text-noche/60 hover:text-noche'"
      >
        <input
          v-model="porTelefono"
          type="radio"
          name="canal"
          class="sr-only"
          :value="opcion.valor"
          :data-test="opcion.valor ? 'por-telefono' : 'en-terminal'"
        >
        {{ opcion.nombre }}
      </label>
    </fieldset>

    <template v-if="!porTelefono">
      <fieldset>
        <legend class="mb-3 text-xs font-medium tracking-wide text-noche/80">
          Medio de pago
        </legend>
        <div class="grid gap-3 sm:grid-cols-3">
          <label
            v-for="opcion in mediosDeCaja"
            :key="opcion"
            class="flex min-h-14 cursor-pointer items-center justify-center rounded-xl border px-3 text-center text-sm font-semibold transition-colors duration-300 has-focus-visible:outline-3 has-focus-visible:outline-offset-2 has-focus-visible:outline-amanecer"
            :class="claseDeOpcion(medio === opcion)"
          >
            <input
              v-model="medio"
              type="radio"
              name="medio"
              class="sr-only"
              :value="opcion"
              :data-test="`medio-${opcion}`"
            >
            {{ nombreDeMedio[opcion] }}
          </label>
        </div>
      </fieldset>
      <BaseCampo
        v-model="recibido"
        v-bind="etiquetas[medio]"
        data-test="recibido"
        inputmode="decimal"
        autocomplete="off"
        :error="revisado ? monto.error : ''"
      />
      <p
        v-if="medio === 'efectivo' && !monto.error"
        data-test="vuelto"
        role="status"
        class="flex items-baseline justify-between gap-4 rounded-2xl bg-ambar/25 px-5 py-4"
      >
        <span class="text-sm">Vuelto</span>
        <strong class="text-3xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(monto.vueltoCentimos) }}</strong>
      </p>
    </template>
    <p
      v-else
      class="rounded-2xl bg-noche/5 px-5 py-4 text-sm leading-relaxed text-noche/75"
    >
      El cliente recibe un correo con un enlace para pagar con su tarjeta. Los asientos quedan apartados para él durante 15 minutos.
    </p>

    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      {{ porTelefono ? 'Enviar enlace de pago' : `Registrar venta de ${formatearSoles(total)}` }}
    </BaseBoton>
  </form>
</template>
