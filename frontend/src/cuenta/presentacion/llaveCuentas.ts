import { inject, type InjectionKey } from 'vue'

import type { Cuentas } from '../aplicacion/cuentas'

export const llaveCuentas: InjectionKey<Cuentas> = Symbol('cuentas')

export function useCuentas(): Cuentas {
  const cuentas = inject(llaveCuentas)
  if (!cuentas) throw new Error('falta entregar las cuentas con provide')
  return cuentas
}
