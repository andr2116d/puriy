<script setup lang="ts">
import { reactive, ref } from 'vue'

import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import BaseBoton from '../../ui/BaseBoton.vue'
import BaseCampo from '../../ui/BaseCampo.vue'
import { aCentimos, mediosDeCaja, type Contado, type MedioDeCaja } from '../dominio/caja'

const { aviso, enviando, hayPendientes } = defineProps<{ aviso: string; enviando: boolean; hayPendientes: boolean }>()
const emit = defineEmits<{ cerrar: [contado: Contado]; cancelar: [] }>()

const etiquetas: Record<MedioDeCaja, { etiqueta: string; ayuda: string }> = {
  efectivo: { etiqueta: 'Efectivo contado', ayuda: 'Todo lo que hay en la caja, también el efectivo inicial.' },
  tarjeta: { etiqueta: 'Total del POS', ayuda: 'El total del cierre de lote del POS, sin lo que devolviste.' },
  yape: { etiqueta: 'Total de Yape', ayuda: 'La suma de los Yape que recibiste en el turno, sin lo que devolviste.' },
}

const escrito = reactive<Record<MedioDeCaja, string>>({ efectivo: '', tarjeta: '', yape: '' })
const revisado = ref(false)
const errorDe = (medio: MedioDeCaja) =>
  revisado.value && aCentimos(escrito[medio]) === null ? 'Escribe el monto, aunque sea 0.' : ''

function enviar() {
  revisado.value = true
  const [efectivo, tarjeta, yape] = mediosDeCaja.map((medio) => aCentimos(escrito[medio]))
  if (efectivo == null || tarjeta == null || yape == null) return
  emit('cerrar', { efectivo, tarjeta, yape })
}
</script>

<template>
  <form
    class="grid gap-5 rounded-3xl border border-noche/10 bg-white p-6 sm:p-8"
    data-test="cerrar-caja"
    novalidate
    @submit.prevent="enviar"
  >
    <div>
      <h2 class="text-2xl font-medium tracking-tight">
        Cierra tu caja
      </h2>
      <p class="mt-1 text-sm text-noche/65">
        Escribe lo que contaste. La diferencia se muestra al cerrar y ya no se puede cambiar.
      </p>
    </div>
    <p
      v-if="hayPendientes"
      data-test="pendientes"
      class="rounded-xl bg-ambar/20 px-4 py-3 text-sm"
    >
      Tienes enlaces que todavía se pueden pagar. Siguen valiendo después del cierre y no cambian tu cuadre.
    </p>
    <div class="grid items-start gap-5 md:grid-cols-3">
      <BaseCampo
        v-for="medio in mediosDeCaja"
        :key="medio"
        v-model="escrito[medio]"
        v-bind="etiquetas[medio]"
        :data-test="`contado-${medio}`"
        inputmode="decimal"
        autocomplete="off"
        :error="errorDe(medio)"
      />
    </div>
    <MensajeError :mensaje="aviso" />
    <div class="flex flex-wrap gap-3">
      <BaseBoton
        tipo="submit"
        :cargando="enviando"
      >
        Cerrar caja
      </BaseBoton>
      <BaseBoton
        variante="texto"
        @click="emit('cancelar')"
      >
        Seguir vendiendo
      </BaseBoton>
    </div>
  </form>
</template>
