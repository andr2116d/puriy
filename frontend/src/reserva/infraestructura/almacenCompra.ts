import type { AlmacenCompra } from '../aplicacion/puertos'

const claveSesion = 'puriy:sesion-compra'
const prefijo = 'puriy:compra:'

export function crearAlmacenCompra(almacen: Storage, nuevaSesion: () => string): AlmacenCompra {
  return {
    sesion() {
      const guardada = almacen.getItem(claveSesion)
      if (guardada !== null) return guardada
      const sesion = nuevaSesion()
      almacen.setItem(claveSesion, sesion)
      return sesion
    },
    leer: (clave) => almacen.getItem(prefijo + clave),
    guardar: (clave, compra) => almacen.setItem(prefijo + clave, compra),
    borrar: (clave) => almacen.removeItem(prefijo + clave),
  }
}
