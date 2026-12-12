import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { campo, texto } from '../../compartido/leerJson'
import { documentos, type TipoDocumento } from '../../persona/dominio/persona'
import type { ApiPasajeros } from '../aplicacion/pasajeros'
import type { Persona } from '../dominio/viajeros'

const esTipo = (valor: string | undefined): valor is TipoDocumento => valor !== undefined && valor in documentos

function aPersona(cuerpo: unknown): Persona {
  const tipoDocumento = texto(cuerpo, 'tipoDocumento')
  const numeroDocumento = texto(cuerpo, 'numeroDocumento')
  const nombres = texto(cuerpo, 'nombres')
  const apellidos = texto(cuerpo, 'apellidos')
  const fechaNacimiento = texto(cuerpo, 'fechaNacimiento')
  if (
    !esTipo(tipoDocumento) ||
    numeroDocumento === undefined ||
    nombres === undefined ||
    apellidos === undefined ||
    fechaNacimiento === undefined
  ) {
    throw new Error('la API devolvió un pasajero incompleto')
  }
  return { tipoDocumento, numeroDocumento, nombres, apellidos, fechaNacimiento }
}

export function crearApiPasajeros(): ApiPasajeros {
  return {
    async misPasajeros(tokenAcceso) {
      const ruta = '/api/mis-pasajeros'
      const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso)
      if (estado !== 200) throw new Error(`la API respondió ${estado} en ${ruta}`)
      const pasajeros = campo(cuerpo, 'pasajeros')
      if (!Array.isArray(pasajeros)) throw new Error('la API no devolvió los pasajeros frecuentes')
      return pasajeros.map(aPersona)
    },
  }
}
