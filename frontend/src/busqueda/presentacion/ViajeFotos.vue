<script setup lang="ts">
import { computed, ref } from 'vue'

import { fuentesDeFoto, type FotoDelBus, type FuentesDeFoto } from '../dominio/ficha'

const { fotos } = defineProps<{ fotos: FotoDelBus[] }>()

// En el celular cada foto ocupa el 85 % del ancho y se desliza; desde md entran tres de 340 px.
// Con eso el navegador pide la versión de 400 o la de 800 según la pantalla, nunca la original.
const tamanios = '(min-width: 768px) 340px, 85vw'

const rotas = ref(new Set<string>())

const visibles = computed(() =>
  fotos.flatMap((foto) => {
    const fuentes = fuentesDeFoto(foto)
    return fuentes && !rotas.value.has(fuentes.src) ? [fuentes] : []
  }),
)

function quitar(foto: FuentesDeFoto) {
  rotas.value = new Set(rotas.value).add(foto.src)
}
</script>

<template>
  <ul
    v-if="visibles.length > 0"
    tabindex="0"
    aria-label="Fotos del bus"
    class="galeria -mx-4 flex snap-x snap-mandatory gap-3 overflow-x-auto overscroll-x-contain px-4 pb-2 md:mx-0 md:grid md:grid-cols-3 md:overflow-visible md:px-0 md:pb-0"
  >
    <li
      v-for="(foto, indice) in visibles"
      :key="foto.src"
      class="entrada-escalonada w-[85vw] shrink-0 snap-start md:w-auto"
      :style="{ '--sibling-index': indice + 1 }"
    >
      <img
        :src="foto.src"
        :srcset="foto.srcset"
        :sizes="tamanios"
        :alt="`Foto ${indice + 1} de ${visibles.length} del bus`"
        width="800"
        height="600"
        loading="lazy"
        decoding="async"
        class="aspect-[4/3] w-full rounded-2xl bg-niebla/30 object-cover"
        @error="quitar(foto)"
      >
    </li>
  </ul>
  <p
    v-else
    class="rounded-2xl border border-dashed border-noche/15 px-5 py-8 text-center text-sm text-noche/60"
  >
    Este bus todavía no tiene fotos.
  </p>
</template>

<style scoped>
.galeria {
  scrollbar-width: thin;
}
</style>
