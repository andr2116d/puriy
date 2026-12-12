<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import type { EnlaceDePago } from '../aplicacion/enlace'
import EnlacePago from './EnlacePago.vue'
import EnlaceVencido from './EnlaceVencido.vue'

const ruta = useRoute()
const enlace = computed<EnlaceDePago | null>(() => {
  const secreto = ruta.hash.slice(1)
  return secreto ? { compra: String(ruta.params.compra), secreto } : null
})
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1080px,calc(100%-2rem))] pt-8 pb-28 sm:pt-12 lg:pb-24">
    <p class="flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
      <span class="size-1.5 rounded-full bg-amanecer" />
      TU COMPRA POR TELÉFONO
    </p>
    <!-- Abrir otro enlace en la misma pestaña solo cambia la dirección: la llave empieza de nuevo. -->
    <EnlacePago
      v-if="enlace"
      :key="ruta.fullPath"
      :enlace="enlace"
    />
    <EnlaceVencido
      v-else
      titulo="Este enlace está incompleto"
      detalle="Abre el enlace completo desde el correo que te mandamos."
    />
  </main>
</template>
