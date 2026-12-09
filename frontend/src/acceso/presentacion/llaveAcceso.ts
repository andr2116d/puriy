import { inject, type InjectionKey } from 'vue'

import type { Acceso } from '../aplicacion/acceso'

export const llaveAcceso: InjectionKey<Acceso> = Symbol('acceso')

export function useAcceso(): Acceso {
  const acceso = inject(llaveAcceso)
  if (!acceso) throw new Error('falta entregar el acceso con provide')
  return acceso
}
