import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import BaseCampo from './BaseCampo.vue'

describe('BaseCampo', () => {
  it('deja el cursor en su campo cuando se lo piden', async () => {
    const campo = mount(BaseCampo, {
      props: { etiqueta: 'Código del boleto', modelValue: '' },
      attachTo: document.body,
    })

    campo.vm.enfocar()

    expect(document.activeElement).toBe(campo.find('input').element)
    campo.unmount()
  })
})
