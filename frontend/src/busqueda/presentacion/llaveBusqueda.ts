import { inject, type InjectionKey } from 'vue'

import type { Busqueda } from '../aplicacion/busqueda'

export const llaveBusqueda: InjectionKey<Busqueda> = Symbol('busqueda')

export function useBusqueda(): Busqueda {
  const busqueda = inject(llaveBusqueda)
  if (!busqueda) throw new Error('falta entregar la búsqueda con provide')
  return busqueda
}
