import { describe, expect, it } from 'vitest'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import type { ResumenSalida } from '../dominio/salida'
import { crearProgramacion } from './programacion'
import type { ApiProgramacion, Sesiones } from './puertos'

const salida: ResumenSalida = {
  id: 1,
  ruta: 'Lima - Tumbes',
  placa: 'PRY-001',
  saleEn: new Date('2027-01-11T01:00:00Z'),
  llegaEn: new Date('2027-01-11T22:00:00Z'),
  cancelada: false,
  vendidos: 0,
}

class ApiEnMemoria implements ApiProgramacion {
  tokens: string[] = []
  cargado = false

  async cargarDatosIniciales(tokenAcceso: string) {
    this.tokens.push(tokenAcceso)
    const yaEstaban = this.cargado
    this.cargado = true
    return { rutas: 50, buses: 50, salidas: 350, yaEstaban }
  }

  async proximasSalidas(tokenAcceso: string) {
    this.tokens.push(tokenAcceso)
    return this.cargado ? [salida] : []
  }
}

function sesionesCon(token: string | null): Sesiones {
  return {
    async conSesion(usar) {
      if (!token) throw new SesionVencidaError()
      return usar(token)
    },
  }
}

describe('programacion', () => {
  it('carga los datos con el acceso de la sesión y devuelve las salidas nuevas', async () => {
    const api = new ApiEnMemoria()

    const resultado = await crearProgramacion({ api, sesiones: sesionesCon('token-admin') }).cargarDatosIniciales()

    expect(resultado).toEqual({ resumen: { rutas: 50, buses: 50, salidas: 350, yaEstaban: false }, salidas: [salida] })
    expect(api.tokens).toEqual(['token-admin', 'token-admin'])
  })

  it('avisa que los datos ya estaban si se carga dos veces', async () => {
    const programacion = crearProgramacion({ api: new ApiEnMemoria(), sesiones: sesionesCon('token-admin') })
    await programacion.cargarDatosIniciales()

    expect((await programacion.cargarDatosIniciales()).resumen.yaEstaban).toBe(true)
  })

  it('lista las próximas salidas, aunque no haya ninguna', async () => {
    expect(await crearProgramacion({ api: new ApiEnMemoria(), sesiones: sesionesCon('token-admin') }).proximasSalidas()).toEqual([])
  })

  it('no pide nada a la API sin sesión', async () => {
    const api = new ApiEnMemoria()

    await expect(crearProgramacion({ api, sesiones: sesionesCon(null) }).proximasSalidas()).rejects.toThrow(SesionVencidaError)
    expect(api.tokens).toEqual([])
  })
})
