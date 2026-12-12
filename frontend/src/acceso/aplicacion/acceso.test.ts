import { describe, expect, it } from 'vitest'

import {
  CodigoInvalidoError,
  ContrasenaDebilError,
  CredencialesInvalidasError,
  DemasiadosIntentosError,
  SesionVencidaError,
  SinPermisoError,
} from '../dominio/errores'
import type { Panel, Rol } from '../dominio/rol'
import type { Sesion, Tokens } from '../dominio/sesion'
import { crearAcceso } from './acceso'
import type { AlmacenSesion, ApiAcceso, Desafio, PasoInicio, ProveedorIdentidad } from './puertos'

const ahora = Date.parse('2026-12-08T10:00:00Z')

interface Cuenta {
  contrasena: string
  pideCodigo?: string
  codigoRecuperacion?: string
}

class ProveedorEnMemoria implements ProveedorIdentidad {
  intentos: string[] = []
  cerradas: string[] = []
  renovacionesRevocadas = new Set<string>()
  codigosEnviados: string[] = []
  caido = false
  private desafios = new Map<string, string>()

  constructor(
    private nombre: string,
    private cuentas: Record<string, Cuenta>,
    private error?: Error,
  ) {}

  async iniciar(correo: string, contrasena: string): Promise<PasoInicio> {
    this.intentos.push(correo)
    if (this.error) throw this.error
    const cuenta = this.cuentas[correo]
    if (!cuenta || cuenta.contrasena !== contrasena) throw new CredencialesInvalidasError()
    if (cuenta.pideCodigo) {
      const sesion = `desafio-${this.nombre}-${correo}`
      this.desafios.set(sesion, cuenta.pideCodigo)
      return { tipo: 'pideCodigo', desafio: { sesion, usuario: correo } }
    }
    return { tipo: 'listo', tokens: this.tokensPara(correo) }
  }

  async confirmarCodigo(desafio: Desafio, codigo: string): Promise<Tokens> {
    if (this.desafios.get(desafio.sesion) !== codigo) throw new CodigoInvalidoError()
    return this.tokensPara(desafio.usuario)
  }

  async renovar(tokenRenovacion: string): Promise<Tokens> {
    if (this.caido) throw new Error('Cognito no responde')
    if (this.renovacionesRevocadas.has(tokenRenovacion)) throw new SesionVencidaError()
    return { acceso: `renovado-${tokenRenovacion}`, renovacion: tokenRenovacion, venceEn: ahora + 3_600_000 }
  }

  async cerrarEnTodosLados(tokenAcceso: string): Promise<void> {
    this.cerradas.push(tokenAcceso)
  }

  async enviarCodigoRecuperacion(correo: string): Promise<void> {
    this.codigosEnviados.push(correo)
  }

  async cambiarContrasena(correo: string, codigo: string, nueva: string): Promise<void> {
    if (nueva.length < 8) throw new ContrasenaDebilError()
    const cuenta = this.cuentas[correo]
    if (!cuenta || cuenta.codigoRecuperacion !== codigo) throw new CodigoInvalidoError()
    cuenta.contrasena = nueva
  }

  private tokensPara(correo: string): Tokens {
    return { acceso: `acceso-${this.nombre}-${correo}`, renovacion: `renovacion-${correo}`, venceEn: ahora + 3_600_000 }
  }
}

class ApiEnMemoria implements ApiAcceso {
  constructor(private roles: Record<string, Rol>) {}

  async nombrePanel(panel: Panel, tokenAcceso: string): Promise<string> {
    if (tokenAcceso === 'acceso-revocado') throw new SesionVencidaError()
    if (tokenAcceso === 'acceso-guardado' && panel === 'mis-viajes') return 'Mis viajes'
    throw new SinPermisoError()
  }

  async rolDe(tokenAcceso: string): Promise<Rol> {
    const rol = this.roles[tokenAcceso]
    if (!rol) throw new Error(`token desconocido ${tokenAcceso}`)
    return rol
  }
}

class AlmacenEnMemoria implements AlmacenSesion {
  sesion: Sesion | null = null

  leer() {
    return this.sesion
  }
  guardar(sesion: Sesion) {
    this.sesion = sesion
  }
  borrar() {
    this.sesion = null
  }
}

function escenario({ errorPasajeros }: { errorPasajeros?: Error } = {}) {
  const pasajeros = new ProveedorEnMemoria(
    'pasajeros',
    { 'ana@correo.pe': { contrasena: 'Viaje2026', codigoRecuperacion: '111111' } },
    errorPasajeros,
  )
  const personal = new ProveedorEnMemoria('personal', {
    'sofia@puriy.pe': { contrasena: 'Turno2026', pideCodigo: '482913', codigoRecuperacion: '222222' },
  })
  const api = new ApiEnMemoria({
    'acceso-pasajeros-ana@correo.pe': 'pasajero',
    'acceso-personal-sofia@puriy.pe': 'supervisor',
  })
  const almacen = new AlmacenEnMemoria()
  const acceso = crearAcceso({ proveedores: { pasajeros, personal }, api, almacen, ahora: () => ahora })
  return { acceso, pasajeros, personal, almacen }
}

