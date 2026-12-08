import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import { crearRuteador } from '../../router'
import type { Acceso } from '../aplicacion/acceso'
import { SesionVencidaError, SinPermisoError } from '../dominio/errores'
import type { Rol } from '../dominio/rol'
import type { Sesion } from '../dominio/sesion'
import { llaveAcceso } from './llaveAcceso'

function accesoDe(rol: Rol | null, abrirPanel: Acceso['abrirPanel']) {
  let sesion: Sesion | null = rol && { grupo: 'personal', rol, acceso: 'a', renovacion: 'r', venceEn: 0 }
  const cerrarSesion = vi.fn<Acceso['cerrarSesion']>(async () => {
    sesion = null
  })
  const acceso = {
    sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => sesion),
    abrirPanel: vi.fn<Acceso['abrirPanel']>(async (panel) => {
      try {
        return await abrirPanel(panel)
      } catch (error) {
        if (error instanceof SesionVencidaError) sesion = null
        throw error
      }
    }),
    cerrarSesion,
  } as unknown as Acceso
  return { acceso, cerrarSesion }
}

async function montarEn(ruta: string, rol: Rol | null, abrirPanel: Acceso['abrirPanel'] = async () => 'Venta en terminal') {
  const { acceso, cerrarSesion } = accesoDe(rol, abrirPanel)
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push(ruta)
  const app = mount(App, { global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso } } })
  await flushPromises()
  return { app, ruteador, cerrarSesion }
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaPanelPersonal', () => {
  it('muestra el panel con el nombre que confirma la API', async () => {
    const { app } = await montarEn('/venta-terminal', 'agente-ventas')

    expect(app.find('h1').text()).toBe('Venta en terminal')
  })

  it('explica que el panel no es suyo cuando la API responde 403', async () => {
    const { app } = await montarEn('/venta-terminal', 'agente-ventas', async () => {
      throw new SinPermisoError()
    })

    expect(app.find('[role="alert"]').text()).toBe('Esta sección no es parte de tu panel.')
  })

  it('pide iniciar sesión de nuevo si la sesión terminó', async () => {
    const { ruteador } = await montarEn('/venta-terminal', 'agente-ventas', async () => {
      throw new SesionVencidaError()
    })

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion'))
    expect(ruteador.currentRoute.value.query.volver).toBe('/venta-terminal')
  })
})

describe('EncabezadoSitio', () => {
  it('ofrece iniciar sesión y volver a la misma dirección a quien no la tiene', async () => {
    const { app, ruteador } = await montarEn('/compra/K7Q2MP?paso=asientos', null)

    const destino = ruteador.resolve(app.find('[data-test="iniciar-sesion"]').attributes('href') ?? '')
    expect(destino.name).toBe('iniciar-sesion')
    expect(destino.query.volver).toBe('/compra/K7Q2MP?paso=asientos')
  })

  it('cierra la sesión y vuelve a la pantalla de inicio', async () => {
    const { app, ruteador, cerrarSesion } = await montarEn('/venta-terminal', 'agente-ventas')

    await app.find('[data-test="cerrar-sesion"]').trigger('click')
    await flushPromises()

    expect(cerrarSesion).toHaveBeenCalledTimes(1)
    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion'))
  })
})
