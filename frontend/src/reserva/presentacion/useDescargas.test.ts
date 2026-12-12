import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'

import { archivosDescargables, type Descarga, type Documentos } from '../dominio/documentos'
import { ReservaRechazadaError } from '../dominio/errores'
import { esperaEntreRevisiones, maximoDeRevisiones, useDescargas } from './useDescargas'

function montar(documentos: Documentos, opciones: { pedirEnlace?: (d: Descarga) => Promise<string>; alFallar?: (c: unknown) => Promise<boolean> } = {}) {
  const actuales = ref(documentos)
  const abrir = vi.fn<(enlace: string) => void>()
  const pedirEnlace = vi.fn<(d: Descarga) => Promise<string>>(opciones.pedirEnlace ?? (async () => 'https://s3/boleto?firma'))
  const revisar = vi.fn<() => Promise<void>>(async () => {})
  let uso!: ReturnType<typeof useDescargas>
  const Arnes = defineComponent({
    setup() {
      uso = useDescargas({ archivos: () => archivosDescargables([12], actuales.value, false), pedirEnlace, revisar, alFallar: opciones.alFallar, abrir })
      return () => null
    },
  })
  const montado = mount(Arnes)
  return { uso, actuales, abrir, pedirEnlace, revisar, montado }
}

const listos: Documentos = { boletosListos: [12], comprobanteListo: true }
const porPreparar: Documentos = { boletosListos: [], comprobanteListo: true }

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('useDescargas al bajar un archivo', () => {
  it('abre el enlace firmado del archivo listo', async () => {
    const { uso, abrir, pedirEnlace } = montar(listos)

    await uso.descargar(uso.archivos.value[0]!)

    expect(pedirEnlace).toHaveBeenCalledWith({ archivo: 'boleto', asiento: 12 })
    expect(abrir).toHaveBeenCalledWith('https://s3/boleto?firma')
    expect(uso.descargando.value).toBeNull()
  })

  it('marca el archivo que se está pidiendo y no pide otro mientras tanto', async () => {
    let llega!: (enlace: string) => void
    const { uso, pedirEnlace } = montar(listos, { pedirEnlace: () => new Promise((r) => (llega = r)) })

    const primera = uso.descargar(uso.archivos.value[0]!)
    expect(uso.descargando.value).toBe('boleto-12')
    await uso.descargar(uso.archivos.value[1]!)
    llega('https://s3/boleto')
    await primera

    expect(pedirEnlace).toHaveBeenCalledTimes(1)
  })

  it('no pide un archivo que todavía se prepara', async () => {
    const { uso, pedirEnlace } = montar(porPreparar)

    await uso.descargar(uso.archivos.value[0]!)

    expect(pedirEnlace).not.toHaveBeenCalled()
  })

  it('si la API dice que se prepara, lo avisa y revisa de nuevo', async () => {
    const { uso, abrir, revisar } = montar(listos, {
      pedirEnlace: async () => Promise.reject(new ReservaRechazadaError('archivo-en-preparacion', 'Todavía se está preparando.')),
    })

    await uso.descargar(uso.archivos.value[0]!)

    expect(uso.aviso.value).toBe('Todavía se está preparando.')
    expect(revisar).toHaveBeenCalledTimes(1)
    expect(abrir).not.toHaveBeenCalled()
  })

  it('con un error de conexión muestra un mensaje general', async () => {
    const { uso } = montar(listos, { pedirEnlace: async () => Promise.reject(new TypeError('Failed to fetch')) })

    await uso.descargar(uso.archivos.value[1]!)

    expect(uso.aviso.value).toBe('No pudimos conectarnos. Inténtalo de nuevo en un momento.')
  })

  it('deja a quien llama resolver el error, como una sesión vencida', async () => {
    const { uso } = montar(listos, { pedirEnlace: async () => Promise.reject(new Error('sesión')), alFallar: async () => true })

    await uso.descargar(uso.archivos.value[0]!)

    expect(uso.aviso.value).toBe('')
  })
})

describe('useDescargas mientras se preparan', () => {
  it('revisa cada cierto tiempo hasta que todo está listo', async () => {
    const { uso, actuales, revisar } = montar(porPreparar)

    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones)
    expect(revisar).toHaveBeenCalledTimes(1)

    actuales.value = listos
    await flushPromises()
    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones * 3)

    expect(revisar).toHaveBeenCalledTimes(1)
    expect(uso.dejoDeRevisar.value).toBe(false)
  })

  it('deja de revisar tras el máximo y lo dice', async () => {
    const { uso, revisar } = montar(porPreparar)

    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones * (maximoDeRevisiones + 3))

    expect(revisar).toHaveBeenCalledTimes(maximoDeRevisiones)
    expect(uso.dejoDeRevisar.value).toBe(true)
  })

  it('vuelve a revisar desde cero si aparece otra compra con archivos por preparar', async () => {
    const { uso, actuales, revisar } = montar(porPreparar)
    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones * maximoDeRevisiones)
    actuales.value = listos
    await flushPromises()

    actuales.value = porPreparar
    await flushPromises()
    expect(uso.dejoDeRevisar.value).toBe(false)
    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones)

    expect(revisar).toHaveBeenCalledTimes(maximoDeRevisiones + 1)
  })

  it('una revisión que falla no detiene las siguientes', async () => {
    const { revisar } = montar(porPreparar)
    revisar.mockRejectedValueOnce(new Error('sin red'))

    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones * 2)

    expect(revisar).toHaveBeenCalledTimes(2)
  })

  it('no sigue revisando cuando la pantalla se cierra', async () => {
    const { revisar, montado } = montar(porPreparar)

    montado.unmount()
    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones * 3)

    expect(revisar).not.toHaveBeenCalled()
  })

  it('sin nada por preparar no revisa', async () => {
    const { revisar } = montar(listos)

    await vi.advanceTimersByTimeAsync(esperaEntreRevisiones * 3)

    expect(revisar).not.toHaveBeenCalled()
  })
})
