<script setup lang="ts">
import { computed } from 'vue'

import { reconocerComodidad, type ClaveComodidad } from '../dominio/servicio'

const { comodidades } = defineProps<{ comodidades: string[] }>()

const reconocidas = computed(() => comodidades.map(reconocerComodidad))

// Trazos propios de 24 × 24, con el mismo grosor que el resto de íconos de la página.
const iconos: Record<ClaveComodidad, string[]> = {
  wifi: ['M5 12.55a11 11 0 0 1 14.08 0', 'M1.42 9a16 16 0 0 1 21.16 0', 'M8.53 16.11a6 6 0 0 1 6.95 0', 'M12 20h.01'],
  bano: ['M12 2.69l5.66 5.66a8 8 0 1 1-11.31 0z'],
  enchufes: ['M12 22v-5', 'M9 8V2', 'M15 8V2', 'M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8z'],
  pantalla: ['M4 3h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z', 'M8 21h8', 'M12 17v4'],
  mantas: ['M12 2 22 7 12 12 2 7z', 'M2 17l10 5 10-5', 'M2 12l10 5 10-5'],
  alimentos: ['M17 8h1a4 4 0 1 1 0 8h-1', 'M3 8h14v9a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4z', 'M6 2v2', 'M10 2v2', 'M14 2v2'],
  otra: ['M12 2a10 10 0 1 0 0 20a10 10 0 1 0 0-20z', 'M9 12l2 2 4-4'],
}
</script>

<template>
  <ul
    v-if="reconocidas.length > 0"
    class="flex flex-wrap gap-2"
  >
    <li
      v-for="comodidad in reconocidas"
      :key="comodidad.nombre"
      :data-comodidad="comodidad.clave"
      class="inline-flex min-h-9 items-center gap-2 rounded-full border border-noche/10 bg-white px-3.5 text-sm text-noche/80"
    >
      <svg
        viewBox="0 0 24 24"
        class="size-4 shrink-0 text-ruta"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      ><path
        v-for="trazo in iconos[comodidad.clave]"
        :key="trazo"
        :d="trazo"
      /></svg>
      {{ comodidad.nombre }}
    </li>
  </ul>
</template>
