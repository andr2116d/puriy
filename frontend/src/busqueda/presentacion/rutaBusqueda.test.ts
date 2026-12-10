import { describe, expect, it } from 'vitest'

import { claveDePedido, consultaConFiltros, filtrosDeConsulta } from './rutaBusqueda'

describe('filtrosDeConsulta', () => {
  it('lee el orden y los filtros de cada tramo', () => {
    const consulta = { orden: 'precio', servicio: 'Cama 160°', franja: 'noche', orden_vuelta: 'duracion' }

    expect(filtrosDeConsulta(consulta, 'ida')).toEqual({ orden: 'precio', tipoAsiento: 'Cama 160°', franja: 'noche' })
    expect(filtrosDeConsulta(consulta, 'vuelta')).toEqual({ orden: 'duracion', tipoAsiento: '', franja: '' })
  })

  it('ignora un orden o una franja que no existen', () => {
    expect(filtrosDeConsulta({ orden: 'barato', franja: 'tarde' }, 'ida')).toEqual({ orden: 'hora', tipoAsiento: '', franja: '' })
  })
})

describe('consultaConFiltros', () => {
  it('guarda los filtros del tramo sin tocar la búsqueda ni el otro tramo', () => {
    const consulta = { origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11', orden_vuelta: 'precio' }

    expect(consultaConFiltros(consulta, 'ida', { orden: 'precio', tipoAsiento: 'Cama 160°', franja: '' })).toEqual({
      origen: 'Lima',
      destino: 'Trujillo',
      fecha: '2026-12-11',
      orden: 'precio',
      servicio: 'Cama 160°',
      orden_vuelta: 'precio',
    })
  })

  it('quita de la dirección lo que vuelve a su valor inicial', () => {
    const consulta = { origen: 'Lima', orden: 'precio', servicio: 'Cama 160°' }

    expect(consultaConFiltros(consulta, 'ida', { orden: 'hora', tipoAsiento: '', franja: '' })).toEqual({ origen: 'Lima' })
  })
})

describe('claveDePedido', () => {
  it('es la misma para la misma búsqueda aunque cambien los filtros', () => {
    expect(claveDePedido({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11' })).toBe(
      claveDePedido({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11' }),
    )
    expect(claveDePedido({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11' })).not.toBe(
      claveDePedido({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-12' }),
    )
  })
})
