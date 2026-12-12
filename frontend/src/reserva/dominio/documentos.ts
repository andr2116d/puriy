// Documentos dice qué archivos de una venta ya se pueden bajar: el boleto de cada asiento llega
// unos segundos después del pago, y el comprobante cuando el proveedor lo acepta.
export interface Documentos {
  boletosListos: number[]
  comprobanteListo: boolean
}

export type Descarga = { archivo: 'boleto'; asiento: number } | { archivo: 'comprobante' }

export interface ArchivoDescargable {
  clave: string
  descarga: Descarga
  nombre: string
  listo: boolean
}

// archivosDescargables arma un botón por boleto y otro para el comprobante. El boleto de una compra
// anulada ya no se ofrece, porque no sirve para embarcar.
export function archivosDescargables(asientos: number[], documentos: Documentos, anulada: boolean): ArchivoDescargable[] {
  const boletos: ArchivoDescargable[] = anulada
    ? []
    : asientos.map((asiento) => ({
        clave: `boleto-${asiento}`,
        descarga: { archivo: 'boleto', asiento },
        nombre: `Boleto del asiento ${asiento}`,
        listo: documentos.boletosListos.includes(asiento),
      }))
  return [
    ...boletos,
    { clave: 'comprobante', descarga: { archivo: 'comprobante' }, nombre: 'Comprobante de pago', listo: documentos.comprobanteListo },
  ]
}

export function hayArchivosPorPreparar(archivos: ArchivoDescargable[]): boolean {
  return archivos.some((archivo) => !archivo.listo)
}
