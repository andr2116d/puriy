import { onMounted, onUnmounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import { ReservaRechazadaError } from '../../reserva/dominio/errores'
import { hayEnlacesPorPagar, type Caja, type Cierre, type Contado, type Terminal } from '../dominio/caja'
import { useVenta } from './llaveVenta'

// Un enlace lo paga el cliente desde su casa, así que la caja se vuelve a leer mientras haya alguno
// por pagar.
export const esperaEntreLecturas = 15_000

export function useCaja() {
  const venta = useVenta()
  const volverSiVencio = useSesionVencida()
  const caja = ref<Caja | null>(null)
  const terminales = ref<Terminal[]>([])
  const cierre = ref<Cierre | null>(null)
  const cargando = ref(true)
  const enviando = ref(false)
  const errorDeCarga = ref('')
  const aviso = ref('')

  async function mensajeDe(causa: unknown): Promise<string> {
    if (await volverSiVencio(causa)) return ''
    return causa instanceof ReservaRechazadaError ? causa.message : mensajeDeError(causa)
  }

  async function cargar() {
    cargando.value = true
    errorDeCarga.value = ''
    try {
      caja.value = await venta.caja()
      if (!caja.value) terminales.value = await venta.terminales()
    } catch (causa) {
      errorDeCarga.value = await mensajeDe(causa)
    } finally {
      cargando.value = false
    }
  }

  async function enviar(operacion: () => Promise<void>) {
    if (enviando.value) return
    enviando.value = true
    aviso.value = ''
    try {
      await operacion()
    } catch (causa) {
      aviso.value = await mensajeDe(causa)
    } finally {
      enviando.value = false
    }
  }

  const abrir = (terminalId: number, inicialCentimos: number) =>
    enviar(async () => {
      caja.value = await venta.abrir(terminalId, inicialCentimos)
    })

  const cerrar = (contado: Contado) =>
    enviar(async () => {
      cierre.value = await venta.cerrar(contado)
      caja.value = null
    })

  function empezarOtra() {
    cierre.value = null
    void cargar()
  }

  let reloj: ReturnType<typeof setInterval> | undefined
  onMounted(() => {
    void cargar()
    reloj = setInterval(async () => {
      if (!caja.value || enviando.value || !hayEnlacesPorPagar(caja.value)) return
      // Si una lectura falla se queda lo que ya se veía: la siguiente lo intenta de nuevo.
      const leida = await venta.caja().catch(() => null)
      if (leida && caja.value && !enviando.value) caja.value = leida
    }, esperaEntreLecturas)
  })
  onUnmounted(() => clearInterval(reloj))

  return { caja, terminales, cierre, cargando, enviando, errorDeCarga, aviso, cargar, abrir, cerrar, empezarOtra }
}
