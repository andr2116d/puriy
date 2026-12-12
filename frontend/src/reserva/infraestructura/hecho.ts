import type { Respuesta } from '../../acceso/infraestructura/pedirConToken'
import { texto } from '../../compartido/leerJson'
import { ReservaRechazadaError } from '../dominio/errores'

// hecho devuelve lo que respondió la API o lanza la regla que no dejó pasar.
export function hecho({ estado, cuerpo }: Respuesta): unknown {
  if (estado < 300) return cuerpo
  throw new ReservaRechazadaError(texto(cuerpo, 'codigo') ?? 'pedido-invalido', texto(cuerpo, 'error') ?? 'No se pudo completar el pedido.')
}
