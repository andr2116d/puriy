import { describe, expect, it } from 'vitest'

import {
  direccionCompleta,
  enlaceAlMapa,
  etapasDelRecorrido,
  fuentesDeFoto,
  textoParaPresentarse,
  type ParadaDelRecorrido,
} from './ficha'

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

describe('enlaceAlMapa', () => {
  const terminal = { nombre: 'Terminal Trujillo', ciudad: 'Trujillo', direccion: 'Av. España 2650', referencia: '' }

  it('busca la dirección de la terminal con su ciudad en el mapa', () => {
    const enlace = new URL(enlaceAlMapa(terminal) ?? '')

    expect(enlace.origin + enlace.pathname).toBe('https://www.google.com/maps/search/')
    expect(enlace.searchParams.get('api')).toBe('1')
    expect(enlace.searchParams.get('query')).toBe('Av. España 2650, Trujillo')
  })

  it('sin dirección no hay a dónde llevar al pasajero', () => {
    expect(enlaceAlMapa({ ...terminal, direccion: '  ' })).toBeNull()
  })
})

describe('fuentesDeFoto', () => {
  const origen = 'https://d123.cloudfront.net/fotos'

  it('ofrece cada versión con su ancho para que el navegador pida la del tamaño de la pantalla', () => {
    const fuentes = fuentesDeFoto({
      versiones: [
        { ancho: 800, url: `${origen}/800/buses/1/a.jpg` },
        { ancho: 400, url: `${origen}/400/buses/1/a.jpg` },
      ],
    })

    expect(fuentes).toEqual({
      srcset: `${origen}/400/buses/1/a.jpg 400w, ${origen}/800/buses/1/a.jpg 800w`,
      src: `${origen}/800/buses/1/a.jpg`,
    })
  })

  it('una foto sin versiones no se puede mostrar', () => {
    expect(fuentesDeFoto({ versiones: [] })).toBeNull()
  })
})

describe('direccionCompleta', () => {
  const terminal = { nombre: 'Terminal Trujillo', ciudad: 'Trujillo', direccion: 'Av. España 2650', referencia: '' }

  it('agrega la ciudad a la dirección', () => {
    expect(direccionCompleta(terminal)).toBe('Av. España 2650, Trujillo')
  })

  it('no repite la ciudad si la dirección ya termina con ella', () => {
    expect(direccionCompleta({ ...terminal, direccion: 'Av. España 2650, trujillo ' })).toBe('Av. España 2650, trujillo')
  })

  it('sin dirección no hay nada que mostrar', () => {
    expect(direccionCompleta({ ...terminal, direccion: ' ' })).toBe('')
  })

  it('el mapa busca la misma dirección que se muestra', () => {
    const enlace = new URL(enlaceAlMapa({ ...terminal, direccion: 'Av. España 2650, Trujillo' }) ?? '')

    expect(enlace.searchParams.get('query')).toBe('Av. España 2650, Trujillo')
  })
})
