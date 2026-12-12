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

const escaneado = ' 0193a1b2-7c4d-7e8f-9a0b-1c2d3e4f5a6b:14.MEUCIQDx9k2v '

function llenar(uso: ReturnType<typeof useEmbarcar>, salida = '12', codigo = escaneado) {
  uso.salida.value = salida
  uso.codigo.value = codigo
}

describe('useEmbarcar', () => {
  it('embarca el código sin espacios en la salida y deja el campo listo para el siguiente', async () => {
    const embarcar = vi.fn<Embarque['embarcar']>(async () => undefined)
    const { uso } = await montar({ embarcar })
    llenar(uso)

    await uso.embarcar()

    expect(embarcar).toHaveBeenCalledWith(12, escaneado.trim())
    expect(uso.resultado.value).toBe('Embarcó el pasajero del asiento 14.')
    expect(uso.codigo.value).toBe('')
    expect(uso.salida.value).toBe('12')
    expect(uso.error.value).toBe('')
    expect(uso.enviando.value).toBe(false)
  })

  it.each([
    ['falta la salida', '', escaneado],
    ['la salida no es un número', 'abc', escaneado],
    ['la salida es cero', '0', escaneado],
    ['falta el código', '12', '   '],
  ])('no llama a la API cuando %s', async (_caso, salida, codigo) => {
    const embarcar = vi.fn<Embarque['embarcar']>(async () => undefined)
    const { uso } = await montar({ embarcar })
    llenar(uso, salida, codigo)

    await uso.embarcar()

    expect(embarcar).not.toHaveBeenCalled()
    expect(uso.error.value).not.toBe('')
  })

  it.each([
    ['codigo-invalido', 'El código no es de un boleto de Puriy o está incompleto. Vuelve a escanearlo.'],
    ['boleto-no-existe', 'No encontramos ese boleto.'],
    ['otra-salida', 'Este boleto es de otra salida.'],
    ['boleto-anulado', 'Este boleto fue anulado.'],
    ['boleto-usado', 'Este boleto ya se usó.'],
    ['embarque-cerrado', 'El embarque de esta salida ya se cerró.'],
  ] as const)('ante el motivo %s muestra su mensaje y limpia el código para el siguiente escaneo', async (motivo, mensaje) => {
    const { uso } = await montar({
      embarcar: async () => {
        throw new EmbarqueRechazadoError(motivo)
      },
    })
    llenar(uso)

    await uso.embarcar()

    expect(uso.error.value).toBe(mensaje)
    expect(uso.resultado.value).toBe('')
    expect(uso.codigo.value).toBe('')
    expect(uso.salida.value).toBe('12')
  })

  it('sin un asiento legible igual confirma el embarque', async () => {
    const { uso } = await montar({ embarcar: async () => undefined })
    llenar(uso, '12', 'algo.firma')

    await uso.embarcar()

    expect(uso.resultado.value).toBe('Embarcó el pasajero.')
  })

  it('si faltan datos no borra el código escaneado', async () => {
    const { uso } = await montar({ embarcar: async () => undefined })
    llenar(uso, '', escaneado)

    await uso.embarcar()

    expect(uso.codigo.value).toBe(escaneado)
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

  it('borra el resultado anterior al intentar con otro código', async () => {
    const embarcar = vi.fn<Embarque['embarcar']>(async () => undefined)
    const { uso } = await montar({ embarcar })
    llenar(uso)
    await uso.embarcar()

    embarcar.mockRejectedValueOnce(new EmbarqueRechazadoError('boleto-usado'))
    uso.codigo.value = escaneado
    await uso.embarcar()

    expect(uso.resultado.value).toBe('')
    expect(uso.error.value).toBe('Este boleto ya se usó.')
  })

  it('manda a iniciar sesión, sin mostrar un error, cuando la sesión venció', async () => {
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