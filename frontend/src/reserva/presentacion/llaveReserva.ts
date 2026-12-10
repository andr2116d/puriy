import { inject, type InjectionKey } from 'vue'

import type { Reserva } from '../aplicacion/reserva'

export const llaveReserva: InjectionKey<Reserva> = Symbol('reserva')

export function useReserva(): Reserva {
  const reserva = inject(llaveReserva)
  if (!reserva) throw new Error('falta entregar la reserva con provide')
  return reserva
}
