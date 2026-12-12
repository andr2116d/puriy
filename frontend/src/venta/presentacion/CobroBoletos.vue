<script setup lang="ts">
import { computed, onMounted } from 'vue'

import MensajeError from '../../acceso/presentacion/MensajeError.vue'
import { archivosDescargables } from '../../reserva/dominio/documentos'
import type { Contacto } from '../../reserva/dominio/viajeros'
import DescargaArchivos from '../../reserva/presentacion/DescargaArchivos.vue'
import { useBusquedaCompra } from '../../reserva/presentacion/useBusquedaCompra'
import { useDescargas } from '../../reserva/presentacion/useDescargas'
import BaseBoton from '../../ui/BaseBoton.vue'

const { codigo, contacto } = defineProps<{ codigo: string; contacto: Pick<Contacto, 'tipoDocumento' | 'numeroDocumento'> }>()

// Son los mismos archivos que el cliente ve en «Mis compras» con su código y su documento.
const { consulta, aviso, buscando, compra, buscar, revisar, pedirEnlace } = useBusquedaCompra()
consulta.value = { codigo, tipoDocumento: contacto.tipoDocumento, numeroDocumento: contacto.numeroDocumento }

const descargas = useDescargas({
  archivos: computed(() =>
    compra.value ? archivosDescargables(compra.value.asientos, compra.value.documentos, compra.value.anulada) : [],
  ),
  pedirEnlace,
  revisar,
})

onMounted(buscar)
</script>

<template>
  <div>
    <p
      v-if="buscando"
      role="status"
      class="text-sm text-noche/60"
    >
      Buscando los boletos…
    </p>
    <DescargaArchivos
      v-else-if="compra"
      :archivos="descargas.archivos.value"
      :descargando="descargas.descargando.value"
      :aviso="descargas.aviso.value"
      :dejo-de-revisar="descargas.dejoDeRevisar.value"
      @descargar="descargas.descargar"
    />
    <div
      v-else
      class="grid justify-items-start gap-3"
    >
      <MensajeError :mensaje="aviso" />
      <BaseBoton
        variante="contorno"
        @click="buscar"
      >
        Buscar los boletos
      </BaseBoton>
    </div>
  </div>
</template>
