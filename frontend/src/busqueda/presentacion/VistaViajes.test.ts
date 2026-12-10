import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'
import type { Busqueda } from '../aplicacion/busqueda'
import { BusquedaInvalidaError, BusquedaRechazadaError } from '../dominio/errores'
import type { Oferta, Viaje } from '../dominio/viaje'
import { llaveBusqueda } from './llaveBusqueda'

function viaje(salidaId: number, origen: string, destino: string): Viaje {
  const hora = new Date('2026-12-11T20:00:00-05:00')
  return {
    salidaId,
    sube: { orden: 2, ciudad: origen, terminal: `Terminal ${origen}`, hora },
    baja: { orden: 3, ciudad: destino, terminal: `Terminal ${destino}`, hora: new Date(hora.getTime() + 4 * 3_600_000) },
    duracionMinutos: 240,
    precioDesdeCentimos: 3400,
    servicios: [{ tipoAsiento: 'Cama 140°', precioCentimos: 3400 }],
    asientosLibres: 12,
  }
}

function directos(...viajes: Viaje[]): Oferta {
  return { viajes, conexiones: [] }
}

const sinViajes: Oferta = { viajes: [], conexiones: [] }

function busquedaCon(cambios: Partial<Busqueda> = {}): Busqueda {
  return {
    buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: directos(viaje(1, 'Trujillo', 'Chiclayo')) })),
    ciudades: vi.fn<Busqueda['ciudades']>(async () => ['Chiclayo', 'Lima', 'Trujillo']),
    servicios: vi.fn<Busqueda['servicios']>(),
    ficha: vi.fn<Busqueda['ficha']>(),
    hoy: () => '2026-12-09',
    ...cambios,
  }
}

const acceso = { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => null) } as unknown as Acceso

