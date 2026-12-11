import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { campo, fecha, numero, texto } from '../../compartido/leerJson'
import { aDocumentos } from '../../reserva/infraestructura/leerDocumentos'
import type { ApiViajes } from '../aplicacion/puertos'
import type { EstadoDeViaje, Viaje } from '../dominio/viaje'

const estados: readonly string[] = ['pagado', 'embarcado', 'anulado']

function esEstado(valor: string | undefined): valor is EstadoDeViaje {
  return valor !== undefined && estados.includes(valor)
}

function numeros(valor: unknown): number[] | undefined {
  return Array.isArray(valor) && valor.every((elemento): elemento is number => typeof elemento === 'number')
    ? valor
    : undefined
}

function aViaje(cuerpo: unknown): Viaje {
  const codigo = texto(cuerpo, 'codigo')
  const origen = texto(cuerpo, 'origen')
  const destino = texto(cuerpo, 'destino')
  const saleEn = fecha(cuerpo, 'saleEn')
  const asientos = numeros(campo(cuerpo, 'asientos'))
  const totalCentimos = numero(cuerpo, 'totalCentimos')
  const estado = texto(cuerpo, 'estado')
  const documentos = aDocumentos(campo(cuerpo, 'documentos'))
  if (
    documentos === undefined ||
    codigo === undefined ||
    origen === undefined ||
    destino === undefined ||
    saleEn === undefined ||
    asientos === undefined ||
    totalCentimos === undefined ||
    !esEstado(estado)
  ) {
    throw new Error('la API devolvió un viaje incompleto')
  }
  return { codigo, origen, destino, saleEn, asientos, totalCentimos, estado, documentos }
}

export function crearApiViajes(): ApiViajes {
  return {
    async misViajes(tokenAcceso, cuales, pagina) {
      const ruta = `/api/mis-viajes?tipo=${cuales}&pagina=${pagina}`
      const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso)
      if (estado !== 200) throw new Error(`la API respondió ${estado} en ${ruta}`)
      const viajes = campo(cuerpo, 'viajes')
      const hayMas = campo(cuerpo, 'hayMas')
      if (!Array.isArray(viajes) || typeof hayMas !== 'boolean') {
        throw new Error('la API no devolvió la lista de viajes')
      }
      return { viajes: viajes.map(aViaje), hayMas }
    },
  }
}