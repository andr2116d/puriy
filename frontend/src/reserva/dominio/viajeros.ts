export type TipoDocumento = 'DNI' | 'CE' | 'PAS'

export interface Persona {
  tipoDocumento: TipoDocumento
  numeroDocumento: string
  nombres: string
  apellidos: string
  // AAAA-MM-DD, como la entrega un campo de fecha.
  fechaNacimiento: string
}

export interface Contacto {
  correo: string
  celular: string
}

export interface Viajeros {
  pasajeros: Persona[]
  contacto: Contacto
  factura: boolean
  ruc: string
}

// Los mismos formatos que revisa la API y que se piden al crear una cuenta.
export const documentos: Record<TipoDocumento, { nombre: string; formato: RegExp; regla: string }> = {
  DNI: { nombre: 'DNI', formato: /^\d{8}$/, regla: 'El DNI tiene 8 dígitos.' },
  CE: {
    nombre: 'Carné de extranjería',
    formato: /^[a-z0-9]{9,12}$/i,
    regla: 'El carné de extranjería tiene de 9 a 12 letras o números.',
  },
  PAS: { nombre: 'Pasaporte', formato: /^[a-z0-9]{6,12}$/i, regla: 'El pasaporte tiene de 6 a 12 letras o números.' },
}

export const personaVacia = (): Persona => ({
  tipoDocumento: 'DNI',
  numeroDocumento: '',
  nombres: '',
  apellidos: '',
  fechaNacimiento: '',
})

export function esMenor(fechaNacimiento: string, hoy: string): boolean {
  if (!fechaNacimiento) return false
  const cumple18 = `${Number(fechaNacimiento.slice(0, 4)) + 18}${fechaNacimiento.slice(4)}`
  return cumple18 > hoy
}

// Devuelve el mensaje de cada campo que no cumple, con la misma ruta que usa la API.
export function revisarViajeros({ pasajeros, contacto, factura, ruc }: Viajeros, hoy: string): Record<string, string> {
  const errores: Record<string, string> = {}
  const vistos = new Set<string>()
  pasajeros.forEach((persona, i) => {
    const marcar = (campo: keyof Persona, mensaje: string) => (errores[`pasajeros.${i}.${campo}`] = mensaje)
    const { formato, regla } = documentos[persona.tipoDocumento]
    const numero = persona.numeroDocumento.trim().toUpperCase()
    const clave = `${persona.tipoDocumento} ${numero}`
    if (!formato.test(numero)) marcar('numeroDocumento', regla)
    else if (vistos.has(clave)) marcar('numeroDocumento', 'Esta persona ya tiene un asiento en este viaje.')
    vistos.add(clave)
    if (!persona.nombres.trim()) marcar('nombres', 'Escribe los nombres.')
    if (!persona.apellidos.trim()) marcar('apellidos', 'Escribe los apellidos.')
    const nacimiento = persona.fechaNacimiento
    if (!nacimiento || nacimiento < '1900-01-01' || nacimiento > hoy) marcar('fechaNacimiento', 'Revisa la fecha de nacimiento.')
  })
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(contacto.correo.trim())) errores['contacto.correo'] = 'Revisa el correo.'
  if (!/^9\d{8}$/.test(contacto.celular.trim())) errores['contacto.celular'] = 'El celular tiene 9 dígitos y empieza con 9.'
  if (factura && !/^\d{11}$/.test(ruc.trim())) errores.ruc = 'El RUC tiene 11 dígitos.'
  return errores
}
