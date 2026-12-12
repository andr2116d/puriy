import { describe, expect, it } from 'vitest'

import { archivosDescargables, hayArchivosPorPreparar } from './documentos'

describe('archivos que se pueden bajar de una compra', () => {
  it('ofrece el boleto de cada asiento y el comprobante, cada uno con si ya está listo', () => {
    const archivos = archivosDescargables([12, 13], { boletosListos: [13], comprobanteListo: true }, false)

    expect(archivos).toEqual([
      { clave: 'boleto-12', descarga: { archivo: 'boleto', asiento: 12 }, nombre: 'Boleto del asiento 12', listo: false },
      { clave: 'boleto-13', descarga: { archivo: 'boleto', asiento: 13 }, nombre: 'Boleto del asiento 13', listo: true },
      { clave: 'comprobante', descarga: { archivo: 'comprobante' }, nombre: 'Comprobante de pago', listo: true },
    ])
  })

  it('de una compra anulada solo ofrece el comprobante: su boleto ya no sirve para embarcar', () => {
    const archivos = archivosDescargables([12], { boletosListos: [12], comprobanteListo: false }, true)

    expect(archivos.map((a) => a.clave)).toEqual(['comprobante'])
  })

  it('sabe si todavía falta preparar alguno', () => {
    expect(hayArchivosPorPreparar(archivosDescargables([12], { boletosListos: [], comprobanteListo: true }, false))).toBe(true)
    expect(hayArchivosPorPreparar(archivosDescargables([12], { boletosListos: [12], comprobanteListo: true }, false))).toBe(false)
    expect(hayArchivosPorPreparar([])).toBe(false)
  })
})
