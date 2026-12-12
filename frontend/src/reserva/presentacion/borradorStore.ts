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

  // En la terminal el mismo navegador atiende a un cliente tras otro: lo que escribió uno no debe
  // aparecer en la compra del siguiente.
  function vaciar() {
    tramos.value = []
    contacto.value = contactoVacio()
    factura.value = false
    ruc.value = ''
  }

  return { tramos, contacto, factura, ruc, prepararTramo, vaciar }
})
