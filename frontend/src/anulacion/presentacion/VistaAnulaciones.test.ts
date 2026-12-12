import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import { ReservaRechazadaError } from '../../reserva/dominio/errores'
import type { Anulaciones } from '../aplicacion/anulaciones'
import type { VentaPorAnular } from '../dominio/anulacion'
import { llaveAnulaciones } from './llaveAnulaciones'
import VistaAnulaciones from './VistaAnulaciones.vue'

const porAnular: VentaPorAnular = {
  id: 'v-1',
  codigo: 'K7Q2MP',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: new Date('2027-01-11T01:00:00Z'),
  asientos: [7, 8],
  totalCentimos: 9000,
  vendidaEn: new Date('2027-01-10T13:00:00Z'),
  canal: 'terminal',
  medio: 'efectivo',
  terminal: 'Terminal Lima',
  embarcada: false,
}
const anulada: VentaPorAnular = {
  ...porAnular,
  anulacion: { motivo: 'venta repetida', hechaEn: new Date('2027-01-10T14:00:00Z'), devolucion: 'en_caja' },
}

function anulacionesFalsas(venta = porAnular) {
  return {
    buscar: vi.fn<Anulaciones['buscar']>(async () => venta),
    anular: vi.fn<Anulaciones['anular']>(async () => 'en_caja'),
  }
}

async function montar(anulaciones: ReturnType<typeof anulacionesFalsas>) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/iniciar-sesion', name: 'iniciar-sesion', component: vacia },
      { path: '/anulaciones', name: 'anulaciones', component: vacia },
    ],
  })
  await ruteador.push('/anulaciones')
  const vista = mount(VistaAnulaciones, {
    global: { plugins: [ruteador], provide: { [llaveAnulaciones as symbol]: anulaciones }, stubs: { EncabezadoSitio: true } },
  })
  return { vista, ruteador }
}

type Vista = Awaited<ReturnType<typeof montar>>['vista']
const texto = (vista: Vista, selector: string) => vista.get(selector).text().replace(/\s+/g, ' ')

async function enviar(vista: Vista, formulario: string) {
  await vista.get(`[data-test="${formulario}"]`).trigger('submit')
  await flushPromises()
}

async function buscar(vista: Vista, codigo = 'k7q2mp') {
  await vista.get('[data-test="codigo"]').setValue(codigo)
  await enviar(vista, 'buscar')
}

describe('VistaAnulaciones al buscar', () => {
  it('muestra el viaje, los asientos y cómo se pagó', async () => {
    const { vista } = await montar(anulacionesFalsas())

    await buscar(vista)

    for (const parte of ['K7Q2MP', 'Vigente', 'Lima', 'Trujillo', '7, 8', 'S/ 90.00', 'Efectivo', 'Terminal Lima']) {
      expect(texto(vista, '[data-test="venta"]')).toContain(parte)
    }
    expect(texto(vista, '[data-test="confirmar"]')).toBe('Anular y devolver S/ 90.00')
  })

  it('no pide a la API un código incompleto', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)

    await buscar(vista, 'K7')

    expect(anulaciones.buscar).not.toHaveBeenCalled()
    expect(vista.text()).toContain('6 letras o números')
  })

  it('dice en el campo que el código no existe y quita la venta anterior', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)
    await buscar(vista)
    anulaciones.buscar.mockRejectedValue(new ReservaRechazadaError('venta-no-existe', 'La venta no existe.'))

    await buscar(vista, 'ZZZZZZ')

    expect(vista.text()).toContain('No hay ninguna venta con ese código.')
    expect(vista.find('[data-test="venta"]').exists()).toBe(false)
  })

  it('una venta ya anulada muestra su registro y no deja anularla', async () => {
    const { vista } = await montar(anulacionesFalsas(anulada))

    await buscar(vista)

    expect(texto(vista, '[data-test="registro"]')).toContain('venta repetida')
    expect(vista.find('[data-test="anular"]').exists()).toBe(false)
  })

  it('una venta embarcada explica por qué no se anula', async () => {
    const { vista } = await montar(anulacionesFalsas({ ...porAnular, embarcada: true }))

    await buscar(vista)

    expect(texto(vista, '[data-test="embarcada"]')).toContain('ya embarcó')
    expect(vista.find('[data-test="anular"]').exists()).toBe(false)
  })

  it('pide iniciar sesión de nuevo si la sesión terminó', async () => {
    const anulaciones = anulacionesFalsas()
    anulaciones.buscar.mockRejectedValue(new SesionVencidaError())
    const { vista, ruteador } = await montar(anulaciones)

    await buscar(vista)

    expect(ruteador.currentRoute.value.fullPath).toBe('/iniciar-sesion?volver=/anulaciones')
  })
})

describe('VistaAnulaciones al anular', () => {
  it('exige el motivo', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)
    await buscar(vista)

    await enviar(vista, 'anular')

    expect(anulaciones.anular).not.toHaveBeenCalled()
    expect(vista.text()).toContain('Escribe por qué se anula')
  })

  it('anula con un motivo frecuente y dice qué hacer con el dinero', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)
    await buscar(vista)

    await vista.get('[data-test="motivo-frecuente"]').trigger('click')
    await enviar(vista, 'anular')

    expect(anulaciones.anular).toHaveBeenCalledWith(porAnular, 'El pasajero no viaja')
    expect(texto(vista, '[data-test="registro"]')).toContain('Entrega S/ 90.00 en efectivo')
    expect(texto(vista, '[data-test="estado"]')).toBe('Anulada')

    await vista.get('[data-test="buscar-otra"]').trigger('click')
    expect(vista.find('[data-test="venta"]').exists()).toBe(false)
    expect(vista.get<HTMLInputElement>('[data-test="codigo"]').element.value).toBe('')
  })

  it('si otra persona la anuló antes, muestra el registro que quedó', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)
    await buscar(vista)
    anulaciones.anular.mockRejectedValue(new ReservaRechazadaError('venta-anulada', 'La venta ya se anuló.'))
    anulaciones.buscar.mockResolvedValue(anulada)

    await vista.get('[data-test="motivo"]').setValue('no viaja')
    await enviar(vista, 'anular')

    expect(texto(vista, '[role="alert"]')).toBe('La venta ya se anuló.')
    expect(texto(vista, '[data-test="registro"]')).toContain('venta repetida')
  })

  it('si no hay una caja con efectivo, lo dice y conserva el motivo', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)
    await buscar(vista)
    anulaciones.anular.mockRejectedValue(new ReservaRechazadaError('sin-efectivo', 'No hay una caja abierta.'))

    await vista.get('[data-test="motivo"]').setValue('no viaja')
    await enviar(vista, 'anular')

    expect(texto(vista, '[data-test="anular"] [role="alert"]')).toBe('No hay una caja abierta.')
    expect(vista.get<HTMLInputElement>('[data-test="motivo"]').element.value).toBe('no viaja')
  })

  it('no la manda dos veces si se pulsa dos veces', async () => {
    const anulaciones = anulacionesFalsas()
    const { vista } = await montar(anulaciones)
    await buscar(vista)
    await vista.get('[data-test="motivo"]').setValue('no viaja')

    void vista.get('[data-test="anular"]').trigger('submit')
    await enviar(vista, 'anular')

    expect(anulaciones.anular).toHaveBeenCalledTimes(1)
  })
})
