<script setup lang="ts">
import { tarjetasDePrueba } from '../dominio/pago'

const token = defineModel<string>({ required: true })
</script>

<template>
  <fieldset class="grid gap-3 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <legend class="sr-only">
      Tarjeta de prueba
    </legend>
    <div>
      <p class="text-lg font-medium tracking-tight">
        Paga con una tarjeta de prueba
      </p>
      <p class="text-sm text-noche/65">
        No se cobra de verdad y no se escribe ningún número de tarjeta.
      </p>
    </div>
    <div class="grid gap-3 sm:grid-cols-2">
      <label
        v-for="tarjeta in tarjetasDePrueba"
        :key="tarjeta.token"
        class="tarjeta flex cursor-pointer items-start gap-3 rounded-xl border p-4 transition duration-300 has-focus-visible:outline-3 has-focus-visible:outline-offset-2 has-focus-visible:outline-amanecer"
        :class="token === tarjeta.token ? 'border-noche bg-noche text-arena shadow-lg shadow-noche/20' : 'border-noche/15 hover:-translate-y-0.5 hover:border-noche/40'"
      >
        <input
          v-model="token"
          type="radio"
          name="tarjeta"
          class="sr-only"
          :value="tarjeta.token"
        >
        <svg
          viewBox="0 0 24 24"
          class="size-6 shrink-0"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          aria-hidden="true"
        ><rect
          x="2.5"
          y="5"
          width="19"
          height="14"
          rx="2.5"
        /><path d="M2.5 9.5h19M6 15h4" /></svg>
        <span>
          <span class="block text-sm font-semibold">{{ tarjeta.nombre }}</span>
          <span class="block text-xs opacity-70">{{ tarjeta.detalle }}</span>
        </span>
      </label>
    </div>
  </fieldset>
</template>

<style scoped>
@media (prefers-reduced-motion: reduce) {
  .tarjeta {
    transition: none;
  }
}
</style>
