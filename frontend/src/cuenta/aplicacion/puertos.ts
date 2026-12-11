import type { Registro } from '../dominio/registro'

export interface ApiCuentas {
  crear(registro: Registro): Promise<void>
  confirmar(correo: string, codigo: string): Promise<void>
  reenviarCodigo(correo: string): Promise<void>
}

export interface Sesiones {
  iniciarSesion(correo: string, contrasena: string): Promise<unknown>
}
