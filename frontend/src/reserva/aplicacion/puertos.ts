import type { Asiento, Compra, TramoDeSalida } from '../dominio/mapa'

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

export interface ApiReserva {
  mapa(viaje: TramoDeSalida, comprador: Comprador, compra?: string): Promise<Asiento[]>
  apartar(viaje: TramoDeSalida, comprador: Comprador, pedido: PedidoApartado): Promise<Compra>
  soltar(compra: string, asiento: number, comprador: Comprador): Promise<void>
  compra(compra: string, comprador: Comprador): Promise<Compra>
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
