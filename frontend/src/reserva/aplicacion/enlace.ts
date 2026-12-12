import { ReservaRechazadaError } from '../dominio/errores'
import type { Compra } from '../dominio/mapa'
import type { Pago } from '../dominio/pago'
import type { ApiReserva } from './puertos'

// EnlaceDePago es la compra que un agente armó por teléfono. El secreto viaja después del # de la
// dirección, que el navegador nunca manda a un servidor, y reemplaza a la sesión de quien compra.
export interface EnlaceDePago {
  compra: string
  secreto: string
}

export function crearEnlaces({ api }: { api: Pick<ApiReserva, 'compra' | 'resumenPago' | 'pagar'> }) {
  return {
    // Una compra ya pagada o vencida no está en curso; el resumen del pago dice cuál de las dos es.
    async compraEnCurso({ compra, secreto }: EnlaceDePago): Promise<Compra | null> {
      try {
        return await api.compra(compra, { sesion: secreto })
      } catch (error) {
        if (error instanceof ReservaRechazadaError) return null
        throw error
      }
    },
    resumenPago: ({ compra, secreto }: EnlaceDePago): Promise<Pago> => api.resumenPago(compra, { sesion: secreto }),
    pagar: ({ compra, secreto }: EnlaceDePago, token: string): Promise<Pago> => api.pagar(compra, token, { sesion: secreto }),
  }
}

export type Enlaces = ReturnType<typeof crearEnlaces>