async function montar(ruta: string, busqueda: Busqueda) {
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push(ruta)
  const app = mount(App, {
    global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso, [llaveBusqueda as symbol]: busqueda } },
    attachTo: document.body,
  })
  await flushPromises()
  return { app, ruteador }
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaViajes', () => {
  it('aplica el orden y los filtros que trae la dirección', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => ({
        ida: directos(viaje(1, 'Trujillo', 'Chiclayo'), { ...viaje(2, 'Trujillo', 'Chiclayo'), servicios: [{ tipoAsiento: 'Cama 160°', precioCentimos: 4300 }] }),
      })),
    })

    const { app } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11&servicio=Cama%20160%C2%B0', busqueda)

    expect(app.findAll('[data-salida]').map((tarjeta) => tarjeta.attributes('data-salida'))).toEqual(['2'])
  })

  it('al filtrar guarda el filtro en la dirección sin volver a buscar', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => ({
        ida: directos(viaje(1, 'Trujillo', 'Chiclayo'), { ...viaje(2, 'Trujillo', 'Chiclayo'), servicios: [{ tipoAsiento: 'Cama 160°', precioCentimos: 4300 }] }),
      })),
    })
    const { app, ruteador } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11', busqueda)

    await app.get('[data-test="orden"]').setValue('precio')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.query.orden).toBe('precio'))
    await flushPromises()
    expect(busqueda.buscar).toHaveBeenCalledTimes(1)
  })


  it('busca con lo que dice la dirección y muestra los viajes', async () => {
    const busqueda = busquedaCon()

    const { app } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11', busqueda)

    expect(busqueda.buscar).toHaveBeenCalledWith({ origen: 'Trujillo', destino: 'Chiclayo', fecha: '2026-12-11' })
    expect(app.get('h1').text()).toContain('Trujillo')
    expect(app.findAll('[data-salida]')).toHaveLength(1)
  })

  it('con regreso muestra la ida y la vuelta', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => ({
        ida: directos(viaje(1, 'Lima', 'Trujillo')),
        vuelta: directos(viaje(2, 'Trujillo', 'Lima'), viaje(3, 'Trujillo', 'Lima')),
      })),
    })

    const { app } = await montar('/viajes?origen=Lima&destino=Trujillo&fecha=2026-12-11&regreso=2026-12-14', busqueda)

    expect(busqueda.buscar).toHaveBeenCalledWith({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11', regreso: '2026-12-14' })
    expect(app.text()).toContain('Vuelta')
    expect(app.findAll('[data-salida]')).toHaveLength(3)
  })

  it('cada viaje lleva a elegir su servicio con el tramo y la búsqueda', async () => {
    const { app } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11&orden=precio', busquedaCon())

    const enlace = app.get('[data-salida="1"] a')

    expect(enlace.attributes('href')).toBe(
      '/viajes/1?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11&orden=precio&tramo=ida&sube=2&baja=3',
    )
  })

  it('en ida y vuelta primero se elige la ida: la vuelta todavía no lleva a sus servicios', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: directos(viaje(1, 'Lima', 'Trujillo')), vuelta: directos(viaje(2, 'Trujillo', 'Lima')) })),
    })

    const { app } = await montar('/viajes?origen=Lima&destino=Trujillo&fecha=2026-12-11&regreso=2026-12-14', busqueda)

    expect(app.find('[data-salida="1"] a').exists()).toBe(true)
    expect(app.find('[data-salida="2"] a').exists()).toBe(false)
    expect(app.text()).toContain('Primero elige tu ida')
  })

  it('con la ida elegida la resume y cada vuelta lleva a sus servicios con la ida', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: directos(viaje(1, 'Lima', 'Trujillo')), vuelta: directos(viaje(2, 'Trujillo', 'Lima')) })),
    })
    const consulta = 'origen=Lima&destino=Trujillo&fecha=2026-12-11&regreso=2026-12-14&ida=1-2-3&ida_servicio=Cama%20140%C2%B0'

    const { app, ruteador } = await montar(`/viajes?${consulta}`, busqueda)

    expect(app.get('[data-test="ida-elegida"]').text()).toContain('Cama 140°')
    expect(app.find('[data-salida="1"]').exists()).toBe(false)
    expect(app.get('[data-salida="2"] a').attributes('href')).toBe(`/viajes/2?${consulta.replace('%20', '+')}&tramo=vuelta&sube=2&baja=3`)

    await app.get('[data-test="cambiar-ida"]').trigger('click')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.query.ida).toBeUndefined())
    expect(busqueda.buscar).toHaveBeenCalledTimes(1)
  })

  it('quitar los filtros los borra todos de la dirección', async () => {
    const { app, ruteador } = await montar(
      '/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11&servicio=Cama%20160%C2%B0&franja=dia',
      busquedaCon(),
    )

    await app.get('[data-test="quitar-filtros"]').trigger('click')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.query).toEqual({ origen: 'Trujillo', destino: 'Chiclayo', fecha: '2026-12-11' }))
  })

  it('avisa cuando no hay viajes para esa fecha', async () => {
    const busqueda = busquedaCon({ buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: sinViajes })) })

    const { app } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11', busqueda)

    expect(app.text()).toContain('No hay viajes de Trujillo a Chiclayo para esta fecha.')
  })

  it('sin viajes deja buscar el día siguiente', async () => {
    const busqueda = busquedaCon({ buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: sinViajes })) })
    const { app, ruteador } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11', busqueda)

    await app.get('[data-test="dia-siguiente"]').trigger('click')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.query.fecha).toBe('2026-12-12'))
  })

  it('sin bus directo muestra las conexiones con un cambio', async () => {
    const conexion = {
      primero: viaje(1, 'Huaraz', 'Lima'),
      segundo: viaje(2, 'Lima', 'Ica'),
      esperaMinutos: 90,
      duracionMinutos: 870,
      precioDesdeCentimos: 6800,
    }
    const busqueda = busquedaCon({ buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: { viajes: [], conexiones: [conexion] } })) })

    const { app } = await montar('/viajes?origen=Huaraz&destino=Ica&fecha=2026-12-11', busqueda)

    expect(app.text()).toContain('No hay bus directo')
    expect(app.text()).toContain('Cambio en Lima')
  })

  it('muestra el mensaje con que la API rechazó la búsqueda', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => {
        throw new BusquedaRechazadaError('Elige una fecha desde hoy.')
      }),
    })

    const { app } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-01', busqueda)

    expect(app.get('[role="alert"]').text()).toBe('Elige una fecha desde hoy.')
  })

  it('explica por qué no busca cuando la dirección trae la misma ciudad', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => {
        throw new BusquedaInvalidaError('misma-ciudad')
      }),
    })

    const { app } = await montar('/viajes?origen=Lima&destino=Lima&fecha=2026-12-11', busqueda)

    expect(app.find('[data-test="reintentar"]').exists()).toBe(false)
    expect(app.get('[role="alert"]').text()).toBe('El origen y el destino deben ser distintos.')
  })

  it('si la API falla, deja volver a intentar', async () => {
    const buscar = vi
      .fn<Busqueda['buscar']>()
      .mockRejectedValueOnce(new Error('HTTP 503'))
      .mockResolvedValueOnce({ ida: directos(viaje(1, 'Trujillo', 'Chiclayo')) })
    const { app } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11', busquedaCon({ buscar }))

    await app.get('[data-test="reintentar"]').trigger('click')
    await flushPromises()

    expect(app.findAll('[data-salida]')).toHaveLength(1)
  })

  it('una búsqueda nueva cambia la dirección', async () => {
    const { app, ruteador } = await montar('/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11', busquedaCon())

    await app.get('[data-test="intercambiar"]').trigger('click')
    await app.get('form').trigger('submit')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.query.origen).toBe('Chiclayo'))
    expect(ruteador.currentRoute.value.query).toEqual({ origen: 'Chiclayo', destino: 'Trujillo', fecha: '2026-12-11' })
  })
})
