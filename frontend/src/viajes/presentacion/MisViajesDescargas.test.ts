import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import type { Viajes } from '../aplicacion/viajes'
import type { Viaje } from '../dominio/viaje'
import { llaveViajes } from './llaveViajes'
import MisViajesDescargas from './MisViajesDescargas.vue'

const viaje: Viaje = {
  codigo: 'K7Q2MP',
  origen: 'Lima',
  destino: 'Cusco',
  saleEn: new Date('2027-01-12T13:00:00Z'),
  terminal: 'Terminal Plaza Norte',
  asientos: [{ numero: 4, piso: 1, tipo: 'Cama 160°' }],
  totalCentimos: 5000,
  estado: 'pagado',
  documentos: { boletosListos: [4], comprobanteListo: true },
}

function servicioFalso() {
  return {
    unViaje: vi.fn<Viajes['unViaje']>(async () => viaje),
    descargar: vi.fn<Viajes['descargar']>(async () => 'https://documentos.s3/boleto?firma'),
  }
}

async function montar(servicio: ReturnType<typeof servicioFalso>, deViaje: Viaje = viaje) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/mis-viajes', name: 'mis-viajes', component: vacia },
      { path: '/iniciar-sesion', name: 'iniciar-sesion', component: vacia },
    ],
  })
  await ruteador.push('/mis-viajes')
  const vista = mount(MisViajesDescargas, {
    props: { viaje: deViaje },
    global: { plugins: [ruteador], provide: { [llaveViajes as symbol]: servicio } },
  })
  return { vista, ruteador }
}

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('MisViajesDescargas', () => {
  it('baja el boleto del viaje con su código', async () => {
    const abrir = vi.spyOn(window.location, 'assign').mockImplementation(() => {})
    const servicio = servicioFalso()
    const { vista } = await montar(servicio)

    await vista.get('[data-test="descargar-boleto-4"]').trigger('click')
    await flushPromises()

    expect(servicio.descargar).toHaveBeenCalledWith('K7Q2MP', { archivo: 'boleto', asiento: 4 })
    expect(abrir).toHaveBeenCalledWith('https://documentos.s3/boleto?firma')
  })

  it('de un viaje anulado solo ofrece el comprobante', async () => {
    const { vista } = await montar(servicioFalso(), { ...viaje, estado: 'anulado' })

    expect(vista.find('[data-test="descargar-boleto-4"]').exists()).toBe(false)
    expect(vista.find('[data-test="descargar-comprobante"]').exists()).toBe(true)
  })

  it('mientras el boleto se prepara vuelve a leer el viaje y activa el botón cuando está listo', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    const servicio = servicioFalso()
    const { vista } = await montar(servicio, { ...viaje, documentos: { boletosListos: [], comprobanteListo: false } })
    expect(vista.get('[data-test="descargar-boleto-4"]').attributes('disabled')).toBeDefined()

    await vi.advanceTimersByTimeAsync(5000)
    await flushPromises()

    expect(servicio.unViaje).toHaveBeenCalledWith('K7Q2MP')
    expect(vista.get('[data-test="descargar-boleto-4"]').attributes('disabled')).toBeUndefined()
  })

  it('con la sesión vencida manda a iniciar sesión sin mostrar un error', async () => {
    const servicio = servicioFalso()
    servicio.descargar.mockRejectedValue(new SesionVencidaError())
    const { vista, ruteador } = await montar(servicio)

    await vista.get('[data-test="descargar-comprobante"]').trigger('click')
    await flushPromises()

    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
    expect(vista.find('[role="alert"]').exists()).toBe(false)
  })
})
