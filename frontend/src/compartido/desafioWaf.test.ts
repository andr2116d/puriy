import { afterEach, describe, expect, it } from 'vitest'

import { cargarDesafio } from './desafioWaf'

const url = 'https://abc123.edge.sdk.awswaf.com/abc123/def456/'
const scripts = () => [...document.head.querySelectorAll('script')]

afterEach(() => scripts().forEach((script) => script.remove()))

describe('cargarDesafio', () => {
  it('agrega el script del SDK sin frenar la carga de la página', () => {
    cargarDesafio({ url })

    expect(scripts()).toHaveLength(1)
    expect(scripts()[0]?.src).toBe(`${url}challenge.js`)
    expect(scripts()[0]?.defer).toBe(true)
  })

  it('no lo agrega dos veces', () => {
    cargarDesafio({ url })
    cargarDesafio({ url })

    expect(scripts()).toHaveLength(1)
  })
})
