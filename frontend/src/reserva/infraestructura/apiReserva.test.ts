import { afterEach, describe, expect, it, vi } from 'vitest'

import { ReservaRechazadaError } from '../dominio/errores'
import { crearApiReserva } from './apiReserva'

const viaje = { salidaId: 7, origen: 1, destino: 2 }
const quien = { sesion: 'sesion-de-navegador' }

function responder(estado: number, cuerpo: unknown) {
  const pedir = vi.fn<(ruta: string, opciones?: RequestInit) => Promise<Response>>(async () =>
    estado === 204 ? new Response(null, { status: 204 }) : new Response(JSON.stringify(cuerpo), { status: estado }),
  )
  vi.stubGlobal('fetch', pedir)
  return pedir
}

afterEach(() => vi.unstubAllGlobals())

describe('apiReserva', () => {
  it('pide el mapa del tramo con la compra en curso', async () => {
    const pedir = responder(200, {
      asientos: [{ numero: 1, piso: 1, fila: 1, columna: 1, tipoAsiento: 'Cama 160°', preferencial: true, precioCentimos: 4500, estado: 'libre' }],
    })

    const asientos = await crearApiReserva().mapa(viaje, quien, 'c-1')

    expect(pedir.mock.calls[0]?.[0]).toBe('/api/salidas/7/asientos?origen=1&destino=2&compra=c-1')
    expect(asientos[0]).toMatchObject({ numero: 1, preferencial: true, estado: 'libre' })
  })

  it('aparta identificando al navegador o a la cuenta', async () => {
    const pedir = responder(201, { id: 'c-1', salidaId: 7, origen: 1, destino: 2, segundosRestantes: 600, asientos: [{ numero: 12, necesitaPreferencial: false }] })

    const compra = await crearApiReserva().apartar(viaje, { ...quien, token: 't' }, { asiento: 12, necesitaPreferencial: false })

    expect(compra).toEqual({ id: 'c-1', viaje, segundosRestantes: 600, asientos: [12] })
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      headers: { 'X-Sesion-Compra': 'sesion-de-navegador', Authorization: 'Bearer t' },
      body: JSON.stringify({ origen: 1, destino: 2, asiento: 12, necesitaPreferencial: false }),
    })
  })

  it('convierte un rechazo en un error con su código', async () => {
    responder(409, { error: 'Ese asiento acaba de ocuparse. Elige otro.', codigo: 'asiento-ocupado' })

    const error = await crearApiReserva()
      .apartar(viaje, quien, { asiento: 12, necesitaPreferencial: false })
      .catch((causa: unknown) => causa)

    expect(error).toBeInstanceOf(ReservaRechazadaError)
    expect(error).toMatchObject({ codigo: 'asiento-ocupado', message: 'Ese asiento acaba de ocuparse. Elige otro.' })
  })

  it('suelta un asiento', async () => {
    const pedir = responder(204, null)

    await crearApiReserva().soltar('c-1', 12, quien)

    expect(pedir.mock.calls[0]?.[0]).toBe('/api/compras/c-1/asientos/12')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'DELETE' })
  })

  it('envía los pasajeros, y el RUC solo si pide factura', async () => {
    const pedir = responder(204, null)
    const persona = { asiento: 3, tipoDocumento: 'DNI' as const, numeroDocumento: '45678912', nombres: 'Ana', apellidos: 'Quispe', fechaNacimiento: '1990-03-02' }
    const contacto = { correo: 'ana@correo.test', celular: '987654321', tipoDocumento: 'DNI' as const, numeroDocumento: '45678912' }

    await crearApiReserva().guardarViajeros('c-1', quien, { pasajeros: [persona], contacto, factura: false, ruc: '20123456789' })

    expect(pedir.mock.calls[0]?.[0]).toBe('/api/compras/c-1/pasajeros')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'PUT', body: JSON.stringify({ pasajeros: [persona], contacto, ruc: '' }) })
  })

  it('dice qué campo rechazó la API', async () => {
    responder(400, { error: 'El RUC tiene 11 dígitos.', codigo: 'datos-invalidos', campo: 'ruc' })

    await expect(crearApiReserva().compra('c-1', quien)).rejects.toMatchObject({ campo: 'ruc' })
  })

  it('trata una falla del servidor como algo que se puede reintentar', async () => {
    responder(500, { error: 'Internal Server Error' })

    await expect(crearApiReserva().compra('c-1', quien)).rejects.not.toBeInstanceOf(ReservaRechazadaError)
  })
})

