import { describe, expect, it } from 'vitest'

import { textoParaPresentarse } from './ficha'

describe('textoParaPresentarse', () => {
  it('dice a qué hora presentarse en la terminal, en hora de Lima', () => {
    expect(textoParaPresentarse(new Date('2026-12-10T19:30:00-05:00'))).toBe('Preséntate a las 19:30')
  })

  it('usa dos cifras para la hora de la madrugada', () => {
    expect(textoParaPresentarse(new Date('2026-12-10T23:45:00-05:00'))).toBe('Preséntate a las 23:45')
    expect(textoParaPresentarse(new Date('2026-12-11T04:05:00-05:00'))).toBe('Preséntate a las 04:05')
  })
})
