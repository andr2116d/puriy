<script setup lang="ts">
import { onMounted, ref } from 'vue'

import type { DetalleViaje } from '../../busqueda/dominio/servicio'
import { formatearHora } from '../../busqueda/dominio/viaje'
import { useBusqueda } from '../../busqueda/presentacion/llaveBusqueda'
import { formatearSalida } from '../dominio/consulta'
import type { TramoDeSalida } from '../dominio/mapa'

const { viaje } = defineProps<{ viaje: TramoDeSalida }>()

const busqueda = useBusqueda()
const detalle = ref<DetalleViaje | null>(null)

onMounted(async () => {
  try {
    detalle.value = await busqueda.servicios(viaje.salidaId, viaje.origen, viaje.destino)
  } catch {
    // El viaje es informativo: si no carga, el cliente igual ve sus asientos y puede pagar.
    detalle.value = null
  }
})
</script>

<template>
  <section
    v-if="detalle"
    aria-label="Tu viaje"
    class="viaje rounded-3xl bg-noche px-6 py-6 text-arena sm:px-8"
  >
    <p class="text-xs text-arena/70 first-letter:uppercase">
      {{ formatearSalida(detalle.sube.hora).dia }}
    </p>
    <div class="mt-4 grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-4">
      <div>
        <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
          {{ formatearHora(detalle.sube.hora) }}
        </p>
        <p class="mt-1 text-sm font-medium">
          {{ detalle.sube.ciudad }}
        </p>
        <p class="text-xs text-arena/65">
          {{ detalle.sube.terminal }}
        </p>
      </div>
      <span
        class="h-px w-10 bg-gradient-to-r from-amanecer to-ambar sm:w-28"
        aria-hidden="true"
      />
      <div class="text-right">
        <p class="text-3xl font-medium tracking-tighter tabular-nums sm:text-4xl">
          {{ formatearHora(detalle.baja.hora) }}
        </p>
        <p class="mt-1 text-sm font-medium">
          {{ detalle.baja.ciudad }}
        </p>
        <p class="text-xs text-arena/65">
          {{ detalle.baja.terminal }}
        </p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.viaje {
  animation: entrar 0.5s cubic-bezier(0.16, 1, 0.3, 1) both;
}

@keyframes entrar {
  from {
    opacity: 0;
    transform: translateY(12px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .viaje {
    animation: none;
  }
}
</style>
