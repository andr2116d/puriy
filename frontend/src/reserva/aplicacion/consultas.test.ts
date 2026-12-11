import { describe, expect, it, vi } from 'vitest'

import type { CompraHecha } from '../dominio/consulta'
import { ReservaRechazadaError } from '../dominio/errores'
import { crearConsultas } from './consultas'
import type { ApiConsultas } from './puertos'

const hecha: CompraHecha = {
  codigo: 'K7Q2MP',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: new Date('2027-01-10T20:00:00-05:00'),
  asientos: [12],
  totalCentimos: 4500,
  anulada: false,
  documentos: { boletosListos: [], comprobanteListo: false },
}

describe('consultas', () => {
  it('busca la compra con el código y el documento ya normalizados', async () => {
    const api = { buscarCompra: vi.fn<ApiConsultas['buscarCompra']>(async () => hecha), descargar: vi.fn<ApiConsultas['descargar']>() }

    const encontrada = await crearConsultas({ api }).buscarCompra({ codigo: ' k7q2mp', tipoDocumento: 'DNI', numeroDocumento: '45678912 ' })

    expect(encontrada).toEqual(hecha)
    expect(api.buscarCompra).toHaveBeenCalledWith({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' })
  })

  it('no pregunta a la API si la consulta está mal escrita', async () => {
    const api = { buscarCompra: vi.fn<ApiConsultas['buscarCompra']>(async () => hecha), descargar: vi.fn<ApiConsultas['descargar']>() }

    await expect(crearConsultas({ api }).buscarCompra({ codigo: 'K7', tipoDocumento: 'DNI', numeroDocumento: '45678912' })).rejects.toThrow(
      'El código de reserva tiene 6 letras o números.',
    )
    expect(api.buscarCompra).not.toHaveBeenCalled()
  })

  it('pide el enlace de un archivo con la consulta ya normalizada', async () => {
    const api = { buscarCompra: vi.fn<ApiConsultas['buscarCompra']>(), descargar: vi.fn<ApiConsultas['descargar']>(async () => 'https://s3/boleto') }

    const enlace = await crearConsultas({ api }).descargar({ codigo: 'k7q2mp', tipoDocumento: 'DNI', numeroDocumento: '45678912' }, { archivo: 'boleto', asiento: 12 })

    expect(enlace).toBe('https://s3/boleto')
    expect(api.descargar).toHaveBeenCalledWith({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' }, { archivo: 'boleto', asiento: 12 })
  })

  it('no pide un enlace con una consulta mal escrita', async () => {
    const api = { buscarCompra: vi.fn<ApiConsultas['buscarCompra']>(), descargar: vi.fn<ApiConsultas['descargar']>() }

    await expect(crearConsultas({ api }).descargar({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '1' }, { archivo: 'comprobante' })).rejects.toBeInstanceOf(
      ReservaRechazadaError,
    )
    expect(api.descargar).not.toHaveBeenCalled()
  })

  it('deja pasar el rechazo de la API', async () => {
    const rechazo = new ReservaRechazadaError('compra-no-encontrada', 'No encontramos una compra con ese código y documento.')
    const api = { buscarCompra: vi.fn<ApiConsultas['buscarCompra']>(async () => Promise.reject(rechazo)), descargar: vi.fn<ApiConsultas['descargar']>() }

    await expect(crearConsultas({ api }).buscarCompra({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' })).rejects.toBe(rechazo)
  })
})
