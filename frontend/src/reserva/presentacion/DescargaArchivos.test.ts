import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import { archivosDescargables } from '../dominio/documentos'
import DescargaArchivos from './DescargaArchivos.vue'

const archivos = archivosDescargables([12, 13], { boletosListos: [12], comprobanteListo: false }, false)

function montar(props: Partial<InstanceType<typeof DescargaArchivos>['$props']> = {}) {
  return mount(DescargaArchivos, { props: { archivos, descargando: null, aviso: '', dejoDeRevisar: false, ...props } })
}

describe('DescargaArchivos', () => {
  it('muestra un botón por archivo con su nombre', () => {
    const vista = montar()

    expect(vista.findAll('[data-test="archivo"]').map((a) => a.text())).toEqual([
      expect.stringContaining('Boleto del asiento 12'),
      expect.stringContaining('Boleto del asiento 13'),
      expect.stringContaining('Comprobante de pago'),
    ])
  })

  it('pide bajar el archivo listo', async () => {
    const vista = montar()

    await vista.get('[data-test="descargar-boleto-12"]').trigger('click')

    expect(vista.emitted('descargar')).toEqual([[archivos[0]]])
  })

  it('el archivo que se prepara tiene el botón apagado y lo dice', async () => {
    const vista = montar()
    const boton = vista.get('[data-test="descargar-boleto-13"]')

    await boton.trigger('click')

    expect(boton.attributes('disabled')).toBeDefined()
    expect(vista.get('[data-test="archivo-boleto-13"]').text()).toContain('Tu boleto se está preparando')
    expect(vista.get('[data-test="archivo-comprobante"]').text()).toContain('Tu comprobante se está preparando')
    expect(vista.emitted('descargar')).toBeUndefined()
  })

  it('mientras pide el enlace marca ese archivo como ocupado y apaga los demás', () => {
    const vista = montar({ descargando: 'boleto-12' })

    expect(vista.get('[data-test="descargar-boleto-12"]').attributes('aria-busy')).toBe('true')
    expect(vista.get('[data-test="descargar-boleto-12"]').text()).toContain('Abriendo')
    expect(vista.findAll('button').every((b) => b.attributes('disabled') !== undefined)).toBe(true)
  })

  it('muestra el aviso de la última descarga', () => {
    expect(montar({ aviso: 'No encontramos ese archivo.' }).get('[role="alert"]').text()).toBe('No encontramos ese archivo.')
  })

  it('cuando deja de revisar pide volver más tarde', () => {
    expect(montar({ dejoDeRevisar: true }).text()).toContain('Está tardando más de lo normal')
    expect(montar().text()).not.toContain('Está tardando más de lo normal')
  })
})
