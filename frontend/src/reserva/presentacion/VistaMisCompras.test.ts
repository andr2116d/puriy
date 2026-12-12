import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

import type { Consultas } from '../aplicacion/consultas'
import type { CompraHecha } from '../dominio/consulta'
import { ReservaRechazadaError } from '../dominio/errores'
import { llaveConsultas } from './llaveConsultas'
import VistaMisCompras from './VistaMisCompras.vue'

const hecha: CompraHecha = {
  codigo: 'K7Q2MP',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: new Date('2027-01-11T01:30:00Z'),
  asientos: [12, 13],
  totalCentimos: 9000,
  anulada: false,
  documentos: { boletosListos: [], comprobanteListo: false },
}

function consultasFalsas(respuesta: () => Promise<CompraHecha> = async () => hecha) {
  return {
    buscarCompra: vi.fn<Consultas['buscarCompra']>(respuesta),
    descargar: vi.fn<Consultas['descargar']>(async () => 'https://documentos.s3/boleto?firma'),
  }
}

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

async function montar(consultas: ReturnType<typeof consultasFalsas>) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'inicio', component: vacia },
      { path: '/mis-compras', name: 'mis-compras', component: vacia },
      { path: '/iniciar-sesion', name: 'iniciar-sesion', component: vacia },
    ],
  })
  await ruteador.push('/mis-compras')
  return mount(VistaMisCompras, {
    global: {
      plugins: [ruteador, createPinia()],
      provide: { [llaveConsultas as symbol]: consultas },
      stubs: { EncabezadoSitio: true },
    },
  })
}

type Vista = Awaited<ReturnType<typeof montar>>
const texto = (vista: Vista) => vista.text().replace(/\s+/g, ' ')

async function buscar(vista: Vista, codigo = 'k7q2mp', numero = '45678912') {
  await vista.get('[name="codigo"]').setValue(codigo)
  await vista.get('[name="consulta.numeroDocumento"]').setValue(numero)
  await vista.get('form').trigger('submit')
  await flushPromises()
}

