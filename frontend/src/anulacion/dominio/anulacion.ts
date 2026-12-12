import { formatearSoles } from '../../busqueda/dominio/viaje'
import { nombreDeCanal, nombreDeMedio, type Canal, type Medio } from '../../venta/dominio/caja'

export const devoluciones = ['devuelta', 'pendiente', 'en_caja', 'en_terminal'] as const

// Devolucion es en qué quedó el dinero: lo devolvió la pasarela, lo sigue intentando, salió de una
// caja o hay que hacerlo con el POS o el Yape de la terminal.
export type Devolucion = (typeof devoluciones)[number]
export type CanalDeVenta = Canal | 'web'

export interface Anulacion {
  motivo: string
  hechaEn: Date
  devolucion: Devolucion
}

export interface VentaPorAnular {
  id: string
  codigo: string
  origen: string
  destino: string
  saleEn: Date
  asientos: number[]
  totalCentimos: number
  vendidaEn: Date
  canal: CanalDeVenta
  medio: Medio
  // Una venta de la web no tiene terminal.
  terminal?: string
  embarcada: boolean
  anulacion?: Anulacion
}

// El motivo entra en una línea de la nota de crédito, por eso es corto.
export const maximoMotivo = 80

export const motivosFrecuentes = ['El pasajero no viaja', 'Error en los datos de la venta', 'La venta se hizo dos veces'] as const

export function errorDeCodigo(escrito: string): string {
  return /^[a-z0-9]{6}$/i.test(escrito.trim()) ? '' : 'El código tiene 6 letras o números, como K7Q2MP.'
}

export function errorDeMotivo(escrito: string): string {
  return escrito.trim() ? '' : 'Escribe por qué se anula. Queda en el registro y en la nota de crédito.'
}

export function dondeSeVendio({ canal, terminal }: VentaPorAnular): string {
  if (canal === 'web') return 'En la web'
  if (canal === 'telefono' || !terminal) return nombreDeCanal[canal]
  return terminal
}

export function conQueSePago({ medio }: VentaPorAnular): string {
  return medio === 'en_linea' ? 'Tarjeta o Yape en línea' : nombreDeMedio[medio]
}

// comoSeDevuelve adelanta, antes de anular, por dónde vuelve el dinero.
export function comoSeDevuelve({ medio, terminal }: VentaPorAnular): string {
  const donde = terminal ?? 'la terminal'
  if (medio === 'en_linea') return 'El dinero vuelve al medio con el que se pagó.'
  if (medio === 'efectivo') return `El efectivo sale de una caja abierta de ${donde}.`
  return medio === 'tarjeta' ? `La devolución se hace en el POS de ${donde}.` : `La devolución se hace con el Yape de ${donde}.`
}

// resultadoDe dice qué pasó con el dinero y, si falta algo, quién lo hace.
export function resultadoDe({ medio, terminal, totalCentimos }: VentaPorAnular, devolucion: Devolucion): { titulo: string; detalle: string } {
  const monto = formatearSoles(totalCentimos)
  const donde = terminal ?? 'la terminal'
  switch (devolucion) {
    case 'devuelta':
      return { titulo: `Devolvimos ${monto}`, detalle: 'Volvió al medio con el que se pagó. El banco decide cuántos días tarda en mostrarlo.' }
    case 'pendiente':
      return { titulo: 'Devolución pendiente', detalle: `La pasarela no respondió. Volvemos a pedir los ${monto} cada 5 minutos, sin que tengas que hacer nada.` }
    case 'en_caja':
      return { titulo: `Entrega ${monto} en efectivo`, detalle: `Ya salió de la caja de ${donde} y el agente lo ve en su turno.` }
    case 'en_terminal':
      return {
        titulo: `Falta devolver ${monto}`,
        detalle: medio === 'yape' ? `Devuélvelo con el Yape de ${donde}.` : `Haz la devolución en el POS de ${donde}, a la misma tarjeta.`,
      }
  }
}
