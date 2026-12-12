<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { hoyEnLima } from '../../busqueda/dominio/busqueda'
import BaseBoton from '../../ui/BaseBoton.vue'
import { mismoDocumento } from '../dominio/viajeros'
import ContadorApartado from './ContadorApartado.vue'
import DatosCompra from './DatosCompra.vue'
import FormularioPasajero from './FormularioPasajero.vue'
import { usePasajerosFrecuentes } from './usePasajerosFrecuentes'
import { useViajeros } from './useViajeros'
import { viajesDeLaRuta } from './viajesDeLaRuta'

const ruta = useRoute()

const hoy = hoyEnLima(new Date())
const { borrador, tramos, cargando, liberados, enviando, guardado, errores, aviso, segundosRestantes, guardar, cargar } =
  useViajeros(viajesDeLaRuta(ruta), hoy)

const frecuentes = usePasajerosFrecuentes()
// Una persona no ocupa dos asientos del mismo tramo, así que deja de ofrecerse en los demás.
const frecuentesPara = (tramo: number, posicion: number) =>
  frecuentes.value.filter(
    (frecuente) => !borrador.tramos[tramo]?.some((persona, i) => i !== posicion && mismoDocumento(frecuente, persona)),
  )

const razonConfirmada = ref(false)
const faltaConfirmar = ref(false)
watch(() => borrador.ruc, () => (razonConfirmada.value = false))

const asientos = computed(() => ({ name: 'asientos', params: { salida: ruta.params.salida }, query: ruta.query }))
const pago = computed(() => ({ name: 'pago', params: { salida: ruta.params.salida }, query: ruta.query }))
const nombreDeTramo = (indice: number) => (indice === 0 ? 'Ida' : 'Vuelta')
// El contacto y el comprobante son de toda la compra; sus errores son iguales en cada tramo.
const erroresDeCompra = computed(() => errores.value[0] ?? {})

function enviar() {
  faltaConfirmar.value = borrador.factura && !razonConfirmada.value
  if (!faltaConfirmar.value) void guardar()
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-6 pb-28 sm:pt-10 lg:pb-24">
    <RouterLink
      :to="asientos"
      class="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-noche/70 transition hover:text-noche"
    >
      <svg
        viewBox="0 0 24 24"
        class="size-4"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        aria-hidden="true"
      ><path d="M19 12H5m6 6-6-6 6-6" /></svg>
      Volver a los asientos
    </RouterLink>
    <h1 class="mt-3 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      ¿Quiénes viajan?
    </h1>
    <p class="mt-1 text-sm text-noche/65">
      Escribe los datos como figuran en el documento que mostrarán al embarcar.
    </p>

    <p
      v-if="cargando"
      class="mt-12 text-center text-sm text-noche/65"
      role="status"
    >
      Revisando tus asientos…
    </p>

    <div
      v-if="liberados"
      class="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-quemado/25 bg-amanecer/10 px-5 py-4"
      role="status"
    >
      <p class="text-sm text-quemado">
        Tus asientos se liberaron. Elígelos de nuevo; lo que escribiste sigue aquí.
      </p>
      <RouterLink
        :to="asientos"
        class="inline-flex min-h-11 items-center rounded-lg bg-noche px-5 text-sm font-semibold text-arena transition hover:bg-ruta"
      >
        Elegir asientos
      </RouterLink>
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
      v-if="tramos.length > 0"
      class="mt-8 grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start"
      novalidate
      @submit.prevent="enviar"
    >
      <div class="grid gap-5">
        <template
          v-for="(tramo, t) in tramos"
          :key="t"
        >
          <h2
            v-if="tramos.length > 1"
            class="text-2xl font-medium tracking-tight"
          >
            {{ nombreDeTramo(t) }}
          </h2>
          <FormularioPasajero
            v-for="(asiento, i) in tramo.asientos"
            :key="`${t}-${i}`"
            v-model="borrador.tramos[t]![i]!"
            class="entrada-escalonada"
            :style="{ '--sibling-index': i + 1 }"
            :numero="i + 1"
            :asiento="asiento"
            :campo="`pasajeros.${i}`"
            :errores="errores[t] ?? {}"
            :hoy="hoy"
            :frecuentes="frecuentesPara(t, i)"
          />
        </template>
        <DatosCompra
          v-model:contacto="borrador.contacto"
          v-model:factura="borrador.factura"
          v-model:ruc="borrador.ruc"
          v-model:razon-confirmada="razonConfirmada"
          :errores="erroresDeCompra"
        />
      </div>

      <aside class="grid gap-4 lg:sticky lg:top-6">
        <!-- En el celular va fijo abajo: al final del formulario no se vería mientras se escribe. -->
        <ContadorApartado
          v-if="!liberados"
          :segundos="segundosRestantes"
          class="fixed inset-x-3 bottom-3 z-20 shadow-xl shadow-noche/15 lg:static lg:shadow-none"
        />
        <MensajeError :mensaje="aviso" />
        <MensajeError :mensaje="faltaConfirmar ? 'Confirma la razón social para pedir factura.' : ''" />
        <BaseBoton
          tipo="submit"
          :cargando="enviando"
        >
          Guardar datos
        </BaseBoton>
        <div
          v-if="guardado"
          class="grid gap-3 rounded-xl bg-[#4f7a2a]/10 px-4 py-4 text-sm text-noche"
          role="status"
        >
          <p>Tus datos quedaron guardados.</p>
          <RouterLink
            :to="pago"
            data-test="ir-al-pago"
            class="inline-flex min-h-12 items-center justify-center rounded-lg bg-noche px-5 font-semibold text-arena transition hover:bg-ruta active:scale-[0.98]"
          >
            Continuar al pago
          </RouterLink>
        </div>
      </aside>
    </form>
  </main>
</template>
