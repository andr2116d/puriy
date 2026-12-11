<script setup lang="ts">
const { buscando } = defineProps<{ buscando: boolean }>()
</script>

<template>
  <div
    v-if="buscando"
    class="overflow-hidden rounded-3xl bg-white"
    role="status"
  >
    <span class="sr-only">Buscando tu compra</span>
    <div class="h-24 bg-noche/90" />
    <div
      class="grid gap-5 p-8"
      aria-hidden="true"
    >
      <div class="brillo h-8 w-2/3 rounded-md" />
      <div class="grid grid-cols-3 gap-4">
        <div class="brillo h-10 rounded-md" />
        <div class="brillo h-10 rounded-md" />
        <div class="brillo h-10 rounded-md" />
      </div>
      <div class="brillo ml-auto h-9 w-32 rounded-md" />
    </div>
  </div>
  <section
    v-else
    class="relative grid min-h-80 place-items-center overflow-hidden rounded-3xl border-2 border-dashed border-noche/15 px-6 py-12 text-center"
  >
    <div
      class="pointer-events-none absolute -bottom-24 -left-16 size-72 rounded-full bg-amanecer/10"
      aria-hidden="true"
    />
    <div class="relative grid max-w-sm justify-items-center gap-4">
      <div
        class="grid h-16 w-24 -rotate-6 place-items-center rounded-xl border-2 border-dashed border-noche/25 bg-white text-xs font-semibold tracking-[0.3em] text-noche/40 motion-safe:animate-flotar"
        aria-hidden="true"
      >
        ······
      </div>
      <p class="text-lg font-medium tracking-tight">
        Tu boleto aparecerá aquí.
      </p>
      <p class="text-sm leading-relaxed text-noche/60">
        No necesitas una cuenta: basta el código de reserva de 6 letras o números y tu documento.
      </p>
    </div>
  </section>
</template>

<style scoped>
.brillo {
  background: linear-gradient(90deg, rgb(11 31 58 / 0.06) 0%, rgb(11 31 58 / 0.12) 50%, rgb(11 31 58 / 0.06) 100%);
  background-size: 200% 100%;
  animation: brillar 1.4s ease-in-out infinite;
}

@keyframes brillar {
  to {
    background-position: -200% 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .brillo {
    animation: none;
  }
}
</style>
