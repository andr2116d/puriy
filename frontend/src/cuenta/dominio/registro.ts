import { celularValido, correoValido, reglaCelular, revisarDocumento, type TipoDocumento } from '@/persona/dominio/persona'

// La versión de los términos y la política de privacidad que se muestra y se guarda al aceptarlos.
export const versionTerminos = '2026-12'

export interface Registro {
  nombres: string
  apellidos: string
  tipoDocumento: TipoDocumento
  numeroDocumento: string
  celular: string
  correo: string
  contrasena: string
  // La versión aceptada, o vacío si todavía no se aceptan.
  terminos: string
}

export type CampoRegistro = Exclude<keyof Registro, 'tipoDocumento'>

export const registroVacio = (): Registro => ({
  nombres: '',
  apellidos: '',
  tipoDocumento: 'DNI',
  numeroDocumento: '',
  celular: '',
  correo: '',
  contrasena: '',
  terminos: '',
})

const reglaContrasena = 'La contraseña debe tener de 8 a 64 caracteres, con al menos una letra y un número.'

function nombreValido(nombre: string): boolean {
  const limpio = nombre.trim()
  return limpio !== '' && [...limpio].length <= 50
}

// La API cuenta los caracteres como Go cuenta runas, por eso se cuentan con el iterador de texto.
function contrasenaValida(contrasena: string): boolean {
  const largo = [...contrasena].length
  return largo >= 8 && largo <= 64 && /\p{L}/u.test(contrasena) && /\p{Nd}/u.test(contrasena)
}

// Devuelve el mensaje de cada campo que no cumple, con el mismo nombre que usa la API.
export function revisarRegistro(r: Registro): Partial<Record<CampoRegistro, string>> {
  const errores: Partial<Record<CampoRegistro, string>> = {}
  if (!nombreValido(r.nombres)) errores.nombres = 'Escribe tus nombres, hasta 50 letras.'
  if (!nombreValido(r.apellidos)) errores.apellidos = 'Escribe tus apellidos, hasta 50 letras.'
  const documento = revisarDocumento(r.tipoDocumento, r.numeroDocumento)
  if (documento) errores.numeroDocumento = documento
  if (!celularValido(r.celular)) errores.celular = reglaCelular
  if (!correoValido(r.correo)) errores.correo = 'Revisa el correo.'
  if (!contrasenaValida(r.contrasena)) errores.contrasena = reglaContrasena
  if (r.terminos !== versionTerminos) errores.terminos = 'Acepta los términos y la política de privacidad.'
  return errores
}
