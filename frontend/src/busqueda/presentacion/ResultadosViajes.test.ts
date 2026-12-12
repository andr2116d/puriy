import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { Viaje } from '../dominio/viaje'
import ResultadosViajes from './ResultadosViajes.vue'

function viaje(salidaId: number, sale: string, minutos: number, servicios: [string, number][]): Viaje {
  const hora = new Date(`2026-12-11T${sale}:00-05:00`)
  return {
    salidaId,
    sube: { orden: 1, ciudad: 'Lima', terminal: 'Terminal Lima', hora },
    baja: { orden: 2, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora: new Date(hora.getTime() + minutos * 60_000) },
    duracionMinutos: minutos,
    precioDesdeCentimos: Math.min(...servicios.map(([, precio]) => precio)),
    servicios: servicios.map(([tipoAsiento, precioCentimos]) => ({ tipoAsiento, precioCentimos })),
    asientosLibres: 20,
  }
}

const viajes = [
  viaje(1, '08:00', 540, [['Cama 160°', 9000]]),
  viaje(2, '13:00', 600, [['Cama 140°', 5000]]),
  viaje(3, '21:00', 520, [['Cama 140°', 7000], ['Cama 160°', 8000]]),
]

const ids = (resultados: ReturnType<typeof mount>) =>
  resultados.findAll('[data-salida]').map((tarjeta) => Number(tarjeta.attributes('data-salida')))

describe('ResultadosViajes', () => {
  it('sale ordenado por hora', () => {
    expect(ids(mount(ResultadosViajes, { props: { viajes } }))).toEqual([1, 2, 3])
  })

  it('al ordenar por precio el primero es el más barato', async () => {
    const resultados = mount(ResultadosViajes, { props: { viajes } })

    await resultados.get('[data-test="orden"]').setValue('precio')

    expect(ids(resultados)).toEqual([2, 3, 1])
  })

  it('ordena por duración', async () => {
    const resultados = mount(ResultadosViajes, { props: { viajes } })

    await resultados.get('[data-test="orden"]').setValue('duracion')

    expect(ids(resultados)).toEqual([3, 1, 2])
  })

  it('al filtrar Cama 160° solo quedan los viajes con ese servicio', async () => {
    const resultados = mount(ResultadosViajes, { props: { viajes } })

    await resultados.get('input[value="Cama 160°"]').setValue(true)

    expect(ids(resultados)).toEqual([1, 3])
    expect(resultados.text()).toContain('2 viajes')
  })

  it('filtra por franja horaria', async () => {
    const resultados = mount(ResultadosViajes, { props: { viajes } })

    await resultados.get('input[value="noche"]').setValue(true)

    expect(ids(resultados)).toEqual([3])
  })

  it('si los filtros dejan la lista vacía, deja quitarlos', async () => {
    const resultados = mount(ResultadosViajes, { props: { viajes: [viajes[0]!] } })
    await resultados.get('input[value="noche"]').setValue(true)
    expect(ids(resultados)).toEqual([])

    await resultados.get('[data-test="quitar-filtros"]').trigger('click')

    expect(ids(resultados)).toEqual([1])
  })
})
