<script setup lang="ts">
import { asientosPreferenciales } from '../dominio/condiciones'
</script>

<template>
  <div class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <div class="flex items-center gap-4">
      <span class="grid size-11 shrink-0 place-items-center rounded-xl bg-amanecer text-noche">
        <svg
          viewBox="0 0 24 24"
          class="size-5"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        ><path d="M12 2a2 2 0 1 0 0 4a2 2 0 1 0 0-4zM9 9h6M12 9v6l4 6M12 15l-4 6M7 9.5 5 13" /></svg>
      </span>
      <p class="font-medium">
        Asientos preferenciales
      </p>
    </div>
    <ul class="flex flex-wrap gap-2">
      <li
        v-for="persona in asientosPreferenciales.para"
        :key="persona"
        class="inline-flex min-h-9 items-center rounded-full border border-noche/10 bg-arena px-3.5 text-sm"
      >
        {{ persona }}
      </li>
    </ul>
    <p class="text-sm text-noche/70">
      {{ asientosPreferenciales.donde }} {{ asientosPreferenciales.confirmacion }}
    </p>
  </div>
</template>
