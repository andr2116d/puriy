<script setup lang="ts">
import { computed, ref } from 'vue'

import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { formatearSoles } from '../../busqueda/dominio/viaje'
import BaseBoton from '../../ui/BaseBoton.vue'
import type { EnlaceDePago } from '../aplicacion/enlace'
import { tarjetasDePrueba } from '../dominio/pago'
import ContadorApartado from './ContadorApartado.vue'
import EnlaceVencido from './EnlaceVencido.vue'
import EnlaceViaje from './EnlaceViaje.vue'
import { useEnlaces } from './llaveEnlaces'
import PagoConfirmado from './PagoConfirmado.vue'
import PagoEnRevision from './PagoEnRevision.vue'
import PagoResumen from './PagoResumen.vue'
import PagoTarjetas from './PagoTarjetas.vue'
import { usePagoDe } from './usePago'

const { enlace } = defineProps<{ enlace: EnlaceDePago }>()

// El enlace dura 15 minutos, más que el apartado de quien compra en la web.
const duracionDelEnlace = 900

const { tramos, cargando, enviando, liberados, aviso, total, porPagar, enRevision, venceEn, segundosRestantes, pagar, cargar } = usePagoDe(
  [enlace],
  useEnlaces(),
)

const token = ref<string>(tarjetasDePrueba[0].token)
const compra = computed(() => tramos.value[0])
const codigo = computed(() => compra.value?.pago.codigo ?? '')
const devuelto = computed(() => compra.value?.pago.estado === 'devuelto')
const sePuedePagar = computed(() => !liberados.value && porPagar.value.length > 0)
const titulo = computed(() => {
  if (codigo.value) return '¡Tu viaje está confirmado!'
  return enRevision.value ? 'Estamos confirmando tu pago' : 'Revisa y paga tu viaje'
})

// El viaje se busca con lo que dice la compra, porque quien abre el enlace no lo eligió aquí.
const viaje = computed(() => compra.value?.compra?.viaje)
</script>

<template>
  <p
    v-if="cargando"
    class="mt-12 text-center text-sm text-noche/65"
    role="status"
  >
    Buscando tu compra…
  </p>
  <EnlaceVencido v-else-if="liberados" />
  <EnlaceVencido
    v-else-if="devuelto"
    titulo="Devolvimos tu pago"
    detalle="El pago llegó cuando los asientos ya se habían liberado. El dinero vuelve a tu tarjeta; elige otros asientos aquí."
  />
  <div
    v-else-if="!compra"
    class="mt-8 grid justify-items-start gap-4"
  >
    <MensajeError :mensaje="aviso" />
    <BaseBoton
      variante="contorno"
      @click="cargar"
    >
      Volver a intentar
    </BaseBoton>
  </div>
  <template v-else>
    <h1 class="mt-4 text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      {{ titulo }}
    </h1>
    <EnlaceViaje
      v-if="viaje"
      :viaje="viaje"
      class="mt-6"
    />
    <PagoConfirmado
      v-if="codigo"
      class="mt-6"
      titulo="Tu viaje"
      :codigo="codigo"
    />
    <PagoEnRevision
      v-else-if="enRevision"
      class="mt-6"
    />
    <form
      v-if="sePuedePagar"
      class="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start"
      @submit.prevent="pagar(token)"
    >
      <PagoTarjetas v-model="token" />
      <aside class="grid gap-4 lg:sticky lg:top-6">
        <ContadorApartado
          v-if="venceEn > 0"
          :segundos="segundosRestantes"
          :duracion="duracionDelEnlace"
          class="fixed inset-x-3 bottom-3 z-20 shadow-xl shadow-noche/15 lg:static lg:shadow-none"
        />
        <PagoResumen
          :tramos="[{ nombre: 'Tu viaje', pago: compra.pago }]"
          :total="total"
        />
        <MensajeError :mensaje="aviso" />
        <BaseBoton
          tipo="submit"
          :cargando="enviando"
        >
          Pagar {{ formatearSoles(total) }}
        </BaseBoton>
      </aside>
    </form>
  </template>
</template>
