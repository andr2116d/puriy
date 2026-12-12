import type { CompraHecha, Consulta } from '../dominio/consulta'
import type { Descarga } from '../dominio/documentos'
import type { Asiento, Compra, TramoDeSalida } from '../dominio/mapa'
import type { Pago } from '../dominio/pago'
import type { Persona, Viajeros } from '../dominio/viajeros'

// Comprador identifica a quien compra: su navegador y, si tiene sesión, su token.
export interface Comprador {
  sesion: string
  token?: string
}

export interface PedidoApartado {
  asiento: number
  necesitaPreferencial: boolean
  compra?: string
}

// ViajerosDeCompra pone a cada persona en su asiento.
export type ViajerosDeCompra = Omit<Viajeros, 'pasajeros'> & { pasajeros: (Persona & { asiento: number })[] }

export interface ApiReserva {
  mapa(viaje: TramoDeSalida, comprador: Comprador, compra?: string): Promise<Asiento[]>
  apartar(viaje: TramoDeSalida, comprador: Comprador, pedido: PedidoApartado): Promise<Compra>
  soltar(compra: string, asiento: number, comprador: Comprador): Promise<void>
  compra(compra: string, comprador: Comprador): Promise<Compra>
  guardarViajeros(compra: string, comprador: Comprador, viajeros: ViajerosDeCompra): Promise<void>
  resumenPago(compra: string, comprador: Comprador): Promise<Pago>
  pagar(compra: string, token: string, comprador: Comprador): Promise<Pago>
}

export interface AlmacenCompra {
  sesion(): string
  leer(clave: string): string | null
  guardar(clave: string, compra: string): void
  borrar(clave: string): void
}

export interface Oyente {
  conectar(): void
  cambiar(): void
  cortarse(): void
}

export interface AvisosDeAsientos {
  // Devuelve la función que deja de escuchar.
  escuchar(salidaId: number, token: string, al: Oyente): () => void
}

export interface SesionesDeCompra {
  sesionVigente(): Promise<{ acceso: string } | null>
}

export interface ApiConsultas {
  buscarCompra(consulta: Consulta): Promise<CompraHecha>
  descargar(consulta: Consulta, descarga: Descarga): Promise<string>
}
