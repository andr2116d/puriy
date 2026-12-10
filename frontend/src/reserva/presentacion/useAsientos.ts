import { computed, onMounted, onUnmounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { ReservaRechazadaError } from '../dominio/errores'
import { asientosTuyos, totalCentimos, type Asiento, type TramoDeSalida } from '../dominio/mapa'
import { useReserva } from './llaveReserva'

// Mientras no llegue el aviso en vivo, el mapa se vuelve a pedir cada pocos segundos.
const pausaEntreConsultas = 5000
const avisoDeVencimiento = 'Pasaron los 10 minutos: tus asientos se liberaron. Elígelos de nuevo.'

export function useAsientos(viaje: TramoDeSalida) {
  const reserva = useReserva()
  const asientos = ref<Asiento[]>([])
  const cargando = ref(true)
  const errorDeCarga = ref('')
  const aviso = ref('')
  const enProceso = ref<number | null>(null)
  const venceEn = ref<number | null>(null)
  const ahora = ref(Date.now())

  const tuyos = computed(() => asientosTuyos(asientos.value))
  const total = computed(() => totalCentimos(asientos.value))
  const segundosRestantes = computed(() =>
    venceEn.value === null || tuyos.value.length === 0 ? null : Math.max(0, Math.ceil((venceEn.value - ahora.value) / 1000)),
  )

  let ultima = 0

  function contarDesde(segundos: number) {
    ahora.value = Date.now()
    venceEn.value = ahora.value + segundos * 1000
  }

  async function actualizar() {
    // Una respuesta que llega tarde no pisa a una más nueva.
    const esta = ++ultima
    try {
      const mapa = await reserva.mapa(viaje)
      if (esta !== ultima) return
      asientos.value = mapa
      errorDeCarga.value = ''
    } catch (causa) {
      if (esta !== ultima || asientos.value.length > 0) return
      errorDeCarga.value = causa instanceof ReservaRechazadaError ? causa.message : mensajeDeError(causa)
    }
  }

  async function cargar() {
    cargando.value = true
    errorDeCarga.value = ''
    try {
      const compra = await reserva.compraEnCurso(viaje)
      if (compra) contarDesde(compra.segundosRestantes)
    } catch {
      // Sin la compra no hay contador, pero el mapa se puede mostrar igual.
    }
    await actualizar()
    cargando.value = false
  }

  async function elegir(asiento: Asiento, necesitaPreferencial = false) {
    if (enProceso.value !== null) return
    enProceso.value = asiento.numero
    aviso.value = ''
    try {
      if (asiento.estado === 'tuyo') {
        await reserva.soltar(viaje, asiento.numero, tuyos.value.length - 1)
        if (tuyos.value.length === 1) venceEn.value = null
      } else {
        contarDesde((await reserva.apartar(viaje, asiento.numero, necesitaPreferencial)).segundosRestantes)
      }
    } catch (causa) {
      if (causa instanceof ReservaRechazadaError) {
        aviso.value = causa.message
        if (causa.codigo === 'compra-vencida') venceEn.value = null
      } else {
        aviso.value = mensajeDeError(causa)
      }
    }
    await actualizar()
    enProceso.value = null
  }

  function marcarElTiempo() {
    ahora.value = Date.now()
    if (venceEn.value !== null && ahora.value >= venceEn.value) {
      venceEn.value = null
      aviso.value = avisoDeVencimiento
      void actualizar()
    }
  }

  let reloj: ReturnType<typeof setInterval> | undefined
  let consulta: ReturnType<typeof setInterval> | undefined

  onMounted(() => {
    void cargar()
    reloj = setInterval(marcarElTiempo, 1000)
    consulta = setInterval(() => {
      if (!document.hidden && !cargando.value && enProceso.value === null) void actualizar()
    }, pausaEntreConsultas)
  })
  onUnmounted(() => {
    clearInterval(reloj)
    clearInterval(consulta)
  })

  return { asientos, tuyos, total, segundosRestantes, cargando, errorDeCarga, aviso, enProceso, elegir, cargar }
}
