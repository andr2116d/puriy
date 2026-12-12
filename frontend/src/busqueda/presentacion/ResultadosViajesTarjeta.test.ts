import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import type { Viaje } from '../dominio/viaje'
import ResultadosViajesTarjeta from './ResultadosViajesTarjeta.vue'

const viaje: Viaje = {
  salidaId: 7,
  sube: { orden: 2, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora: new Date('2026-12-11T05:00:00-05:00') },
  baja: { orden: 3, ciudad: 'Chiclayo', terminal: 'Terminal Chiclayo', hora: new Date('2026-12-11T09:30:00-05:00') },
  duracionMinutos: 270,
  precioDesdeCentimos: 3400,
  servicios: [
    { tipoAsiento: 'Cama 140°', precioCentimos: 3400 },
    { tipoAsiento: 'Cama 160°', precioCentimos: 4300 },
  ],
  asientosLibres: 13,
}

const texto = (viajeMostrado: Viaje) =>
  mount(ResultadosViajesTarjeta, { props: { viaje: viajeMostrado } })
    .text()
    .replace(/\s+/g, ' ')

describe('ResultadosViajesTarjeta', () => {
  it('muestra la hora de salida y de llegada en la hora de Lima', () => {
    expect(texto(viaje)).toContain('05:00')
    expect(texto(viaje)).toContain('09:30')
  })

  it('muestra la duración en horas y minutos', () => {
    expect(texto(viaje)).toContain('4 h 30 min')
  })

  it('muestra la terminal de embarque', () => {
    expect(texto(viaje)).toContain('Embarque en Terminal Trujillo')
  })

  it('muestra el precio desde y el de cada servicio', () => {
    expect(texto(viaje)).toContain('Desde S/ 34.00')
    expect(texto(viaje)).toContain('Cama 140° S/ 34.00')
    expect(texto(viaje)).toContain('Cama 160° S/ 43.00')
  })

  it('muestra los asientos libres en el tramo', () => {
    expect(texto(viaje)).toContain('13 asientos libres')
    expect(texto({ ...viaje, asientosLibres: 1 })).toContain('1 asiento libre')
  })

  it('marca la llegada al día siguiente', () => {
    const deNoche = { ...viaje, baja: { ...viaje.baja, hora: new Date('2026-12-12T07:00:00-05:00') } }

    expect(texto(deNoche)).toContain('+1 día')
  })

  it('avisa que el viaje está agotado en lugar de mostrar cero asientos', () => {
    const agotado = texto({ ...viaje, asientosLibres: 0 })

    expect(agotado).toContain('Agotado')
    expect(agotado).not.toContain('0 asientos libres')
  })

  it('no lleva a elegir asientos de un viaje agotado', async () => {
    const ruteador = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:ruta(.*)', component: { template: '<div />' } }] })
    const montar = (asientosLibres: number) =>
      mount(ResultadosViajesTarjeta, {
        props: { viaje: { ...viaje, asientosLibres }, enlace: '/viajes/7' },
        global: { plugins: [ruteador] },
      })

    expect(montar(13).find('a').exists()).toBe(true)
    expect(montar(0).find('a').exists()).toBe(false)
  })
})
