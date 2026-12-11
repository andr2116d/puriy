<script setup lang="ts">
defineProps<{ codigo: string; titulo: string }>()
</script>

<template>
  <div
    class="confirmado rounded-3xl bg-noche px-6 py-10 text-center text-arena"
    role="status"
  >
    <p class="text-sm text-arena/70">
      {{ titulo }}: tu código de reserva
    </p>
    <p
      class="mt-2 text-[clamp(2.5rem,10vw,4.5rem)] font-semibold tracking-[0.18em] text-ambar"
      data-test="codigo"
    >
      {{ codigo }}
    </p>
    <p class="mt-3 text-sm text-arena/80">
      Guárdalo: el boleto y el comprobante llegan después a tu correo.
    </p>
    <RouterLink
      data-test="ver-en-mis-compras"
      :to="{ name: 'mis-compras' }"
      class="mt-6 inline-flex min-h-11 items-center gap-2 rounded-md border border-white/25 px-5 text-sm font-medium transition-colors hover:bg-white/10"
    >
      Verla cuando quieras en Mis compras <span aria-hidden="true">→</span>
    </RouterLink>
  </div>
</template>

<style scoped>
.confirmado {
  animation: aparecer 0.6s cubic-bezier(0.16, 1, 0.3, 1) both;
}

@keyframes aparecer {
  from {
    opacity: 0;
    transform: translateY(18px) scale(0.97);
  }
}

@media (prefers-reduced-motion: reduce) {
  .confirmado {
    animation: none;
  }
}
</style>
