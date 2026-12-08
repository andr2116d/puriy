import type { Rol } from './rol'

export type GrupoUsuarios = 'pasajeros' | 'personal'

export interface Tokens {
  acceso: string
  renovacion: string
  venceEn: number
}

export interface Sesion extends Tokens {
  grupo: GrupoUsuarios
  rol: Rol
}

// Se renueva un poco antes de que venza, para que un pedido en camino no llegue con el acceso vencido.
const margenRenovacion = 60_000

export function debeRenovarse(tokens: Tokens, ahora: number): boolean {
  return tokens.venceEn - ahora < margenRenovacion
}
