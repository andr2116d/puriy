import type { Panel, Rol } from '../dominio/rol'
import type { Sesion, Tokens } from '../dominio/sesion'

export interface Desafio {
  sesion: string
  usuario: string
}

export type PasoInicio = { tipo: 'listo'; tokens: Tokens } | { tipo: 'pideCodigo'; desafio: Desafio }

export interface ProveedorIdentidad {
  iniciar(correo: string, contrasena: string): Promise<PasoInicio>
  confirmarCodigo(desafio: Desafio, codigo: string): Promise<Tokens>
  renovar(tokenRenovacion: string): Promise<Tokens>
  cerrarEnTodosLados(tokenAcceso: string): Promise<void>
  enviarCodigoRecuperacion(correo: string): Promise<void>
  cambiarContrasena(correo: string, codigo: string, nueva: string): Promise<void>
}

export interface ApiAcceso {
  rolDe(tokenAcceso: string): Promise<Rol>
  nombrePanel(panel: Panel, tokenAcceso: string): Promise<string>
}

export interface AlmacenSesion {
  leer(): Sesion | null
  guardar(sesion: Sesion): void
  borrar(): void
}
