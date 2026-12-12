<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { formatearSoles } from '../../busqueda/dominio/viaje'
import { useBorradorStore } from '../../reserva/presentacion/borradorStore'
import ContadorApartado from '../../reserva/presentacion/ContadorApartado.vue'
import PagoResumen from '../../reserva/presentacion/PagoResumen.vue'
import { usePago } from '../../reserva/presentacion/usePago'
import { nombreDeTramo, viajesDeLaRuta } from '../../reserva/presentacion/viajesDeLaRuta'
import BaseBoton from '../../ui/BaseBoton.vue'
import type { EnlaceMandado, MedioDeCaja } from '../dominio/caja'
import CobroBoletos from './CobroBoletos.vue'
import CobroFormulario from './CobroFormulario.vue'
import CopiarEnlace from './CopiarEnlace.vue'
import { useVenta } from './llaveVenta'

const ruta = useRoute()
const venta = useVenta()
const borrador = useBorradorStore()
const { tramos, cargando, enviando, liberados, faltanDatos, aviso, porPagar, venceEn, segundosRestantes, cobrar, cargar } = usePago(
  viajesDeLaRuta(ruta),
)

// Los boletos se buscan con el documento de quien compra, que se borra al atender al siguiente.
const contacto = { ...borrador.contacto }
const vuelto = ref(0)
const enlaces = ref<(EnlaceMandado & { nombre: string })[]>([])

const pasajeros = computed(() => ({ name: 'pasajeros', params: { salida: ruta.params.salida }, query: ruta.query }))
const resumen = computed(() => tramos.value.map(({ pago }, i) => ({ nombre: nombreDeTramo(i, tramos.value.length), pago })))
const vendidos = computed(() => resumen.value.flatMap(({ nombre, pago }) => (pago.codigo ? [{ nombre, codigo: pago.codigo }] : [])))
// Si un tramo ya se vendió y el otro falló, solo se cobra lo que falta.
const porCobrar = computed(() => porPagar.value.reduce((suma, { pago }) => suma + pago.totalCentimos, 0))
const sePuedeCobrar = computed(() => !liberados.value && porPagar.value.length > 0)
const termino = computed(() => !sePuedeCobrar.value && (vendidos.value.length > 0 || enlaces.value.length > 0))
const titulo = computed(() => {
  if (!termino.value) return 'Cobra la venta'
  return vendidos.value.length > 0 ? 'Venta registrada' : 'Enlace enviado'
})

async function cobrarEnTerminal(medio: MedioDeCaja, vueltoCentimos: number) {
  await cobrar(({ viaje, pago }) => venta.vender(viaje, medio, pago.totalCentimos))
  vuelto.value = vueltoCentimos
}

// Cada tramo es una compra aparte y lleva su propio enlace. Desde aquí ya no se cobra: lo paga el
// cliente.
function mandarEnlace() {
  return cobrar(async ({ viaje, pago }) => {
    const nombre = resumen.value[tramos.value.findIndex((tramo) => tramo.viaje === viaje)]?.nombre ?? ''
    enlaces.value.push({ ...(await venta.enlazar(viaje)), nombre })
    return { ...pago, estado: 'en_curso' }
  })
}

