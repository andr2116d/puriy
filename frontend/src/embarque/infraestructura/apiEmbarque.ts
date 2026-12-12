import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { texto } from '../../compartido/leerJson'
import type { ApiEmbarque } from '../aplicacion/puertos'
import { EmbarqueRechazadoError } from '../dominio/errores'

export function crearApiEmbarque(): ApiEmbarque {
  return {
    async embarcar(tokenAcceso, salida, codigo) {
      const ruta = `/api/salidas/${salida}/embarques`
      const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso, 'POST', { codigo })
      if (estado === 201) return
      const mensaje = texto(cuerpo, 'error')
      if (mensaje !== undefined) throw new EmbarqueRechazadoError(mensaje)
      throw new Error(`la API respondio ${estado} en ${ruta}`)
    },
  }
}