describe('VistaMisCompras', () => {
  it('antes de buscar explica qué datos se necesitan', async () => {
    const vista = await montar(consultasFalsas())

    expect(texto(vista)).toContain('código de reserva')
    expect(vista.find('[data-test="boleto"]').exists()).toBe(false)
  })

  it('muestra la compra con su código, su viaje, sus asientos y su total', async () => {
    const consultas = consultasFalsas()
    const vista = await montar(consultas)

    await buscar(vista)

    expect(consultas.buscarCompra).toHaveBeenCalledWith({ codigo: 'k7q2mp', tipoDocumento: 'DNI', numeroDocumento: '45678912' })
    const boleto = vista.get('[data-test="boleto"]')
    expect(boleto.text().replace(/\s+/g, ' ')).toContain('K7Q2MP')
    expect(boleto.text()).toContain('Lima')
    expect(boleto.text()).toContain('Trujillo')
    expect(boleto.text()).toContain('domingo, 10 de enero de 2027')
    expect(boleto.text()).toContain('20:30')
    expect(boleto.text()).toContain('12 y 13')
    expect(boleto.text()).toMatch(/S\/\s?90\.00/)
    expect(boleto.text()).toContain('Confirmada')
  })

  it('marca una compra anulada', async () => {
    const vista = await montar(consultasFalsas(async () => ({ ...hecha, anulada: true, asientos: [12] })))

    await buscar(vista)

    expect(vista.get('[data-test="boleto"]').text()).toContain('Anulada')
    expect(vista.get('[data-test="boleto"]').text()).toContain('Asiento 12')
  })

  it('avisa cuando no hay una compra con ese código y documento', async () => {
    const vista = await montar(
      consultasFalsas(async () => {
        throw new ReservaRechazadaError('compra-no-encontrada', 'No encontramos una compra con ese código y documento.')
      }),
    )

    await buscar(vista)

    expect(vista.get('[role="alert"]').text()).toBe('No encontramos una compra con ese código y documento.')
    expect(vista.find('[data-test="boleto"]').exists()).toBe(false)
  })

  it('marca el campo mal escrito sin perder lo demás', async () => {
    const vista = await montar(
      consultasFalsas(async () => {
        throw new ReservaRechazadaError('consulta-invalida', 'El código de reserva tiene 6 letras o números.', 'codigo')
      }),
    )

    await buscar(vista, 'K7')

    expect(texto(vista)).toContain('El código de reserva tiene 6 letras o números.')
    expect(vista.get<HTMLInputElement>('[name="consulta.numeroDocumento"]').element.value).toBe('45678912')
  })

  it('si la conexión falla lo dice sin culpar a los datos', async () => {
    const vista = await montar(
      consultasFalsas(async () => {
        throw new TypeError('Failed to fetch')
      }),
    )

    await buscar(vista)

    expect(vista.get('[role="alert"]').text()).toContain('No pudimos conectarnos')
  })

  it('al buscar otra compra quita la anterior', async () => {
    let responder: (compra: CompraHecha) => void = () => {}
    const consultas = consultasFalsas()
    const vista = await montar(consultas)
    await buscar(vista)
    consultas.buscarCompra.mockImplementation(() => new Promise((resolver) => (responder = resolver)))

    await buscar(vista, 'ZZZZZZ')

    expect(vista.find('[data-test="boleto"]').exists()).toBe(false)
    expect(vista.get('[type="submit"]').attributes('aria-busy')).toBe('true')
    responder({ ...hecha, codigo: 'ZZZZZZ' })
    await flushPromises()
    expect(vista.get('[data-test="boleto"]').text()).toContain('ZZZZZZ')
  })

  it('baja el boleto listo con el código y el documento de la compra que se ve', async () => {
    const abrir = vi.spyOn(window.location, 'assign').mockImplementation(() => {})
    const consultas = consultasFalsas(async () => ({ ...hecha, documentos: { boletosListos: [12], comprobanteListo: true } }))
    const vista = await montar(consultas)
    await buscar(vista)
    await vista.get('[name="codigo"]').setValue('OTRO99')

    await vista.get('[data-test="descargar-boleto-12"]').trigger('click')
    await flushPromises()

    expect(consultas.descargar).toHaveBeenCalledWith(
      { codigo: 'k7q2mp', tipoDocumento: 'DNI', numeroDocumento: '45678912' },
      { archivo: 'boleto', asiento: 12 },
    )
    expect(abrir).toHaveBeenCalledWith('https://documentos.s3/boleto?firma')
  })

  it('una compra anulada solo ofrece el comprobante', async () => {
    const vista = await montar(consultasFalsas(async () => ({ ...hecha, anulada: true })))

    await buscar(vista)

    expect(vista.find('[data-test="descargar-boleto-12"]').exists()).toBe(false)
    expect(vista.find('[data-test="descargar-comprobante"]').exists()).toBe(true)
  })

  it('mientras el boleto se prepara vuelve a revisar la compra y activa el botón cuando está listo', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    const consultas = consultasFalsas()
    const vista = await montar(consultas)
    await buscar(vista)
    expect(vista.get('[data-test="descargar-boleto-12"]').attributes('disabled')).toBeDefined()
    consultas.buscarCompra.mockResolvedValue({ ...hecha, documentos: { boletosListos: [12, 13], comprobanteListo: true } })

    await vi.advanceTimersByTimeAsync(5000)
    await flushPromises()

    expect(consultas.buscarCompra).toHaveBeenCalledTimes(2)
    expect(consultas.buscarCompra).toHaveBeenLastCalledWith({ codigo: 'k7q2mp', tipoDocumento: 'DNI', numeroDocumento: '45678912' })
    expect(vista.get('[data-test="descargar-boleto-12"]').attributes('disabled')).toBeUndefined()
  })
})
