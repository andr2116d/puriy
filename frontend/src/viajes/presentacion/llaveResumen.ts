import { inject, type InjectionKey } from 'vue'

import type { Resumen } from '../aplicacion/resumen'

export const llaveResumen: InjectionKey<Resumen> = Symbol('resumen')

export function useResumen(): Resumen {
  const resumen = inject(llaveResumen)
  if (!resumen) throw new Error('falta entregar el resumen con provide')
  return resumen
}