<script setup lang="ts">
import EncabezadoSitio from '@/acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '@/acceso/presentacion/MensajeError.vue'
import { usePanel } from '@/acceso/presentacion/usePanel'
import BasePortada from '@/ui/BasePortada.vue'
import { usePasajerosFrecuentes } from '@/reserva/presentacion/usePasajerosFrecuentes'
import MisViajesDescargas from './MisViajesDescargas.vue'
import MisViajesPasajeros from './MisViajesPasajeros.vue'
import MisViajesPestanas from './MisViajesPestanas.vue'
import MisViajesResumen from './MisViajesResumen.vue'
import MisViajesTarjeta from './MisViajesTarjeta.vue'
import MisViajesVacio from './MisViajesVacio.vue'
import { useMiResumen } from './useMiResumen'
import { useMisViajes } from './useMisViajes'

const panel = usePanel('mis-viajes')
const { cuales, viajes, hayMas, cargando, cargandoMas, error, elegir, cargarMas } = useMisViajes()
const { resumen, error: errorResumen } = useMiResumen()
const pasajeros = usePasajerosFrecuentes()
</script>

<template>
  <EncabezadoSitio />
  <BasePortada antetitulo="CADA BOLETO, UNA HISTORIA">
    Tus próximos <span class="text-amanecer sm:block">buenos recuerdos.</span>
    <template #detalle>
      Tus boletos viven aquí: los que vienen, los que pasaron y los que dejaste en pausa.
    </template>
  </BasePortada>
  <main class="mx-auto grid w-[min(1280px,calc(100%-3rem))] gap-8 py-10 sm:py-14">
    <p
      v-if="panel.cargando.value"
      class="text-sm text-noche/60"
    >
      Buscando tus boletos…
    </p>
    <MensajeError
      v-else-if="panel.error.value"
      :mensaje="panel.error.value"
    />
    <template v-else>
      <MisViajesResumen
        v-if="resumen"
        :resumen="resumen"
      />
      <div
        v-else-if="errorResumen"
        data-test="resumen-error"
      >
        <MensajeError :mensaje="errorResumen" />
      </div>
      <MisViajesPestanas
        :model-value="cuales"
        @update:model-value="elegir"
      />
      <p
        v-if="cargando"
        class="text-sm text-noche/60"
      >
        Buscando tus boletos…
      </p>
      <MensajeError
        v-else-if="error"
        :mensaje="error"
      />
      <MisViajesVacio
        v-else-if="viajes.length === 0"
        :pestana="cuales"
      />
      <div
        v-else
        class="grid gap-4"
      >
        <MisViajesTarjeta
          v-for="viaje in viajes"
          :key="viaje.codigo || `${viaje.saleEn.getTime()}-${viaje.asientos[0]?.numero}`"
          :viaje="viaje"
        >
          <MisViajesDescargas :viaje="viaje" />
        </MisViajesTarjeta>
        <button
          v-if="hayMas"
          type="button"
          data-test="cargar-mas"
          :disabled="cargandoMas"
          class="min-h-12 justify-self-center rounded-md border border-noche/15 px-6 text-sm font-medium text-noche transition-colors hover:border-noche/40 disabled:opacity-50"
          @click="cargarMas"
        >
          {{ cargandoMas ? 'Cargando…' : 'Cargar más' }}
        </button>
      </div>
      <MisViajesPasajeros
        v-if="pasajeros.length > 0"
        :pasajeros="pasajeros"
      />
    </template>
  </main>
</template>