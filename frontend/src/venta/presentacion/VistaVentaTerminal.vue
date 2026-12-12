<script setup lang="ts">
import { computed, ref } from 'vue'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { formatearHora, formatearSoles } from '../../busqueda/dominio/viaje'
import BaseBoton from '../../ui/BaseBoton.vue'
import { hayEnlacesPorPagar } from '../dominio/caja'
import CajaApertura from './CajaApertura.vue'
import CajaCierre from './CajaCierre.vue'
import CajaCuadre from './CajaCuadre.vue'
import CajaDevoluciones from './CajaDevoluciones.vue'
import CajaEnlaces from './CajaEnlaces.vue'
import CajaVendido from './CajaVendido.vue'
import CajaVentas from './CajaVentas.vue'
import { useCaja } from './useCaja'

const { caja, terminales, cierre, cargando, enviando, errorDeCarga, aviso, cargar, abrir, cerrar, empezarOtra } = useCaja()

const cerrando = ref(false)
const hayPendientes = computed(() => caja.value !== null && hayEnlacesPorPagar(caja.value))

function volverAVender() {
  cerrando.value = false
  aviso.value = ''
}

function abrirOtra() {
  cerrando.value = false
  empezarOtra()
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1280px,calc(100%-3rem))] py-12 sm:py-16">
    <p class="mb-5 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
      <span class="size-1.5 rounded-full bg-amanecer" />
      VENTA EN TERMINAL
    </p>
    <p
      v-if="cargando"
      role="status"
      class="text-sm text-noche/60"
    >
      Abriendo tu panel…
    </p>
    <div
      v-else-if="errorDeCarga"
      class="grid justify-items-start gap-4"
    >
      <MensajeError :mensaje="errorDeCarga" />
      <BaseBoton
        variante="contorno"
        data-test="reintentar"
        @click="cargar"
      >
        Volver a intentar
      </BaseBoton>
    </div>
    <CajaCuadre
      v-else-if="cierre"
      :cierre="cierre"
      @abrir-otra="abrirOtra"
    />
    <CajaApertura
      v-else-if="!caja"
      :terminales="terminales"
      :aviso="aviso"
      :enviando="enviando"
      @abrir="abrir"
    />
    <template v-else>
      <div class="flex flex-wrap items-end justify-between gap-6">
        <div>
          <h1 class="text-4xl font-medium tracking-tighter sm:text-6xl">
            {{ caja.terminal.ciudad }}
          </h1>
          <p class="mt-2 text-sm text-noche/65">
            {{ caja.terminal.nombre }} · abierta a las {{ formatearHora(caja.abiertaEn) }} con {{ formatearSoles(caja.inicialCentimos) }}
          </p>
        </div>
        <div
          v-if="!cerrando"
          class="flex w-full flex-wrap gap-3 sm:w-auto"
        >
          <RouterLink
            :to="{ name: 'inicio' }"
            data-test="nueva-venta"
            class="inline-flex min-h-12 flex-1 items-center justify-center rounded-md bg-amanecer px-6 text-sm font-semibold whitespace-nowrap transition-colors hover:bg-ambar"
          >
            Nueva venta
          </RouterLink>
          <BaseBoton
            variante="contorno"
            class="flex-1 whitespace-nowrap"
            data-test="ir-a-cerrar"
            @click="cerrando = true"
          >
            Cerrar caja
          </BaseBoton>
        </div>
      </div>
      <CajaCierre
        v-if="cerrando"
        class="mt-8"
        :aviso="aviso"
        :enviando="enviando"
        :hay-pendientes="hayPendientes"
        @cerrar="cerrar"
        @cancelar="volverAVender"
      />
      <CajaVendido
        class="mt-8"
        :vendido="caja.vendido"
      />
      <div class="mt-10 grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <div class="grid gap-10">
          <CajaVentas :ventas="caja.ventas" />
          <CajaDevoluciones
            v-if="caja.devoluciones.length > 0"
            :devoluciones="caja.devoluciones"
          />
        </div>
        <CajaEnlaces :enlaces="caja.enlaces" />
      </div>
    </template>
  </main>
</template>
