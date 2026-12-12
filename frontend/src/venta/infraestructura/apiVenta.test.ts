import { afterEach, describe, expect, it, vi } from 'vitest'

import { crearApiVenta } from './apiVenta'

function responder(estado: number, cuerpo: unknown) {
  const pedir = vi.fn<(ruta: string, opciones?: RequestInit) => Promise<Response>>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', pedir)
  return pedir
}

const caja = {
  terminal: { id: 3, nombre: 'Terminal Trujillo', ciudad: 'Trujillo' },
  inicialCentimos: 10000,
  abiertaEn: '2027-01-10T13:00:00Z',
  vendido: { efectivo: 30000, tarjeta: 15000, yape: 0, en_linea: 4500 },
  ventas: [{ codigo: 'K7Q2MP', canal: 'terminal', medio: 'efectivo', montoCentimos: 30000, hechaEn: '2027-01-10T14:00:00Z', anulada: false }],
  enlaces: [{ estado: 'pendiente', montoCentimos: 4500, segundosRestantes: 600, direccion: 'https://puriy.pe/pagar/c-1#s' }],
  devoluciones: [{ codigo: 'H5J6KL', montoCentimos: 4500, hechaEn: '2027-01-10T16:00:00Z' }],
}

afterEach(() => vi.unstubAllGlobals())

describe('apiVenta', () => {
  it('lee la caja abierta con sus ventas y sus enlaces', async () => {
    responder(200, caja)

    const leida = await crearApiVenta().caja('t')

    expect(leida).toMatchObject({ terminal: { ciudad: 'Trujillo' }, vendido: { efectivo: 30000, en_linea: 4500 } })
    expect(leida?.ventas[0]?.hechaEn).toEqual(new Date('2027-01-10T14:00:00Z'))
    expect(leida?.devoluciones).toEqual([{ codigo: 'H5J6KL', montoCentimos: 4500, hechaEn: new Date('2027-01-10T16:00:00Z') }])
    expect(leida?.enlaces[0]?.direccion).toBe('https://puriy.pe/pagar/c-1#s')
  })

  it('sin caja abierta devuelve null', async () => {
    responder(404, { error: 'Abre tu caja para empezar a vender.', codigo: 'sin-caja' })

    expect(await crearApiVenta().caja('t')).toBeNull()
  })

  it('no inventa montos si la respuesta viene incompleta', async () => {
    responder(200, { ...caja, vendido: { efectivo: 30000 } })

    await expect(crearApiVenta().caja('t')).rejects.toThrow('incompletos')
  })

  it('abre la caja en la terminal elegida', async () => {
    const pedir = responder(201, caja)

    await crearApiVenta().abrir('t', 3, 10000)

    expect(pedir.mock.calls[0]?.[0]).toBe('/api/caja')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'POST', body: JSON.stringify({ terminalId: 3, inicialCentimos: 10000 }) })
  })

  it('cierra con lo contado de cada medio', async () => {
    const cuenta = { medio: 'efectivo', vendidoCentimos: 1, devueltoCentimos: 0, esperadoCentimos: 2, contadoCentimos: 3, diferenciaCentimos: 1 }
    const pedir = responder(200, { cerradaEn: '2027-01-10T22:00:00Z', diferenciaCentimos: 1, cuentas: [cuenta] })

    const cierre = await crearApiVenta().cerrar('t', { efectivo: 3, tarjeta: 0, yape: 0 })

    expect(pedir.mock.calls[0]?.[1]?.body).toBe(JSON.stringify({ efectivoCentimos: 3, tarjetaCentimos: 0, yapeCentimos: 0 }))
    expect(cierre).toMatchObject({ diferenciaCentimos: 1, cuentas: [cuenta] })
  })

  it('cobra en la terminal y devuelve el código', async () => {
    const pedir = responder(201, { estado: 'aprobado', codigo: 'K7Q2MP', totalCentimos: 4500, asientos: [{ numero: 1, precioCentimos: 4500 }] })

    const pago = await crearApiVenta().vender('t', 'c-1', 'yape', 4500)

    expect(pago.codigo).toBe('K7Q2MP')
    expect(pedir.mock.calls[0]?.[0]).toBe('/api/compras/c-1/venta')
    expect(pedir.mock.calls[0]?.[1]?.body).toBe(JSON.stringify({ medio: 'yape', montoCentimos: 4500 }))
  })

  it('manda el enlace y dice si el correo salió', async () => {
    responder(201, { direccion: 'https://puriy.pe/pagar/c-1#s', montoCentimos: 4500, segundosRestantes: 900, correoEnviado: false })

    expect(await crearApiVenta().enlazar('t', 'c-1')).toEqual({ direccion: 'https://puriy.pe/pagar/c-1#s', segundosRestantes: 900, correoEnviado: false })
  })

  it('convierte un rechazo en un error con su código', async () => {
    responder(409, { error: 'Abre tu caja para empezar a vender.', codigo: 'sin-caja' })

    await expect(crearApiVenta().vender('t', 'c-1', 'efectivo', 4500)).rejects.toMatchObject({ codigo: 'sin-caja', message: 'Abre tu caja para empezar a vender.' })
  })
})
