import { inject, type InjectionKey } from 'vue'

import type { Viajes } from '../aplicacion/viajes'

export const llaveViajes: InjectionKey<Viajes> = Symbol('viajes')

export function useViajes(): Viajes {
  const viajes = inject(llaveViajes)
  if (!viajes) throw new Error('falta entregar los viajes con provide')
  return viajes
}
