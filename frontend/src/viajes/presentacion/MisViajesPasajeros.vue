<script setup lang="ts">
import { documentoTapado, nombreCompleto, type Persona } from '../../reserva/dominio/viajeros'

defineProps<{ pasajeros: Persona[] }>()
</script>

<template>
  <section
    data-test="pasajeros-frecuentes"
    aria-labelledby="pasajeros-frecuentes"
    class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-6"
  >
    <div>
      <h2
        id="pasajeros-frecuentes"
        class="text-xl font-medium tracking-tighter"
      >
        Mis pasajeros frecuentes
      </h2>
      <p class="mt-1 text-sm text-noche/70">
        Las personas con las que más viajas. En tu próxima compra sus datos se completan con un toque.
      </p>
    </div>
    <ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <li
        v-for="persona in pasajeros"
        :key="`${persona.tipoDocumento}-${persona.numeroDocumento}`"
        class="min-w-0 rounded-xl bg-arena px-4 py-3"
      >
        <p class="truncate text-sm font-semibold">
          {{ nombreCompleto(persona) }}
        </p>
        <p class="text-xs text-noche/65 tabular-nums">
          {{ documentoTapado(persona) }}
        </p>
      </li>
    </ul>
  </section>
</template>
