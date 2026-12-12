<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import type { Asiento, EstadoAsiento } from '../dominio/mapa'

const { asiento, enProceso = false } = defineProps<{ asiento: Asiento; enProceso?: boolean }>()
const emit = defineEmits<{ elegir: [asiento: Asiento] }>()

const nombres: Record<EstadoAsiento, string> = {
  libre: 'libre',
  tuyo: 'elegido por ti',
  apartado: 'apartado por otra persona',
  vendido: 'vendido',
}

const sePuedeTocar = computed(() => asiento.estado === 'libre' || asiento.estado === 'tuyo')
const etiqueta = computed(() =>
  [
    `Asiento ${asiento.numero}`,
    asiento.tipoAsiento,
    formatearSoles(asiento.precioCentimos),
    nombres[asiento.estado],
    ...(asiento.preferencial ? ['preferencial'] : []),
  ].join(', '),
)
</script>

<template>
  <button
    type="button"
    class="asiento"
    :class="[`asiento-${asiento.estado}`, { 'asiento-preferencial': asiento.preferencial }]"
    :data-test="`asiento-${asiento.numero}`"
    :disabled="!sePuedeTocar"
    :aria-pressed="asiento.estado === 'tuyo'"
    :aria-busy="enProceso"
    :aria-label="etiqueta"
    :title="etiqueta"
    @click="emit('elegir', asiento)"
  >
    <span
      class="respaldo"
      aria-hidden="true"
    />
    <span
      v-if="enProceso"
      class="size-4 animate-spin rounded-full border-2 border-current border-t-transparent"
      aria-hidden="true"
    />
    <svg
      v-else-if="asiento.estado === 'tuyo'"
      viewBox="0 0 24 24"
      class="marca size-5"
      fill="none"
      stroke="currentColor"
      stroke-width="3"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    ><path d="m5 12.5 4.5 4.5L19 7" /></svg>
    <span
      v-else
      aria-hidden="true"
    >{{ asiento.numero }}</span>
  </button>
</template>

<style scoped>
.asiento {
  position: relative;
  display: grid;
  width: 100%;
  aspect-ratio: 1;
  min-height: 2.75rem;
  place-items: center;
  cursor: pointer;
  border: 1.5px solid color-mix(in oklab, var(--color-noche) 22%, transparent);
  border-radius: 0.9rem 0.9rem 0.6rem 0.6rem;
  background: white;
  font-size: 0.875rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  transition:
    transform 0.25s cubic-bezier(0.16, 1, 0.3, 1),
    box-shadow 0.25s,
    background-color 0.2s,
    border-color 0.2s;
}

.respaldo {
  position: absolute;
  inset: auto 18% 0.3rem;
  height: 0.25rem;
  border-radius: 999px;
  background: currentColor;
  opacity: 0.18;
}

.asiento-libre:hover {
  transform: translateY(-3px);
  border-color: var(--color-noche);
  box-shadow: 0 10px 20px -10px color-mix(in oklab, var(--color-noche) 45%, transparent);
}

.asiento:active:not(:disabled) {
  transform: scale(0.94);
}

.asiento-preferencial {
  border-color: var(--color-ruta);
  border-style: dashed;
  border-width: 2px;
}

.asiento-tuyo {
  border-color: var(--color-amanecer);
  border-style: solid;
  background: var(--color-amanecer);
  box-shadow: 0 10px 22px -10px var(--color-amanecer);
}

.asiento-apartado {
  cursor: not-allowed;
  border-color: color-mix(in oklab, var(--color-ambar) 80%, var(--color-quemado));
  background: repeating-linear-gradient(
    45deg,
    color-mix(in oklab, var(--color-ambar) 38%, white) 0 5px,
    white 5px 10px
  );
  color: var(--color-quemado);
}

.asiento-vendido {
  cursor: not-allowed;
  border-color: transparent;
  background: color-mix(in oklab, var(--color-niebla) 45%, white);
  color: color-mix(in oklab, var(--color-noche) 45%, transparent);
}

.marca {
  animation: marcar 0.35s cubic-bezier(0.34, 1.56, 0.64, 1);
}

@keyframes marcar {
  from {
    opacity: 0;
    transform: scale(0.3);
  }
}

@media (prefers-reduced-motion: reduce) {
  .asiento {
    transition: none;
  }

  .marca {
    animation: none;
  }
}
</style>
