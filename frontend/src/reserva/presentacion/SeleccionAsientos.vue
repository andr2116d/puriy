<script setup lang="ts">
import { ref, watch } from 'vue'

import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { asientosPreferenciales } from '../../busqueda/dominio/condiciones'
import type { Asiento, TramoDeSalida } from '../dominio/mapa'
import ContadorApartado from './ContadorApartado.vue'
import MapaAsientos from './MapaAsientos.vue'
import ResumenCompra from './ResumenCompra.vue'
import { useAsientos } from './useAsientos'

const { viaje, tipoAsiento = '' } = defineProps<{ viaje: TramoDeSalida; tipoAsiento?: string }>()

const emit = defineEmits<{ elegidos: [cantidad: number] }>()

const { asientos, tuyos, total, segundosRestantes, cargando, errorDeCarga, aviso, enProceso, enVivo, elegir, cargar } = useAsientos(viaje)

watch(() => tuyos.value.length, (cantidad) => emit('elegidos', cantidad))

// Los mismos textos que la página del viaje, para que no digan cosas distintas.
const paraQuienes = new Intl.ListFormat('es-PE').format(asientosPreferenciales.para.map((persona) => persona.toLowerCase()))

const porConfirmar = ref<Asiento | null>(null)

function tocar(asiento: Asiento) {
  porConfirmar.value = null
  if (asiento.preferencial && asiento.estado === 'libre') porConfirmar.value = asiento
  else void elegir(asiento)
}

function confirmarPreferencial() {
  const asiento = porConfirmar.value
  porConfirmar.value = null
  if (asiento) void elegir(asiento, true)
}
</script>

<template>
  <div>
    <p
      v-if="enVivo"
      class="mt-3 inline-flex items-center gap-2 text-xs font-medium text-noche/65"
    >
      <span
        class="size-2 rounded-full bg-[#4f7a2a] motion-safe:animate-pulse"
        aria-hidden="true"
      />
      Mapa en vivo
    </p>

    <p
      v-if="cargando"
      class="mt-12 text-center text-sm text-noche/65"
      role="status"
    >
      Cargando los asientos…
    </p>
    <div
      v-else-if="errorDeCarga"
      class="mt-8 grid justify-items-start gap-4"
    >
      <MensajeError :mensaje="errorDeCarga" />
      <button
        type="button"
        data-test="reintentar"
        class="min-h-11 rounded-lg border border-noche/15 px-5 font-medium transition hover:border-noche/40"
        @click="cargar"
      >
        Volver a intentar
      </button>
    </div>
    <div
      v-else
      class="mt-8 grid gap-8 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start"
    >
      <MapaAsientos
        :asientos="asientos"
        :en-proceso="enProceso"
        :tipo-inicial="tipoAsiento"
        @elegir="tocar"
      />

      <aside class="grid gap-4 lg:sticky lg:top-6">
        <!-- En el celular va fijo abajo: junto al mapa quedaría fuera de la pantalla. -->
        <div class="fixed inset-x-3 bottom-3 z-20 grid gap-2 lg:static lg:gap-4">
          <MensajeError
            :mensaje="aviso"
            class="bg-white shadow-lg lg:shadow-none"
          />
          <Transition name="panel">
            <div
              v-if="porConfirmar"
              class="rounded-2xl border-2 border-dashed border-ruta bg-white p-5 text-sm"
            >
              <p class="font-medium">
                El asiento {{ porConfirmar.numero }} es preferencial
              </p>
              <p class="mt-1 text-noche/70">
                Es para {{ paraQuienes }}. {{ asientosPreferenciales.confirmacion }}
              </p>
              <div class="mt-4 flex flex-wrap gap-2">
                <button
                  type="button"
                  data-test="confirmar-preferencial"
                  class="min-h-11 rounded-lg bg-noche px-4 font-medium text-arena transition hover:bg-ruta active:scale-[0.98]"
                  @click="confirmarPreferencial"
                >
                  El pasajero lo necesita
                </button>
                <button
                  type="button"
                  class="min-h-11 rounded-lg px-4 font-medium text-noche/70 hover:text-noche"
                  @click="porConfirmar = null"
                >
                  Elegir otro
                </button>
              </div>
            </div>
          </Transition>
          <ContadorApartado
            v-if="segundosRestantes !== null"
            :segundos="segundosRestantes"
          />
        </div>
        <ResumenCompra
          :asientos="tuyos"
          :total="total"
          @soltar="tocar"
        />
      </aside>
    </div>
  </div>
</template>

<style scoped>
.panel-enter-active,
.panel-leave-active {
  transition:
    opacity 0.25s,
    transform 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}

.panel-enter-from,
.panel-leave-to {
  opacity: 0;
  transform: translateY(10px);
}

@media (prefers-reduced-motion: reduce) {
  .panel-enter-active,
  .panel-leave-active {
    transition: none;
  }
}
</style>
