// La carga de las rutas de ejemplo solo existe en dev y qa; en prod la API no la ofrece.
export class CargaNoDisponibleError extends Error {
  override name = 'CargaNoDisponibleError'
}
