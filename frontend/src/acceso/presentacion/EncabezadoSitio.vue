<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'

import { panelDe } from '../dominio/rol'
import { useAcceso } from './llaveAcceso'
import { useSesionStore } from './sesionStore'
import { useEnvio } from './useEnvio'

const acceso = useAcceso()
const ruta = useRoute()
const ruteador = useRouter()
const { rol } = storeToRefs(useSesionStore())

const { enviando: cerrando, error, ejecutar } = useEnvio()

function cerrarSesion() {
  return ejecutar(async () => {
    await acceso.cerrarSesion()
    rol.value = null
    await ruteador.push({ name: 'iniciar-sesion' })
  })
}
</script>

<template>
  <header class="bg-noche text-arena">
    <div class="mx-auto flex h-20 w-[min(1280px,calc(100%-3rem))] items-center justify-between gap-4 border-b border-white/10">
      <RouterLink
        to="/"
        class="inline-flex"
      >
        <img
          src="/marca/puriy-logo-fondo-oscuro.svg"
          alt="Puriy, ir al inicio"
          width="128"
          height="39"
          class="w-24 sm:w-32"
        >
      </RouterLink>
      <nav
        v-if="rol"
        aria-label="Tu cuenta"
        class="flex items-center gap-2 text-xs sm:gap-4"
      >
        <RouterLink
          :to="{ name: panelDe(rol) }"
          class="rounded-md px-3 py-3 text-arena/80 hover:text-arena"
        >
          Mi panel
        </RouterLink>
        <RouterLink
          v-if="rol === 'administracion'"
          data-test="ir-programacion"
          :to="{ name: 'programacion' }"
          class="rounded-md px-3 py-3 text-arena/80 hover:text-arena"
        >
          Programación
        </RouterLink>
        <RouterLink
          v-if="rol === 'supervisor'"
          data-test="ir-anulaciones"
          :to="{ name: 'anulaciones' }"
          class="rounded-md px-3 py-3 text-arena/80 hover:text-arena"
          active-class="text-ambar"
        >
          Anulaciones
        </RouterLink>
        <button
          type="button"
          data-test="cerrar-sesion"
          class="min-h-11 rounded-md border border-white/25 px-4 hover:bg-white/10"
          :disabled="cerrando"
          @click="cerrarSesion"
        >
          Cerrar sesión
        </button>
      </nav>
      <nav
        v-else
        aria-label="Tus compras"
        class="flex items-center gap-2 text-xs sm:gap-4"
      >
        <RouterLink
          data-test="mis-compras"
          :to="{ name: 'mis-compras' }"
          class="rounded-md px-3 py-3 text-arena/80 transition-colors hover:text-arena"
          active-class="text-ambar"
        >
          Mis compras
        </RouterLink>
        <RouterLink
          data-test="iniciar-sesion"
          :to="{ name: 'iniciar-sesion', query: { volver: ruta.fullPath } }"
          class="inline-flex min-h-11 items-center rounded-md border border-white/25 px-4 hover:bg-white/10"
        >
          Iniciar sesión
        </RouterLink>
      </nav>
    </div>
    <p
      v-if="error"
      role="alert"
      class="bg-amanecer/15 px-6 py-2 text-center text-xs text-ambar"
    >
      {{ error }}
    </p>
  </header>
</template>
