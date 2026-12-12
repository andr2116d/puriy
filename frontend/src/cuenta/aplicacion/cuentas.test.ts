import { describe, expect, it } from 'vitest'

import { CuentaRechazadaError } from '../dominio/errores'
import { registroVacio, versionTerminos, type Registro } from '../dominio/registro'
import { crearCuentas } from './cuentas'
import type { ApiCuentas, Sesiones } from './puertos'

function apiEnMemoria(falla?: Error) {
  const llamadas: string[] = []
  const api: ApiCuentas = {
    async crear(r) {
      llamadas.push(`crear ${r.correo}`)
      if (falla) throw falla
    },
    async confirmar(correo, codigo) {
      llamadas.push(`confirmar ${correo} ${codigo}`)
      if (falla) throw falla
    },
    async reenviarCodigo(correo) {
      llamadas.push(`reenviar ${correo}`)
    },
  }
  return { api, llamadas }
}

function sesionesEnMemoria() {
  const iniciadas: string[] = []
  const sesiones: Sesiones = {
    async iniciarSesion(correo) {
      iniciadas.push(correo)
      return { tipo: 'dentro', rol: 'pasajero' }
    },
  }
  return { sesiones, iniciadas }
}

const ana = (): Registro => ({
  ...registroVacio(),
  nombres: ' Ana ',
  apellidos: 'Quispe',
  numeroDocumento: ' 45678912 ',
  celular: '987654321',
  correo: ' Ana@Correo.pe ',
  contrasena: 'viajes2026',
  terminos: versionTerminos,
})

describe('cuentas de pasajeros', () => {
  it('no llama a la API si algún dato no cumple', async () => {
    const { api, llamadas } = apiEnMemoria()
    const cuentas = crearCuentas({ api, sesiones: sesionesEnMemoria().sesiones })

    await expect(cuentas.crear({ ...ana(), celular: '044123456' })).rejects.toMatchObject({
      codigo: 'datos-invalidos',
      campos: { celular: 'El celular debe tener 9 dígitos y empezar con 9.' },
    })
    expect(llamadas).toEqual([])
  })

  it('manda los datos sin espacios a los lados y el correo en minúsculas', async () => {
    const enviados: Registro[] = []
    const { api } = apiEnMemoria()
    api.crear = async (r) => void enviados.push(r)
    const cuentas = crearCuentas({ api, sesiones: sesionesEnMemoria().sesiones })

    await cuentas.crear(ana())

    expect(enviados[0]).toMatchObject({ nombres: 'Ana', numeroDocumento: '45678912', correo: 'ana@correo.pe' })
  })

  it('al confirmar el correo inicia la sesión con la contraseña que acaba de elegir', async () => {
    const { api, llamadas } = apiEnMemoria()
    const { sesiones, iniciadas } = sesionesEnMemoria()
    const cuentas = crearCuentas({ api, sesiones })

    await expect(cuentas.confirmar('ana@correo.pe', '000007', 'viajes2026')).resolves.toBe(true)

    expect(llamadas).toEqual(['confirmar ana@correo.pe 000007'])
    expect(iniciadas).toEqual(['ana@correo.pe'])
  })

  it('sin la contraseña a mano solo confirma, y la persona inicia sesión después', async () => {
    const { api } = apiEnMemoria()
    const { sesiones, iniciadas } = sesionesEnMemoria()

    await expect(crearCuentas({ api, sesiones }).confirmar('ana@correo.pe', '000007')).resolves.toBe(false)

    expect(iniciadas).toEqual([])
  })

  it('si entrar falla después de confirmar, la cuenta queda confirmada igual', async () => {
    const { api } = apiEnMemoria()
    const sesiones: Sesiones = {
      iniciarSesion: async () => {
        throw new Error('Cognito no responde')
      },
    }

    await expect(crearCuentas({ api, sesiones }).confirmar('ana@correo.pe', '000007', 'viajes2026')).resolves.toBe(false)
  })

  it('si el código no sirve no inicia sesión', async () => {
    const { api } = apiEnMemoria(new CuentaRechazadaError('codigo-invalido', 'El código no coincide.'))
    const { sesiones, iniciadas } = sesionesEnMemoria()

    await expect(crearCuentas({ api, sesiones }).confirmar('ana@correo.pe', '000008', 'viajes2026')).rejects.toBeInstanceOf(
      CuentaRechazadaError,
    )
    expect(iniciadas).toEqual([])
  })

  it('rechaza un código que no son 6 dígitos sin llamar a la API', async () => {
    const { api, llamadas } = apiEnMemoria()

    await expect(crearCuentas({ api, sesiones: sesionesEnMemoria().sesiones }).confirmar('ana@correo.pe', '12a456')).rejects.toMatchObject({
      codigo: 'codigo-invalido',
    })
    expect(llamadas).toEqual([])
  })
})
