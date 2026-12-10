<script setup lang="ts">
import { computed, ref, useId } from 'vue'

import BaseBoton from '../../ui/BaseBoton.vue'
import { diasHaciaAdelante, revisarBusqueda, sumarDias, type PedidoBusqueda } from '../dominio/busqueda'
import BuscadorViajesCiudad from './BuscadorViajesCiudad.vue'
import { mensajeDeRechazo } from './mensajes'

const {
  ciudades,
  hoy,
  inicial,
  compacto = false,
} = defineProps<{
  ciudades: string[]
  hoy: string
  inicial: PedidoBusqueda
  compacto?: boolean
}>()
const emit = defineEmits<{ buscar: [pedido: PedidoBusqueda] }>()

const id = useId()
const origen = ref(inicial.origen)
const destino = ref(inicial.destino)
const fecha = ref(inicial.fecha)
const idaYVuelta = ref(inicial.regreso !== undefined)
const regreso = ref(inicial.regreso ?? '')
const vueltas = ref(0)
const error = ref('')

const ultimoDia = computed(() => sumarDias(hoy, diasHaciaAdelante))

function intercambiar() {
  ;[origen.value, destino.value] = [destino.value, origen.value]
  vueltas.value++
}

function buscar() {
  const pedido: PedidoBusqueda = { origen: origen.value, destino: destino.value, fecha: fecha.value }
  if (idaYVuelta.value) pedido.regreso = regreso.value
  const motivo = revisarBusqueda(pedido, hoy)
  error.value = motivo ? mensajeDeRechazo[motivo] : ''
  if (!motivo) emit('buscar', pedido)
}
</script>

<template>
  <form
    novalidate
    class="rounded-2xl bg-arena p-4 text-noche shadow-2xl shadow-noche/20 sm:p-6"
    :class="{ 'border border-noche/10 bg-white shadow-none': compacto }"
    :aria-describedby="error ? `${id}-error` : undefined"
    @submit.prevent="buscar"
  >
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <label class="group inline-flex min-h-11 cursor-pointer items-center gap-3 text-sm font-medium">
        <input
          v-model="idaYVuelta"
          data-test="ida-y-vuelta"
          type="checkbox"
          class="peer sr-only"
        >
        <span
          class="relative h-6 w-11 rounded-full bg-noche/15 transition-colors duration-300 peer-checked:bg-noche peer-focus-visible:outline-3 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-amanecer after:absolute after:top-1 after:left-1 after:size-4 after:rounded-full after:bg-white after:shadow after:transition-transform after:duration-300 after:ease-[cubic-bezier(0.34,1.56,0.64,1)] peer-checked:after:translate-x-5"
          aria-hidden="true"
        />
        Ida y vuelta
      </label>
      <p
        v-if="!compacto"
        class="text-xs text-noche/60"
      >
        El primer paso de tu próxima historia.
      </p>
    </div>

    <div class="grid gap-3 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)_auto]">
      <div class="relative grid gap-3 sm:grid-cols-2">
        <div class="campo">
          <BuscadorViajesCiudad
            v-model="origen"
            etiqueta="¿De dónde sales?"
            :ciudades="ciudades"
          />
        </div>
        <button
          type="button"
          data-test="intercambiar"
          aria-label="Intercambiar origen y destino"
          class="absolute top-1/2 left-1/2 z-10 grid size-10 -translate-1/2 place-items-center rounded-full border border-noche/15 bg-white text-noche shadow-sm transition hover:border-amanecer hover:text-quemado active:scale-90"
          @click="intercambiar"
        >
          <svg
            viewBox="0 0 24 24"
            class="size-4 transition-transform duration-500 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
            :style="{ transform: `rotate(${vueltas * 180}deg)` }"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"
          ><path d="M7 4v16M7 4 3 8m4-4 4 4M17 20V4m0 16-4-4m4 4 4-4" /></svg>
        </button>
        <div class="campo sm:pl-8">
          <BuscadorViajesCiudad
            v-model="destino"
            etiqueta="¿A dónde vamos?"
            :ciudades="ciudades"
          />
        </div>
      </div>

      <div
        class="grid gap-3"
        :class="{ 'grid-cols-2': idaYVuelta }"
      >
        <label class="campo">
          <span class="block text-xs font-medium text-noche/65">Ida</span>
          <input
            v-model="fecha"
            data-test="fecha"
            type="date"
            :min="hoy"
            :max="ultimoDia"
            required
            class="mt-1 w-full bg-transparent text-base font-medium text-noche outline-none"
          >
        </label>
        <Transition name="regreso">
          <label
            v-if="idaYVuelta"
            class="campo"
          >
            <span class="block text-xs font-medium text-noche/65">Regreso</span>
            <input
              v-model="regreso"
              data-test="regreso"
              type="date"
              :min="fecha || hoy"
              :max="ultimoDia"
              required
              class="mt-1 w-full bg-transparent text-base font-medium text-noche outline-none"
            >
          </label>
        </Transition>
      </div>

      <BaseBoton
        tipo="submit"
        class="group min-h-16 w-full rounded-xl text-base lg:w-auto lg:px-8"
      >
        Buscar mi pasaje
        <svg
          viewBox="0 0 24 24"
          class="size-5 transition-transform group-hover:translate-x-1"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          aria-hidden="true"
        ><path d="M5 12h14m-6-6 6 6-6 6" /></svg>
      </BaseBoton>
    </div>

    <p
      v-if="error"
      :id="`${id}-error`"
      role="alert"
      class="mt-3 text-sm font-medium text-[#a62a24]"
    >
      {{ error }}
    </p>
  </form>
</template>

<style scoped>
.campo {
  display: block;
  min-height: 4.25rem;
  border: 1px solid color-mix(in oklab, var(--color-noche) 15%, transparent);
  border-radius: 0.75rem;
  background: white;
  padding: 0.75rem 1rem;
  transition:
    border-color 0.2s,
    box-shadow 0.2s;
}

.campo:focus-within {
  border-color: var(--color-quemado);
  box-shadow: 0 0 0 4px color-mix(in oklab, var(--color-amanecer) 18%, transparent);
}

.regreso-enter-active,
.regreso-leave-active {
  transition:
    opacity 0.3s,
    transform 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}

.regreso-enter-from,
.regreso-leave-to {
  opacity: 0;
  transform: translateX(-8px);
}
</style>
