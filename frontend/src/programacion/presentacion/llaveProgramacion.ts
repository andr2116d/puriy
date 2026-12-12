import { inject, type InjectionKey } from 'vue'

import type { Programacion } from '../aplicacion/programacion'

export const llaveProgramacion: InjectionKey<Programacion> = Symbol('programacion')

export function useProgramacion(): Programacion {
  const programacion = inject(llaveProgramacion)
  if (!programacion) throw new Error('falta entregar la programación con provide')
  return programacion
}
