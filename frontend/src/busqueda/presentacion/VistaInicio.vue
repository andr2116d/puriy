<script setup lang="ts">
import { useRouter } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import EscenaBoleto from '../../acceso/presentacion/EscenaBoleto.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import type { PedidoBusqueda } from '../dominio/busqueda'
import BuscadorViajes from './BuscadorViajes.vue'
import { useBusqueda } from './llaveBusqueda'
import { consultaDePedido } from './rutaBusqueda'
import { useCiudades } from './useCiudades'

const busqueda = useBusqueda()
const ruteador = useRouter()
const { ciudades, errorCiudades, sinCiudades } = useCiudades()
const hoy = busqueda.hoy()

function buscar(pedido: PedidoBusqueda) {
  return ruteador.push({ name: 'viajes', query: consultaDePedido(pedido) })
}
</script>

<template>
  <EncabezadoSitio />
  <main>
    <section class="relative overflow-hidden bg-noche pb-16 text-arena sm:pb-24">
      <div class="relative mx-auto grid w-[min(1280px,calc(100%-3rem))] gap-10 pt-14 sm:pt-20 lg:grid-cols-[1.05fr_1fr] lg:items-center">
        <div>
          <p class="mb-6 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-arena/70">
            <span
              class="size-1.5 rounded-full bg-amanecer"
              aria-hidden="true"
            />
            PASAJES DE BUS EN EL PERÚ
          </p>
          <h1 class="text-[clamp(2.5rem,6vw,4.75rem)] leading-[0.95] font-medium tracking-tighter text-balance">
            Tu próximo viaje empieza aquí.
          </h1>
          <p class="mt-6 max-w-md text-base leading-relaxed text-arena/75">
            Elige de dónde sales, a dónde vas y cuándo. Te mostramos cada salida con su precio y los asientos que quedan.
          </p>
        </div>
        <EscenaBoleto class="hidden lg:block" />
      </div>
      <div class="relative mx-auto mt-10 w-[min(1280px,calc(100%-2rem))] sm:mt-4">
        <MensajeError
          :mensaje="errorCiudades"
          class="mb-3"
        />
        <p
          v-if="sinCiudades"
          data-test="sin-ciudades"
          role="status"
          class="mb-3 rounded-md border border-arena/20 bg-arena/10 px-4 py-3 text-sm text-arena"
        >
          Todavía no hay viajes a la venta. Vuelve a buscar en unos minutos.
        </p>
        <BuscadorViajes
          :ciudades="ciudades"
          :hoy="hoy"
          :inicial="{ origen: '', destino: '', fecha: hoy }"
          @buscar="buscar"
        />
      </div>
    </section>
  </main>
</template>
