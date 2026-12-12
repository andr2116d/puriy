<script setup lang="ts">
import { nextTick, useTemplateRef } from 'vue'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import BaseBoton from '../../ui/BaseBoton.vue'
import BaseCampo from '../../ui/BaseCampo.vue'
import AnulacionMotivo from './AnulacionMotivo.vue'
import AnulacionRegistro from './AnulacionRegistro.vue'
import AnulacionVenta from './AnulacionVenta.vue'
import { useAnulacion } from './useAnulacion'

const { codigo, motivo, venta, buscando, anulando, errorCodigo, errorMotivo, aviso, buscar, anular, empezarOtra } = useAnulacion()
const campoCodigo = useTemplateRef<InstanceType<typeof BaseCampo>>('campoCodigo')

async function buscarOtra() {
  empezarOtra()
  await nextTick()
  campoCodigo.value?.enfocar()
}
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1280px,calc(100%-3rem))] py-12 sm:py-16">
    <p class="mb-5 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
      <span class="size-1.5 rounded-full bg-amanecer" />
      SUPERVISIÓN
    </p>
    <div class="grid items-start gap-8 lg:grid-cols-[22rem_minmax(0,1fr)] lg:gap-14">
      <div class="lg:sticky lg:top-8">
        <h1 class="text-4xl font-medium tracking-tighter sm:text-6xl lg:text-5xl">
          Anular una venta
        </h1>
        <form
          data-test="buscar"
          class="mt-8 grid gap-4"
          novalidate
          @submit.prevent="buscar"
        >
          <BaseCampo
            ref="campoCodigo"
            v-model="codigo"
            etiqueta="Código de reserva"
            ayuda="Está en el boleto y en el correo de la compra."
            name="codigo"
            data-test="codigo"
            :error="errorCodigo"
            maxlength="6"
            placeholder="K7Q2MP"
            autocomplete="off"
            autocapitalize="characters"
            spellcheck="false"
            class="font-semibold tracking-[0.3em] uppercase placeholder:tracking-[0.3em]"
          />
          <BaseBoton
            tipo="submit"
            :variante="venta ? 'contorno' : 'primaria'"
            :cargando="buscando"
          >
            {{ buscando ? 'Buscando la venta…' : 'Buscar venta' }}
          </BaseBoton>
        </form>
      </div>
      <div class="grid gap-5">
        <MensajeError
          v-if="!venta || venta.anulacion || venta.embarcada"
          :mensaje="aviso"
        />
        <p
          v-if="!venta && !aviso"
          class="rounded-3xl border border-dashed border-noche/15 px-6 py-14 text-center text-sm leading-relaxed text-noche/60"
        >
          Busca una venta por su código para ver el viaje y cómo se devuelve el dinero.
        </p>
        <template v-if="venta">
          <AnulacionVenta :venta="venta" />
          <template v-if="venta.anulacion">
            <AnulacionRegistro
              :venta="venta"
              :anulacion="venta.anulacion"
            />
            <BaseBoton
              variante="contorno"
              data-test="buscar-otra"
              class="sm:justify-self-start"
              @click="buscarOtra"
            >
              Buscar otra venta
            </BaseBoton>
          </template>
          <p
            v-else-if="venta.embarcada"
            data-test="embarcada"
            class="rounded-3xl border border-noche/10 bg-white p-6 text-sm leading-relaxed sm:p-8"
          >
            El pasajero ya embarcó, así que esta venta no se puede anular.
          </p>
          <AnulacionMotivo
            v-else
            v-model="motivo"
            :venta="venta"
            :error="errorMotivo"
            :aviso="aviso"
            :anulando="anulando"
            @anular="anular"
          />
        </template>
      </div>
    </div>
  </main>
</template>
