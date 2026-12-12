import { ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import { asientoDelBoleto } from '../dominio/boleto'
import { EmbarqueRechazadoError } from '../dominio/errores'
import { useEmbarque } from './llaveEmbarque'
import { mensajesDeRechazo } from './mensajesDeRechazo'

export function useEmbarcar() {
  const servicio = useEmbarque()
  const volverSiVencio = useSesionVencida()

  const salida = ref('')
  const codigo = ref('')
  const enviando = ref(false)
  const error = ref('')
  const resultado = ref('')

  // Después de cada intento el código se limpia, embarque o no: el lector de QR escribe el siguiente
  // a continuación de lo que quede en el campo.
  async function embarcar() {
    error.value = ''
    resultado.value = ''
    const numeroDeSalida = Number(salida.value)
    const boleto = codigo.value.trim()
    if (!Number.isInteger(numeroDeSalida) || numeroDeSalida < 1 || boleto === '') {
      error.value = 'Escribe el número de salida y escanea el QR del boleto.'
      return
    }
    enviando.value = true
    try {
      await servicio.embarcar(numeroDeSalida, boleto)
      const asiento = asientoDelBoleto(boleto)
      resultado.value = asiento === undefined ? 'Embarcó el pasajero.' : `Embarcó el pasajero del asiento ${asiento}.`
    } catch (causa) {
      if (await volverSiVencio(causa)) return
      error.value = causa instanceof EmbarqueRechazadoError ? mensajesDeRechazo[causa.motivo] : mensajeDeError(causa)
    } finally {
      codigo.value = ''
      enviando.value = false
    }
  }

  return { salida, codigo, enviando, error, resultado, embarcar }
}
