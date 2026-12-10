export type EstadoPago = 'pendiente' | 'aprobado' | 'en_revision' | 'en_curso' | 'devuelto'

export interface Pago {
  estado: EstadoPago
  codigo?: string
  totalCentimos: number
  asientos: { numero: number; precioCentimos: number }[]
}

// La pasarela es simulada: cada tarjeta de prueba es un token y no hay número que escribir, así
// ningún dato de tarjeta pasa por Puriy.
export const tarjetasDePrueba = [
  { token: 'tkn_prueba_aprobada', nombre: 'Tarjeta aprobada', detalle: 'El banco acepta el cobro.' },
  { token: 'tkn_prueba_sin_fondos', nombre: 'Sin fondos', detalle: 'El banco la rechaza.' },
  { token: 'tkn_prueba_vencida', nombre: 'Tarjeta vencida', detalle: 'El banco la rechaza.' },
  { token: 'tkn_prueba_lenta', nombre: 'Banco lento', detalle: 'No responde y el pago queda en revisión.' },
] as const
