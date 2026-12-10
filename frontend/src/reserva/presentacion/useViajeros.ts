import { computed, onMounted, onUnmounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { ReservaRechazadaError } from '../dominio/errores'
import type { TramoDeSalida } from '../dominio/mapa'
import { revisarViajeros } from '../dominio/viajeros'
import { useBorradorStore } from './borradorStore'
import { useReserva } from './llaveReserva'

export interface TramoConAsientos {
  viaje: TramoDeSalida
  asientos: number[]
}

export function useViajeros(viajes: TramoDeSalida[], hoy: string) {
  const reserva = useReserva()
  const borrador = useBorradorStore()
  const tramos = ref<TramoConAsientos[]>([])
  const cargando = ref(true)
  const liberados = ref(false)
  const enviando = ref(false)
  const guardado = ref(false)
  const errores = ref<Record<string, string>[]>([])
  const aviso = ref('')
  const venceEn = ref(0)
  const ahora = ref(Date.now())
  const segundosRestantes = computed(() => Math.max(0, Math.ceil((venceEn.value - ahora.value) / 1000)))

  async function cargar() {
    cargando.value = true
    aviso.value = ''
    try {
      const compras = await Promise.all(viajes.map((viaje) => reserva.compraEnCurso(viaje)))
      if (compras.length === 0 || compras.some((compra) => !compra || compra.asientos.length === 0)) {
        liberados.value = true
        return
      }
      tramos.value = compras.map((compra, i) => ({ viaje: viajes[i]!, asientos: compra!.asientos }))
      tramos.value.forEach((tramo, i) => borrador.prepararTramo(i, tramo.asientos.length))
      ahora.value = Date.now()
      venceEn.value = ahora.value + Math.min(...compras.map((compra) => compra!.segundosRestantes)) * 1000
    } catch (causa) {
      aviso.value = mensajeDeError(causa)
    } finally {
      cargando.value = false
    }
  }

  const viajerosDe = (indice: number, asientos: number[]) => ({
    pasajeros: asientos.map((asiento, i) => ({ ...borrador.tramos[indice]![i]!, asiento })),
    contacto: { ...borrador.contacto },
    factura: borrador.factura,
    ruc: borrador.ruc,
  })

  async function guardar() {
    if (enviando.value || liberados.value) return
    aviso.value = ''
    guardado.value = false
    errores.value = tramos.value.map((tramo, i) => revisarViajeros(viajerosDe(i, tramo.asientos), hoy))
    if (errores.value.some((deTramo) => Object.keys(deTramo).length > 0)) return
    enviando.value = true
    try {
      for (const [i, tramo] of tramos.value.entries()) {
        await reserva.guardarViajeros(tramo.viaje, viajerosDe(i, tramo.asientos))
      }
      guardado.value = true
    } catch (causa) {
      if (!(causa instanceof ReservaRechazadaError)) aviso.value = mensajeDeError(causa)
      else if (causa.codigo === 'compra-vencida') liberados.value = true
      else aviso.value = causa.message
    } finally {
      enviando.value = false
    }
  }

  let reloj: ReturnType<typeof setInterval> | undefined
  onMounted(() => {
    void cargar()
    reloj = setInterval(() => {
      ahora.value = Date.now()
      if (venceEn.value > 0 && ahora.value >= venceEn.value) liberados.value = true
    }, 1000)
  })
  onUnmounted(() => clearInterval(reloj))

  return { borrador, tramos, cargando, liberados, enviando, guardado, errores, aviso, segundosRestantes, guardar, cargar }
}
