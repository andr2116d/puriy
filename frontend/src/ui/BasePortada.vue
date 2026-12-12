<script setup lang="ts">
const { antetitulo } = defineProps<{ antetitulo: string }>()
</script>

<template>
  <section class="overflow-hidden bg-noche text-arena">
    <div class="relative mx-auto w-[min(1280px,calc(100%-3rem))] pt-12 pb-16 sm:pt-16 sm:pb-20">
      <div
        class="pointer-events-none absolute -top-14 -right-20 size-40 animate-amanecer rounded-full bg-amanecer sm:top-4 sm:right-0 sm:size-80"
        aria-hidden="true"
      />
      <div
        class="pointer-events-none absolute -top-10 -right-40 size-[460px] rounded-full border border-white/5 sm:-right-16"
        aria-hidden="true"
      />
      <div class="relative max-w-xl">
        <p class="mb-6 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-arena/80">
          <span class="size-1.5 rounded-full bg-amanecer" />
          {{ antetitulo }}
        </p>
        <h1 class="text-5xl leading-[1.08] font-medium tracking-tighter sm:text-7xl">
          <slot />
        </h1>
        <p
          v-if="$slots.detalle"
          data-test="detalle"
          class="mt-6 max-w-sm text-sm leading-relaxed text-niebla"
        >
          <slot name="detalle" />
        </p>
      </div>
    </div>
  </section>
</template>
