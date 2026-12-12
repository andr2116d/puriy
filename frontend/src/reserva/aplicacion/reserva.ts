import { ReservaRechazadaError } from '../dominio/errores'
import type { Asiento, Compra, TramoDeSalida } from '../dominio/mapa'
import type { Pago } from '../dominio/pago'
import type { AlmacenCompra, ApiReserva, AvisosDeAsientos, Comprador, Oyente, SesionesDeCompra, ViajerosDeCompra } from './puertos'

export interface DependenciasReserva {
  api: ApiReserva
  almacen: AlmacenCompra
  sesiones: SesionesDeCompra
  avisos?: AvisosDeAsientos
}

const claveDe = ({ salidaId, origen, destino }: TramoDeSalida) => `${salidaId}:${origen}-${destino}`
// La compra ya pagada se recuerda aparte, para volver a ver su código sin estorbar a la siguiente.
const claveDePagada = (viaje: TramoDeSalida) => `pagada:${claveDe(viaje)}`
const liberados = () => new ReservaRechazadaError('compra-vencida', 'Tus asientos se liberaron. Elígelos de nuevo.')

export function crearReserva({ api, almacen, sesiones, avisos }: DependenciasReserva) {
  async function comprador(): Promise<Comprador> {
    const token = (await sesiones.sesionVigente())?.acceso
    return token === undefined ? { sesion: almacen.sesion() } : { sesion: almacen.sesion(), token }
  }

  // Una compra vencida o borrada ya no sirve: se olvida para que la siguiente empiece de cero.
  async function olvidandoLaVencida<T>(viaje: TramoDeSalida, operacion: () => Promise<T>): Promise<T> {
    try {
      return await operacion()
    } catch (error) {
      if (error instanceof ReservaRechazadaError && error.codigo === 'compra-vencida') almacen.borrar(claveDe(viaje))
      throw error
    }
  }

  return {
    // El canal en vivo pide un token: sin cuenta no se escucha y la pantalla sigue consultando.
    async escuchar(viaje: TramoDeSalida, oyente: Oyente): Promise<() => void> {
      const token = (await sesiones.sesionVigente())?.acceso
      if (!avisos || token === undefined) return () => {}
      return avisos.escuchar(viaje.salidaId, token, oyente)
    },

    async mapa(viaje: TramoDeSalida): Promise<Asiento[]> {
      return api.mapa(viaje, await comprador(), almacen.leer(claveDe(viaje)) ?? undefined)
    },

    async compraEnCurso(viaje: TramoDeSalida): Promise<Compra | null> {
      const id = almacen.leer(claveDe(viaje))
      if (id === null) return null
      try {
        return await olvidandoLaVencida(viaje, async () => api.compra(id, await comprador()))
      } catch (error) {
        if (error instanceof ReservaRechazadaError) return null
        throw error
      }
    },

    async apartar(viaje: TramoDeSalida, asiento: number, necesitaPreferencial: boolean): Promise<Compra> {
      const id = almacen.leer(claveDe(viaje))
      const pedido = { asiento, necesitaPreferencial, ...(id === null ? {} : { compra: id }) }
      const compra = await olvidandoLaVencida(viaje, async () => api.apartar(viaje, await comprador(), pedido))
      almacen.guardar(claveDe(viaje), compra.id)
      return compra
    },

    async guardarViajeros(viaje: TramoDeSalida, viajeros: ViajerosDeCompra): Promise<void> {
      const id = almacen.leer(claveDe(viaje))
      if (id === null) throw liberados()
      await olvidandoLaVencida(viaje, async () => api.guardarViajeros(id, await comprador(), viajeros))
    },

    async resumenPago(viaje: TramoDeSalida): Promise<Pago> {
      const id = almacen.leer(claveDe(viaje)) ?? almacen.leer(claveDePagada(viaje))
      if (id === null) throw liberados()
      return api.resumenPago(id, await comprador())
    },

    async pagar(viaje: TramoDeSalida, token: string): Promise<Pago> {
      const id = almacen.leer(claveDe(viaje))
      if (id === null) throw liberados()
      const pago = await olvidandoLaVencida(viaje, async () => api.pagar(id, token, await comprador()))
      if (pago.estado === 'aprobado') {
        almacen.guardar(claveDePagada(viaje), id)
        almacen.borrar(claveDe(viaje))
      }
      return pago
    },

    // El agente de ventas termina la compra de otra forma: la cobra en su caja o la pasa a su cliente
    // con un enlace. Si sale bien ya no es suya, por eso se olvida.
    async entregar<T>(viaje: TramoDeSalida, operacion: (compra: string) => Promise<T>): Promise<T> {
      const id = almacen.leer(claveDe(viaje))
      if (id === null) throw liberados()
      const resultado = await olvidandoLaVencida(viaje, async () => operacion(id))
      almacen.borrar(claveDe(viaje))
      return resultado
    },

    // quedan es cuántos asientos conserva la compra; sin ninguno, la API ya la borró.
    async soltar(viaje: TramoDeSalida, asiento: number, quedan: number): Promise<void> {
      const id = almacen.leer(claveDe(viaje))
      if (id === null) return
      await api.soltar(id, asiento, await comprador())
      if (quedan === 0) almacen.borrar(claveDe(viaje))
    },
  }
}

export type Reserva = ReturnType<typeof crearReserva>
