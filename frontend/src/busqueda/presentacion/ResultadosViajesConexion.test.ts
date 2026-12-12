import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { Conexion, Viaje } from '../dominio/viaje'
import ResultadosViajesConexion from './ResultadosViajesConexion.vue'

function tramo(salidaId: number, origen: string, destino: string, sube: string, baja: string): Viaje {
  return {
    salidaId,
    sube: { orden: 1, ciudad: origen, terminal: `Terminal ${origen}`, hora: new Date(`${sube}-05:00`) },
    baja: { orden: 2, ciudad: destino, terminal: `Terminal ${destino}`, hora: new Date(`${baja}-05:00`) },
    duracionMinutos: 0,
    precioDesdeCentimos: 5000,
    servicios: [{ tipoAsiento: 'Semicama', precioCentimos: 5000 }],
    asientosLibres: 8,
  }
}

const conexion: Conexion = {
  primero: tramo(1, 'Huaraz', 'Lima', '2026-12-11T08:00:00', '2026-12-11T16:00:00'),
  segundo: tramo(2, 'Lima', 'Ica', '2026-12-11T17:30:00', '2026-12-11T22:30:00'),
  esperaMinutos: 90,
  duracionMinutos: 870,
  precioDesdeCentimos: 10000,
}

const texto = () =>
  mount(ResultadosViajesConexion, { props: { conexion } })
    .text()
    .replace(/\s+/g, ' ')

describe('ResultadosViajesConexion', () => {
  it('muestra la salida del primer bus y la llegada del segundo', () => {
    expect(texto()).toContain('08:00')
    expect(texto()).toContain('22:30')
  })

  it('marca que llega dos días después', () => {
    const deNoche = { ...conexion, segundo: { ...conexion.segundo, baja: { ...conexion.segundo.baja, hora: new Date('2026-12-13T01:00:00-05:00') } } }

    expect(mount(ResultadosViajesConexion, { props: { conexion: deNoche } }).text()).toContain('+2 días')
  })

  it('muestra dónde es el cambio y cuánto se espera', () => {
    expect(texto()).toContain('Cambio en Lima')
    expect(texto()).toContain('1 h 30 min de espera')
  })

  it('muestra la duración total y el precio desde de los dos tramos', () => {
    expect(texto()).toContain('14 h 30 min')
    expect(texto()).toContain('Desde S/ 100.00')
  })

  it('muestra la terminal de cada embarque', () => {
    expect(texto()).toContain('Terminal Huaraz')
    expect(texto()).toContain('Terminal Lima')
  })
})
