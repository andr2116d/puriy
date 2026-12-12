import { ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import { ReservaRechazadaError } from '../../reserva/dominio/errores'
import { errorDeCodigo, errorDeMotivo, type VentaPorAnular } from '../dominio/anulacion'
import { useAnulaciones } from './llaveAnulaciones'

export function useAnulacion() {
  const anulaciones = useAnulaciones()
  const volverSiVencio = useSesionVencida()
  const codigo = ref('')
  const motivo = ref('')
  const venta = ref<VentaPorAnular | null>(null)
  const buscando = ref(false)
  const anulando = ref(false)
  const errorCodigo = ref('')
  const errorMotivo = ref('')
  const aviso = ref('')

  async function mensajeDe(causa: unknown): Promise<string> {
    if (await volverSiVencio(causa)) return ''
    return causa instanceof ReservaRechazadaError ? causa.message : mensajeDeError(causa)
  }

  async function buscar() {
    if (buscando.value || anulando.value) return
    aviso.value = errorMotivo.value = motivo.value = ''
    venta.value = null
    errorCodigo.value = errorDeCodigo(codigo.value)
    if (errorCodigo.value) return
    buscando.value = true
    try {
      venta.value = await anulaciones.buscar(codigo.value)
    } catch (causa) {
      const mensaje = await mensajeDe(causa)
      if (causa instanceof ReservaRechazadaError && causa.codigo === 'venta-no-existe') errorCodigo.value = 'No hay ninguna venta con ese código.'
      else aviso.value = mensaje
    } finally {
      buscando.value = false
    }
  }

  async function anular() {
    const porAnular = venta.value
    if (!porAnular || anulando.value) return
    aviso.value = ''
    errorMotivo.value = errorDeMotivo(motivo.value)
    if (errorMotivo.value) return
    anulando.value = true
    try {
      const devolucion = await anulaciones.anular(porAnular, motivo.value)
      venta.value = { ...porAnular, anulacion: { motivo: motivo.value.trim(), hechaEn: new Date(), devolucion } }
    } catch (causa) {
      aviso.value = await mensajeDe(causa)
      // Otra persona pudo anularla o embarcarla mientras se escribía el motivo: se muestra cómo quedó.
      if (causa instanceof ReservaRechazadaError) venta.value = await anulaciones.buscar(porAnular.codigo).catch(() => porAnular)
    } finally {
      anulando.value = false
    }
  }

  function empezarOtra() {
    codigo.value = motivo.value = aviso.value = errorCodigo.value = errorMotivo.value = ''
    venta.value = null
  }

  return { codigo, motivo, venta, buscando, anulando, errorCodigo, errorMotivo, aviso, buscar, anular, empezarOtra }
}
