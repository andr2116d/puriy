import { campo, pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import type { ApiProgramacion } from '../aplicacion/puertos'
import { CargaNoDisponibleError } from '../dominio/errores'
import type { ResumenCarga, ResumenSalida } from '../dominio/salida'

async function pedir(ruta: string, tokenAcceso: string, metodo?: string): Promise<unknown> {
  const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso, metodo)
  if (estado !== 200) throw new Error(`la API respondió ${estado} en ${ruta}`)
  return cuerpo
}

function numero(cuerpo: unknown, nombre: string): number | undefined {
  const valor = campo(cuerpo, nombre)
  return typeof valor === 'number' ? valor : undefined
}

function texto(cuerpo: unknown, nombre: string): string | undefined {
  const valor = campo(cuerpo, nombre)
  return typeof valor === 'string' ? valor : undefined
}

function fecha(cuerpo: unknown, nombre: string): Date | undefined {
  const valor = new Date(texto(cuerpo, nombre) ?? Number.NaN)
  return Number.isNaN(valor.getTime()) ? undefined : valor
}

function aResumenCarga(cuerpo: unknown): ResumenCarga {
  const [rutas, buses, salidas] = ['rutas', 'buses', 'salidas'].map((nombre) => numero(cuerpo, nombre))
  const yaEstaban = campo(cuerpo, 'yaEstaban')
  if (rutas === undefined || buses === undefined || salidas === undefined || typeof yaEstaban !== 'boolean') {
    throw new Error('la API no devolvió el resumen de la carga')
  }
  return { rutas, buses, salidas, yaEstaban }
}

function aResumenSalida(cuerpo: unknown): ResumenSalida {
  const id = numero(cuerpo, 'id')
  const ruta = texto(cuerpo, 'ruta')
  const placa = texto(cuerpo, 'placa')
  const saleEn = fecha(cuerpo, 'saleEn')
  const llegaEn = fecha(cuerpo, 'llegaEn')
  const cancelada = campo(cuerpo, 'cancelada')
  const vendidos = numero(cuerpo, 'vendidos')
  if (
    id === undefined ||
    ruta === undefined ||
    placa === undefined ||
    saleEn === undefined ||
    llegaEn === undefined ||
    typeof cancelada !== 'boolean' ||
    vendidos === undefined
  ) {
    throw new Error('la API devolvió una salida incompleta')
  }
  return { id, ruta, placa, saleEn, llegaEn, cancelada, vendidos }
}

export function crearApiProgramacion(): ApiProgramacion {
  return {
    async cargarDatosIniciales(tokenAcceso) {
      const ruta = '/api/admin/datos-iniciales'
      const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso, 'POST')
      if (estado === 404) throw new CargaNoDisponibleError()
      if (estado !== 200) throw new Error(`la API respondió ${estado} en ${ruta}`)
      return aResumenCarga(cuerpo)
    },

    async proximasSalidas(tokenAcceso) {
      const cuerpo = await pedir('/api/admin/salidas', tokenAcceso)
      if (!Array.isArray(cuerpo)) throw new Error('la API no devolvió la lista de salidas')
      return cuerpo.map(aResumenSalida)
    },
  }
}
