<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import { archivosDescargables } from '../../reserva/dominio/documentos'
import DescargaArchivos from '../../reserva/presentacion/DescargaArchivos.vue'
import { useDescargas } from '../../reserva/presentacion/useDescargas'
import type { Viaje } from '../dominio/viaje'
import { useViajes } from './llaveViajes'

const { viaje } = defineProps<{ viaje: Viaje }>()

const viajes = useViajes()
const volverSiVencio = useSesionVencida()
// Cada tarjeta revisa solo su viaje: así un boleto que se prepara no vuelve a pedir toda la lista.
const documentos = ref(viaje.documentos)
watch(
  () => viaje.documentos,
  (nuevos) => (documentos.value = nuevos),
)

const descargas = useDescargas({
  archivos: computed(() => archivosDescargables(viaje.asientos.map((asiento) => asiento.numero), documentos.value, viaje.estado === 'anulado')),
  pedirEnlace: (descarga) => viajes.descargar(viaje.codigo, descarga),
  revisar: async () => {
    documentos.value = (await viajes.unViaje(viaje.codigo)).documentos
  },
  alFallar: volverSiVencio,
})
</script>

<template>
  <DescargaArchivos
    :archivos="descargas.archivos.value"
    :descargando="descargas.descargando.value"
    :aviso="descargas.aviso.value"
    :dejo-de-revisar="descargas.dejoDeRevisar.value"
    @descargar="descargas.descargar"
  />
</template>
