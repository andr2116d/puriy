<script setup lang="ts">
import { equipaje } from '../dominio/condiciones'
</script>

<template>
  <div class="grid gap-5 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <div class="flex items-center gap-4">
      <span class="grid size-11 shrink-0 place-items-center rounded-xl bg-ruta text-white">
        <svg
          viewBox="0 0 24 24"
          class="size-5"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        ><path d="M6 7h12a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2zM9 7V4h6v3M9 20v1M15 20v1" /></svg>
      </span>
      <div>
        <p class="font-medium">
          Equipaje incluido
        </p>
        <p
          data-test="incluido"
          class="text-sm text-noche/70"
        >
          {{ equipaje.bodegaKg }} kg en bodega y {{ equipaje.manoKg }} kg de mano
        </p>
      </div>
    </div>

    <div>
      <p class="mb-2 text-sm font-medium">
        No puedes llevar
      </p>
      <ul class="grid gap-2 sm:grid-cols-2">
        <li
          v-for="prohibido in equipaje.prohibidos"
          :key="prohibido.nombre"
          data-test="prohibido"
          class="flex gap-3 rounded-xl bg-arena px-4 py-3 text-sm"
        >
          <svg
            viewBox="0 0 24 24"
            class="mt-0.5 size-4 shrink-0 text-quemado"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"
          ><path d="M12 2a10 10 0 1 0 0 20a10 10 0 1 0 0-20zM4.93 4.93l14.14 14.14" /></svg>
          <span>
            <strong class="block font-medium">{{ prohibido.nombre }}</strong>
            <span class="text-noche/65">{{ prohibido.detalle }}</span>
          </span>
        </li>
      </ul>
    </div>

    <p
      data-test="exceso"
      class="border-t border-noche/10 pt-4 text-sm text-noche/75"
    >
      {{ equipaje.exceso }}
    </p>
  </div>
</template>
