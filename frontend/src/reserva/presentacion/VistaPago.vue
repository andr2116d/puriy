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
import PagoTarjetas from './PagoTarjetas.vue'
import { usePago } from './usePago'
import { viajesDeLaRuta } from './viajesDeLaRuta'

const ruta = useRoute()
const { tramos, cargando, enviando, liberados, faltanDatos, aviso, total, porPagar, enRevision, venceEn, segundosRestantes, pagar, cargar } =
  usePago(viajesDeLaRuta(ruta))

const token = ref<string>(tarjetasDePrueba[0].token)
const asientos = computed(() => ({ name: 'asientos', params: { salida: ruta.params.salida }, query: ruta.query }))
const pasajeros = computed(() => ({ name: 'pasajeros', params: { salida: ruta.params.salida }, query: ruta.query }))
const nombreDeTramo = (indice: number) => (tramos.value.length === 1 ? 'Tu viaje' : indice === 0 ? 'Ida' : 'Vuelta')
const confirmados = computed(() =>
  tramos.value.flatMap((t, i) => (t.pago.codigo ? [{ titulo: nombreDeTramo(i), codigo: t.pago.codigo }] : [])),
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

    <div
      v-if="enRevision"
      class="mt-6 rounded-2xl border border-ambar bg-ambar/20 px-5 py-5"
      role="status"
    >
      <p class="text-lg font-medium">
        Pago en revisión
      </p>
      <p class="mt-1 text-sm text-noche/75">
        El banco no respondió a tiempo. Tus asientos siguen guardados mientras lo confirmamos; no vuelvas a pagar.
      </p>
    </div>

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
        <section
          aria-label="Resumen del pago"
          class="rounded-2xl border border-noche/10 bg-white p-5"
        >
          <template
            v-for="(tramo, i) in tramos"
            :key="i"
          >
            <h2 class="mt-3 text-sm font-medium first:mt-0">
              {{ nombreDeTramo(i) }}
            </h2>
            <ul class="mt-2 grid gap-1.5 text-sm">
              <li
                v-for="asiento in tramo.pago.asientos"
                :key="asiento.numero"
                class="flex justify-between gap-4"
              >
                <span class="text-noche/70">Asiento {{ asiento.numero }}</span>
                <span class="tabular-nums">{{ formatearSoles(asiento.precioCentimos) }}</span>
              </li>
            </ul>
          </template>
          <p class="mt-4 flex items-baseline justify-between border-t border-dashed border-noche/15 pt-4 text-sm">
            Total <strong class="text-3xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(total) }}</strong>
          </p>
        </section>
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