onUnmounted(() => {
  if (vendidos.value.length > 0 || enlaces.value.length > 0) borrador.vaciar()
})
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-6 pb-28 sm:pt-10 lg:pb-24">
    <RouterLink
      v-if="sePuedeCobrar"
      :to="pasajeros"
      class="inline-flex min-h-11 items-center text-sm font-medium text-noche/70 transition hover:text-noche"
    >
      Volver a los datos
    </RouterLink>
    <h1 class="mt-3 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      {{ titulo }}
    </h1>

    <p
      v-if="cargando"
      class="mt-12 text-center text-sm text-noche/65"
      role="status"
    >
      Revisando la compra…
    </p>

    <div
      v-if="liberados"
      class="mt-6 rounded-2xl border border-quemado/25 bg-amanecer/10 px-5 py-5 text-sm text-quemado"
      role="status"
    >
      Estos asientos ya no están apartados en este navegador. Si ya cobraste o mandaste el enlace, la venta está en tu caja.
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

    <p
      v-if="termino && vuelto > 0"
      data-test="entregar-vuelto"
      class="mt-6 flex flex-wrap items-baseline justify-between gap-4 rounded-2xl bg-ambar/30 px-6 py-5"
      role="status"
    >
      Entrega de vuelto <strong class="text-4xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(vuelto) }}</strong>
    </p>

    <section
      v-for="vendido in vendidos"
      :key="vendido.codigo"
      data-test="vendido"
      class="mt-6 grid gap-6 rounded-3xl border border-noche/10 bg-white p-6 sm:p-8 lg:grid-cols-[18rem_minmax(0,1fr)] lg:gap-10"
    >
      <div>
        <h2 class="text-sm text-noche/65">
          {{ vendido.nombre }}: código de reserva
        </h2>
        <p
          data-test="codigo"
          class="mt-1 text-4xl font-semibold tracking-[0.16em]"
        >
          {{ vendido.codigo }}
        </p>
        <p class="mt-3 text-sm text-noche/65">
          El boleto y el comprobante también llegan al correo del cliente.
        </p>
      </div>
      <CobroBoletos
        :codigo="vendido.codigo"
        :contacto="contacto"
      />
    </section>

    <section
      v-for="enlace in enlaces"
      :key="enlace.direccion"
      data-test="enlace-mandado"
      class="mt-6 grid gap-4 rounded-3xl border border-noche/10 bg-white p-6 sm:p-8"
      role="status"
    >
      <h2 class="text-lg font-medium">
        {{ enlace.nombre }}
      </h2>
      <p class="max-w-xl text-sm leading-relaxed text-noche/75">
        <template v-if="enlace.correoEnviado">
          El correo ya salió. El cliente tiene 15 minutos para pagar; si no lo hace, los asientos se liberan solos.
        </template>
        <template v-else>
          No se pudo mandar el correo. Copia el enlace y pásaselo al cliente: tiene 15 minutos para pagar.
        </template>
      </p>
      <CopiarEnlace :direccion="enlace.direccion" />
    </section>

    <div
      v-if="termino || liberados"
      class="mt-8 flex flex-wrap gap-3"
    >
      <RouterLink
        :to="{ name: 'inicio' }"
        class="inline-flex min-h-12 items-center rounded-md bg-amanecer px-6 text-sm font-semibold transition-colors hover:bg-ambar"
      >
        Nueva venta
      </RouterLink>
      <RouterLink
        :to="{ name: 'venta-terminal' }"
        data-test="ir-a-mi-caja"
        class="inline-flex min-h-12 items-center rounded-md border border-noche/20 px-6 text-sm font-semibold transition-colors hover:bg-noche/5"
      >
        Ver mi caja
      </RouterLink>
    </div>

    <div
      v-if="sePuedeCobrar"
      class="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start"
    >
      <div class="grid gap-4">
        <CobroFormulario
          :total="porCobrar"
          :enviando="enviando"
          @cobrar="cobrarEnTerminal"
          @enlazar="mandarEnlace"
        />
        <MensajeError :mensaje="aviso" />
        <div
          v-if="aviso"
          class="flex flex-wrap gap-5 text-sm font-medium underline underline-offset-4"
        >
          <RouterLink
            v-if="faltanDatos"
            :to="pasajeros"
          >
            Completar los datos
          </RouterLink>
          <RouterLink
            v-else
            :to="{ name: 'venta-terminal' }"
          >
            Ir a mi caja
          </RouterLink>
        </div>
      </div>
      <aside class="grid gap-4 lg:sticky lg:top-6">
        <ContadorApartado
          v-if="venceEn > 0"
          :segundos="segundosRestantes"
          class="fixed inset-x-3 bottom-3 z-20 shadow-xl shadow-noche/15 lg:static lg:shadow-none"
        />
        <PagoResumen
          :tramos="resumen.filter(({ pago }) => pago.estado === 'pendiente')"
          :total="porCobrar"
        />
      </aside>
    </div>
  </main>
</template>
