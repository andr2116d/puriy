import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import type { Viajes } from '../aplicacion/viajes'
import type { PaginaDeViajes, Viaje } from '../dominio/viaje'
import { llaveViajes } from './llaveViajes'
import { useMisViajes } from './useMisViajes'

function viaje(codigo: string): Viaje {
  return {
    codigo,
    origen: 'Lima',
    destino: 'Cusco',
    saleEn: new Date('2026-12-12T13:00:00Z'),
    terminal: 'Terminal Plaza Norte',
    asientos: [{ numero: 1, piso: 1, tipo: 'Cama 160°' }],
    totalCentimos: 5000,
    estado: 'pagado',
    documentos: { boletosListos: [], comprobanteListo: false },
  }
}

async function montar(servicio: Pick<Viajes, 'misViajes'>) {
  let uso!: ReturnType<typeof useMisViajes>
  const Arnes = defineComponent({
    setup() {
      uso = useMisViajes()
      return () => null
    },
  })
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { render: () => null } },
      { path: '/iniciar-sesion', name: 'iniciar-sesion', component: { render: () => null } },
    ],
  })
  await ruteador.push('/')
  mount(Arnes, { global: { plugins: [ruteador], provide: { [llaveViajes as symbol]: servicio } } })
  return { uso, ruteador }
}

describe('useMisViajes', () => {
  it('pide al montar la primera página de los próximos viajes', async () => {
    const misViajes = vi.fn<Viajes['misViajes']>(async () => ({ viajes: [viaje('A1')], hayMas: true }))
    const { uso } = await montar({ misViajes })

    await flushPromises()

    expect(misViajes).toHaveBeenCalledWith('proximos', 1)
    expect(uso.viajes.value.map((v) => v.codigo)).toEqual(['A1'])
    expect(uso.hayMas.value).toBe(true)
    expect(uso.cargando.value).toBe(false)
  })

  it('muestra que está cargando hasta que llega la primera página', async () => {
    let llega!: (pagina: PaginaDeViajes) => void
    const misViajes = vi.fn<Viajes['misViajes']>(() => new Promise<PaginaDeViajes>((resolver) => (llega = resolver)))
    const { uso } = await montar({ misViajes })

    expect(uso.cargando.value).toBe(true)
    llega({ viajes: [], hayMas: false })
    await flushPromises()

    expect(uso.cargando.value).toBe(false)
  })
  it('carga más pidiendo la página siguiente y la suma a la lista', async () => {
    const misViajes = vi
      .fn<Viajes['misViajes']>()
      .mockResolvedValueOnce({ viajes: [viaje('A1')], hayMas: true })
      .mockResolvedValueOnce({ viajes: [viaje('A2')], hayMas: false })
    const { uso } = await montar({ misViajes })
    await flushPromises()

    await uso.cargarMas()

    expect(misViajes).toHaveBeenLastCalledWith('proximos', 2)
    expect(uso.viajes.value.map((v) => v.codigo)).toEqual(['A1', 'A2'])
    expect(uso.hayMas.value).toBe(false)
  })

  it('no pide otra página si no hay más', async () => {
    const misViajes = vi.fn<Viajes['misViajes']>(async () => ({ viajes: [viaje('A1')], hayMas: false }))
    const { uso } = await montar({ misViajes })
    await flushPromises()

    await uso.cargarMas()

    expect(misViajes).toHaveBeenCalledTimes(1)
  })

  it('al elegir los anteriores empieza otra lista desde la página 1', async () => {
    const misViajes = vi
      .fn<Viajes['misViajes']>()
      .mockResolvedValueOnce({ viajes: [viaje('A1')], hayMas: true })
      .mockResolvedValueOnce({ viajes: [viaje('B1')], hayMas: false })
    const { uso } = await montar({ misViajes })
    await flushPromises()

    await uso.elegir('anteriores')

    expect(misViajes).toHaveBeenLastCalledWith('anteriores', 1)
    expect(uso.cuales.value).toBe('anteriores')
    expect(uso.viajes.value.map((v) => v.codigo)).toEqual(['B1'])
  })

  it('ignora la respuesta tardía de una lista que ya no se mira', async () => {
    let tarde!: (pagina: PaginaDeViajes) => void
    const misViajes = vi
      .fn<Viajes['misViajes']>()
      .mockImplementationOnce(() => new Promise<PaginaDeViajes>((resolver) => (tarde = resolver)))
      .mockResolvedValueOnce({ viajes: [viaje('B1')], hayMas: false })
    const { uso } = await montar({ misViajes })

    await uso.elegir('anteriores')
    tarde({ viajes: [viaje('A1')], hayMas: false })
    await flushPromises()

    expect(uso.viajes.value.map((v) => v.codigo)).toEqual(['B1'])
  })

  it('dice con palabras que no tiene permiso', async () => {
    const misViajes = vi.fn<Viajes['misViajes']>(async () => {
      throw new SinPermisoError()
    })
    const { uso } = await montar({ misViajes })
    await flushPromises()

    expect(uso.error.value).toBe('Esta sección no es parte de tu panel.')
    expect(uso.cargando.value).toBe(false)
  })

  it('manda a iniciar sesión, con la vuelta, si la sesión venció', async () => {
    const misViajes = vi.fn<Viajes['misViajes']>(async () => {
      throw new SesionVencidaError()
    })
    const { uso, ruteador } = await montar({ misViajes })
    await flushPromises()

    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
    expect(ruteador.currentRoute.value.query.volver).toBe('/')
    expect(uso.error.value).toBe('')
  })
})
