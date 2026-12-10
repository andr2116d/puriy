import { describe, expect, it } from 'vitest'

import { claveDePedido, consultaConFiltros, consultaDeResultados, consultaDelViaje, consultaSinIda, filtrosDeConsulta, idaDeConsulta, tramoDeConsulta } from './rutaBusqueda'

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

describe('consultaDelViaje y tramoDeConsulta', () => {
  it('lleva al viaje la búsqueda, los filtros y el tramo, y se lee de vuelta', () => {
    const consulta = consultaDelViaje({ origen: 'Lima', fecha: '2026-12-11', orden: 'precio' }, 'vuelta', { sube: 2, baja: 3 })

    expect(consulta).toEqual({ origen: 'Lima', fecha: '2026-12-11', orden: 'precio', tramo: 'vuelta', sube: '2', baja: '3' })
    expect(tramoDeConsulta(consulta)).toEqual({ tramo: 'vuelta', sube: 2, baja: 3 })
  })

  it.each([
    [{ tramo: 'ida', sube: '2' }],
    [{ tramo: 'ida', sube: 'dos', baja: '3' }],
    [{ tramo: 'otro', sube: '2', baja: '3' }],
    [{ tramo: 'ida', sube: '3', baja: '2' }],
  ])('sin un tramo válido no hay tramo: %o', (consulta) => {
    expect(tramoDeConsulta(consulta)).toBeNull()
  })

  it('al volver a los resultados quita el tramo y lo elegido, pero no la búsqueda ni los filtros', () => {
    const consulta = { origen: 'Lima', orden: 'precio', tramo: 'ida', sube: '2', baja: '3', elegido: 'Cama 160°' }

    expect(consultaDeResultados(consulta)).toEqual({ origen: 'Lima', orden: 'precio' })
  })
})

describe('idaDeConsulta', () => {
  it('lee la ida elegida mientras se elige la vuelta', () => {
    expect(idaDeConsulta({ ida: '7-2-3', ida_servicio: 'Cama 160°' })).toEqual({ salidaId: 7, sube: 2, baja: 3, tipoAsiento: 'Cama 160°' })
  })

  it.each([[{}], [{ ida: '7-2-3' }], [{ ida: '7-3-2', ida_servicio: 'Cama' }], [{ ida: 'siete', ida_servicio: 'Cama' }]])(
    'sin una ida completa no hay ida: %o',
    (consulta) => {
      expect(idaDeConsulta(consulta)).toBeNull()
    },
  )

  it('cambiar la ida la quita de la dirección', () => {
    expect(consultaSinIda({ origen: 'Lima', ida: '7-2-3', ida_servicio: 'Cama 160°' })).toEqual({ origen: 'Lima' })
  })
})
