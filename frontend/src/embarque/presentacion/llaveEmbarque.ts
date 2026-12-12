import { inject, type InjectionKey } from 'vue'

import type { Embarque } from '../aplicacion/embarque'

export const llaveEmbarque: InjectionKey<Embarque> = Symbol('embarque')

export function useEmbarque(): Embarque {
  const embarque = inject(llaveEmbarque)
  if (!embarque) throw new Error('falta entregar el embarque con provide')
  return embarque
}