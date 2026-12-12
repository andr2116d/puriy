import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { campo, exigir, fecha, monto, texto, unoDe } from '../../compartido/leerJson'
import { hecho } from '../../reserva/infraestructura/hecho'
import { mediosDeCaja } from '../../venta/dominio/caja'
import type { ApiAnulaciones } from '../aplicacion/puertos'
import { devoluciones, type Anulacion, type VentaPorAnular } from '../dominio/anulacion'

const canales = ['web', 'terminal', 'telefono'] as const
const medios = [...mediosDeCaja, 'en_linea'] as const

function aAsientos(cuerpo: unknown): number[] {
  const asientos = campo(cuerpo, 'asientos')
  return exigir(Array.isArray(asientos) && asientos.every((asiento) => typeof asiento === 'number') ? asientos : undefined)
}

function aAnulacion(cuerpo: unknown): Anulacion {
  return { motivo: exigir(texto(cuerpo, 'motivo')), hechaEn: exigir(fecha(cuerpo, 'hechaEn')), devolucion: unoDe(devoluciones, cuerpo, 'devolucion') }
}

function aVenta(cuerpo: unknown): VentaPorAnular {
  const terminal = texto(cuerpo, 'terminal')
  const anulacion = campo(cuerpo, 'anulacion')
  const embarcada = campo(cuerpo, 'embarcada')
  return {
    id: exigir(texto(cuerpo, 'id')),
    codigo: exigir(texto(cuerpo, 'codigo')),
    origen: exigir(texto(cuerpo, 'origen')),
    destino: exigir(texto(cuerpo, 'destino')),
    saleEn: exigir(fecha(cuerpo, 'saleEn')),
    asientos: aAsientos(cuerpo),
    totalCentimos: monto(cuerpo, 'totalCentimos'),
    vendidaEn: exigir(fecha(cuerpo, 'vendidaEn')),
    canal: unoDe(canales, cuerpo, 'canal'),
    medio: unoDe(medios, cuerpo, 'medio'),
    embarcada: exigir(typeof embarcada === 'boolean' ? embarcada : undefined),
    ...(terminal === undefined ? {} : { terminal }),
    ...(anulacion === undefined ? {} : { anulacion: aAnulacion(anulacion) }),
  }
}

export function crearApiAnulaciones(): ApiAnulaciones {
  return {
    async buscar(token, codigo) {
      return aVenta(hecho(await pedirConToken(`/api/ventas/${encodeURIComponent(codigo)}`, token)))
    },

    async anular(token, ventaId, motivo) {
      return unoDe(devoluciones, hecho(await pedirConToken(`/api/ventas/${encodeURIComponent(ventaId)}/anulacion`, token, 'POST', { motivo })), 'devolucion')
    },
  }
}
