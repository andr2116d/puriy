import { describe, expect, it } from 'vitest'

import { comoSeDevuelve, conQueSePago, dondeSeVendio, errorDeCodigo, errorDeMotivo, resultadoDe, type VentaPorAnular } from './anulacion'

const venta: VentaPorAnular = {
  id: 'v-1',
  codigo: 'K7Q2MP',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: new Date('2027-01-11T01:00:00Z'),
  asientos: [7],
  totalCentimos: 4500,
  vendidaEn: new Date('2027-01-10T13:00:00Z'),
  canal: 'terminal',
  medio: 'efectivo',
  terminal: 'Terminal Lima',
  embarcada: false,
}
const limpio = (texto: string) => texto.replace(/\s+/g, ' ')

describe('anulacion', () => {
  it.each(['K7Q2MP', ' k7q2mp '])('acepta el código «%s»', (codigo) => expect(errorDeCodigo(codigo)).toBe(''))
  it.each(['', 'K7Q2', 'K7Q2MPX', 'K7Q-MP'])('rechaza el código «%s»', (codigo) => expect(errorDeCodigo(codigo)).toContain('6 letras o números'))

  it('el motivo no puede ser solo espacios', () => {
    expect(errorDeMotivo('   ')).toContain('Escribe por qué')
    expect(errorDeMotivo('no viaja')).toBe('')
  })

  it('dice dónde se vendió y con qué se pagó', () => {
    expect(dondeSeVendio(venta)).toBe('Terminal Lima')
    expect(dondeSeVendio({ ...venta, canal: 'telefono' })).toBe('Por teléfono')
    expect(dondeSeVendio({ ...venta, canal: 'web' })).toBe('En la web')
    expect(conQueSePago(venta)).toBe('Efectivo')
    expect(conQueSePago({ ...venta, medio: 'en_linea' })).toBe('Tarjeta o Yape en línea')
  })

  it.each([
    ['en_linea', 'medio con el que se pagó'],
    ['efectivo', 'caja abierta de Terminal Lima'],
    ['tarjeta', 'POS de Terminal Lima'],
    ['yape', 'Yape de Terminal Lima'],
  ] as const)('antes de anular adelanta cómo vuelve lo pagado con %s', (medio, quiere) => {
    expect(comoSeDevuelve({ ...venta, medio })).toContain(quiere)
  })

  it.each([
    ['devuelta', 'en_linea', 'Devolvimos S/ 45.00', 'banco'],
    ['pendiente', 'en_linea', 'Devolución pendiente', 'cada 5 minutos'],
    ['en_caja', 'efectivo', 'Entrega S/ 45.00 en efectivo', 'caja de Terminal Lima'],
    ['en_terminal', 'tarjeta', 'Falta devolver S/ 45.00', 'POS de Terminal Lima'],
    ['en_terminal', 'yape', 'Falta devolver S/ 45.00', 'Yape de Terminal Lima'],
  ] as const)('con la devolución %s de %s dice qué falta', (devolucion, medio, titulo, detalle) => {
    const resultado = resultadoDe({ ...venta, medio }, devolucion)
    expect(limpio(resultado.titulo)).toBe(titulo)
    expect(resultado.detalle).toContain(detalle)
  })
})
