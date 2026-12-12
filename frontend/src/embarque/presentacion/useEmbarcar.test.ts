import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import type { Embarque } from '../aplicacion/embarque'
import { EmbarqueRechazadoError } from '../dominio/errores'
import { llaveEmbarque } from './llaveEmbarque'
import { useEmbarcar } from './useEmbarcar'

async function montar(servicio: Embarque) {
  let uso!: ReturnType<typeof useEmbarcar>
  const Arnes = defineComponent({
    setup() {
      uso = useEmbarcar()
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
  mount(Arnes, { global: { plugins: [ruteador], provide: { [llaveEmbarque as symbol]: servicio } } })
  return { uso, ruteador }
}

function llenar(uso: ReturnType<typeof useEmbarcar>, salida = '12', codigo = ' 7:14 ') {
  uso.salida.value = salida
  uso.codigo.value = codigo
}

describe('useEmbarcar', () => {
  it('embarca el codigo sin espacios en la salida y deja el campo listo para el siguiente', async () => {
    const embarcar = vi.fn<Embarque['embarcar']>(async () => undefined)
    const { uso } = await montar({ embarcar })
    llenar(uso)

    await uso.embarcar()

    expect(embarcar).toHaveBeenCalledWith(12, '7:14')
    expect(uso.resultado.value).toBe('Embarcado: 7:14')
    expect(uso.codigo.value).toBe('')
    expect(uso.salida.value).toBe('12')
    expect(uso.error.value).toBe('')
    expect(uso.enviando.value).toBe(false)
  })

  it.each([
    ['falta la salida', '', '7:14'],
    ['la salida no es un numero', 'abc', '7:14'],
    ['la salida es cero', '0', '7:14'],
    ['falta el codigo', '12', '   '],
  ])('no llama a la API cuando %s', async (_caso, salida, codigo) => {
    const embarcar = vi.fn<Embarque['embarcar']>(async () => undefined)
    const { uso } = await montar({ embarcar })
    llenar(uso, salida, codigo)

    await uso.embarcar()

    expect(embarcar).not.toHaveBeenCalled()
    expect(uso.error.value).not.toBe('')
  })

  it('muestra el motivo del rechazo y conserva el codigo', async () => {
    const { uso } = await montar({
      embarcar: async () => {
        throw new EmbarqueRechazadoError('Este boleto ya se us\u00f3.')
      },
    })
    llenar(uso)

    await uso.embarcar()

    expect(uso.error.value).toBe('Este boleto ya se us\u00f3.')
    expect(uso.resultado.value).toBe('')
    expect(uso.codigo.value).toBe(' 7:14 ')
  })

  it('avisa que no pudo conectarse si la API falla', async () => {
    const { uso } = await montar({
      embarcar: async () => {
        throw new Error('caida')
      },
    })
    llenar(uso)

    await uso.embarcar()

    expect(uso.error.value).not.toBe('')
    expect(uso.enviando.value).toBe(false)
  })

  it('borra el resultado anterior al intentar con otro codigo', async () => {
    const embarcar = vi.fn<Embarque['embarcar']>(async () => undefined)
    const { uso } = await montar({ embarcar })
    llenar(uso)
    await uso.embarcar()

    embarcar.mockRejectedValueOnce(new EmbarqueRechazadoError('El pasajero ya embarc\u00f3.'))
    uso.codigo.value = '7:15'
    await uso.embarcar()

    expect(uso.resultado.value).toBe('')
    expect(uso.error.value).toBe('El pasajero ya embarc\u00f3.')
  })

  it('manda a iniciar sesion, sin mostrar un error, cuando la sesion vencio', async () => {
    const { uso, ruteador } = await montar({
      embarcar: async () => {
        throw new SesionVencidaError()
      },
    })
    llenar(uso)

    await uso.embarcar()
    await flushPromises()

    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
    expect(uso.error.value).toBe('')
  })
})