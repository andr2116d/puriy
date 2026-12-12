import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, type Pinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import type { Reserva } from '../aplicacion/reserva'
import { ReservaRechazadaError } from '../dominio/errores'
import type { Persona } from '../dominio/viajeros'
import { llavePasajeros } from './llavePasajeros'
import { llaveReserva } from './llaveReserva'
import VistaPasajeros from './VistaPasajeros.vue'

function reservaFalsa(asientos = [3, 4]) {
  return {
    compraEnCurso: vi.fn<Reserva['compraEnCurso']>(async () =>
      asientos.length ? { id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 120, asientos } : null,
    ),
    guardarViajeros: vi.fn<Reserva['guardarViajeros']>(async () => {}),
  }
}

const anaTorres: Persona = {
  tipoDocumento: 'CE',
  numeroDocumento: 'AB1234567',
  nombres: 'Ana',
  apellidos: 'Torres',
  fechaNacimiento: '1990-03-02',
}
const beto: Persona = { tipoDocumento: 'DNI', numeroDocumento: '40000001', nombres: 'Beto', apellidos: 'Ruiz', fechaNacimiento: '1985-07-20' }

async function montar(
  reserva: ReturnType<typeof reservaFalsa>,
  pinia: Pinia = createPinia(),
  frecuentes: () => Promise<Persona[]> = async () => [],
) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/viajes/:salida/asientos', name: 'asientos', component: vacia },
      { path: '/viajes/:salida/pasajeros', name: 'pasajeros', component: vacia },
      { path: '/viajes/:salida/pago', name: 'pago', component: vacia },
    ],
  })
  await ruteador.push('/viajes/7/pasajeros?fecha=2026-12-11&tramo=ida&sube=1&baja=2&elegido=Cama')
  const vista = mount(VistaPasajeros, {
    global: {
      plugins: [ruteador, pinia],
      provide: { [llavePasajeros as symbol]: { frecuentes }, [llaveReserva as symbol]: reserva, [llaveAcceso as symbol]: {} },
      stubs: { EncabezadoSitio: true },
    },
  })
  await flushPromises()
  return vista
}

type Vista = Awaited<ReturnType<typeof montar>>
const escribir = (vista: Vista, campo: string, valor: string) => vista.get(`[name="${campo}"]`).setValue(valor)
const texto = (vista: Vista) => vista.text().replace(/\s+/g, ' ')
const enviar = async (vista: Vista) => {
  await vista.get('form').trigger('submit')
  await flushPromises()
}

async function llenar(vista: Vista) {
  for (const [i, numero] of ['45678912', '40000001'].entries()) {
    await escribir(vista, `pasajeros.${i}.numeroDocumento`, numero)
    await escribir(vista, `pasajeros.${i}.nombres`, 'Ana')
    await escribir(vista, `pasajeros.${i}.apellidos`, 'Quispe')
    await escribir(vista, `pasajeros.${i}.fechaNacimiento`, '1990-03-02')
  }
  await escribir(vista, 'contacto.correo', 'ana@correo.test')
  await escribir(vista, 'contacto.celular', '987654321')
  await escribir(vista, 'contacto.numeroDocumento', '45678912')
}

beforeEach(() => vi.useFakeTimers({ now: new Date('2026-12-10T12:00:00-05:00') }))
afterEach(() => vi.useRealTimers())

