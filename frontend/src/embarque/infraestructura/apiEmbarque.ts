import { pedirConToken } from '../../acceso/infraestructura/pedirConToken'
import { texto } from '../../compartido/leerJson'
import type { ApiEmbarque } from '../aplicacion/puertos'
import { EmbarqueRechazadoError, esMotivoDeRechazo } from '../dominio/errores'

export function crearApiEmbarque(): ApiEmbarque {
  return {
    async embarcar(tokenAcceso, salida, codigo) {
      const ruta = `/api/salidas/${salida}/embarques`
      const { estado, cuerpo } = await pedirConToken(ruta, tokenAcceso, 'POST', { codigo })
      if (estado === 201) return
      const motivo = texto(cuerpo, 'codigo')
      if (esMotivoDeRechazo(motivo)) throw new EmbarqueRechazadoError(motivo)
      throw new Error(`la API respondió ${estado} en ${ruta}`)
    },
  }
}
