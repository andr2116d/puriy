import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { campo, fecha, numero, texto } from '../../compartido/leerJson'
import type { Descarga } from '../../reserva/dominio/documentos'
import { ReservaRechazadaError } from '../../reserva/dominio/errores'
import { aDocumentos, aEnlace } from '../../reserva/infraestructura/leerDocumentos'
import type { ApiViajes } from '../aplicacion/puertos'
import type { AsientoDeViaje, EstadoDeViaje, Viaje } from '../dominio/viaje'

const estados: readonly string[] = ['pagado', 'en_revision', 'embarcado', 'anulado']

function esEstado(valor: string | undefined): valor is EstadoDeViaje {
  return valor !== undefined && estados.includes(valor)
}

function aAsientos(valor: unknown): AsientoDeViaje[] | undefined {
  if (!Array.isArray(valor)) return undefined
  const asientos = valor.flatMap((uno) => {
    const numeroDeAsiento = numero(uno, 'numero')
    const piso = numero(uno, 'piso')
    const tipo = texto(uno, 'tipo')
    return numeroDeAsiento === undefined || piso === undefined || tipo === undefined ? [] : [{ numero: numeroDeAsiento, piso, tipo }]
  })
  return asientos.length === valor.length ? asientos : undefined
}

function aViaje(cuerpo: unknown): Viaje {
  const codigo = texto(cuerpo, 'codigo')
  const origen = texto(cuerpo, 'origen')
  const destino = texto(cuerpo, 'destino')
  const terminal = texto(cuerpo, 'terminal')
  const saleEn = fecha(cuerpo, 'saleEn')
  const asientos = aAsientos(campo(cuerpo, 'asientos'))
  const totalCentimos = numero(cuerpo, 'totalCentimos')
  const estado = texto(cuerpo, 'estado')
  const documentos = aDocumentos(campo(cuerpo, 'documentos'))
  if (
    documentos === undefined ||
    codigo === undefined ||
    origen === undefined ||
    destino === undefined ||
    terminal === undefined ||
    saleEn === undefined ||
    asientos === undefined ||
    totalCentimos === undefined ||
    !esEstado(estado)
  ) {
    throw new Error('la API devolvió un viaje incompleto')
  }
  return { codigo, origen, destino, terminal, saleEn, asientos, totalCentimos, estado, documentos }
}

// pedirOk deja pasar solo la respuesta 200. Un rechazo con código (el viaje o el archivo que no es
// de la cuenta, el boleto que todavía se prepara) llega a la pantalla con el mensaje de la API.
async function pedirOk(ruta: string, tokenAcceso: string): Promise<unknown> {
  const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso)
  if (estado === 200) return cuerpo
  const codigo = texto(cuerpo, 'codigo')
  if (codigo !== undefined) throw new ReservaRechazadaError(codigo, texto(cuerpo, 'error') ?? 'No se pudo completar el pedido.')
  throw new Error(`la API respondió ${estado} en ${ruta}`)
}

function consultaDe(descarga: Descarga): URLSearchParams {
  const consulta = new URLSearchParams({ archivo: descarga.archivo })
  if (descarga.archivo === 'boleto') consulta.set('asiento', String(descarga.asiento))
  return consulta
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

    async unViaje(tokenAcceso, codigo) {
      return aViaje(await pedirOk(`/api/mis-viajes/${encodeURIComponent(codigo)}`, tokenAcceso))
    },

    async descargar(tokenAcceso, codigo, descarga) {
      return aEnlace(await pedirOk(`/api/mis-viajes/${encodeURIComponent(codigo)}/descarga?${consultaDe(descarga)}`, tokenAcceso))
    },
  }
}