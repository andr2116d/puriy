import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { campo, exigir, fecha, lista, monto, texto, unoDe } from '../../compartido/leerJson'
import { aPago } from '../../reserva/infraestructura/apiReserva'
import { hecho } from '../../reserva/infraestructura/hecho'
import type { ApiVenta } from '../aplicacion/puertos'
import {
  mediosDeCaja,
  type Caja,
  type Canal,
  type Cierre,
  type CuentaDeCierre,
  type DevolucionDeCaja,
  type EnlaceDeCaja,
  type EstadoEnlace,
  type Medio,
  type Terminal,
  type VentaDeCaja,
} from '../dominio/caja'

const medios: Medio[] = [...mediosDeCaja, 'en_linea']
const canales: Canal[] = ['terminal', 'telefono']
const estados: EstadoEnlace[] = ['pendiente', 'pagado', 'en_revision', 'vencido']

function aTerminal(cuerpo: unknown): Terminal {
  return { id: monto(cuerpo, 'id'), nombre: exigir(texto(cuerpo, 'nombre')), ciudad: exigir(texto(cuerpo, 'ciudad')) }
}

function aVenta(cuerpo: unknown): VentaDeCaja {
  return {
    codigo: exigir(texto(cuerpo, 'codigo')),
    canal: unoDe(canales, cuerpo, 'canal'),
    medio: unoDe(medios, cuerpo, 'medio'),
    montoCentimos: monto(cuerpo, 'montoCentimos'),
    hechaEn: exigir(fecha(cuerpo, 'hechaEn')),
    anulada: campo(cuerpo, 'anulada') === true,
  }
}

function aEnlace(cuerpo: unknown): EnlaceDeCaja {
  const codigo = texto(cuerpo, 'codigo')
  const direccion = texto(cuerpo, 'direccion')
  return {
    estado: unoDe(estados, cuerpo, 'estado'),
    montoCentimos: monto(cuerpo, 'montoCentimos'),
    segundosRestantes: monto(cuerpo, 'segundosRestantes'),
    ...(codigo === undefined ? {} : { codigo }),
    ...(direccion === undefined ? {} : { direccion }),
  }
}

function aDevolucion(cuerpo: unknown): DevolucionDeCaja {
  return { codigo: exigir(texto(cuerpo, 'codigo')), montoCentimos: monto(cuerpo, 'montoCentimos'), hechaEn: exigir(fecha(cuerpo, 'hechaEn')) }
}

function aCaja(cuerpo: unknown): Caja {
  const vendido = campo(cuerpo, 'vendido')
  return {
    terminal: aTerminal(campo(cuerpo, 'terminal')),
    inicialCentimos: monto(cuerpo, 'inicialCentimos'),
    abiertaEn: exigir(fecha(cuerpo, 'abiertaEn')),
    vendido: Object.fromEntries(medios.map((medio) => [medio, monto(vendido, medio)])) as Record<Medio, number>,
    ventas: lista(cuerpo, 'ventas', aVenta),
    enlaces: lista(cuerpo, 'enlaces', aEnlace),
    devoluciones: lista(cuerpo, 'devoluciones', aDevolucion),
  }
}

function aCuenta(cuerpo: unknown): CuentaDeCierre {
  return {
    medio: unoDe(mediosDeCaja, cuerpo, 'medio'),
    vendidoCentimos: monto(cuerpo, 'vendidoCentimos'),
    devueltoCentimos: monto(cuerpo, 'devueltoCentimos'),
    esperadoCentimos: monto(cuerpo, 'esperadoCentimos'),
    contadoCentimos: monto(cuerpo, 'contadoCentimos'),
    diferenciaCentimos: monto(cuerpo, 'diferenciaCentimos'),
  }
}

function aCierre(cuerpo: unknown): Cierre {
  return {
    cerradaEn: exigir(fecha(cuerpo, 'cerradaEn')),
    diferenciaCentimos: monto(cuerpo, 'diferenciaCentimos'),
    cuentas: lista(cuerpo, 'cuentas', aCuenta),
  }
}

const rutaDeCompra = (compra: string, final: string) => `/api/compras/${encodeURIComponent(compra)}/${final}`

export function crearApiVenta(): ApiVenta {
  return {
    async caja(token) {
      const respuesta = await pedirConToken('/api/caja', token)
      return respuesta.estado === 404 ? null : aCaja(hecho(respuesta))
    },

    async terminales(token) {
      return lista(hecho(await pedirConToken('/api/caja/terminales', token)), 'terminales', aTerminal)
    },

    async abrir(token, terminalId, inicialCentimos) {
      return aCaja(hecho(await pedirConToken('/api/caja', token, 'POST', { terminalId, inicialCentimos })))
    },

    async cerrar(token, { efectivo, tarjeta, yape }) {
      const contado = { efectivoCentimos: efectivo, tarjetaCentimos: tarjeta, yapeCentimos: yape }
      return aCierre(hecho(await pedirConToken('/api/caja/cierre', token, 'POST', contado)))
    },

    async vender(token, compra, medio, montoCentimos) {
      return aPago(hecho(await pedirConToken(rutaDeCompra(compra, 'venta'), token, 'POST', { medio, montoCentimos })))
    },

    async enlazar(token, compra) {
      const cuerpo = hecho(await pedirConToken(rutaDeCompra(compra, 'enlace'), token, 'POST'))
      return {
        direccion: exigir(texto(cuerpo, 'direccion')),
        segundosRestantes: monto(cuerpo, 'segundosRestantes'),
        correoEnviado: campo(cuerpo, 'correoEnviado') === true,
      }
    },
  }
}
