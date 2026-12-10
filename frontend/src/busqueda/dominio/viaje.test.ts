import { describe, expect, it } from 'vitest'

import { filtrarViajes, formatearDuracion, formatearSoles, ordenarViajes, tiposDeAsiento, type Viaje } from './viaje'

function viaje(salidaId: number, sube: string, minutos: number, servicios: Viaje['servicios']): Viaje {
  const hora = new Date(sube)
  return {
    salidaId,
    sube: { orden: 1, ciudad: 'Lima', terminal: 'Terminal Lima', hora },
    baja: { orden: 2, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora: new Date(hora.getTime() + minutos * 60_000) },
    duracionMinutos: minutos,
    precioDesdeCentimos: Math.min(...servicios.map((s) => s.precioCentimos)),
    servicios,
    asientosLibres: 30,
  }
}

const madrugada = viaje(1, '2026-12-11T06:30:00-05:00', 600, [{ tipoAsiento: 'Semicama', precioCentimos: 6000 }])
const tarde = viaje(2, '2026-12-11T15:00:00-05:00', 540, [
  { tipoAsiento: 'Cama 140°', precioCentimos: 7600 },
  { tipoAsiento: 'Cama 160°', precioCentimos: 9700 },
])
const noche = viaje(3, '2026-12-11T21:00:00-05:00', 560, [{ tipoAsiento: 'Semicama', precioCentimos: 5400 }])
const viajes = [madrugada, tarde, noche]

const ids = (lista: Viaje[]) => lista.map((v) => v.salidaId)

describe('ordenarViajes', () => {
  it('por hora de salida', () => {
    expect(ids(ordenarViajes([noche, madrugada, tarde], 'hora'))).toEqual([1, 2, 3])
  })

  it('por precio, primero el más barato', () => {
    expect(ids(ordenarViajes(viajes, 'precio'))).toEqual([3, 1, 2])
  })

  it('por duración, primero el más corto', () => {
    expect(ids(ordenarViajes(viajes, 'duracion'))).toEqual([2, 3, 1])
  })

  it('no cambia la lista que recibe', () => {
    const lista = [noche, madrugada]
    ordenarViajes(lista, 'hora')
    expect(ids(lista)).toEqual([3, 1])
  })
})

describe('filtrarViajes', () => {
  it('deja solo los que tienen ese tipo de asiento', () => {
    expect(ids(filtrarViajes(viajes, { tipoAsiento: 'Cama 160°' }))).toEqual([2])
  })

  it('separa de día y de noche desde las 18:00 de Lima', () => {
    expect(ids(filtrarViajes(viajes, { franja: 'dia' }))).toEqual([1, 2])
    expect(ids(filtrarViajes(viajes, { franja: 'noche' }))).toEqual([3])
  })

  it('combina los dos filtros', () => {
    expect(ids(filtrarViajes(viajes, { tipoAsiento: 'Semicama', franja: 'noche' }))).toEqual([3])
  })

  it('sin filtros deja todos', () => {
    expect(ids(filtrarViajes(viajes, {}))).toEqual([1, 2, 3])
  })
})

describe('tiposDeAsiento', () => {
  it('lista cada tipo una vez y en orden alfabético', () => {
    expect(tiposDeAsiento(viajes)).toEqual(['Cama 140°', 'Cama 160°', 'Semicama'])
  })
})

describe('formatearSoles', () => {
  it('muestra los céntimos como soles', () => {
    expect(formatearSoles(4500).replace(/\s/g, ' ')).toBe('S/ 45.00')
  })
})

describe('formatearDuracion', () => {
  it.each([
    [45, '45 min'],
    [120, '2 h'],
    [545, '9 h 5 min'],
  ])('%i minutos se leen como %s', (minutos, texto) => {
    expect(formatearDuracion(minutos)).toBe(texto)
  })
})
