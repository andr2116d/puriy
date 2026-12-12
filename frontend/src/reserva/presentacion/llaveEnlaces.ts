import { inject, type InjectionKey } from 'vue'

import type { Enlaces } from '../aplicacion/enlace'

export const llaveEnlaces: InjectionKey<Enlaces> = Symbol('enlaces')

export function useEnlaces(): Enlaces {
  const enlaces = inject(llaveEnlaces)
  if (!enlaces) throw new Error('falta entregar los enlaces con provide')
  return enlaces
}
