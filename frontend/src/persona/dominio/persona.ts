export type TipoDocumento = 'DNI' | 'CE' | 'PAS'

// Los mismos formatos que revisa la API al guardar a los pasajeros de una compra y al crear una cuenta.
export const documentos: Record<TipoDocumento, { nombre: string; formato: RegExp; regla: string }> = {
  DNI: { nombre: 'DNI', formato: /^\d{8}$/, regla: 'El DNI debe tener 8 dígitos.' },
  CE: {
    nombre: 'Carné de extranjería',
    formato: /^[a-z0-9]{9,12}$/i,
    regla: 'El carné de extranjería debe tener de 9 a 12 letras o números.',
  },
  PAS: { nombre: 'Pasaporte', formato: /^[a-z0-9]{6,12}$/i, regla: 'El pasaporte debe tener de 6 a 12 letras o números.' },
}

export const reglaCelular = 'El celular debe tener 9 dígitos y empezar con 9.'

// Devuelve la regla que el número no cumple, o nada si sirve.
export function revisarDocumento(tipo: TipoDocumento, numero: string): string | undefined {
  const { formato, regla } = documentos[tipo]
  return formato.test(numero.trim()) ? undefined : regla
}

export function celularValido(celular: string): boolean {
  return /^9\d{8}$/.test(celular.trim())
}

export function correoValido(correo: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(correo.trim())
}
