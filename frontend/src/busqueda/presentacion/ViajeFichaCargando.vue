<template>
  <!-- Tiene la forma de la ficha: el recorrido, la terminal, el bus y las fotos llegan sin mover la página. -->
  <div
    data-test="ficha-cargando"
    class="relleno grid gap-8"
    aria-busy="true"
    aria-hidden="true"
    inert
  >
    <div class="grid gap-4 md:grid-cols-2 md:items-start">
      <div class="grid gap-5 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
        <span class="barra w-24" />
        <span
          v-for="parada in 4"
          :key="parada"
          class="grid grid-cols-[3.5rem_1.5rem_1fr] items-center gap-x-3"
        >
          <span class="barra w-10 justify-self-end" />
          <span class="barra size-3 justify-self-center rounded-full" />
          <span class="barra w-2/3" />
        </span>
      </div>
      <div class="grid gap-4">
        <span class="barra block h-44 w-full rounded-2xl" />
        <span class="barra block h-32 w-full rounded-2xl" />
      </div>
    </div>
    <div class="flex gap-3 overflow-hidden md:grid md:grid-cols-3">
      <span
        v-for="foto in 3"
        :key="foto"
        class="barra block aspect-[4/3] w-[85vw] shrink-0 rounded-2xl md:w-auto"
      />
    </div>
  </div>
</template>

<style scoped>
.relleno {
  --tono: color-mix(in oklab, var(--color-noche) 8%, var(--color-arena));
  --brillo: color-mix(in oklab, white 70%, var(--color-arena));
}

.barra {
  display: block;
  min-block-size: 0.75rem;
  border-radius: 9999px;
  background-color: var(--tono);
}

@media (prefers-reduced-motion: no-preference) {
  .barra {
    background-image: linear-gradient(110deg, transparent 30%, var(--brillo) 50%, transparent 70%);
    background-size: 200% 100%;
    background-attachment: fixed;
    animation: brillo 1.8s linear infinite;
  }
}

@media (forced-colors: active) {
  .barra {
    forced-color-adjust: none;
    background-color: GrayText;
    background-image: none;
  }
}

@keyframes brillo {
  from {
    background-position: 100% 0;
  }

  to {
    background-position: -100% 0;
  }
}
</style>
