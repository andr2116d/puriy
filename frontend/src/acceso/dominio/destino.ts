export const rutaInicioSesion = '/iniciar-sesion'

// Solo se vuelve a una ruta de esta misma web: los navegadores leen «//» y «/\» como otro sitio.
export function destinoSeguro(valor: unknown): string | null {
  if (typeof valor !== 'string' || !valor.startsWith('/') || /^\/[/\\]/.test(valor)) {
    return null
  }
  if (valor === rutaInicioSesion || /^\/iniciar-sesion[?#/]/.test(valor)) {
    return null
  }
  return valor
}
