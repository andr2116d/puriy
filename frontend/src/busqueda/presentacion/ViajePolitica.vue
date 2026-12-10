<script setup lang="ts">
import { anulacion, postergacion } from '../dominio/condiciones'

const partes = [postergacion, anulacion]
</script>

<template>
  <div class="divide-y divide-noche/10 rounded-2xl border border-noche/10 bg-white">
    <details
      v-for="(parte, indice) in partes"
      :key="parte.titulo"
      :open="indice === 0"
      class="parte group"
    >
      <summary class="flex min-h-14 cursor-pointer list-none items-center justify-between gap-4 px-5 font-medium sm:px-6 [&::-webkit-details-marker]:hidden">
        {{ parte.titulo }}
        <svg
          viewBox="0 0 24 24"
          class="size-5 shrink-0 text-noche/60 transition group-open:rotate-180 motion-reduce:transition-none"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          aria-hidden="true"
        ><path d="m6 9 6 6 6-6" /></svg>
      </summary>
      <ul class="grid gap-2.5 px-5 pb-5 text-sm text-noche/75 sm:px-6">
        <li
          v-for="punto in parte.puntos"
          :key="punto"
          class="flex gap-3"
        >
          <span
            class="mt-2 size-1.5 shrink-0 rounded-full bg-amanecer"
            aria-hidden="true"
          />
          {{ punto }}
        </li>
      </ul>
    </details>
  </div>
</template>

<style scoped>
/* Donde el navegador sabe animar la altura automática, la parte se abre con suavidad. */
@supports (interpolate-size: allow-keywords) {
  .parte {
    interpolate-size: allow-keywords;
  }

  .parte::details-content {
    block-size: 0;
    overflow: clip;
    transition:
      block-size 0.3s cubic-bezier(0.16, 1, 0.3, 1),
      content-visibility 0.3s allow-discrete;
  }

  .parte[open]::details-content {
    block-size: auto;
  }

  @media (prefers-reduced-motion: reduce) {
    .parte::details-content {
      transition: none;
    }
  }
}
</style>