describe('VistaPasajeros', () => {
  it('pide los datos de cada asiento apartado', async () => {
    const vista = await montar(reservaFalsa())

    expect(texto(vista)).toContain('Asiento 3')
    expect(texto(vista)).toContain('Asiento 4')
  })

  it('marca lo que falta y no envía nada', async () => {
    const reserva = reservaFalsa()
    const vista = await montar(reserva)

    await enviar(vista)

    expect(texto(vista)).toContain('El DNI debe tener 8 dígitos.')
    expect(reserva.guardarViajeros).not.toHaveBeenCalled()
  })

  it('guarda cada pasajero en su asiento', async () => {
    const reserva = reservaFalsa()
    const vista = await montar(reserva)
    await llenar(vista)

    await enviar(vista)

    expect(reserva.guardarViajeros).toHaveBeenCalledWith(
      { salidaId: 7, origen: 1, destino: 2 },
      expect.objectContaining({
        factura: false,
        contacto: { correo: 'ana@correo.test', celular: '987654321', tipoDocumento: 'DNI', numeroDocumento: '45678912' },
        pasajeros: [expect.objectContaining({ asiento: 3, numeroDocumento: '45678912' }), expect.objectContaining({ asiento: 4 })],
      }),
    )
    expect(texto(vista)).toContain('Tus datos quedaron guardados')
    expect(vista.get('[data-test="ir-al-pago"]').attributes('href')).toContain('/viajes/7/pago')
  })

  describe('pasajeros frecuentes', () => {
    const botones = (vista: Vista, formulario: number) => vista.findAll('fieldset')[formulario]!.findAll('[data-test="pasajero-frecuente"]')
    const valor = (vista: Vista, campo: string) => (vista.get(`[name="${campo}"]`).element as HTMLInputElement).value

    it('elegir a Ana Torres llena su documento, sus nombres y su fecha de nacimiento', async () => {
      const vista = await montar(reservaFalsa(), undefined, async () => [anaTorres, beto])

      await botones(vista, 0)[0]!.trigger('click')

      expect(valor(vista, 'pasajeros.0.tipoDocumento')).toBe('CE')
      expect(valor(vista, 'pasajeros.0.numeroDocumento')).toBe('AB1234567')
      expect(valor(vista, 'pasajeros.0.nombres')).toBe('Ana')
      expect(valor(vista, 'pasajeros.0.apellidos')).toBe('Torres')
      expect(valor(vista, 'pasajeros.0.fechaNacimiento')).toBe('1990-03-02')
      expect(botones(vista, 0)[0]!.attributes('aria-pressed')).toBe('true')
    })

    it('no ofrece en otro asiento a quien ya tiene uno', async () => {
      const vista = await montar(reservaFalsa(), undefined, async () => [anaTorres, beto])

      await botones(vista, 0)[0]!.trigger('click')

      expect(botones(vista, 1).map((boton) => boton.text())).toEqual([expect.stringContaining('Beto Ruiz')])
    })

    it('corregir un dato no cambia a la persona guardada para otro asiento', async () => {
      const vista = await montar(reservaFalsa(), undefined, async () => [anaTorres])
      await botones(vista, 0)[0]!.trigger('click')

      await escribir(vista, 'pasajeros.0.nombres', 'Ana María')

      expect(anaTorres.nombres).toBe('Ana')
      expect(botones(vista, 0)[0]!.text()).toContain('Ana Torres')
    })

    it('muestra el documento tapado', async () => {
      const vista = await montar(reservaFalsa(), undefined, async () => [anaTorres])

      expect(botones(vista, 0)[0]!.text()).toContain('•••• 4567')
      expect(botones(vista, 0)[0]!.text()).not.toContain('AB1234567')
    })

    it('si no cargan, la compra sigue igual', async () => {
      const vista = await montar(reservaFalsa(), undefined, async () => {
        throw new Error('caída')
      })

      expect(texto(vista)).not.toContain('pasajero frecuente')
      expect(vista.find('[name="pasajeros.0.nombres"]').exists()).toBe(true)
    })
  })

  it('avisa lo que debe llevar un menor de edad', async () => {
    const vista = await montar(reservaFalsa())

    await escribir(vista, 'pasajeros.0.fechaNacimiento', '2011-12-01')

    expect(texto(vista)).toContain('autorización notarial')
  })

  it('para factura pide el RUC y confirmar la razón social', async () => {
    const reserva = reservaFalsa()
    const vista = await montar(reserva)
    await llenar(vista)
    await vista.get('[data-test="factura"]').setValue()
    await escribir(vista, 'ruc', '20123456789')

    await enviar(vista)
    expect(reserva.guardarViajeros).not.toHaveBeenCalled()
    await vista.get('[data-test="confirmar-razon-social"]').setValue(true)
    await enviar(vista)

    expect(reserva.guardarViajeros).toHaveBeenCalledOnce()
  })

  it('muestra el rechazo de la API', async () => {
    const reserva = reservaFalsa()
    reserva.guardarViajeros.mockRejectedValue(
      new ReservaRechazadaError('documento-repetido', 'Esta persona ya tiene un asiento en este viaje.'),
    )
    const vista = await montar(reserva)
    await llenar(vista)

    await enviar(vista)

    expect(vista.get('[role="alert"]').text()).toBe('Esta persona ya tiene un asiento en este viaje.')
  })

  it('pide el documento de quien compra con su propio tipo', async () => {
    const reserva = reservaFalsa()
    const vista = await montar(reserva)
    await llenar(vista)
    await vista.get('[name="contacto.tipoDocumento"]').setValue('PAS')
    await escribir(vista, 'contacto.numeroDocumento', 'AB12')

    await enviar(vista)

    expect(texto(vista)).toContain('El pasaporte debe tener de 6 a 12 letras o números.')
    expect(reserva.guardarViajeros).not.toHaveBeenCalled()
  })

  it('avisa cuando ese correo o documento ya tiene compras en curso', async () => {
    const reserva = reservaFalsa()
    reserva.guardarViajeros.mockRejectedValue(
      new ReservaRechazadaError('demasiadas-compras', 'Ya tienes 2 compras con asientos apartados. Termina o suelta una para seguir.'),
    )
    const vista = await montar(reserva)
    await llenar(vista)

    await enviar(vista)

    expect(vista.get('[role="alert"]').text()).toContain('Ya tienes 2 compras con asientos apartados')
    expect(texto(vista)).not.toContain('Tus asientos se liberaron')
  })

  it('al vencer los apartados pide elegir de nuevo sin borrar lo escrito', async () => {
    const pinia = createPinia()
    const vista = await montar(reservaFalsa(), pinia)
    await llenar(vista)

    await vi.advanceTimersByTimeAsync(121_000)

    expect(texto(vista)).toContain('Tus asientos se liberaron')
    expect(vista.get<HTMLInputElement>('[name="pasajeros.0.nombres"]').element.value).toBe('Ana')
    vista.unmount()
    const deNuevo = await montar(reservaFalsa([8, 9]), pinia)
    expect(deNuevo.get<HTMLInputElement>('[name="pasajeros.1.numeroDocumento"]').element.value).toBe('40000001')
  })

  it('sin asientos apartados manda a elegirlos', async () => {
    const vista = await montar(reservaFalsa([]))

    expect(texto(vista)).toContain('Tus asientos se liberaron')
    expect(vista.find('form').exists()).toBe(false)
  })
})
