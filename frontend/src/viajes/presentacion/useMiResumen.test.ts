import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import type { Resumen } from '../aplicacion/resumen'
import type { ResumenDeViajes } from '../dominio/resumen'
import { llaveResumen } from './llaveResumen'
import { useMiResumen } from './useMiResumen'

const resumen: ResumenDeViajes = {
  viajes: 3,
  totalCentimos: 13500,
  rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 2 },
  tipoMasUsado: 'Cama 160°',
}

async function montar(servicio: Resumen) {
  let uso!: ReturnType<typeof useMiResumen>
  const Arnes = defineComponent({
    setup() {
      uso = useMiResumen()
      return () => null
    },
  })
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { render: () => null } },
      { path: '/iniciar-sesion', name: 'iniciar-sesion', component: { render: () => null } },
    ],
  })
  await ruteador.push('/')
  mount(Arnes, { global: { plugins: [ruteador], provide: { [llaveResumen as symbol]: servicio } } })
  return { uso, ruteador }
}

describe('useMiResumen', () => {
  it('pide el resumen al montar y lo guarda', async () => {
    const miResumen = vi.fn<Resumen['miResumen']>(async () => resumen)
    const { uso } = await montar({ miResumen })

    await flushPromises()

    expect(miResumen).toHaveBeenCalledTimes(1)
    expect(uso.resumen.value).toEqual(resumen)
    expect(uso.cargando.value).toBe(false)
    expect(uso.error.value).toBe('')
  })

  it('muestra que esta cargando hasta que llega el resumen', async () => {
    let llega!: (valor: ResumenDeViajes) => void
    const miResumen = vi.fn<Resumen['miResumen']>(() => new Promise<ResumenDeViajes>((resolver) => (llega = resolver)))
    const { uso } = await montar({ miResumen })

    expect(uso.cargando.value).toBe(true)
    llega(resumen)
    await flushPromises()

    expect(uso.cargando.value).toBe(false)
  })

  it.each([
    ['la conexion falla', new Error('caida')],
    ['no tiene permiso', new SinPermisoError()],
  ])('avisa cuando %s y no deja un resumen a medias', async (_caso, causa) => {
    const { uso } = await montar({
      miResumen: async () => {
        throw causa
      },
    })

    await flushPromises()

    expect(uso.error.value).not.toBe('')
    expect(uso.resumen.value).toBeNull()
    expect(uso.cargando.value).toBe(false)
  })

  it('manda a iniciar sesión, sin mostrar un error, cuando la sesión venció', async () => {
    const { uso, ruteador } = await montar({
      miResumen: async () => {
        throw new SesionVencidaError()
      },
    })

    await flushPromises()

    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
    expect(uso.error.value).toBe('')
  })
})