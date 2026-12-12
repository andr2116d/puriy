<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { formatearSoles } from '../../busqueda/dominio/viaje'
import BaseBoton from '../../ui/BaseBoton.vue'
import { tarjetasDePrueba } from '../dominio/pago'
import ContadorApartado from './ContadorApartado.vue'
import PagoConfirmado from './PagoConfirmado.vue'
import PagoEnRevision from './PagoEnRevision.vue'
import PagoResumen from './PagoResumen.vue'
import PagoTarjetas from './PagoTarjetas.vue'
import { usePago } from './usePago'
import { nombreDeTramo, viajesDeLaRuta } from './viajesDeLaRuta'

const ruta = useRoute()
const { tramos, cargando, enviando, liberados, faltanDatos, aviso, total, porPagar, enRevision, venceEn, segundosRestantes, pagar, cargar } =
  usePago(viajesDeLaRuta(ruta))

const token = ref<string>(tarjetasDePrueba[0].token)
const asientos = computed(() => ({ name: 'asientos', params: { salida: ruta.params.salida }, query: ruta.query }))
const pasajeros = computed(() => ({ name: 'pasajeros', params: { salida: ruta.params.salida }, query: ruta.query }))
const resumen = computed(() => tramos.value.map(({ pago }, i) => ({ nombre: nombreDeTramo(i, tramos.value.length), pago })))
const confirmados = computed(() =>
  resumen.value.flatMap(({ nombre, pago }) => (pago.codigo ? [{ titulo: nombre, codigo: pago.codigo }] : [])),
)
const sePuedePagar = computed(() => !liberados.value && !enRevision.value && porPagar.value.length > 0)
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-6 pb-28 sm:pt-10 lg:pb-24">
    <RouterLink
      v-if="sePuedePagar"
      :to="pasajeros"
      class="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-noche/70 transition hover:text-noche"
    >
      Volver a los datos
    </RouterLink>
    <h1 class="mt-3 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      {{ confirmados.length && !porPagar.length ? '¡Tu viaje está confirmado!' : 'Paga tus asientos' }}
    </h1>

    <p
      v-if="cargando"
      class="mt-12 text-center text-sm text-noche/65"
      role="status"
    >
      Revisando tu compra…
    </p>

    <div
      v-if="liberados"
      class="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-quemado/25 bg-amanecer/10 px-5 py-4"
      role="status"
    >
      <p class="text-sm text-quemado">
        Tus asientos se liberaron. Elígelos de nuevo.
      </p>
      <RouterLink
        :to="asientos"
        class="inline-flex min-h-11 items-center rounded-lg bg-noche px-5 text-sm font-semibold text-arena transition hover:bg-ruta"
      >
        Elegir asientos
      </RouterLink>
    </div>

    <PagoEnRevision
      v-if="enRevision"
      class="mt-6"
    />

    <div
      v-if="confirmados.length"
      class="mt-6 grid gap-4 sm:grid-cols-[repeat(auto-fit,minmax(18rem,1fr))]"
    >
      <PagoConfirmado
        v-for="venta in confirmados"
        :key="venta.codigo"
        v-bind="venta"
      />
    </div>

    <div
      v-if="!cargando && tramos.length === 0 && aviso"
      class="mt-6 grid justify-items-start gap-4"
    >
      <MensajeError :mensaje="aviso" />
      <BaseBoton
        variante="contorno"
        @click="cargar"
      >
        Volver a intentar
      </BaseBoton>
    </div>

    <form
      v-if="sePuedePagar"
      class="mt-8 grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start"
      @submit.prevent="pagar(token)"
    >
      <PagoTarjetas v-model="token" />

      <aside class="grid gap-4 lg:sticky lg:top-6">
        <ContadorApartado
          v-if="venceEn > 0"
          :segundos="segundosRestantes"
          class="fixed inset-x-3 bottom-3 z-20 shadow-xl shadow-noche/15 lg:static lg:shadow-none"
        />
        <PagoResumen
          :tramos="resumen"
          :total="total"
        />
        <MensajeError :mensaje="aviso" />
        <RouterLink
          v-if="faltanDatos"
          :to="pasajeros"
          class="text-sm font-medium text-quemado underline underline-offset-4"
        >
          Completar los datos
        </RouterLink>
        <BaseBoton
          tipo="submit"
          :cargando="enviando"
        >
          Pagar {{ formatearSoles(total) }}
        </BaseBoton>
      </aside>
    </form>
  </main>
</template>
