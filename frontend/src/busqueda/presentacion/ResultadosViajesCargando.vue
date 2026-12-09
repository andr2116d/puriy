<template>
  <ol
    class="esqueleto grid gap-4"
    aria-hidden="true"
    inert
  >
    <li
      v-for="numero in 3"
      :key="numero"
      class="rounded-2xl border border-noche/10 bg-white p-6"
    >
      <div class="flex items-center justify-between gap-6">
        <span class="barra h-9 w-20" />
        <span class="barra hidden h-px flex-1 sm:block" />
        <span class="barra h-9 w-20" />
        <span class="barra hidden h-10 w-28 md:block" />
      </div>
      <div class="mt-6 flex gap-3">
        <span class="barra h-4 w-44" />
        <span class="barra h-4 w-24" />
      </div>
    </li>
  </ol>
</template>

<style scoped>
.esqueleto {
  --tono: color-mix(in oklab, var(--color-noche) 8%, white);
  --brillo: color-mix(in oklab, var(--color-noche) 3%, white);
}

.barra {
  display: block;
  border-radius: 999px;
  background: linear-gradient(90deg, var(--tono) 25%, var(--brillo) 50%, var(--tono) 75%) 0 0 / 300% 100%;
  animation: brillar 1.4s ease-in-out infinite;
}

@keyframes brillar {
  to {
    background-position: -150% 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .barra {
    animation: none;
  }
}

@media (forced-colors: active) {
  .barra {
    forced-color-adjust: none;
    background: GrayText;
  }
}
</style>
