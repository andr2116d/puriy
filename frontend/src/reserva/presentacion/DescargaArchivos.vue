<script setup lang="ts">
import type { ArchivoDescargable } from '../dominio/documentos'

const { archivos, descargando, aviso, dejoDeRevisar } = defineProps<{
  archivos: ArchivoDescargable[]
  descargando: string | null
  aviso: string
  dejoDeRevisar: boolean
}>()

const emit = defineEmits<{ descargar: [archivo: ArchivoDescargable] }>()

function enPreparacion(archivo: ArchivoDescargable): string {
  return archivo.descarga.archivo === 'boleto' ? 'Tu boleto se está preparando' : 'Tu comprobante se está preparando'
}
</script>

<template>
  <section
    class="grid gap-3"
    aria-labelledby="titulo-documentos"
  >
    <h3
      id="titulo-documentos"
      class="text-[10px] font-medium tracking-[0.2em] text-noche/50"
    >
      TUS DOCUMENTOS
    </h3>
    <ul class="grid gap-2">
      <li
        v-for="archivo in archivos"
        :key="archivo.clave"
        :data-test="`archivo-${archivo.clave}`"
        class="archivo relative flex flex-wrap items-center gap-x-4 gap-y-3 overflow-hidden rounded-2xl border px-4 py-3 transition-colors duration-500"
        :class="archivo.listo ? 'border-noche/10 bg-arena/40' : 'preparando border-dashed border-noche/15 bg-white'"
      >
        <span
          class="grid size-10 shrink-0 place-items-center rounded-xl transition-colors duration-500"
          :class="archivo.listo ? 'bg-noche text-ambar' : 'bg-noche/5 text-noche/40'"
          aria-hidden="true"
        >
          <svg
            viewBox="0 0 24 24"
            class="size-5"
            fill="none"
            stroke="currentColor"
            stroke-width="1.6"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" />
            <path d="M14 3v5h5M9 13h6M9 17h4" />
          </svg>
        </span>
        <div
          data-test="archivo"
          class="min-w-0 flex-1"
        >
          <p class="text-sm font-medium">
            {{ archivo.nombre }}
          </p>
          <Transition
            name="estado"
            mode="out-in"
          >
            <p
              v-if="archivo.listo"
              key="listo"
              class="text-xs text-noche/60"
            >
              PDF · el enlace vale 15 minutos
            </p>
            <p
              v-else
              key="preparando"
              class="flex items-center gap-1.5 text-xs text-noche/60"
            >
              {{ enPreparacion(archivo) }}
              <span
                class="puntos inline-flex gap-0.5"
                aria-hidden="true"
              ><i /><i /><i /></span>
            </p>
          </Transition>
        </div>
        <button
          type="button"
          :data-test="`descargar-${archivo.clave}`"
          class="group inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-full px-4 text-sm font-semibold transition-[background-color,color,transform,box-shadow] duration-300 sm:w-auto focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-amanecer enabled:hover:-translate-y-0.5 enabled:active:translate-y-0 disabled:cursor-not-allowed"
          :class="archivo.listo ? 'bg-amanecer text-noche enabled:hover:shadow-[0_12px_30px_-12px_rgb(255_122_26/0.8)]' : 'bg-noche/5 text-noche/40'"
          :disabled="!archivo.listo || descargando !== null"
          :aria-busy="descargando === archivo.clave"
          :aria-label="archivo.listo ? `Descargar ${archivo.nombre}` : enPreparacion(archivo)"
          @click="emit('descargar', archivo)"
        >
          <svg
            v-if="descargando === archivo.clave"
            viewBox="0 0 24 24"
            class="size-4 motion-safe:animate-spin"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            aria-hidden="true"
          >
            <path
              d="M21 12a9 9 0 1 1-6.2-8.6"
              stroke-linecap="round"
            />
          </svg>
          <svg
            v-else
            viewBox="0 0 24 24"
            class="size-4 transition-transform duration-300 group-enabled:group-hover:translate-y-0.5"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M12 4v11m0 0-4.5-4.5M12 15l4.5-4.5M5 20h14" />
          </svg>
          {{ descargando === archivo.clave ? 'Abriendo…' : 'Descargar' }}
        </button>
      </li>
    </ul>
    <p
      v-if="dejoDeRevisar"
      class="text-xs leading-relaxed text-noche/60"
    >
      Está tardando más de lo normal. Vuelve a revisar en unos minutos.
    </p>
    <p
      v-if="aviso"
      role="alert"
      class="rounded-xl bg-amanecer/10 px-4 py-2.5 text-xs text-noche"
    >
      {{ aviso }}
    </p>
  </section>
</template>

<style scoped>
/* Un brillo cruza la fila mientras el archivo se prepara, para que se note que sigue en camino. */
.preparando::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(100deg, transparent 30%, rgb(255 255 255 / 0.7) 50%, transparent 70%);
  transform: translateX(-100%);
  animation: brillo 2.2s cubic-bezier(0.4, 0, 0.2, 1) infinite;
  pointer-events: none;
}

.puntos i {
  width: 3px;
  height: 3px;
  border-radius: 9999px;
  background: currentColor;
  animation: punto 1.2s ease-in-out infinite;
}
.puntos i:nth-child(2) {
  animation-delay: 0.15s;
}
.puntos i:nth-child(3) {
  animation-delay: 0.3s;
}

.estado-enter-active,
.estado-leave-active {
  transition:
    opacity 0.25s ease,
    transform 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}
.estado-enter-from {
  opacity: 0;
  transform: translateY(6px);
}
.estado-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

@keyframes brillo {
  to {
    transform: translateX(100%);
  }
}

@keyframes punto {
  0%,
  100% {
    opacity: 0.25;
    transform: translateY(0);
  }
  50% {
    opacity: 1;
    transform: translateY(-2px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .preparando::after,
  .puntos i {
    animation: none;
  }
  .estado-enter-active,
  .estado-leave-active {
    transition: none;
  }
}
</style>
