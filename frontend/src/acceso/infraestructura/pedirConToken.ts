import { SesionVencidaError, SinPermisoError } from '../dominio/errores'

export interface Respuesta {
  estado: number
  cuerpo: unknown
}

// Solo traduce lo que significa lo mismo para toda la API; cada cliente decide qué hacer con el
// resto de los estados.
export async function pedirConToken(ruta: string, tokenAcceso: string, metodo = 'GET'): Promise<Respuesta> {
  const opciones: RequestInit = { headers: { Authorization: `Bearer ${tokenAcceso}` } }
  if (metodo !== 'GET') opciones.method = metodo
  const respuesta = await fetch(ruta, opciones)
  if (respuesta.status === 401) throw new SesionVencidaError()
  if (respuesta.status === 403) throw new SinPermisoError()
  if (respuesta.status >= 500) throw new Error(`la API respondió ${respuesta.status} en ${ruta}`)
  const texto = await respuesta.text()
  return { estado: respuesta.status, cuerpo: texto ? JSON.parse(texto) : null }
}

export function campo(cuerpo: unknown, nombre: string): unknown {
  return typeof cuerpo === 'object' && cuerpo !== null ? (cuerpo as Record<string, unknown>)[nombre] : undefined
}

export function numero(cuerpo: unknown, nombre: string): number | undefined {
  const valor = campo(cuerpo, nombre)
  return typeof valor === 'number' ? valor : undefined
}

export function texto(cuerpo: unknown, nombre: string): string | undefined {
  const valor = campo(cuerpo, nombre)
  return typeof valor === 'string' ? valor : undefined
}

export function fecha(cuerpo: unknown, nombre: string): Date | undefined {
  const valor = new Date(texto(cuerpo, nombre) ?? Number.NaN)
  return Number.isNaN(valor.getTime()) ? undefined : valor
}
