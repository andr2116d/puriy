<script setup lang="ts">
import { computed } from 'vue'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { formatearSalida, type CompraHecha } from '../dominio/consulta'

const { compra } = defineProps<{ compra: CompraHecha }>()

const listaEnEspanol = new Intl.ListFormat('es', { type: 'conjunction' })
const salida = computed(() => formatearSalida(compra.saleEn))
const asientos = computed(
  () => `${compra.asientos.length === 1 ? 'Asiento' : 'Asientos'} ${listaEnEspanol.format(compra.asientos.map(String))}`,
)
</script>

<template>
  <article
    data-test="boleto"
    class="boleto relative overflow-hidden rounded-3xl bg-white shadow-[0_30px_80px_-45px_rgb(11_31_58/0.6)]"
    :aria-label="`Compra ${compra.codigo}`"
  >
    <header class="flex flex-wrap items-center justify-between gap-3 bg-noche px-6 py-5 text-arena sm:px-8">
      <div>
        <p class="text-[10px] font-medium tracking-[0.23em] text-arena/60">
          CÓDIGO DE RESERVA
        </p>
        <p class="mt-1 text-3xl font-semibold tracking-[0.2em] text-ambar tabular-nums">
          {{ compra.codigo }}
        </p>
      </div>
      <span
        class="inline-flex items-center gap-2 rounded-full px-3.5 py-1.5 text-xs font-semibold"
        :class="compra.anulada ? 'bg-white/10 text-arena/80' : 'bg-amanecer text-noche'"
      >
        <span
          class="size-1.5 rounded-full"
          :class="compra.anulada ? 'bg-arena/60' : 'bg-noche motion-safe:animate-pulse'"
          aria-hidden="true"
        />
        {{ compra.anulada ? 'Anulada' : 'Confirmada' }}
      </span>
    </header>

    <div class="grid gap-6 px-6 py-7 sm:px-8">
      <div class="entrada-escalonada grid grid-cols-[1fr_auto_1fr] items-center gap-4">
        <div>
          <p class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
            ORIGEN
          </p>
          <p
            class="mt-1 text-2xl font-medium tracking-tighter sm:text-3xl"
            :class="{ 'text-noche/50 line-through decoration-1': compra.anulada }"
          >
            {{ compra.origen }}
          </p>
        </div>
        <svg
          viewBox="0 0 120 24"
          class="h-6 w-20 text-amanecer sm:w-28"
          aria-hidden="true"
        >
          <path
            d="M2 12 H112"
            stroke="currentColor"
            stroke-width="2"
            stroke-dasharray="6 6"
            fill="none"
            :class="{ 'motion-safe:animate-carretera': !compra.anulada }"
          />
          <path
            d="M106 6 L114 12 L106 18"
            stroke="currentColor"
            stroke-width="2"
            fill="none"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
        <div class="text-right">
          <p class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
            DESTINO
          </p>
          <p
            class="mt-1 text-2xl font-medium tracking-tighter sm:text-3xl"
            :class="{ 'text-noche/50 line-through decoration-1': compra.anulada }"
          >
            {{ compra.destino }}
          </p>
        </div>
      </div>

      <dl class="grid gap-4 sm:grid-cols-3">
        <div class="entrada-escalonada">
          <dt class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
            SALIDA
          </dt>
          <dd class="mt-1 text-sm first-letter:uppercase">
            {{ salida.dia }}
          </dd>
        </div>
        <div class="entrada-escalonada">
          <dt class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
            HORA
          </dt>
          <dd class="mt-1 text-sm font-semibold tabular-nums">
            {{ salida.hora }}
          </dd>
        </div>
        <div class="entrada-escalonada">
          <dt class="text-[10px] font-medium tracking-[0.2em] text-noche/50">
            ASIENTOS
          </dt>
          <dd class="mt-1 text-sm">
            {{ asientos }}
          </dd>
        </div>
      </dl>
      <div class="entrada-escalonada border-t border-noche/10 pt-6">
        <slot />
      </div>
    </div>

    <footer class="perforado relative flex flex-wrap items-end justify-between gap-3 border-t-2 border-dashed border-noche/15 px-6 pt-6 pb-7 sm:px-8">
      <p class="max-w-xs text-xs leading-relaxed text-noche/60">
        {{
          compra.anulada
            ? 'Esta compra se anuló: los asientos ya están libres para otros pasajeros.'
            : 'Muestra este código al embarcar. El boleto y el comprobante llegan a tu correo.'
        }}
      </p>
      <p class="text-right">
        <span class="block text-[10px] font-medium tracking-[0.2em] text-noche/50">TOTAL</span>
        <strong class="text-3xl font-medium tracking-tighter tabular-nums">{{ formatearSoles(compra.totalCentimos) }}</strong>
      </p>
    </footer>
  </article>
</template>

<style scoped>
.boleto {
  animation: llegar 0.7s cubic-bezier(0.16, 1, 0.3, 1) both;
}

/* Las muescas del boleto se recortan con el color de fondo de la página. */
.perforado::before,
.perforado::after {
  content: '';
  position: absolute;
  top: -0.75rem;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 9999px;
  background: var(--color-arena);
}
.perforado::before {
  left: -0.75rem;
}
.perforado::after {
  right: -0.75rem;
}

@keyframes llegar {
  from {
    opacity: 0;
    transform: translateY(24px) rotate(-1.5deg) scale(0.98);
    filter: blur(4px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .boleto {
    animation: none;
  }
}
</style>
