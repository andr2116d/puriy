<script setup lang="ts">
import { formatearSoles } from '../../busqueda/dominio/viaje'
import type { Asiento } from '../dominio/mapa'

const { asientos, total } = defineProps<{ asientos: Asiento[]; total: number }>()
const emit = defineEmits<{ soltar: [asiento: Asiento] }>()
</script>

<template>
  <section
    aria-label="Tu compra"
    class="rounded-2xl border border-noche/10 bg-white p-5"
  >
    <h2 class="text-lg font-medium tracking-tight">
      Tu compra
    </h2>
    <p
      v-if="asientos.length === 0"
      class="mt-2 text-sm text-noche/65"
    >
      Elige hasta 5 asientos. Los guardamos 10 minutos mientras compras.
    </p>
    <TransitionGroup
      v-else
      tag="ul"
      name="linea"
      class="mt-3 grid gap-2"
    >
      <li
        v-for="asiento in asientos"
        :key="asiento.numero"
        class="flex items-center justify-between gap-3 rounded-xl bg-arena px-3 py-2 text-sm"
      >
        <span>
          <strong class="font-semibold">Asiento {{ asiento.numero }}</strong>
          <span class="block text-xs text-noche/60">Piso {{ asiento.piso }} · {{ asiento.tipoAsiento }}</span>
        </span>
        <span class="flex items-center gap-1">
          <span class="font-medium tabular-nums">{{ formatearSoles(asiento.precioCentimos) }}</span>
          <button
            type="button"
            class="grid size-11 place-items-center rounded-full text-noche/50 transition hover:bg-noche/5 hover:text-noche"
            :aria-label="`Soltar el asiento ${asiento.numero}`"
            @click="emit('soltar', asiento)"
          >
            <svg
              viewBox="0 0 24 24"
              class="size-4"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              aria-hidden="true"
            ><path d="M6 6l12 12M18 6 6 18" /></svg>
          </button>
        </span>
      </li>
    </TransitionGroup>
    <p class="mt-4 flex items-baseline justify-between border-t border-dashed border-noche/15 pt-4 text-sm">
      Total <strong class="text-2xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(total) }}</strong>
    </p>
  </section>
</template>

<style scoped>
.linea-enter-active,
.linea-leave-active {
  transition:
    opacity 0.3s,
    transform 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}

.linea-enter-from,
.linea-leave-to {
  opacity: 0;
  transform: translateX(16px);
}

@media (prefers-reduced-motion: reduce) {
  .linea-enter-active,
  .linea-leave-active {
    transition: none;
  }
}
</style>
