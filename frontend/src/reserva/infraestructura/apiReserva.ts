import { campo, fecha, numero, texto } from '../../compartido/leerJson'
import type { ApiConsultas, ApiReserva, Comprador } from '../aplicacion/puertos'
import type { CompraHecha } from '../dominio/consulta'
import { ReservaRechazadaError } from '../dominio/errores'
import type { Asiento, Compra, EstadoAsiento } from '../dominio/mapa'
import type { EstadoPago, Pago } from '../dominio/pago'
import { aDocumentos, aEnlace } from './leerDocumentos'

const estados: EstadoAsiento[] = ['libre', 'vendido', 'apartado', 'tuyo']
const estadosDePago: EstadoPago[] = ['pendiente', 'aprobado', 'en_revision', 'en_curso', 'devuelto']

// Sin comprador el pedido no lleva la sesión del navegador, como la búsqueda de una compra ya hecha.
async function pedir(ruta: string, comprador: Comprador | undefined, metodo = 'GET', enviado?: unknown): Promise<unknown> {
  const headers: Record<string, string> = {}
  if (comprador !== undefined) headers['X-Sesion-Compra'] = comprador.sesion
  if (comprador?.token !== undefined) headers.Authorization = `Bearer ${comprador.token}`
  const opciones: RequestInit = { method: metodo, headers }
  if (enviado !== undefined) opciones.body = JSON.stringify(enviado)
  const respuesta = await fetch(ruta, opciones)
  const cuerpo: unknown = await respuesta.json().catch(() => null)
  if (respuesta.ok) return cuerpo
  const codigo = texto(cuerpo, 'codigo')
  if (codigo !== undefined) {
    throw new ReservaRechazadaError(codigo, texto(cuerpo, 'error') ?? 'No se pudo completar el pedido.', texto(cuerpo, 'campo'))
  }
  throw new Error(`la API respondió ${respuesta.status} en ${ruta}`)
}

function incompleto(): Error {
  return new Error('la API devolvió datos incompletos de los asientos')
}

function aAsiento(cuerpo: unknown): Asiento {
  const [n, piso, fila, columna, precioCentimos] = ['numero', 'piso', 'fila', 'columna', 'precioCentimos'].map((nombre) =>
    numero(cuerpo, nombre),
  )
  const tipoAsiento = texto(cuerpo, 'tipoAsiento')
  const estado = estados.find((e) => e === texto(cuerpo, 'estado'))
  const preferencial = campo(cuerpo, 'preferencial')
  if (
    n === undefined ||
    piso === undefined ||
    fila === undefined ||
    columna === undefined ||
    precioCentimos === undefined ||
    tipoAsiento === undefined ||
    estado === undefined ||
    typeof preferencial !== 'boolean'
  ) {
    throw incompleto()
  }
  return { numero: n, piso, fila, columna, tipoAsiento, preferencial, precioCentimos, estado }
}

function aCompra(cuerpo: unknown): Compra {
  const id = texto(cuerpo, 'id')
  const segundosRestantes = numero(cuerpo, 'segundosRestantes')
  const asientos = campo(cuerpo, 'asientos')
  const [salidaId, origen, destino] = ['salidaId', 'origen', 'destino'].map((nombre) => numero(cuerpo, nombre))
  if (
    id === undefined ||
    segundosRestantes === undefined ||
    salidaId === undefined ||
    origen === undefined ||
    destino === undefined ||
    !Array.isArray(asientos)
  ) {
    throw incompleto()
  }
  return {
    id,
    viaje: { salidaId, origen, destino },
    segundosRestantes,
    asientos: asientos.map((a) => {
      const n = numero(a, 'numero')
      if (n === undefined) throw incompleto()
      return n
    }),
  }
}

export function aPago(cuerpo: unknown): Pago {
  const estado = estadosDePago.find((e) => e === texto(cuerpo, 'estado'))
  const totalCentimos = numero(cuerpo, 'totalCentimos')
  const asientos = campo(cuerpo, 'asientos')
  if (estado === undefined || totalCentimos === undefined || !Array.isArray(asientos)) throw incompleto()
  const codigo = texto(cuerpo, 'codigo')
  return {
    estado,
    ...(codigo === undefined ? {} : { codigo }),
    totalCentimos,
    asientos: asientos.map((a) => {
      const n = numero(a, 'numero')
      const precioCentimos = numero(a, 'precioCentimos')
      if (n === undefined || precioCentimos === undefined) throw incompleto()
      return { numero: n, precioCentimos }
    }),
  }
}

function aCompraHecha(cuerpo: unknown): CompraHecha {
  const [codigo, origen, destino] = ['codigo', 'origen', 'destino'].map((nombre) => texto(cuerpo, nombre))
  const saleEn = fecha(cuerpo, 'saleEn')
  const totalCentimos = numero(cuerpo, 'totalCentimos')
  const anulada = campo(cuerpo, 'anulada')
  const asientos = campo(cuerpo, 'asientos')
  const documentos = aDocumentos(campo(cuerpo, 'documentos'))
  if (
    documentos === undefined ||
    codigo === undefined ||
    origen === undefined ||
    destino === undefined ||
    saleEn === undefined ||
    totalCentimos === undefined ||
    typeof anulada !== 'boolean' ||
    !Array.isArray(asientos) ||
    !asientos.every((a) => typeof a === 'number')
  ) {
    throw new Error('la API devolvió datos incompletos de la compra')
  }
  return { codigo, origen, destino, saleEn, asientos, totalCentimos, anulada, documentos }
}

export function crearApiReserva(): ApiReserva & ApiConsultas {
  return {
    async mapa({ salidaId, origen, destino }, comprador, compra) {
      const consulta = new URLSearchParams({ origen: String(origen), destino: String(destino) })
      if (compra !== undefined) consulta.set('compra', compra)
      const asientos = campo(await pedir(`/api/salidas/${salidaId}/asientos?${consulta}`, comprador), 'asientos')
      if (!Array.isArray(asientos)) throw incompleto()
      return asientos.map(aAsiento)
    },

    async apartar({ salidaId, origen, destino }, comprador, { asiento, necesitaPreferencial, compra }) {
      const enviado = { origen, destino, asiento, necesitaPreferencial, compra }
      return aCompra(await pedir(`/api/salidas/${salidaId}/apartados`, comprador, 'POST', enviado))
    },

    async soltar(compra, asiento, comprador) {
      await pedir(`/api/compras/${encodeURIComponent(compra)}/asientos/${asiento}`, comprador, 'DELETE')
    },

    async guardarViajeros(compra, comprador, { pasajeros, contacto, factura, ruc }) {
      const enviado = { pasajeros, contacto, ruc: factura ? ruc : '' }
      await pedir(`/api/compras/${encodeURIComponent(compra)}/pasajeros`, comprador, 'PUT', enviado)
    },

    async resumenPago(compra, comprador) {
      return aPago(await pedir(`/api/compras/${encodeURIComponent(compra)}/pago`, comprador))
    },

    async pagar(compra, token, comprador) {
      return aPago(await pedir(`/api/compras/${encodeURIComponent(compra)}/pago`, comprador, 'POST', { token }))
    },

    async compra(compra, comprador) {
      return aCompra(await pedir(`/api/compras/${encodeURIComponent(compra)}`, comprador))
    },

    async buscarCompra(consulta) {
      return aCompraHecha(await pedir('/api/mis-compras', undefined, 'POST', consulta))
    },

    async descargar(consulta, descarga) {
      return aEnlace(await pedir('/api/mis-compras/descarga', undefined, 'POST', { ...consulta, ...descarga }))
    },
  }
}
