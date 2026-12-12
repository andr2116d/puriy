import { CuentaRechazadaError } from '../dominio/errores'
import { revisarRegistro, type Registro } from '../dominio/registro'
import type { ApiCuentas, Sesiones } from './puertos'

export interface DependenciasCuentas {
  api: ApiCuentas
  sesiones: Sesiones
}

function normalizar(r: Registro): Registro {
  return {
    ...r,
    nombres: r.nombres.trim(),
    apellidos: r.apellidos.trim(),
    numeroDocumento: r.numeroDocumento.trim().toUpperCase(),
    celular: r.celular.trim(),
    correo: r.correo.trim().toLowerCase(),
  }
}

export function crearCuentas({ api, sesiones }: DependenciasCuentas) {
  async function crear(registro: Registro): Promise<string> {
    const limpio = normalizar(registro)
    const campos = revisarRegistro(limpio)
    if (Object.keys(campos).length > 0) {
      throw new CuentaRechazadaError('datos-invalidos', 'Revisa los datos marcados.', campos)
    }
    await api.crear(limpio)
    return limpio.correo
  }

  // confirmar abre la sesión solo si la persona acaba de escribir su contraseña en esta pantalla, y
  // dice si lo logró. La cuenta ya queda confirmada aunque entrar falle: en ese caso la persona
  // inicia sesión a mano, porque el código ya no sirve para intentarlo otra vez.
  async function confirmar(correo: string, codigo: string, contrasena?: string): Promise<boolean> {
    if (!/^\d{6}$/.test(codigo.trim())) {
      throw new CuentaRechazadaError('codigo-invalido', 'El código tiene 6 dígitos.')
    }
    await api.confirmar(correo, codigo.trim())
    if (!contrasena) return false
    try {
      await sesiones.iniciarSesion(correo, contrasena)
      return true
    } catch {
      return false
    }
  }

  function reenviarCodigo(correo: string): Promise<void> {
    return api.reenviarCodigo(correo)
  }

  return { crear, confirmar, reenviarCodigo }
}

export type Cuentas = ReturnType<typeof crearCuentas>
