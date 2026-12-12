<script setup lang="ts">
import { computed } from 'vue'

import EncabezadoSitio from '../../acceso/presentacion/EncabezadoSitio.vue'
import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import BaseBoton from '../../ui/BaseBoton.vue'
import { useSalidasProgramadas } from './useSalidasProgramadas'

const { salidas, resumen, cargando, cargandoDatos, error, cargarDatosIniciales } = useSalidasProgramadas()

// Las salidas se muestran con la hora de Lima, que es donde sale el bus, aunque se mire desde otro
// lugar.
const formatoFecha = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'America/Lima',
  dateStyle: 'medium',
  timeStyle: 'short',
})

const avisoCarga = computed(() => {
  if (!resumen.value) return ''
  if (resumen.value.yaEstaban) return 'Los datos de ejemplo ya estaban cargados.'
  const { rutas, buses, salidas: creadas } = resumen.value
  return `Se crearon ${rutas} rutas, ${buses} buses y ${creadas} salidas.`
})

const filas = computed(() =>
  salidas.value.map((salida) => ({
    ...salida,
    sale: formatoFecha.format(salida.saleEn),
    llega: formatoFecha.format(salida.llegaEn),
  })),
)
</script>

<template>
  <EncabezadoSitio />
  <main class="mx-auto w-[min(1280px,calc(100%-3rem))] py-14 sm:py-20">
    <p class="mb-5 flex items-center gap-2.5 text-[10px] font-medium tracking-[0.23em] text-noche/70">
      <span class="size-1.5 rounded-full bg-amanecer" />
      ADMINISTRACIÓN
    </p>
    <div class="mb-10 flex flex-wrap items-end justify-between gap-6">
      <h1 class="text-4xl font-medium tracking-tighter sm:text-6xl">
        Programación de salidas
      </h1>
      <BaseBoton
        data-test="cargar-datos"
        :cargando="cargandoDatos"
        @click="cargarDatosIniciales"
      >
        Cargar 50 rutas de ejemplo
      </BaseBoton>
    </div>
    <p
      v-if="avisoCarga"
      role="status"
      class="mb-6 rounded-md border border-noche/10 bg-arena px-4 py-3 text-sm"
    >
      {{ avisoCarga }}
    </p>
    <MensajeError
      class="mb-6"
      :mensaje="error"
    />
    <p
      v-if="cargando"
      class="text-sm text-noche/60"
    >
      Buscando las próximas salidas…
    </p>
    <p
      v-else-if="filas.length === 0"
      data-test="sin-salidas"
      class="text-sm text-noche/60"
    >
      Todavía no hay salidas programadas.
    </p>
    <div
      v-else
      class="overflow-x-auto"
    >
      <table class="w-full min-w-[640px] text-left text-sm">
        <caption class="sr-only">
          Próximas salidas
        </caption>
        <thead class="border-b border-noche/15 text-[11px] tracking-[0.12em] text-noche/60 uppercase">
          <tr>
            <th
              scope="col"
              class="py-3 pr-4 font-medium"
            >
              Ruta
            </th>
            <th
              scope="col"
              class="py-3 pr-4 font-medium"
            >
              Bus
            </th>
            <th
              scope="col"
              class="py-3 pr-4 font-medium"
            >
              Sale
            </th>
            <th
              scope="col"
              class="py-3 pr-4 font-medium"
            >
              Llega
            </th>
            <th
              scope="col"
              class="py-3 pr-4 text-right font-medium"
            >
              Vendidos
            </th>
            <th
              scope="col"
              class="py-3 font-medium"
            >
              Estado
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="fila in filas"
            :key="fila.id"
            data-test="salida"
            class="border-b border-noche/5"
          >
            <td class="py-3 pr-4 font-medium">
              {{ fila.ruta }}
            </td>
            <td class="py-3 pr-4 tabular-nums">
              {{ fila.placa }}
            </td>
            <td class="py-3 pr-4">
              {{ fila.sale }}
            </td>
            <td class="py-3 pr-4">
              {{ fila.llega }}
            </td>
            <td class="py-3 pr-4 text-right tabular-nums">
              {{ fila.vendidos }}
            </td>
            <td class="py-3">
              <span :class="fila.cancelada ? 'text-quemado' : 'text-noche/70'">
                {{ fila.cancelada ? 'Cancelada' : 'Programada' }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </main>
</template>
