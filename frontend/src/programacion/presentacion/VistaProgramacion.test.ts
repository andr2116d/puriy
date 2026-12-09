import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import { crearRuteador } from '../../router'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import type { Rol } from '../../acceso/dominio/rol'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import type { Programacion, ResultadoCarga } from '../aplicacion/programacion'
import { CargaNoDisponibleError } from '../dominio/errores'
import type { ResumenSalida } from '../dominio/salida'
import { llaveProgramacion } from './llaveProgramacion'

const salida: ResumenSalida = {
  id: 1,
  ruta: 'Lima - Tumbes',
  placa: 'PRY-001',
  saleEn: new Date('2027-01-11T01:00:00Z'),
  llegaEn: new Date('2027-01-11T22:00:00Z'),
  cancelada: false,
  vendidos: 3,
}

// La sesión vive afuera para que la prueba pueda olvidarla, como hace la app cuando la API la rechaza.
let sesion: Awaited<ReturnType<Acceso['sesionVigente']>> = null

function accesoDe(rol: Rol): Acceso {
  sesion = { grupo: 'personal', rol, acceso: 'a', renovacion: 'r', venceEn: 0 }
  return {
    sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => sesion),
    abrirPanel: vi.fn<Acceso['abrirPanel']>(async () => 'Resumen'),
  } as unknown as Acceso
}

function programacionCon(cambios: Partial<Programacion> = {}): Programacion {
  return {
    proximasSalidas: vi.fn<Programacion['proximasSalidas']>(async () => []),
    cargarDatosIniciales: vi.fn<Programacion['cargarDatosIniciales']>(async () => ({
      resumen: { rutas: 50, buses: 50, salidas: 350, yaEstaban: false },
      salidas: [salida],
    })),
    ...cambios,
  }
}

async function montar(programacion: Programacion, rol: Rol = 'administracion') {
  const acceso = accesoDe(rol)
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push('/programacion')
  const app = mount(App, {
    global: {
      plugins: [ruteador],
      provide: { [llaveAcceso as symbol]: acceso, [llaveProgramacion as symbol]: programacion },
    },
  })
  await flushPromises()
  return { app, ruteador }
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaProgramacion', () => {
  it('avisa que no hay salidas y ofrece cargar las rutas de ejemplo', async () => {
    const { app } = await montar(programacionCon())

    expect(app.find('[data-test="sin-salidas"]').exists()).toBe(true)
    expect(app.find('[data-test="cargar-datos"]').text()).toContain('Cargar 50 rutas de ejemplo')
  })

  it('carga los datos con un clic y muestra las salidas nuevas', async () => {
    const programacion = programacionCon()
    const { app } = await montar(programacion)

    await app.find('[data-test="cargar-datos"]').trigger('click')
    await flushPromises()

    expect(programacion.cargarDatosIniciales).toHaveBeenCalledTimes(1)
    expect(app.find('[role="status"]').text()).toBe('Se crearon 50 rutas, 50 buses y 350 salidas.')
    const fila = app.find('[data-test="salida"]')
    expect(fila.text()).toContain('Lima - Tumbes')
    expect(fila.text()).toContain('PRY-001')
    expect(fila.text()).toContain('3')
  })

  it('avisa si los datos de ejemplo ya estaban', async () => {
    const { app } = await montar(
      programacionCon({
        cargarDatosIniciales: async (): Promise<ResultadoCarga> => ({
          resumen: { rutas: 0, buses: 0, salidas: 0, yaEstaban: true },
          salidas: [salida],
        }),
      }),
    )

    await app.find('[data-test="cargar-datos"]').trigger('click')
    await flushPromises()

    expect(app.find('[role="status"]').text()).toBe('Los datos de ejemplo ya estaban cargados.')
  })

  it('marca las salidas canceladas', async () => {
    const { app } = await montar(programacionCon({ proximasSalidas: async () => [{ ...salida, cancelada: true }] }))

    expect(app.find('[data-test="salida"]').text()).toContain('Cancelada')
  })

  it('explica el error si la API no deja cargar', async () => {
    const { app } = await montar(
      programacionCon({
        cargarDatosIniciales: async () => {
          throw new SinPermisoError()
        },
      }),
    )

    await app.find('[data-test="cargar-datos"]').trigger('click')
    await flushPromises()

    expect(app.find('[role="alert"]').text()).toBe('Esta sección no es parte de tu panel.')
  })

  it('explica que la carga de ejemplo no está en este entorno', async () => {
    const { app } = await montar(
      programacionCon({
        cargarDatosIniciales: async () => {
          throw new CargaNoDisponibleError()
        },
      }),
    )

    await app.find('[data-test="cargar-datos"]').trigger('click')
    await flushPromises()

    expect(app.find('[role="alert"]').text()).toBe('Las rutas de ejemplo solo se cargan en dev y qa.')
  })

  it('pide iniciar sesión de nuevo si la sesión terminó', async () => {
    const { ruteador } = await montar(
      programacionCon({
        proximasSalidas: async () => {
          sesion = null
          throw new SesionVencidaError()
        },
      }),
    )

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion'))
    expect(ruteador.currentRoute.value.query.volver).toBe('/programacion')
  })

  it('no deja entrar a quien no es de administración', async () => {
    const { ruteador } = await montar(programacionCon(), 'supervisor')

    expect(ruteador.currentRoute.value.name).toBe('resumen')
  })

  it('muestra el enlace a la programación solo a administración', async () => {
    const { app } = await montar(programacionCon())

    expect(app.find('[data-test="ir-programacion"]').exists()).toBe(true)
  })
})
