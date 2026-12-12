import { computed, onMounted, onUnmounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { ReservaRechazadaError } from '../dominio/errores'
import type { TramoDeSalida } from '../dominio/mapa'
import type { Pago } from '../dominio/pago'
import { useReserva } from './llaveReserva'

export interface TramoPorPagar {
  viaje: TramoDeSalida
  pago: Pago
}

export function usePago(viajes: TramoDeSalida[]) {
  const reserva = useReserva()
  const tramos = ref<TramoPorPagar[]>([])
  const cargando = ref(true)
  const enviando = ref(false)
  const liberados = ref(false)
  const faltanDatos = ref(false)
  const aviso = ref('')
  const venceEn = ref(0)
  const ahora = ref(Date.now())

  const total = computed(() => tramos.value.reduce((suma, t) => suma + t.pago.totalCentimos, 0))
  const porPagar = computed(() => tramos.value.filter((t) => t.pago.estado === 'pendiente'))
  const enRevision = computed(() => tramos.value.some((t) => t.pago.estado === 'en_revision' || t.pago.estado === 'en_curso'))
  const segundosRestantes = computed(() => Math.max(0, Math.ceil((venceEn.value - ahora.value) / 1000)))

  function leerFallo(causa: unknown) {
    if (!(causa instanceof ReservaRechazadaError)) aviso.value = mensajeDeError(causa)
    else if (causa.codigo === 'compra-vencida') liberados.value = true
    else {
      faltanDatos.value = causa.codigo === 'faltan-datos'
      aviso.value = causa.message
    }
  }

  async function cargar() {
    cargando.value = true
    aviso.value = ''
    try {
      if (viajes.length === 0) {
        liberados.value = true
        return
      }
      // El contador es de las compras que todavía no se pagan; una pagada ya no tiene.
      const compras = await Promise.all(viajes.map((viaje) => reserva.compraEnCurso(viaje)))
      const plazos = compras.flatMap((compra) => (compra ? [compra.segundosRestantes] : []))
      tramos.value = await Promise.all(viajes.map(async (viaje) => ({ viaje, pago: await reserva.resumenPago(viaje) })))
      ahora.value = Date.now()
      venceEn.value = plazos.length === 0 ? 0 : ahora.value + Math.min(...plazos) * 1000
    } catch (causa) {
      leerFallo(causa)
    } finally {
      cargando.value = false
    }
  }

  async function pagar(token: string) {
    // Un solo envío a la vez: un doble clic no vuelve a pedir el cobro.
    if (enviando.value || liberados.value) return
    enviando.value = true
    aviso.value = ''
    faltanDatos.value = false
    try {
      for (const tramo of porPagar.value) tramo.pago = await reserva.pagar(tramo.viaje, token)
    } catch (causa) {
      leerFallo(causa)
    } finally {
      enviando.value = false
    }
  }

  let reloj: ReturnType<typeof setInterval> | undefined
  onMounted(() => {
    void cargar()
    reloj = setInterval(() => {
      ahora.value = Date.now()
      const vencio = venceEn.value > 0 && ahora.value >= venceEn.value
      if (vencio && porPagar.value.length > 0 && !enviando.value) liberados.value = true
    }, 1000)
  })
  onUnmounted(() => clearInterval(reloj))

  return { tramos, cargando, enviando, liberados, faltanDatos, aviso, total, porPagar, enRevision, venceEn, segundosRestantes, pagar, cargar }
}
