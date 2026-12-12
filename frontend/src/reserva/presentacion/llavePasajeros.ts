import { inject, type InjectionKey } from 'vue'

import type { Pasajeros } from '../aplicacion/pasajeros'

export const llavePasajeros: InjectionKey<Pasajeros> = Symbol('pasajeros')

export function usePasajeros(): Pasajeros {
  const pasajeros = inject(llavePasajeros)
  if (!pasajeros) throw new Error('falta entregar los pasajeros con provide')
  return pasajeros
}
