import { ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import { EmbarqueRechazadoError } from '../dominio/errores'
import { useEmbarque } from './llaveEmbarque'

export function useEmbarcar() {
  const servicio = useEmbarque()
  const volverSiVencio = useSesionVencida()

  const salida = ref('')
  const codigo = ref('')
  const enviando = ref(false)
  const error = ref('')
  const resultado = ref('')

  async function embarcar() {
    error.value = ''
    resultado.value = ''
    const numeroDeSalida = Number(salida.value)
    const boleto = codigo.value.trim()
    if (!Number.isInteger(numeroDeSalida) || numeroDeSalida < 1 || boleto === '') {
      error.value = 'Escribe el n\u00famero de salida y el c\u00f3digo del boleto.'
      return
    }
    enviando.value = true
    try {
      await servicio.embarcar(numeroDeSalida, boleto)
      resultado.value = `Embarcado: ${boleto}`
      codigo.value = ''
    } catch (causa) {
      if (await volverSiVencio(causa)) return
      error.value = causa instanceof EmbarqueRechazadoError ? causa.message : mensajeDeError(causa)
    } finally {
      enviando.value = false
    }
  }

  return { salida, codigo, enviando, error, resultado, embarcar }
}