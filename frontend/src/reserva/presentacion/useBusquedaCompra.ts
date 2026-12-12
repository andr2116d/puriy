import { ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { consultaVacia, type CompraHecha, type Consulta } from '../dominio/consulta'
import type { Descarga } from '../dominio/documentos'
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
  // buscada es la consulta de la compra que se ve. Las descargas la usan aunque el formulario ya
  // tenga otros datos escritos.
  let buscada: Consulta | null = null

  async function buscar() {
    const esteTurno = ++turno
    errores.value = {}
    aviso.value = ''
    compra.value = null
    buscada = null
    buscando.value = true
    const enviada = { ...consulta.value }
    try {
      const encontrada = await consultas.buscarCompra(enviada)
      if (esteTurno !== turno) return
      compra.value = encontrada
      buscada = enviada
    } catch (causa) {
      if (esteTurno !== turno) return
      if (causa instanceof ReservaRechazadaError && causa.campo) errores.value = { [causa.campo]: causa.message }
      else aviso.value = causa instanceof ReservaRechazadaError ? causa.message : mensajeDeError(causa)
    } finally {
      if (esteTurno === turno) buscando.value = false
    }
  }

  // revisar vuelve a leer la compra que se ve, sin limpiar la pantalla, para saber qué archivos ya
  // están listos.
  async function revisar() {
    if (buscada === null) return
    const esteTurno = turno
    const actual = await consultas.buscarCompra(buscada)
    if (esteTurno === turno) compra.value = actual
  }

  async function pedirEnlace(descarga: Descarga): Promise<string> {
    if (buscada === null) throw new Error('no hay una compra para bajar sus archivos')
    return consultas.descargar(buscada, descarga)
  }

  return { consulta, errores, aviso, buscando, compra, buscar, revisar, pedirEnlace }
}
