import { onMounted, ref } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { useSesionVencida } from '../../acceso/presentacion/useSesionVencida'
import { CargaNoDisponibleError } from '../dominio/errores'
import type { ResumenCarga, ResumenSalida } from '../dominio/salida'
import { useProgramacion } from './llaveProgramacion'

export function useSalidasProgramadas() {
  const programacion = useProgramacion()
  const volverSiVencio = useSesionVencida()

  const salidas = ref<ResumenSalida[]>([])
  const resumen = ref<ResumenCarga | null>(null)
  const cargando = ref(true)
  const cargandoDatos = ref(false)
  const error = ref('')

  async function manejar(causa: unknown) {
    if (await volverSiVencio(causa)) return
    error.value =
      causa instanceof CargaNoDisponibleError ? 'Las rutas de ejemplo solo se cargan en dev y qa.' : mensajeDeError(causa)
  }

  async function listar() {
    cargando.value = true
    error.value = ''
    try {
      salidas.value = await programacion.proximasSalidas()
    } catch (causa) {
      await manejar(causa)
    } finally {
      cargando.value = false
    }
  }

  async function cargarDatosIniciales() {
    cargandoDatos.value = true
    error.value = ''
    try {
      const resultado = await programacion.cargarDatosIniciales()
      resumen.value = resultado.resumen
      salidas.value = resultado.salidas
    } catch (causa) {
      await manejar(causa)
    } finally {
      cargandoDatos.value = false
    }
  }

  onMounted(listar)

  return { salidas, resumen, cargando, cargandoDatos, error, cargarDatosIniciales }
}
