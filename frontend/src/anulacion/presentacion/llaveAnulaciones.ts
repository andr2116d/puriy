import { inject, type InjectionKey } from 'vue'

import type { Anulaciones } from '../aplicacion/anulaciones'

export const llaveAnulaciones: InjectionKey<Anulaciones> = Symbol('anulaciones')

export function useAnulaciones(): Anulaciones {
  const anulaciones = inject(llaveAnulaciones)
  if (!anulaciones) throw new Error('falta entregar las anulaciones con provide')
  return anulaciones
}