describe('iniciarSesion', () => {
  it('deja dentro a una pasajera con el rol que dice la API', async () => {
    const { acceso, almacen } = escenario()

    const resultado = await acceso.iniciarSesion('ana@correo.pe', 'Viaje2026')

    expect(resultado).toEqual({ tipo: 'dentro', rol: 'pasajero' })
    expect(almacen.sesion).toMatchObject({ grupo: 'pasajeros', rol: 'pasajero', acceso: 'acceso-pasajeros-ana@correo.pe' })
  })

  it('pide el código del autenticador al personal sin abrirle la sesión', async () => {
    const { acceso, almacen } = escenario()

    const resultado = await acceso.iniciarSesion('sofia@puriy.pe', 'Turno2026')

    expect(resultado.tipo).toBe('pideCodigo')
    expect(almacen.sesion).toBeNull()
  })

  it('da el mismo error con un correo desconocido y con una contraseña mala', async () => {
    const { acceso } = escenario()

    await expect(acceso.iniciarSesion('nadie@correo.pe', 'Viaje2026')).rejects.toThrow(CredencialesInvalidasError)
    await expect(acceso.iniciarSesion('ana@correo.pe', 'otra')).rejects.toThrow(CredencialesInvalidasError)
  })

  it('no busca en el personal cuando los pasajeros piden esperar', async () => {
    const { acceso, personal } = escenario({ errorPasajeros: new DemasiadosIntentosError() })

    await expect(acceso.iniciarSesion('sofia@puriy.pe', 'Turno2026')).rejects.toThrow(DemasiadosIntentosError)
    expect(personal.intentos).toEqual([])
  })
})

describe('confirmarCodigo', () => {
  it('abre la sesión del personal con el código correcto', async () => {
    const { acceso, almacen } = escenario()
    const paso = await acceso.iniciarSesion('sofia@puriy.pe', 'Turno2026')
    if (paso.tipo !== 'pideCodigo') throw new Error('se esperaba el pedido de código')

    const resultado = await acceso.confirmarCodigo(paso.desafio, '482913')

    expect(resultado).toEqual({ tipo: 'dentro', rol: 'supervisor' })
    expect(almacen.sesion).toMatchObject({ grupo: 'personal', rol: 'supervisor' })
  })

  it('no abre la sesión con un código equivocado', async () => {
    const { acceso, almacen } = escenario()
    const paso = await acceso.iniciarSesion('sofia@puriy.pe', 'Turno2026')
    if (paso.tipo !== 'pideCodigo') throw new Error('se esperaba el pedido de código')

    await expect(acceso.confirmarCodigo(paso.desafio, '000000')).rejects.toThrow(CodigoInvalidoError)
    expect(almacen.sesion).toBeNull()
  })
})

function sesionGuardada(minutosParaVencer: number): Sesion {
  return {
    grupo: 'pasajeros',
    rol: 'pasajero',
    acceso: 'acceso-guardado',
    renovacion: 'renovacion-guardada',
    venceEn: ahora + minutosParaVencer * 60_000,
  }
}

describe('sesionVigente', () => {
  it('no hay sesión si nadie inició', async () => {
    const { acceso } = escenario()

    expect(await acceso.sesionVigente()).toBeNull()
  })

  it('devuelve la sesión guardada mientras el acceso dure', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = sesionGuardada(30)

    expect(await acceso.sesionVigente()).toEqual(sesionGuardada(30))
  })

  it('renueva sola un acceso que está por vencer y la guarda', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = sesionGuardada(-61)

    const sesion = await acceso.sesionVigente()

    expect(sesion).toMatchObject({ acceso: 'renovado-renovacion-guardada', rol: 'pasajero', venceEn: ahora + 3_600_000 })
    expect(almacen.sesion).toEqual(sesion)
  })

  it('olvida la sesión cuando ya no se puede renovar', async () => {
    const { acceso, almacen, pasajeros } = escenario()
    almacen.sesion = sesionGuardada(-61)
    pasajeros.renovacionesRevocadas.add('renovacion-guardada')

    expect(await acceso.sesionVigente()).toBeNull()
    expect(almacen.sesion).toBeNull()
  })

  it('sigue con el acceso que aún sirve si Cognito no responde al renovar', async () => {
    const { acceso, almacen, pasajeros } = escenario()
    almacen.sesion = sesionGuardada(0.5)
    pasajeros.caido = true

    expect(await acceso.sesionVigente()).toEqual(sesionGuardada(0.5))
  })

  it('no da por buena una sesión vencida si Cognito no responde', async () => {
    const { acceso, almacen, pasajeros } = escenario()
    almacen.sesion = sesionGuardada(-1)
    pasajeros.caido = true

    expect(await acceso.sesionVigente()).toBeNull()
  })
})

