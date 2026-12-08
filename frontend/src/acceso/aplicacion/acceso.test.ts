import { describe, expect, it } from 'vitest'

import {
  CodigoInvalidoError,
  CredencialesInvalidasError,
  DemasiadosIntentosError,
} from '../dominio/errores'
import type { Rol } from '../dominio/rol'
import type { Sesion, Tokens } from '../dominio/sesion'
import { crearAcceso } from './acceso'
import type { AlmacenSesion, ApiAcceso, Desafio, PasoInicio, ProveedorIdentidad } from './puertos'

const ahora = Date.parse('2026-12-08T10:00:00Z')

interface Cuenta {
  contrasena: string
  pideCodigo?: string
}

class ProveedorEnMemoria implements ProveedorIdentidad {
  intentos: string[] = []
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

  private tokensPara(correo: string): Tokens {
    return { acceso: `acceso-${this.nombre}-${correo}`, renovacion: `renovacion-${correo}`, venceEn: ahora + 3_600_000 }
  }
}

class ApiEnMemoria implements ApiAcceso {
  constructor(private roles: Record<string, Rol>) {}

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
    { 'ana@correo.pe': { contrasena: 'Viaje2026' } },
    errorPasajeros,
  )
  const personal = new ProveedorEnMemoria('personal', {
    'sofia@puriy.pe': { contrasena: 'Turno2026', pideCodigo: '482913' },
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
