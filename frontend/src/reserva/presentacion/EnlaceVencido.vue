<script setup lang="ts">
const { titulo = 'Este enlace ya venció', detalle = 'Los asientos se liberaron y no se cobró nada. Pide otro enlace por teléfono o elige tus asientos aquí.' } =
  defineProps<{ titulo?: string; detalle?: string }>()
</script>

<template>
  <div
    class="mt-4"
    role="status"
  >
    <h1 class="text-[clamp(1.875rem,4vw,3rem)] font-medium tracking-tighter">
      {{ titulo }}
    </h1>
    <p class="mt-3 max-w-md text-sm leading-relaxed text-noche/70">
      {{ detalle }}
    </p>
    <RouterLink
      :to="{ name: 'inicio' }"
      class="mt-6 inline-flex min-h-12 items-center rounded-md bg-noche px-6 text-sm font-semibold text-arena transition hover:bg-ruta"
    >
      Buscar un viaje
    </RouterLink>
  </div>
</template>
