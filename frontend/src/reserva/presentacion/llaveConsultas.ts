import { inject, type InjectionKey } from 'vue'

import type { Consultas } from '../aplicacion/consultas'

export const llaveConsultas: InjectionKey<Consultas> = Symbol('consultas')

export function useConsultas(): Consultas {
  const consultas = inject(llaveConsultas)
  if (!consultas) throw new Error('falta entregar las consultas con provide')
  return consultas
}
