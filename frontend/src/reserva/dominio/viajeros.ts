import { celularValido, correoValido, reglaCelular, revisarDocumento, type TipoDocumento } from '@/persona/dominio/persona'

export interface Persona {
  tipoDocumento: TipoDocumento
  numeroDocumento: string
  nombres: string
  apellidos: string
  // AAAA-MM-DD, como la entrega un campo de fecha.
  fechaNacimiento: string
}

// Contacto es quien compra, aunque no viaje. Con su correo y su documento encuentra la compra sin
// cuenta, y la compra pasa a su cuenta si la crea después.
export interface Contacto {
  correo: string
  celular: string
  tipoDocumento: TipoDocumento
  numeroDocumento: string
}

export interface Viajeros {
  pasajeros: Persona[]
  contacto: Contacto
  factura: boolean
  ruc: string
}

export const contactoVacio = (): Contacto => ({ correo: '', celular: '', tipoDocumento: 'DNI', numeroDocumento: '' })

export const personaVacia = (): Persona => ({
  tipoDocumento: 'DNI',
  numeroDocumento: '',
  nombres: '',
  apellidos: '',
  fechaNacimiento: '',
})

export const nombreCompleto = ({ nombres, apellidos }: Persona): string => `${nombres} ${apellidos}`.trim()

// Deja ver lo justo para reconocer a la persona sin mostrar su documento entero en la pantalla.
export const documentoTapado = ({ tipoDocumento, numeroDocumento }: Persona): string =>
  `${tipoDocumento} •••• ${numeroDocumento.slice(-4)}`

export const mismoDocumento = (una: Persona, otra: Persona): boolean =>
  una.tipoDocumento === otra.tipoDocumento && una.numeroDocumento.trim().toUpperCase() === otra.numeroDocumento.trim().toUpperCase()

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
    const numero = persona.numeroDocumento.trim().toUpperCase()
    const clave = `${persona.tipoDocumento} ${numero}`
    const regla = revisarDocumento(persona.tipoDocumento, numero)
    if (regla) marcar('numeroDocumento', regla)
    else if (vistos.has(clave)) marcar('numeroDocumento', 'Esta persona ya tiene un asiento en este viaje.')
    vistos.add(clave)
    if (!persona.nombres.trim()) marcar('nombres', 'Escribe los nombres.')
    if (!persona.apellidos.trim()) marcar('apellidos', 'Escribe los apellidos.')
    const nacimiento = persona.fechaNacimiento
    if (!nacimiento || nacimiento < '1900-01-01' || nacimiento > hoy) marcar('fechaNacimiento', 'Revisa la fecha de nacimiento.')
  })
  if (!correoValido(contacto.correo)) errores['contacto.correo'] = 'Revisa el correo.'
  if (!celularValido(contacto.celular)) errores['contacto.celular'] = reglaCelular
  const reglaContacto = revisarDocumento(contacto.tipoDocumento, contacto.numeroDocumento)
  if (reglaContacto) errores['contacto.numeroDocumento'] = reglaContacto
  if (factura && !/^\d{11}$/.test(ruc.trim())) errores.ruc = 'El RUC tiene 11 dígitos.'
  return errores
}
