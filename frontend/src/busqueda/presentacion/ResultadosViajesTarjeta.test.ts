import { describe, expect, it } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'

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

const montar = (viajeMostrado: Viaje) =>
  mount(ResultadosViajesTarjeta, { props: { viaje: viajeMostrado }, global: { stubs: { RouterLink: RouterLinkStub } } })

const texto = (viajeMostrado: Viaje) =>
  montar(viajeMostrado)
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

  it('lleva al mapa de asientos del tramo del pasajero', () => {
    expect(montar(viaje).getComponent(RouterLinkStub).props('to')).toEqual({
      name: 'asientos',
      params: { salidaId: 7 },
      query: { origen: 2, destino: 3, de: 'Trujillo', a: 'Chiclayo' },
    })
  })

  it('no deja elegir asientos si no queda ninguno', () => {
    const lleno = montar({ ...viaje, asientosLibres: 0 })

    expect(lleno.findComponent(RouterLinkStub).exists()).toBe(false)
    expect(lleno.text()).toContain('Agotado')
  })
})
