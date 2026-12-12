<script setup lang="ts">
import { computed, ref, useId } from 'vue'

import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import BaseBoton from '../../ui/BaseBoton.vue'
import BaseCampo from '../../ui/BaseCampo.vue'
import { aCentimos, type Terminal } from '../dominio/caja'

const { terminales, aviso, enviando } = defineProps<{ terminales: Terminal[]; aviso: string; enviando: boolean }>()
const emit = defineEmits<{ abrir: [terminalId: number, inicialCentimos: number] }>()

const idTerminal = useId()
const elegida = ref('')
const inicial = ref('')
const revisado = ref(false)

const centimos = computed(() => aCentimos(inicial.value))
const errorTerminal = computed(() => (revisado.value && !elegida.value ? 'Elige la terminal donde vas a vender.' : ''))
const errorInicial = computed(() => (revisado.value && centimos.value === null ? 'Escribe un monto, como 100 o 100.50.' : ''))

function enviar() {
  revisado.value = true
  if (!elegida.value || centimos.value === null) return
  emit('abrir', Number(elegida.value), centimos.value)
}
</script>

<template>
  <section class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_26rem] lg:gap-16">
    <div>
      <h1 class="text-4xl font-medium tracking-tighter sm:text-6xl">
        Abre tu caja <span class="block text-noche/45">para empezar a vender.</span>
      </h1>
      <p class="mt-5 max-w-md text-sm leading-relaxed text-noche/70">
        Cuenta el efectivo con el que empiezas el turno. Al cerrar se compara lo que vendiste con lo que tienes.
      </p>
    </div>
    <form
      class="grid gap-5 rounded-3xl border border-noche/10 bg-white p-6 sm:p-8"
      data-test="abrir-caja"
      novalidate
      @submit.prevent="enviar"
    >
      <div class="grid gap-2">
        <label
          :for="idTerminal"
          class="text-xs font-medium tracking-wide text-noche/80"
        >Terminal</label>
        <select
          :id="idTerminal"
          v-model="elegida"
          data-test="terminal"
          class="h-12 w-full rounded-md border border-noche/15 bg-white px-4 text-base text-noche transition-colors hover:border-noche/30 focus:border-amanecer"
          :class="{ 'border-quemado': errorTerminal }"
          :aria-invalid="errorTerminal ? true : undefined"
          :aria-describedby="errorTerminal ? `${idTerminal}-error` : undefined"
        >
          <option
            value=""
            disabled
          >
            Elige tu terminal
          </option>
          <option
            v-for="terminal in terminales"
            :key="terminal.id"
            :value="String(terminal.id)"
          >
            {{ terminal.ciudad }} · {{ terminal.nombre }}
          </option>
        </select>
        <p
          v-if="errorTerminal"
          :id="`${idTerminal}-error`"
          class="text-xs font-medium text-quemado"
        >
          {{ errorTerminal }}
        </p>
      </div>
      <BaseCampo
        v-model="inicial"
        etiqueta="Efectivo inicial en soles"
        ayuda="Si empiezas sin efectivo, escribe 0."
        data-test="inicial"
        inputmode="decimal"
        autocomplete="off"
        :error="errorInicial"
      />
      <MensajeError :mensaje="aviso" />
      <BaseBoton
        tipo="submit"
        :cargando="enviando"
      >
        Abrir caja
      </BaseBoton>
    </form>
  </section>
</template>
