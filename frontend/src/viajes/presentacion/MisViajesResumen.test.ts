import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import { formatearSoles } from '../../busqueda/dominio/viaje'
import type { ResumenDeViajes } from '../dominio/resumen'
import MisViajesResumen from './MisViajesResumen.vue'

const conViajes: ResumenDeViajes = {
  viajes: 3,
  totalCentimos: 13500,
  rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 2 },
  tipoMasUsado: 'Cama 160°',
}

function montar(resumen: ResumenDeViajes) {
  return mount(MisViajesResumen, { props: { resumen } })
}

describe('MisViajesResumen', () => {
  it('muestra los viajes, lo gastado, la ruta frecuente y el tipo de asiento preferido', () => {
    const tarjeta = montar(conViajes)

    expect(tarjeta.find('[data-test="resumen-viajes"]').text()).toBe('3')
    expect(tarjeta.find('[data-test="resumen-total"]').text()).toBe(formatearSoles(13500))
    const ruta = tarjeta.find('[data-test="resumen-ruta"]').text()
    expect(ruta).toContain('Lima')
    expect(ruta).toContain('Trujillo')
    expect(ruta).toContain('2 veces')
    expect(tarjeta.find('[data-test="resumen-asiento"]').text()).toBe('Cama 160°')
  })

  it('dice una vez en singular cuando la ruta se hizo una sola vez', () => {
    const tarjeta = montar({ ...conViajes, rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 1 } })

    const ruta = tarjeta.find('[data-test="resumen-ruta"]').text()
    expect(ruta).toContain('1 vez')
    expect(ruta).not.toContain('veces')
  })

  it('invita a viajar en lugar de mostrar ceros cuando no hay viajes', () => {
    const tarjeta = montar({ viajes: 0, totalCentimos: 0, rutaFrecuente: null, tipoMasUsado: null })

    expect(tarjeta.find('[data-test="resumen-vacio"]').exists()).toBe(true)
    expect(tarjeta.find('[data-test="resumen-viajes"]').exists()).toBe(false)
    expect(tarjeta.find('[data-test="resumen-asiento"]').exists()).toBe(false)
  })
})