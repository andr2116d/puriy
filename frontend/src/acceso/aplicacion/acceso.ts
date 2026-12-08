import { CredencialesInvalidasError } from '../dominio/errores'
import type { Rol } from '../dominio/rol'
import type { GrupoUsuarios, Tokens } from '../dominio/sesion'
import type { AlmacenSesion, ApiAcceso, Desafio, ProveedorIdentidad } from './puertos'

export interface DependenciasAcceso {
  proveedores: Record<GrupoUsuarios, ProveedorIdentidad>
  api: ApiAcceso
  almacen: AlmacenSesion
  ahora: () => number
}

export interface DesafioPendiente extends Desafio {
  grupo: GrupoUsuarios
}

export type ResultadoInicio = { tipo: 'dentro'; rol: Rol } | { tipo: 'pideCodigo'; desafio: DesafioPendiente }

// Pasajeros y personal están en grupos de usuarios distintos, pero entran por la misma pantalla: se
// prueba primero en el de pasajeros, que es donde está casi todo el mundo.
const ordenDeBusqueda: GrupoUsuarios[] = ['pasajeros', 'personal']

export function crearAcceso({ proveedores, api, almacen }: DependenciasAcceso) {
  async function abrir(grupo: GrupoUsuarios, tokens: Tokens): Promise<ResultadoInicio> {
    const rol = await api.rolDe(tokens.acceso)
    almacen.guardar({ ...tokens, grupo, rol })
    return { tipo: 'dentro', rol }
  }

  async function iniciarSesion(correo: string, contrasena: string): Promise<ResultadoInicio> {
    for (const grupo of ordenDeBusqueda) {
      try {
        const paso = await proveedores[grupo].iniciar(correo, contrasena)
        if (paso.tipo === 'pideCodigo') {
          return { tipo: 'pideCodigo', desafio: { ...paso.desafio, grupo } }
        }
        return await abrir(grupo, paso.tokens)
      } catch (error) {
        if (!(error instanceof CredencialesInvalidasError)) throw error
      }
    }
    throw new CredencialesInvalidasError()
  }

  async function confirmarCodigo(desafio: DesafioPendiente, codigo: string): Promise<ResultadoInicio> {
    const tokens = await proveedores[desafio.grupo].confirmarCodigo(desafio, codigo)
    return abrir(desafio.grupo, tokens)
  }

  return { iniciarSesion, confirmarCodigo }
}

export type Acceso = ReturnType<typeof crearAcceso>
