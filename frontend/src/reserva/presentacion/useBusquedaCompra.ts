import { ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { consultaVacia, type CompraHecha, type Consulta } from '../dominio/consulta'
import { ReservaRechazadaError } from '../dominio/errores'
import { useConsultas } from './llaveConsultas'

export function useBusquedaCompra() {
  const consultas = useConsultas()
  const consulta = ref<Consulta>(consultaVacia())
  const errores = ref<Record<string, string>>({})
  const aviso = ref('')
  const buscando = ref(false)
  const compra = ref<CompraHecha | null>(null)
  // Si se busca otra compra antes de que llegue la anterior, la respuesta vieja se descarta.
  let turno = 0

  async function buscar() {
    const esteTurno = ++turno
    errores.value = {}
    aviso.value = ''
    compra.value = null
    buscando.value = true
    try {
      const encontrada = await consultas.buscarCompra({ ...consulta.value })
      if (esteTurno === turno) compra.value = encontrada
    } catch (causa) {
      if (esteTurno !== turno) return
      if (causa instanceof ReservaRechazadaError && causa.campo) errores.value = { [causa.campo]: causa.message }
      else aviso.value = causa instanceof ReservaRechazadaError ? causa.message : mensajeDeError(causa)
    } finally {
      if (esteTurno === turno) buscando.value = false
    }
  }

  return { consulta, errores, aviso, buscando, compra, buscar }
}
