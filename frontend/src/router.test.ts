import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import type { Acceso } from './acceso/aplicacion/acceso'
import type { Rol } from './acceso/dominio/rol'
import { useSesionStore } from './acceso/presentacion/sesionStore'
import { crearRuteador } from './router'

function accesoCon(rol: Rol | null): Acceso {
  const sesion = rol && { grupo: 'pasajeros' as const, rol, acceso: 'a', renovacion: 'r', venceEn: 0 }
  return { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => sesion) } as unknown as Acceso
}

async function navegar(ruta: string, rol: Rol | null) {
  const ruteador = crearRuteador({ acceso: accesoCon(rol), historial: createMemoryHistory() })
  await ruteador.push(ruta)
  return ruteador.currentRoute.value
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('crearRuteador', () => {
  it('muestra la página no encontrada en una ruta que no existe', async () => {
    expect((await navegar('/ruta/que/no/existe', null)).name).toBe('no-encontrada')
  })

  it.each([
    ['/viajes/7/asientos', 'asientos'],
    ['/viajes/siete/asientos', 'no-encontrada'],
    ['/viajes/7/pasajeros', 'pasajeros'],
    ['/viajes/7/pago', 'pago'],
    ['/pagar/0193a1b2-7c4d-7e8f-9a0b-1c2d3e4f5a6b#secreto', 'enlace-de-pago'],
  ])('en %s muestra %s, también sin cuenta', async (direccion, nombre) => {
    expect((await navegar(direccion, null)).name).toBe(nombre)
  })

  it('manda a iniciar sesión con la dirección completa a quien entra sin sesión a un panel', async () => {
    const ruta = await navegar('/mis-viajes?pestana=proximos', null)

    expect(ruta.name).toBe('iniciar-sesion')
    expect(ruta.query.volver).toBe('/mis-viajes?pestana=proximos')
  })

  it.each<[Rol, string]>([
    ['pasajero', 'mis-viajes'],
    ['agente-ventas', 'venta-terminal'],
    ['agente-embarque', 'embarque'],
    ['supervisor', 'resumen'],
    ['administracion', 'resumen'],
  ])('lleva a %s directo a su panel si ya tiene sesión', async (rol, panel) => {
    expect((await navegar('/iniciar-sesion', rol)).name).toBe(panel)
  })

  it('lleva al cobro a quien vende en la terminal, con el viaje que eligió', async () => {
    const ruta = await navegar('/viajes/7/pago?tramo=ida&sube=1&baja=2', 'agente-ventas')

    expect(ruta.fullPath).toBe('/viajes/7/cobro?tramo=ida&sube=1&baja=2')
  })

  it('no deja cobrar a un pasajero ni a quien no tiene sesión', async () => {
    expect((await navegar('/viajes/7/cobro', 'pasajero')).name).toBe('mis-viajes')
    expect((await navegar('/viajes/7/cobro', null)).name).toBe('iniciar-sesion')
  })

  it('solo el supervisor entra a anular ventas', async () => {
    expect((await navegar('/anulaciones', 'supervisor')).name).toBe('anulaciones')
    expect((await navegar('/anulaciones', 'administracion')).name).toBe('resumen')
    expect((await navegar('/anulaciones', 'agente-ventas')).name).toBe('venta-terminal')
  })

  it('lleva a su panel a quien ya tiene sesión y entra a crear una cuenta', async () => {
    expect((await navegar('/crear-cuenta', 'pasajero')).name).toBe('mis-viajes')
  })

  it.each([['/crear-cuenta', 'crear-cuenta'], ['/terminos', 'terminos']])('abre %s sin sesión', async (direccion, nombre) => {
    expect((await navegar(direccion, null)).name).toBe(nombre)
  })

  it('devuelve a su panel a quien entra al panel de otro rol', async () => {
    expect((await navegar('/venta-terminal', 'pasajero')).name).toBe('mis-viajes')
  })

  it('deja entrar a cada rol a su panel', async () => {
    expect((await navegar('/embarque', 'agente-embarque')).name).toBe('embarque')
  })

  it('deja ver las páginas públicas sin sesión', async () => {
    expect((await navegar('/recuperar-acceso', null)).name).toBe('recuperar-acceso')
  })

  it('deja buscar una compra sin cuenta y también con ella', async () => {
    expect((await navegar('/mis-compras', null)).name).toBe('mis-compras')
    expect((await navegar('/mis-compras', 'pasajero')).name).toBe('mis-compras')
  })

  it('deja buscar viajes sin sesión', async () => {
    expect((await navegar('/', null)).name).toBe('inicio')
    expect((await navegar('/viajes?origen=Lima&destino=Trujillo&fecha=2026-12-11', null)).name).toBe('viajes')
  })

  it('guarda el rol de la sesión para el resto de la web', async () => {
    await navegar('/recuperar-acceso', 'supervisor')

    expect(useSesionStore().rol).toBe('supervisor')
  })
})