describe('apiReserva pagos', () => {
  const respuesta = { estado: 'aprobado', codigo: 'K7Q2MP', totalCentimos: 4500, asientos: [{ numero: 12, precioCentimos: 4500 }] }

  it('paga enviando solo el token', async () => {
    const pedir = responder(201, respuesta)

    expect(await crearApiReserva().pagar('c-1', 'tkn_prueba_aprobada', quien)).toEqual(respuesta)

    expect(pedir.mock.calls[0]?.[0]).toBe('/api/compras/c-1/pago')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'POST', body: JSON.stringify({ token: 'tkn_prueba_aprobada' }) })
  })

  it('lee lo que se va a pagar, sin código todavía', async () => {
    responder(200, { estado: 'pendiente', totalCentimos: 4500, asientos: respuesta.asientos })

    expect(await crearApiReserva().resumenPago('c-1', quien)).toEqual({ estado: 'pendiente', totalCentimos: 4500, asientos: respuesta.asientos })
  })

  it('busca la compra con los datos en el cuerpo y sin la sesión del navegador', async () => {
    const pedir = responder(200, {
      codigo: 'K7Q2MP',
      origen: 'Lima',
      destino: 'Trujillo',
      saleEn: '2027-01-10T20:00:00-05:00',
      asientos: [12, 13],
      totalCentimos: 9000,
      anulada: false,
      documentos: { boletosListos: [12], comprobanteListo: false },
    })
    const consulta = { codigo: 'K7Q2MP', tipoDocumento: 'DNI' as const, numeroDocumento: '45678912' }

    const compra = await crearApiReserva().buscarCompra(consulta)

    expect(compra).toEqual({
      codigo: 'K7Q2MP',
      origen: 'Lima',
      destino: 'Trujillo',
      saleEn: new Date('2027-01-10T20:00:00-05:00'),
      asientos: [12, 13],
      totalCentimos: 9000,
      anulada: false,
      documentos: { boletosListos: [12], comprobanteListo: false },
    })
    expect(pedir.mock.calls[0]?.[0]).toBe('/api/mis-compras')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'POST', body: JSON.stringify(consulta) })
    expect(pedir.mock.calls[0]?.[1]?.headers).not.toHaveProperty('X-Sesion-Compra')
  })

  it('avisa la compra que no se encontró', async () => {
    responder(404, { codigo: 'compra-no-encontrada', error: 'No encontramos una compra con ese código y documento.' })

    await expect(crearApiReserva().buscarCompra({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '40000001' })).rejects.toMatchObject({
      codigo: 'compra-no-encontrada',
    })
  })

  it('pide el enlace de un archivo con los datos en el cuerpo y sin la sesión del navegador', async () => {
    const pedir = responder(200, { enlace: 'https://documentos.s3/boleto?firma' })
    const consulta = { codigo: 'K7Q2MP', tipoDocumento: 'DNI' as const, numeroDocumento: '45678912' }

    const enlace = await crearApiReserva().descargar(consulta, { archivo: 'boleto', asiento: 12 })

    expect(enlace).toBe('https://documentos.s3/boleto?firma')
    expect(pedir.mock.calls[0]?.[0]).toBe('/api/mis-compras/descarga')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'POST', body: JSON.stringify({ ...consulta, archivo: 'boleto', asiento: 12 }) })
    expect(pedir.mock.calls[0]?.[1]?.headers).not.toHaveProperty('X-Sesion-Compra')
  })

  it('avisa el archivo que todavía se prepara', async () => {
    responder(409, { codigo: 'archivo-en-preparacion', error: 'Todavía se está preparando.' })

    await expect(
      crearApiReserva().descargar({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' }, { archivo: 'comprobante' }),
    ).rejects.toMatchObject({ codigo: 'archivo-en-preparacion' })
  })

  it.each([
    ['no trae el enlace', {}],
    ['trae un enlace que no es una dirección web', { enlace: 'javascript:alert(1)' }],
  ])('rechaza una descarga que %s', async (_caso, cuerpo) => {
    responder(200, cuerpo)

    await expect(
      crearApiReserva().descargar({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' }, { archivo: 'comprobante' }),
    ).rejects.toThrow('enlace de descarga')
  })

  it('rechaza una compra sin saber qué archivos están listos', async () => {
    responder(200, {
      codigo: 'K7Q2MP',
      origen: 'Lima',
      destino: 'Trujillo',
      saleEn: '2027-01-10T20:00:00-05:00',
      asientos: [12],
      totalCentimos: 4500,
      anulada: false,
      documentos: { boletosListos: ['12'], comprobanteListo: false },
    })

    await expect(crearApiReserva().buscarCompra({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' })).rejects.toThrow('datos incompletos de la compra')
  })

  it('rechaza una compra con datos incompletos', async () => {
    responder(200, { codigo: 'K7Q2MP', origen: 'Lima' })

    await expect(crearApiReserva().buscarCompra({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' })).rejects.toThrow('datos incompletos de la compra')
  })
})
