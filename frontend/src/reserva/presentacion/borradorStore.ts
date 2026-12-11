import { ref } from 'vue'
import { defineStore } from 'pinia'

import { contactoVacio, personaVacia, type Contacto, type Persona } from '../dominio/viajeros'

// Lo escrito vive solo en memoria: sobrevive a volver al mapa, pero no queda ningún documento
// guardado en el navegador.
export const useBorradorStore = defineStore('borradorDeViajeros', () => {
  const tramos = ref<Persona[][]>([])
  const contacto = ref<Contacto>(contactoVacio())
  const factura = ref(false)
  const ruc = ref('')

  // Las personas se guardan por orden y no por asiento, así al elegir otros asientos siguen ahí.
  function prepararTramo(indice: number, asientos: number) {
    const personas = (tramos.value[indice] ??= [])
    while (personas.length < asientos) personas.push(personaVacia())
  }

  return { tramos, contacto, factura, ruc, prepararTramo }
})
