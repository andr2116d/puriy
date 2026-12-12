import { inject, type InjectionKey } from 'vue'

import type { Venta } from '../aplicacion/venta'

export const llaveVenta: InjectionKey<Venta> = Symbol('venta')

export function useVenta(): Venta {
  const venta = inject(llaveVenta)
  if (!venta) throw new Error('falta entregar la venta con provide')
  return venta
}
