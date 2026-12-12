<script setup lang="ts">
import { ref } from 'vue'

const { direccion } = defineProps<{ direccion: string }>()

const aviso = ref('')

async function copiar() {
  try {
    await navigator.clipboard.writeText(direccion)
    aviso.value = 'Enlace copiado'
  } catch {
    // El navegador puede negar el portapapeles: el enlace se muestra para copiarlo a mano.
    aviso.value = direccion
  }
}
</script>

<template>
  <div class="grid justify-items-start gap-2">
    <button
      type="button"
      data-test="copiar-enlace"
      class="inline-flex min-h-11 items-center rounded-full border border-noche/15 px-4 text-sm font-medium transition hover:border-noche/40"
      @click="copiar"
    >
      Copiar enlace
    </button>
    <p
      role="status"
      class="text-xs break-all text-noche/65 empty:hidden"
    >
      {{ aviso }}
    </p>
  </div>
</template>
