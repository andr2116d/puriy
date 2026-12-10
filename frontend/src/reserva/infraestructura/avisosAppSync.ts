import { texto } from '../../compartido/leerJson'
import type { AvisosDeAsientos } from '../aplicacion/puertos'

// AppSync Events recibe la autorización como un subprotocolo del WebSocket, en base64 para URL.
function cabecera(autorizacion: object): string {
  return `header-${btoa(JSON.stringify(autorizacion)).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')}`
}

export function crearAvisosAppSync(
  { host, url }: { host: string; url: string },
  Socket: typeof WebSocket = WebSocket,
): AvisosDeAsientos {
  return {
    escuchar(salidaId, token, al) {
      const autorizacion = { host, Authorization: token }
      const socket = new Socket(url, ['aws-appsync-event-ws', cabecera(autorizacion)])

      socket.onopen = () =>
        socket.send(
          JSON.stringify({ type: 'subscribe', id: `salida-${salidaId}`, channel: `/salidas/${salidaId}`, authorization: autorizacion }),
        )
      socket.onmessage = (mensaje) => {
        const tipo = texto(JSON.parse(String(mensaje.data)), 'type')
        if (tipo === 'subscribe_success') al.conectar()
        else if (tipo === 'data') al.cambiar()
        else if (tipo === 'subscribe_error' || tipo === 'connection_error') {
          al.cortarse()
          socket.close()
        }
      }
      socket.onclose = () => al.cortarse()

      return () => {
        socket.onclose = null
        socket.onmessage = null
        socket.onopen = null
        socket.close()
      }
    },
  }
}
