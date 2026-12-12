import { CodigoInvalidoError, CredencialesInvalidasError, SesionVencidaError } from '../dominio/errores'
import type { Panel, Rol } from '../dominio/rol'
import { debeRenovarse, type GrupoUsuarios, type Sesion, type Tokens } from '../dominio/sesion'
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

export type ResultadoCambio = { tipo: 'listo' } | { tipo: 'pideCodigo'; desafio: DesafioPendiente }

export type ResultadoInicio = { tipo: 'dentro'; rol: Rol } | { tipo: 'pideCodigo'; desafio: DesafioPendiente }

// Pasajeros y personal están en grupos de usuarios distintos, pero entran por la misma pantalla: se
// prueba primero en el de pasajeros, que es donde está casi todo el mundo.
const ordenDeBusqueda: GrupoUsuarios[] = ['pasajeros', 'personal']

export function crearAcceso({ proveedores, api, almacen, ahora }: DependenciasAcceso) {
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

  async function sesionVigente(): Promise<Sesion | null> {
    const sesion = almacen.leer()
    if (!sesion || !debeRenovarse(sesion, ahora())) return sesion
    try {
      const renovada = { ...sesion, ...(await proveedores[sesion.grupo].renovar(sesion.renovacion)) }
      almacen.guardar(renovada)
      return renovada
    } catch (error) {
      // Si Cognito tarda, quien ya tiene un acceso que todavía sirve sigue usándolo.
      if (!(error instanceof SesionVencidaError) && sesion.venceEn > ahora()) return sesion
      almacen.borrar()
      return null
    }
  }

  async function cerrarSesion(): Promise<void> {
    const sesion = await sesionVigente()
    if (!sesion) return
    await proveedores[sesion.grupo].cerrarEnTodosLados(sesion.acceso)
    almacen.borrar()
  }

  async function enviarCodigoRecuperacion(correo: string): Promise<void> {
    await Promise.all(ordenDeBusqueda.map((grupo) => proveedores[grupo].enviarCodigoRecuperacion(correo)))
  }

  // Cognito no dice en qué grupo está el correo: el código solo sirve en el grupo donde se envió de verdad.
  async function cambiarContrasena(correo: string, codigo: string, nueva: string): Promise<ResultadoCambio> {
    for (const grupo of ordenDeBusqueda) {
      try {
        await proveedores[grupo].cambiarContrasena(correo, codigo, nueva)
      } catch (error) {
        if (error instanceof CodigoInvalidoError) continue
        throw error
      }
      return cerrarSesionesTrasCambio(grupo, correo, nueva)
    }
    throw new CodigoInvalidoError()
  }

  async function cerrarSesionesTrasCambio(grupo: GrupoUsuarios, correo: string, nueva: string): Promise<ResultadoCambio> {
    const paso = await proveedores[grupo].iniciar(correo, nueva)
    if (paso.tipo === 'pideCodigo') {
      return { tipo: 'pideCodigo', desafio: { ...paso.desafio, grupo } }
    }
    await proveedores[grupo].cerrarEnTodosLados(paso.tokens.acceso)
    return { tipo: 'listo' }
  }

  async function cerrarOtrasSesiones(desafio: DesafioPendiente, codigo: string): Promise<void> {
    const tokens = await proveedores[desafio.grupo].confirmarCodigo(desafio, codigo)
    await proveedores[desafio.grupo].cerrarEnTodosLados(tokens.acceso)
  }

  // conSesion olvida la sesión si la API ya no la acepta: si no, el ruteador la seguiría tomando por
  // buena y nunca pediría iniciar sesión de nuevo.
  async function conSesion<T>(usar: (tokenAcceso: string) => Promise<T>): Promise<T> {
    const sesion = await sesionVigente()
    if (!sesion) throw new SesionVencidaError()
    try {
      return await usar(sesion.acceso)
    } catch (error) {
      if (error instanceof SesionVencidaError) almacen.borrar()
      throw error
    }
  }

  function abrirPanel(panel: Panel): Promise<string> {
    return conSesion((tokenAcceso) => api.nombrePanel(panel, tokenAcceso))
  }

  return {
    iniciarSesion,
    confirmarCodigo,
    sesionVigente,
    cerrarSesion,
    enviarCodigoRecuperacion,
    cambiarContrasena,
    cerrarOtrasSesiones,
    conSesion,
    abrirPanel,
  }
}

export type Acceso = ReturnType<typeof crearAcceso>
