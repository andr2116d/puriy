import { campo, texto } from '../../compartido/leerJson'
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

// aEnlace lee el enlace firmado de una descarga. Solo acepta una dirección web, porque la página
// navega a ella: un `javascript:` ejecutaría código. En local LocalStack firma con http.
export function aEnlace(cuerpo: unknown): string {
  const enlace = texto(cuerpo, 'enlace')
  if (enlace === undefined || !['https:', 'http:'].includes(protocoloDe(enlace))) {
    throw new Error('la API no devolvió un enlace de descarga válido')
  }
  return enlace
}

function protocoloDe(direccion: string): string {
  try {
    return new URL(direccion).protocol
  } catch {
    return ''
  }
}
