<script setup lang="ts">
import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import BasePortada from '../../ui/BasePortada.vue'
import MisComprasBoleto from './MisComprasBoleto.vue'
import MisComprasEspera from './MisComprasEspera.vue'
import MisComprasFormulario from './MisComprasFormulario.vue'
import { useBusquedaCompra } from './useBusquedaCompra'

const { consulta, errores, aviso, buscando, compra, buscar } = useBusquedaCompra()
</script>

<template>
  <EncabezadoSitio />
  <BasePortada antetitulo="TU BOLETO, CON O SIN CUENTA">
    Encuentra tu compra <span class="text-amanecer sm:block">en un momento.</span>
    <template #detalle>
      Con el código de reserva y el documento de quien compró ves tu viaje, tus asientos y lo que pagaste.
    </template>
  </BasePortada>
  <main class="mx-auto grid w-[min(1280px,calc(100%-3rem))] items-start gap-8 py-10 sm:py-14 lg:grid-cols-[minmax(0,26rem)_1fr] lg:gap-12">
    <div class="grid gap-4 lg:sticky lg:top-8">
      <MisComprasFormulario
        v-model="consulta"
        :errores="errores"
        :buscando="buscando"
        @buscar="buscar"
      />
      <MensajeError :mensaje="aviso" />
    </div>
    <div aria-live="polite">
      <Transition
        name="cambio"
        mode="out-in"
      >
        <MisComprasBoleto
          v-if="compra"
          :key="compra.codigo"
          :compra="compra"
        />
        <MisComprasEspera
          v-else
          :buscando="buscando"
        />
      </Transition>
    </div>
  </main>
</template>

<style scoped>
.cambio-enter-active,
.cambio-leave-active {
  transition:
    opacity 0.25s ease,
    transform 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}
.cambio-enter-from,
.cambio-leave-to {
  opacity: 0;
  transform: translateY(8px);
}

@media (prefers-reduced-motion: reduce) {
  .cambio-enter-active,
  .cambio-leave-active {
    transition: none;
  }
}
</style>
