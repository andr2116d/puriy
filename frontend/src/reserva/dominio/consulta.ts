import { reglaDocumento, type TipoDocumento } from './viajeros'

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
}

export const consultaVacia = (): Consulta => ({ codigo: '', tipoDocumento: 'DNI', numeroDocumento: '' })

export function normalizarConsulta({ codigo, tipoDocumento, numeroDocumento }: Consulta): Consulta {
  return { codigo: codigo.trim().toUpperCase(), tipoDocumento, numeroDocumento: numeroDocumento.trim().toUpperCase() }
}

export function revisarConsulta(consulta: Consulta): Record<string, string> {
  const { codigo, tipoDocumento, numeroDocumento } = normalizarConsulta(consulta)
  const errores: Record<string, string> = {}
  if (!/^[A-Z0-9]{6}$/.test(codigo)) errores.codigo = 'El código de reserva tiene 6 letras o números.'
  const regla = reglaDocumento(tipoDocumento, numeroDocumento)
  if (regla) errores.numeroDocumento = regla
  return errores
}
