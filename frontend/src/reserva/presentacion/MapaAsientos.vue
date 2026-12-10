<script setup lang="ts">
import { computed, ref } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { pisosDe, type Asiento } from '../dominio/mapa'
import MapaAsientosAsiento from './MapaAsientosAsiento.vue'

const {
  asientos,
  enProceso = null,
  tipoInicial = '',
} = defineProps<{ asientos: Asiento[]; enProceso?: number | null; tipoInicial?: string }>()
const emit = defineEmits<{ elegir: [asiento: Asiento] }>()

const pisos = computed(() => pisosDe(asientos))
// Se abre en el piso del servicio que el pasajero eligió.
const pisoElegido = ref(asientos.find((a) => a.tipoAsiento === tipoInicial)?.piso ?? 1)
const piso = computed(() => pisos.value.find((p) => p.numero === pisoElegido.value) ?? pisos.value[0])
// El bus tiene tantas columnas como use el piso; la del pasillo queda vacía.
const columnas = computed(() => Math.max(1, ...(piso.value?.asientos.map((a) => a.columna) ?? [])))
const precioDesde = (delPiso: Asiento[]) => formatearSoles(Math.min(...delPiso.map((a) => a.precioCentimos)))

const leyenda = [
  { clase: 'border border-noche/25 bg-white', texto: 'Libre' },
  { clase: 'bg-amanecer', texto: 'Tu elección' },
  { clase: 'border border-ambar bg-ambar/40', texto: 'Apartado por otra persona' },
  { clase: 'bg-niebla/50', texto: 'Vendido' },
  { clase: 'border-2 border-dashed border-ruta bg-white', texto: 'Preferencial' },
]
</script>

<template>
  <div class="grid justify-items-center gap-5">
    <div
      v-if="pisos.length > 1"
      class="inline-grid auto-cols-fr grid-flow-col gap-1 rounded-full bg-noche/5 p-1"
      role="group"
      aria-label="Piso del bus"
    >
      <button
        v-for="opcion in pisos"
        :key="opcion.numero"
        type="button"
        :data-test="`piso-${opcion.numero}`"
        :aria-pressed="opcion.numero === piso?.numero"
        class="min-h-12 rounded-full px-5 text-sm font-medium transition duration-300"
        :class="opcion.numero === piso?.numero ? 'bg-noche text-arena shadow-lg shadow-noche/20' : 'text-noche/70 hover:text-noche'"
        @click="pisoElegido = opcion.numero"
      >
        Piso {{ opcion.numero }}
        <span class="block text-xs font-normal opacity-75">desde {{ precioDesde(opcion.asientos) }}</span>
      </button>
    </div>

    <div
      v-if="piso"
      class="w-full max-w-80 rounded-t-[3.5rem] rounded-b-3xl border border-noche/10 bg-white px-4 pt-5 pb-6 shadow-xl shadow-noche/8 sm:px-6"
    >
      <div class="mb-5 flex items-center justify-between border-b border-dashed border-noche/15 pb-4 text-xs text-noche/55">
        <span>Frente del bus · {{ piso.asientos[0]?.tipoAsiento }}</span>
        <svg
          viewBox="0 0 24 24"
          class="size-7"
          fill="none"
          stroke="currentColor"
          stroke-width="1.5"
          aria-hidden="true"
        ><circle
          cx="12"
          cy="12"
          r="9"
        /><circle
          cx="12"
          cy="12"
          r="2.5"
        /><path d="M3 11h6.5m5 0H21M12 14.5V21" /></svg>
      </div>
      <Transition
        name="piso"
        mode="out-in"
      >
        <div
          :key="piso.numero"
          class="grid justify-center gap-2"
          :style="{ gridTemplateColumns: `repeat(${columnas}, minmax(0, 3.5rem))` }"
          role="group"
          :aria-label="`Asientos del piso ${piso.numero}`"
        >
          <MapaAsientosAsiento
            v-for="asiento in piso.asientos"
            :key="asiento.numero"
            :asiento="asiento"
            :en-proceso="enProceso === asiento.numero"
            :style="{ gridRow: asiento.fila, gridColumn: asiento.columna }"
            @elegir="emit('elegir', $event)"
          />
        </div>
      </Transition>
    </div>

    <ul class="flex flex-wrap justify-center gap-x-4 gap-y-2 text-xs text-noche/70">
      <li
        v-for="estado in leyenda"
        :key="estado.texto"
        class="flex items-center gap-1.5"
      >
        <span
          class="size-3.5 rounded"
          :class="estado.clase"
          aria-hidden="true"
        />
        {{ estado.texto }}
      </li>
    </ul>
  </div>
</template>

<style scoped>
.piso-enter-active,
.piso-leave-active {
  transition:
    opacity 0.2s,
    transform 0.2s;
}

.piso-enter-from {
  opacity: 0;
  transform: translateX(14px);
}

.piso-leave-to {
  opacity: 0;
  transform: translateX(-14px);
}

@media (prefers-reduced-motion: reduce) {
  .piso-enter-active,
  .piso-leave-active {
    transition: none;
  }
}
</style>
