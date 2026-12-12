// Leen un campo de una respuesta de la API sin confiar en su forma: si falta o no es del tipo
// esperado, devuelven undefined y cada cliente decide si eso es un error.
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
