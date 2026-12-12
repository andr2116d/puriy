import { revisarDocumento, type TipoDocumento } from '@/persona/dominio/persona'

import type { Documentos } from './documentos'

// Consulta es lo que pide «Mis compras» sin cuenta: el código de reserva y el documento de quien
// compró. Los dos juntos protegen la compra, porque el código solo se adivina con muchos intentos.
export interface Consulta {
  codigo: string
  tipoDocumento: TipoDocumento
  numeroDocumento: string
}

export interface CompraHecha {
  codigo: string
  origen: string
  destino: string
  saleEn: Date
  asientos: number[]
  totalCentimos: number
  anulada: boolean
  documentos: Documentos
}

export const consultaVacia = (): Consulta => ({ codigo: '', tipoDocumento: 'DNI', numeroDocumento: '' })

export function normalizarConsulta({ codigo, tipoDocumento, numeroDocumento }: Consulta): Consulta {
  return { codigo: codigo.trim().toUpperCase(), tipoDocumento, numeroDocumento: numeroDocumento.trim().toUpperCase() }
}

export function revisarConsulta(consulta: Consulta): Record<string, string> {
  const { codigo, tipoDocumento, numeroDocumento } = normalizarConsulta(consulta)
  const errores: Record<string, string> = {}
  if (!/^[A-Z0-9]{6}$/.test(codigo)) errores.codigo = 'El código de reserva tiene 6 letras o números.'
  const regla = revisarDocumento(tipoDocumento, numeroDocumento)
  if (regla) errores.numeroDocumento = regla
  return errores
}

const formatoDia = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'America/Lima',
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})
const formatoHora = new Intl.DateTimeFormat('es-PE', { timeZone: 'America/Lima', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

// El bus sale de Perú, por eso la hora es la de Lima aunque quien consulta esté en otro país.
export function formatearSalida(saleEn: Date): { dia: string; hora: string } {
  return { dia: formatoDia.format(saleEn), hora: formatoHora.format(saleEn) }
}
