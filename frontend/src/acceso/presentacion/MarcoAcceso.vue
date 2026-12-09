<script setup lang="ts">
import EscenaBoleto from './EscenaBoleto.vue'

const { eyebrow, titulo, descripcion } = defineProps<{
  eyebrow: string
  titulo: string
  descripcion: string
}>()
</script>

<template>
  <div class="grid min-h-dvh lg:grid-cols-[1.05fr_1fr]">
    <section class="relative overflow-hidden bg-noche px-6 pt-6 pb-8 text-arena sm:px-10 lg:px-14 lg:py-10">
      <RouterLink
        to="/"
        class="inline-flex"
      >
        <img
          src="/marca/puriy-logo-fondo-oscuro.svg"
          alt="Puriy, ir al inicio"
          width="128"
          height="39"
          class="w-28 sm:w-32"
        >
      </RouterLink>
      <EscenaBoleto class="mt-6 lg:mt-14" />
    </section>
    <main class="flex items-center justify-center px-6 py-12 sm:px-10">
      <div class="w-full max-w-md">
        <p class="mb-5 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
          <span class="size-1.5 rounded-full bg-amanecer" />
          {{ eyebrow }}
        </p>
        <h1 class="text-4xl font-medium tracking-tighter sm:text-5xl">
          {{ titulo }}
        </h1>
        <p class="mt-4 mb-8 text-sm leading-relaxed text-noche/70">
          {{ descripcion }}
        </p>
        <slot />
      </div>
    </main>
  </div>
</template>
