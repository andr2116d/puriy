<script setup lang="ts">
import { ref } from 'vue'

const inclinacion = ref({ x: 0, y: 0 })
const anchosCodigoBarras = [2, 1, 3, 1, 2, 4, 1]
const barras = Array.from({ length: 28 }, (_, i) => ({ id: i, ancho: anchosCodigoBarras[i % 7] }))

function inclinar(evento: PointerEvent) {
  if (evento.pointerType !== 'mouse' || matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const caja = (evento.currentTarget as HTMLElement).getBoundingClientRect()
  inclinacion.value = {
    x: ((evento.clientY - caja.top) / caja.height - 0.5) * -8,
    y: ((evento.clientX - caja.left) / caja.width - 0.5) * 8,
  }
}

function enderezar() {
  inclinacion.value = { x: 0, y: 0 }
}
</script>

<template>
  <div
    class="relative h-36 perspective-[1100px] sm:h-[460px]"
    aria-hidden="true"
  >
    <div class="absolute top-4 right-0 left-24 hidden justify-between text-[8px] tracking-[0.13em] text-niebla sm:flex">
      08°06′ S &nbsp; 79°02′ O <span class="tracking-[0.2em]">EL NORTE TE ESPERA</span>
    </div>
    <div class="absolute -top-4 -right-14 size-[400px] rounded-full border border-white/5 sm:-right-10" />
    <div class="absolute top-0 right-2 size-32 animate-amanecer rounded-full bg-amanecer sm:top-16 sm:right-2 sm:size-72" />
    <svg
      class="absolute inset-0 size-full"
      viewBox="0 0 620 640"
      fill="none"
      preserveAspectRatio="none"
    >
      <path
        d="M462 0V147C462 202 394 216 394 270V397C394 466 95 476 95 550V640"
        stroke="#6b7b8f"
        opacity=".5"
      />
      <path
        d="M486 0V147C486 223 418 232 418 270V397C418 493 119 500 119 550V640"
        stroke="#6b7b8f"
        opacity=".5"
      />
      <path
        class="animate-carretera"
        d="M474 0V147C474 211 406 224 406 270V397C406 480 107 488 107 550V640"
        stroke="#b6c2d3"
        stroke-width="2"
        stroke-dasharray="8 12"
      />
    </svg>
    <p class="absolute top-12 left-0 z-10 flex -rotate-5 items-center gap-2 rounded-md border border-white/10 bg-ruta px-3 py-2.5 text-[10px] text-arena sm:top-12 sm:left-4">
      <span class="size-1.5 rounded-full bg-ambar" />
      Cierras los ojos. Cambias de ciudad.
    </p>
    <div
      class="absolute top-24 left-4 z-10 hidden w-[340px] transition-transform duration-300 ease-out sm:block"
      :style="{ transform: `rotateX(${inclinacion.x}deg) rotateY(${inclinacion.y}deg)` }"
      @pointermove="inclinar"
      @pointerleave="enderezar"
    >
      <article class="animate-boleto rounded-xl bg-arena text-noche shadow-[0_20px_40px_#020f2140] [transform:rotate(-7deg)]">
        <div class="flex items-center justify-between px-6 pt-5 pb-4">
          <img
            src="/marca/puriy-logo.svg"
            alt=""
            width="88"
            height="27"
          >
          <span class="text-[7px] tracking-[0.13em] text-slate-500">BOARDING PASS ↗</span>
        </div>
        <div class="flex justify-between px-6 pb-4">
          <div class="flex flex-col">
            <span class="mb-1 text-[7px] tracking-[0.18em] text-slate-500">ORIGEN</span>
            <strong class="text-2xl font-semibold tracking-tighter">Trujillo</strong>
            <small class="text-[10px] tracking-[0.19em] text-slate-500">TRU</small>
          </div>
          <span class="self-center text-2xl text-slate-400">→</span>
          <div class="flex flex-col text-right">
            <span class="mb-1 text-[7px] tracking-[0.18em] text-slate-500">DESTINO</span>
            <strong class="text-2xl font-semibold tracking-tighter">Lima</strong>
            <small class="text-[10px] tracking-[0.19em] text-slate-500">LIM</small>
          </div>
        </div>
        <div class="grid grid-cols-3 gap-2 border-t border-noche/10 px-6 py-4 text-[7px] tracking-[0.15em] text-slate-500">
          <div>SERVICIO<strong class="mt-1 block text-sm tracking-tight text-noche">Cama ✳</strong></div>
          <div>ASIENTO<strong class="mt-1 block text-sm tracking-tight text-noche">12</strong></div>
          <div>EMBARQUE<strong class="mt-1 block text-sm tracking-tight text-noche">22:00</strong></div>
        </div>
        <div class="mx-4 border-t-2 border-dashed border-noche/15" />
        <div class="flex items-end justify-between px-6 pt-4 pb-5">
          <div class="text-[8px] tracking-[0.15em] text-slate-500">
            MENOS PENDIENTES.
            <strong class="block text-base tracking-tight text-noche">Más camino.</strong>
            <small class="text-[8px] tracking-normal">Boleto de ejemplo · Sin validez</small>
          </div>
          <div class="flex h-8 items-stretch gap-px">
            <i
              v-for="barra in barras"
              :key="barra.id"
              class="bg-noche"
              :style="{ width: `${barra.ancho}px` }"
            />
          </div>
        </div>
      </article>
    </div>
    <p class="absolute right-0 bottom-0 z-10 hidden animate-flotar items-center sm:flex gap-3 rounded-md bg-white/5 px-4 py-3 text-xs text-niebla backdrop-blur sm:right-6 sm:bottom-6">
      <span class="text-xl text-ambar">☀</span>
      <span>Y al despertar…<strong class="block text-sm font-medium text-arena">ya estás más cerca.</strong></span>
    </p>
  </div>
</template>
