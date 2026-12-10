<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

import { filtrarViajes, ordenarViajes, tiposDeAsiento, type Franja, type Viaje } from '../dominio/viaje'
import ResultadosViajesTarjeta from './ResultadosViajesTarjeta.vue'
import type { FiltrosVista } from './rutaBusqueda'

const { viajes, enlaceDe = undefined } = defineProps<{ viajes: Viaje[]; enlaceDe?: (viaje: Viaje) => RouteLocationRaw }>()

// Quien muestra los resultados decide dónde guardar el orden y los filtros; si no los enlaza, viven aquí.
// Van juntos para que quitar varios filtros sea un solo cambio.
const filtros = defineModel<FiltrosVista>('filtros', { default: () => ({ orden: 'hora', tipoAsiento: '', franja: '' }) })

function campoDeFiltros<K extends keyof FiltrosVista>(campo: K) {
  return computed({
    get: () => filtros.value[campo],
    set: (valor: FiltrosVista[K]) => {
      filtros.value = { ...filtros.value, [campo]: valor }
    },
  })
}

const orden = campoDeFiltros('orden')
const tipoAsiento = campoDeFiltros('tipoAsiento')
const franja = campoDeFiltros('franja')

const tipos = computed(() => tiposDeAsiento(viajes))
const mostrados = computed(() =>
  ordenarViajes(
    filtrarViajes(viajes, { tipoAsiento: tipoAsiento.value || undefined, franja: franja.value || undefined }),
    orden.value,
  ),
)
const hayFiltros = computed(() => tipoAsiento.value !== '' || franja.value !== '')
const cantidad = computed(() => (mostrados.value.length === 1 ? '1 viaje' : `${mostrados.value.length} viajes`))

const franjas: { valor: Franja | ''; texto: string }[] = [
  { valor: '', texto: 'A cualquier hora' },
  { valor: 'dia', texto: 'De día' },
  { valor: 'noche', texto: 'De noche, desde las 18:00' },
]

function quitarFiltros() {
  filtros.value = { ...filtros.value, tipoAsiento: '', franja: '' }
}
</script>

<template>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-6 lg:grid-cols-[14rem_minmax(0,1fr)] lg:gap-10">
    <aside
      aria-label="Filtros"
      class="grid gap-x-10 gap-y-3 border-b border-noche/10 pb-4 sm:flex sm:flex-wrap lg:flex-col lg:border-0 lg:pb-0"
    >
      <fieldset
        v-if="tipos.length > 1"
        class="min-w-0"
      >
        <legend class="mb-2 text-sm font-medium">
          Tipo de servicio
        </legend>
        <div class="flex flex-wrap gap-x-5 lg:flex-col">
          <label class="opcion">
            <input
              v-model="tipoAsiento"
              type="radio"
              value=""
            > Todos
          </label>
          <label
            v-for="tipo in tipos"
            :key="tipo"
            class="opcion"
          >
            <input
              v-model="tipoAsiento"
              type="radio"
              :value="tipo"
            > {{ tipo }}
          </label>
        </div>
      </fieldset>
      <fieldset class="min-w-0">
        <legend class="mb-2 text-sm font-medium">
          Hora de salida
        </legend>
        <div class="flex flex-wrap gap-x-5 lg:flex-col">
          <label
            v-for="opcion in franjas"
            :key="opcion.valor"
            class="opcion"
          >
            <input
              v-model="franja"
              type="radio"
              :value="opcion.valor"
            > {{ opcion.texto }}
          </label>
        </div>
      </fieldset>
    </aside>

    <section aria-labelledby="titulo-resultados">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <p
          id="titulo-resultados"
          class="text-sm text-noche/70"
          role="status"
        >
          <strong class="font-semibold text-noche">{{ cantidad }}</strong> para esta fecha
        </p>
        <label class="flex items-center gap-2 text-sm text-noche/70">
          Ordenar por
          <select
            v-model="orden"
            data-test="orden"
            class="min-h-11 rounded-lg border border-noche/15 bg-white px-3 font-medium text-noche"
          >
            <option value="hora">Hora de salida</option>
            <option value="precio">Precio más bajo</option>
            <option value="duracion">Menor duración</option>
          </select>
        </label>
      </div>

      <TransitionGroup
        tag="ol"
        name="viaje"
        class="relative grid gap-4"
      >
        <li
          v-for="(viaje, indice) in mostrados"
          :key="viaje.salidaId"
          :data-salida="viaje.salidaId"
          class="entrada-escalonada"
          :style="{ '--sibling-index': indice + 1 }"
        >
          <ResultadosViajesTarjeta
            :viaje="viaje"
            :enlace="enlaceDe?.(viaje)"
          />
        </li>
      </TransitionGroup>

      <div
        v-if="mostrados.length === 0 && hayFiltros"
        class="rounded-2xl border border-dashed border-noche/20 px-6 py-12 text-center"
      >
        <p class="text-lg font-medium">
          Ningún viaje cumple esos filtros.
        </p>
        <button
          type="button"
          data-test="quitar-filtros"
          class="mt-4 min-h-11 font-medium text-quemado underline underline-offset-4"
          @click="quitarFiltros"
        >
          Quitar filtros
        </button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.opcion {
  display: flex;
  min-height: 2.75rem;
  flex-shrink: 0;
  cursor: pointer;
  align-items: center;
  gap: 0.625rem;
  white-space: nowrap;
  font-size: 0.875rem;
  color: color-mix(in oklab, var(--color-noche) 75%, transparent);
}

.opcion input {
  width: 1rem;
  height: 1rem;
  accent-color: var(--color-noche);
}

.viaje-move {
  transition: transform 0.45s cubic-bezier(0.16, 1, 0.3, 1);
}

.viaje-leave-active {
  position: absolute;
  inset-inline: 0;
  transition: opacity 0.2s;
}

.viaje-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .viaje-move,
  .viaje-leave-active {
    transition: none;
  }
}
</style>
