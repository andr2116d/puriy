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
  asientos: [4, 5],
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

  it('nombra los asientos en singular o plural', () => {
    expect(montar({ asientos: [7] }).text()).toContain('Asiento 7')
    expect(montar().text()).toContain('Asientos 4 y 5')
  })

  it.each([
    ['pagado', 'Confirmado'],
    ['embarcado', 'Embarcado'],
    ['anulado', 'Anulado'],
  ] as const)('dice el estado %s con palabras: %s', (estado, palabra) => {
    expect(montar({ estado }).find('[data-test="estado"]').text()).toBe(palabra)
  })
})
