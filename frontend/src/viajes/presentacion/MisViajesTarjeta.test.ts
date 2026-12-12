import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import { formatearSalida } from '../../reserva/dominio/consulta'
import type { Viaje } from '../dominio/viaje'
import MisViajesTarjeta from './MisViajesTarjeta.vue'

const viaje: Viaje = {
  codigo: 'ABC123',
  origen: 'Lima',
  destino: 'Cusco',
  saleEn: new Date('2026-12-12T13:00:00Z'),
  terminal: 'Terminal Plaza Norte',
  asientos: [{ numero: 4, piso: 1, tipo: 'Cama 160°' }, { numero: 5, piso: 1, tipo: 'Cama 160°' }],
  totalCentimos: 18050,
  estado: 'pagado',
  documentos: { boletosListos: [], comprobanteListo: false },
}

function montar(cambios: Partial<Viaje> = {}) {
  return mount(MisViajesTarjeta, { props: { viaje: { ...viaje, ...cambios } } })
}

describe('MisViajesTarjeta', () => {
  it('muestra la ruta, el código y el total en soles con dos decimales', () => {
    const texto = montar().text()

    expect(texto).toContain('Lima')
    expect(texto).toContain('Cusco')
    expect(texto).toContain('ABC123')
    expect(texto).toContain(formatearSoles(18050))
    expect(formatearSoles(18050)).toContain('180.50')
  })

  it('muestra el día y la hora de salida en hora de Lima', () => {
    const texto = montar().text()

    expect(texto).toContain(formatearSalida(viaje.saleEn).dia)
    expect(texto).toContain('08:00')
  })

  it('un bus que sale a las 03:00 UTC figura a las 22:00 del día anterior', () => {
    const texto = montar({ saleEn: new Date('2026-12-12T03:00:00Z') }).text()

    expect(texto).toContain('22:00')
    expect(texto).toContain(formatearSalida(new Date('2026-12-11T12:00:00Z')).dia)
  })

  it('dice la terminal, y el piso y el tipo de cada asiento', () => {
    const vista = montar({
      asientos: [
        { numero: 4, piso: 1, tipo: 'Cama 160°' },
        { numero: 35, piso: 2, tipo: 'Semicama' },
      ],
    })

    expect(vista.find('[data-test="terminal"]').text()).toContain('Terminal Plaza Norte')
    expect(vista.findAll('[data-test="asiento"]').map((asiento) => asiento.text())).toEqual([
      'Asiento 4 · Piso 1 · Cama 160°',
      'Asiento 35 · Piso 2 · Semicama',
    ])
  })

  it('no inventa el piso de un asiento que el bus ya no tiene', () => {
    expect(montar({ asientos: [{ numero: 4, piso: 0, tipo: '' }] }).find('[data-test="asiento"]').text()).toBe('Asiento 4')
  })

  it('con el pago en revisión explica qué falta, en lugar del código', () => {
    const vista = montar({ codigo: '', estado: 'en_revision' })

    expect(vista.find('[data-test="en-revision"]').text()).toContain('Estamos confirmando tu pago')
    expect(vista.attributes('aria-label')).toBe('Viaje de Lima a Cusco')
  })

  it.each([
    ['pagado', 'Pagado'],
    ['en_revision', 'Pago en revisión'],
    ['embarcado', 'Embarcado'],
    ['anulado', 'Anulado'],
  ] as const)('dice el estado %s con palabras: %s', (estado, palabra) => {
    expect(montar({ estado }).find('[data-test="estado"]').text()).toBe(palabra)
  })
})
