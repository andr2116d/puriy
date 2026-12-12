import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import { llaveBusqueda } from '../../busqueda/presentacion/llaveBusqueda'
import type { Busqueda } from '../../busqueda/aplicacion/busqueda'
import type { Enlaces } from '../aplicacion/enlace'
import { ReservaRechazadaError } from '../dominio/errores'
import type { Pago } from '../dominio/pago'
import { llaveEnlaces } from './llaveEnlaces'
import VistaEnlace from './VistaEnlace.vue'

const porPagar: Pago = { estado: 'pendiente', totalCentimos: 4500, asientos: [{ numero: 3, precioCentimos: 4500 }] }
const enlace = { compra: 'c-1', secreto: 'secreto-del-correo' }
const parada = (ciudad: string, hora: string) => ({ orden: 1, ciudad, terminal: `Terminal ${ciudad}`, hora: new Date(hora) })

function enlacesFalsos(pago: Pago = porPagar) {
  return {
    compraEnCurso: vi.fn<Enlaces['compraEnCurso']>(async () => ({
      id: 'c-1',
      viaje: { salidaId: 7, origen: 1, destino: 2 },
      segundosRestantes: 900,
      asientos: [3],
    })),
    resumenPago: vi.fn<Enlaces['resumenPago']>(async () => pago),
    pagar: vi.fn<Enlaces['pagar']>(async () => ({ ...porPagar, estado: 'aprobado', codigo: 'K7Q2MP' })),
  }
}

async function montar(enlaces: ReturnType<typeof enlacesFalsos>, direccion = '/pagar/c-1#secreto-del-correo', servicios?: Busqueda['servicios']) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'inicio', component: vacia },
      { path: '/mis-compras', name: 'mis-compras', component: vacia },
      { path: '/pagar/:compra', component: vacia },
    ],
  })
  await ruteador.push(direccion)
  const busqueda = {
    servicios: servicios ?? (async () => ({ sube: parada('Lima', '2027-01-10T13:00:00Z'), baja: parada('Trujillo', '2027-01-10T22:00:00Z') })),
  }
  const vista = mount(VistaEnlace, {
    global: {
      plugins: [ruteador],
      provide: { [llaveEnlaces as symbol]: enlaces, [llaveBusqueda as symbol]: busqueda },
      stubs: { EncabezadoSitio: true },
    },
  })
  await flushPromises()
  return vista
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('VistaEnlace', () => {
  it('muestra el viaje, los asientos y cuánto tiempo queda', async () => {
    const vista = await montar(enlacesFalsos())

    expect(vista.text()).toContain('Trujillo')
    expect(vista.text()).toContain('Asiento 3')
    expect(vista.get('[role="timer"]').text()).toBe('15:00')
  })

  it('paga con el secreto de la dirección y muestra el código', async () => {
    const enlaces = enlacesFalsos()
    const vista = await montar(enlaces)

    await vista.get('form').trigger('submit')
    await flushPromises()

    expect(enlaces.pagar).toHaveBeenCalledWith(enlace, 'tkn_prueba_aprobada')
    expect(vista.get('[data-test="codigo"]').text()).toBe('K7Q2MP')
    expect(vista.find('form').exists()).toBe(false)
  })

  it('al pasar los 15 minutos dice que venció y ya no deja pagar', async () => {
    const vista = await montar(enlacesFalsos())

    await vi.advanceTimersByTimeAsync(901_000)

    expect(vista.text()).toContain('Este enlace ya venció')
    expect(vista.find('form').exists()).toBe(false)
  })

  it('un enlace vencido no ofrece pagar', async () => {
    const enlaces = enlacesFalsos()
    enlaces.compraEnCurso.mockResolvedValue(null)
    enlaces.resumenPago.mockRejectedValue(new ReservaRechazadaError('compra-vencida', 'Se liberaron.'))

    expect((await montar(enlaces)).text()).toContain('Este enlace ya venció')
  })

  it('un enlace ya pagado muestra su código otra vez', async () => {
    const enlaces = enlacesFalsos({ ...porPagar, estado: 'aprobado', codigo: 'K7Q2MP' })
    enlaces.compraEnCurso.mockResolvedValue(null)

    expect((await montar(enlaces)).get('[data-test="codigo"]').text()).toBe('K7Q2MP')
  })

  it('sin el secreto no consulta nada y pide abrir el enlace completo', async () => {
    const enlaces = enlacesFalsos()
    const vista = await montar(enlaces, '/pagar/c-1')

    expect(vista.text()).toContain('incompleto')
    expect(enlaces.resumenPago).not.toHaveBeenCalled()
  })

  it('se puede pagar aunque el viaje no cargue', async () => {
    const vista = await montar(enlacesFalsos(), undefined, async () => Promise.reject(new Error('sin conexión')))

    expect(vista.find('form').exists()).toBe(true)
  })

  it('si no hay conexión deja volver a intentar', async () => {
    const enlaces = enlacesFalsos()
    enlaces.resumenPago.mockRejectedValueOnce(new Error('sin conexión'))
    const vista = await montar(enlaces)

    await vista.get('button').trigger('click')
    await flushPromises()

    expect(vista.find('form').exists()).toBe(true)
  })
})
