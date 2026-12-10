import { describe, expect, it } from 'vitest'

import { etapasDelRecorrido, textoParaPresentarse, type ParadaDelRecorrido } from './ficha'

describe('textoParaPresentarse', () => {
  it('dice a qué hora presentarse en la terminal, en hora de Lima', () => {
    expect(textoParaPresentarse(new Date('2026-12-10T19:30:00-05:00'))).toBe('Preséntate a las 19:30')
  })

  it('usa dos cifras para la hora de la madrugada', () => {
    expect(textoParaPresentarse(new Date('2026-12-10T23:45:00-05:00'))).toBe('Preséntate a las 23:45')
    expect(textoParaPresentarse(new Date('2026-12-11T04:05:00-05:00'))).toBe('Preséntate a las 04:05')
  })
})

function parada(ciudad: string, marca: Partial<Pick<ParadaDelRecorrido, 'sube' | 'baja'>> = {}): ParadaDelRecorrido {
  return { orden: 0, ciudad, terminal: `Terminal ${ciudad}`, hora: new Date(0), sube: false, baja: false, ...marca }
}

describe('etapasDelRecorrido', () => {
  it('marca dónde sube y dónde baja el pasajero en un tramo dentro de la ruta', () => {
    const recorrido = [
      parada('Lima'),
      parada('Chimbote'),
      parada('Trujillo', { sube: true }),
      parada('Pacasmayo'),
      parada('Chiclayo', { baja: true }),
      parada('Piura'),
      parada('Tumbes'),
    ]

    expect(etapasDelRecorrido(recorrido).map(({ ciudad, etapa, marca }) => [ciudad, etapa, marca])).toEqual([
      ['Lima', 'antes', ''],
      ['Chimbote', 'antes', ''],
      ['Trujillo', 'sube', 'Subes aquí'],
      ['Pacasmayo', 'viaja', ''],
      ['Chiclayo', 'baja', 'Bajas aquí'],
      ['Piura', 'despues', ''],
      ['Tumbes', 'despues', ''],
    ])
  })

  it('sin paradas en medio, sube en la primera y baja en la última', () => {
    const etapas = etapasDelRecorrido([parada('Lima', { sube: true }), parada('Trujillo', { baja: true })])

    expect(etapas.map(({ etapa }) => etapa)).toEqual(['sube', 'baja'])
  })
})
