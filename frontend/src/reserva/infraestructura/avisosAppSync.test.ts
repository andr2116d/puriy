import { describe, expect, it, vi } from 'vitest'

import { crearAvisosAppSync } from './avisosAppSync'

const configuracion = { host: 'api.ejemplo.test', url: 'wss://vivo.ejemplo.test/event/realtime' }

class SocketFalso {
  static ultimo: SocketFalso
  enviados: unknown[] = []
  cerrado = false
  onopen: (() => void) | null = null
  onclose: (() => void) | null = null
  onmessage: ((evento: { data: string }) => void) | null = null
  readonly url: string
  readonly protocolos: string[]

  constructor(url: string, protocolos: string[]) {
    this.url = url
    this.protocolos = protocolos
    SocketFalso.ultimo = this
  }
  send(texto: string) {
    this.enviados.push(JSON.parse(texto))
  }
  close() {
    this.cerrado = true
  }
  recibir(mensaje: object) {
    this.onmessage?.({ data: JSON.stringify(mensaje) })
  }
}

function escuchar() {
  const al = { cambiar: vi.fn<() => void>(), conectar: vi.fn<() => void>(), cortarse: vi.fn<() => void>() }
  const dejar = crearAvisosAppSync(configuracion, SocketFalso as unknown as typeof WebSocket).escuchar(7, 'token', al)
  return { al, dejar, socket: SocketFalso.ultimo }
}

describe('avisosAppSync', () => {
  it('se suscribe al canal de la salida con el token', () => {
    const { socket } = escuchar()

    socket.onopen?.()

    const [, cabecera] = socket.protocolos
    const autorizacion = { host: 'api.ejemplo.test', Authorization: 'token' }
    expect(socket.url).toBe(configuracion.url)
    expect(socket.protocolos[0]).toBe('aws-appsync-event-ws')
    expect(JSON.parse(atob((cabecera ?? '').replace('header-', '').replaceAll('-', '+').replaceAll('_', '/')))).toEqual(autorizacion)
    expect(socket.enviados).toEqual([{ type: 'subscribe', id: expect.any(String), channel: '/salidas/7', authorization: autorizacion }])
  })

  it('avisa cuando queda suscrito y con cada cambio', () => {
    const { al, socket } = escuchar()

    socket.recibir({ type: 'subscribe_success' })
    socket.recibir({ type: 'ka' })
    socket.recibir({ type: 'data', event: '{}' })

    expect(al.conectar).toHaveBeenCalledOnce()
    expect(al.cambiar).toHaveBeenCalledOnce()
  })

  it('avisa si se corta o si no lo dejan suscribirse', () => {
    const { al, socket } = escuchar()

    socket.recibir({ type: 'subscribe_error' })
    socket.onclose?.()

    expect(al.cortarse).toHaveBeenCalled()
    expect(socket.cerrado).toBe(true)
  })

  it('al dejar de escuchar cierra sin avisar un corte', () => {
    const { al, dejar, socket } = escuchar()

    dejar()
    socket.onclose?.()

    expect(socket.cerrado).toBe(true)
    expect(al.cortarse).not.toHaveBeenCalled()
  })
})
