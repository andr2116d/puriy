import { ref } from 'vue'

import { mensajeDeError } from './mensajes'

// Un solo envío a la vez: un doble clic no repite el pedido a Cognito.
export function useEnvio() {
  const enviando = ref(false)
  const error = ref('')

  async function ejecutar(accion: () => Promise<void>, alFallar?: (causa: unknown) => void) {
    if (enviando.value) return
    enviando.value = true
    error.value = ''
    try {
      await accion()
    } catch (causa) {
      error.value = mensajeDeError(causa)
      alFallar?.(causa)
    } finally {
      enviando.value = false
    }
  }

  return { enviando, error, ejecutar }
}
