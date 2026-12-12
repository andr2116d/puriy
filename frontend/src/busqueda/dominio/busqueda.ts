import { sinTildes } from './ciudad'

// Hasta dónde se puede buscar desde hoy, igual que en la API.
export const diasHaciaAdelante = 90

export interface PedidoBusqueda {
  origen: string
  destino: string
  fecha: string
  regreso?: string
}

export type MotivoRechazo =
  | 'falta-ciudad'
  | 'misma-ciudad'
  | 'fecha-invalida'
  | 'fecha-pasada'
  | 'fecha-lejana'
  | 'regreso-antes'
  | 'regreso-lejano'

const formatoDia = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Lima' })
const formaDeFecha = /^\d{4}-\d{2}-\d{2}$/

// Los días de la búsqueda se cuentan en la hora de Lima, aunque el navegador esté en otra zona.
export function hoyEnLima(ahora: Date): string {
  return formatoDia.format(ahora)
}

export function sumarDias(fecha: string, dias: number): string {
  const dia = new Date(`${fecha}T00:00:00Z`)
  dia.setUTCDate(dia.getUTCDate() + dias)
  return dia.toISOString().slice(0, 10)
}

// Las fechas AAAA-MM-DD se comparan como texto porque ese orden es el mismo que el del calendario.
export function revisarBusqueda(pedido: PedidoBusqueda, hoy: string): MotivoRechazo | null {
  const ultimoDia = sumarDias(hoy, diasHaciaAdelante)
  if (!pedido.origen.trim() || !pedido.destino.trim()) return 'falta-ciudad'
  if (sinTildes(pedido.origen) === sinTildes(pedido.destino)) return 'misma-ciudad'
  if (!formaDeFecha.test(pedido.fecha)) return 'fecha-invalida'
  if (pedido.fecha < hoy) return 'fecha-pasada'
  if (pedido.fecha > ultimoDia) return 'fecha-lejana'
  if (pedido.regreso === undefined) return null
  if (!formaDeFecha.test(pedido.regreso) || pedido.regreso < pedido.fecha) return 'regreso-antes'
  if (pedido.regreso > ultimoDia) return 'regreso-lejano'
  return null
}
