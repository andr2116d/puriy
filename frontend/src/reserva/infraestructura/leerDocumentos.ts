import { campo } from '../../compartido/leerJson'
import type { Documentos } from '../dominio/documentos'

// aDocumentos lee qué archivos de una venta ya se pueden bajar. Devuelve undefined si la API no lo
// dice bien, para que quien la llama rechace la respuesta entera.
export function aDocumentos(cuerpo: unknown): Documentos | undefined {
  const boletosListos = campo(cuerpo, 'boletosListos')
  const comprobanteListo = campo(cuerpo, 'comprobanteListo')
  if (!Array.isArray(boletosListos) || !boletosListos.every((a) => typeof a === 'number') || typeof comprobanteListo !== 'boolean') {
    return undefined
  }
  return { boletosListos, comprobanteListo }
}