describe('cerrarSesion', () => {
  it('cierra la sesión en todos lados y la olvida en este navegador', async () => {
    const { acceso, almacen, pasajeros } = escenario()
    almacen.sesion = sesionGuardada(30)

    await acceso.cerrarSesion()

    expect(pasajeros.cerradas).toEqual(['acceso-guardado'])
    expect(almacen.sesion).toBeNull()
  })

  it('no hace nada si no había sesión', async () => {
    const { acceso, pasajeros } = escenario()

    await acceso.cerrarSesion()

    expect(pasajeros.cerradas).toEqual([])
  })
})

describe('enviarCodigoRecuperacion', () => {
  it('lo pide en los dos grupos, sin decir en cuál está el correo', async () => {
    const { acceso, pasajeros, personal } = escenario()

    await acceso.enviarCodigoRecuperacion('sofia@puriy.pe')

    expect(pasajeros.codigosEnviados).toEqual(['sofia@puriy.pe'])
    expect(personal.codigosEnviados).toEqual(['sofia@puriy.pe'])
  })
})

describe('cambiarContrasena', () => {
  it('cambia la contraseña de una pasajera y cierra sus demás sesiones', async () => {
    const { acceso, almacen, pasajeros } = escenario()

    const resultado = await acceso.cambiarContrasena('ana@correo.pe', '111111', 'NuevoViaje1')

    expect(resultado).toEqual({ tipo: 'listo' })
    expect(pasajeros.cerradas).toEqual(['acceso-pasajeros-ana@correo.pe'])
    expect(almacen.sesion).toBeNull()
    await expect(acceso.iniciarSesion('ana@correo.pe', 'NuevoViaje1')).resolves.toMatchObject({ tipo: 'dentro' })
  })

  it('pide el código del autenticador al personal para cerrar sus demás sesiones', async () => {
    const { acceso, almacen, personal } = escenario()

    const resultado = await acceso.cambiarContrasena('sofia@puriy.pe', '222222', 'NuevoTurno1')
    if (resultado.tipo !== 'pideCodigo') throw new Error('se esperaba el pedido de código')
    await acceso.cerrarOtrasSesiones(resultado.desafio, '482913')

    expect(personal.cerradas).toEqual(['acceso-personal-sofia@puriy.pe'])
    expect(almacen.sesion).toBeNull()
  })

  it('rechaza un código que no es de ningún grupo', async () => {
    const { acceso } = escenario()

    await expect(acceso.cambiarContrasena('ana@correo.pe', '999999', 'NuevoViaje1')).rejects.toThrow(CodigoInvalidoError)
  })

  it('avisa que la contraseña nueva es débil', async () => {
    const { acceso } = escenario()

    await expect(acceso.cambiarContrasena('ana@correo.pe', '111111', 'corta')).rejects.toThrow(ContrasenaDebilError)
  })
})

describe('abrirPanel', () => {
  it('trae el panel con el acceso de la sesión', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = sesionGuardada(30)

    expect(await acceso.abrirPanel('mis-viajes')).toBe('Mis viajes')
  })

  it('respeta lo que la API decide sobre el permiso', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = sesionGuardada(30)

    await expect(acceso.abrirPanel('venta-terminal')).rejects.toThrow(SinPermisoError)
  })

  it('olvida la sesión si la API ya no la acepta', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = { ...sesionGuardada(30), acceso: 'acceso-revocado' }

    await expect(acceso.abrirPanel('mis-viajes')).rejects.toThrow(SesionVencidaError)
    expect(almacen.sesion).toBeNull()
  })

  it('pide iniciar sesión si no la hay', async () => {
    const { acceso } = escenario()

    await expect(acceso.abrirPanel('mis-viajes')).rejects.toThrow(SesionVencidaError)
  })
})

describe('conSesion', () => {
  it('entrega el acceso vigente a quien lo pide', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = sesionGuardada(30)

    expect(await acceso.conSesion(async (token) => `usado con ${token}`)).toBe(`usado con ${sesionGuardada(30).acceso}`)
  })

  it('olvida la sesión si la API ya no la acepta', async () => {
    const { acceso, almacen } = escenario()
    almacen.sesion = sesionGuardada(30)

    await expect(
      acceso.conSesion(async () => {
        throw new SesionVencidaError()
      }),
    ).rejects.toThrow(SesionVencidaError)
    expect(almacen.sesion).toBeNull()
  })

  it('no llama a nadie si no hay sesión', async () => {
    const { acceso } = escenario()
    let llamado = false

    await expect(
      acceso.conSesion(async () => {
        llamado = true
      }),
    ).rejects.toThrow(SesionVencidaError)
    expect(llamado).toBe(false)
  })
})
