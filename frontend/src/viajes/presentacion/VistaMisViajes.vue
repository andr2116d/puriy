<script setup lang="ts">
import { ref } from 'vue'

import EncabezadoSitio from '@/acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '@/acceso/presentacion/MensajeError.vue'
import { usePanel } from '@/acceso/presentacion/usePanel'
import BasePortada from '@/ui/BasePortada.vue'
import MisViajesPestanas, { type Pestana } from './MisViajesPestanas.vue'
import MisViajesVacio from './MisViajesVacio.vue'

const { cargando, error } = usePanel('mis-viajes')
const pestana = ref<Pestana>('proximos')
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
      v-if="cargando"
      class="text-sm text-noche/60"
    >
      Buscando tus boletos…
    </p>
    <MensajeError
      v-else-if="error"
      :mensaje="error"
    />
    <template v-else>
      <MisViajesPestanas v-model="pestana" />
      <MisViajesVacio :pestana="pestana" />
    </template>
  </main>
</template>
