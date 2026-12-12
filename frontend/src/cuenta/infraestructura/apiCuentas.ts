import { campo, texto } from '@/compartido/leerJson'
import type { ApiCuentas } from '../aplicacion/puertos'
import { CuentaRechazadaError } from '../dominio/errores'
import type { CampoRegistro } from '../dominio/registro'

function camposDe(cuerpo: unknown): Partial<Record<CampoRegistro, string>> {
  const campos = campo(cuerpo, 'campos')
  if (typeof campos !== 'object' || campos === null) return {}
  return Object.fromEntries(Object.entries(campos).filter(([, mensaje]) => typeof mensaje === 'string'))
}

async function enviar(ruta: string, cuerpo: unknown): Promise<void> {
  const respuesta = await fetch(ruta, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(cuerpo),
  })
  if (respuesta.ok) return
  const leido: unknown = await respuesta.json().catch(() => null)
  const codigo = texto(leido, 'codigo')
  if (codigo !== undefined) {
    throw new CuentaRechazadaError(codigo, texto(leido, 'error') ?? 'No se pudo completar el pedido.', camposDe(leido))
  }
  // El WAF corta el exceso de intentos antes de que lleguen a la API, sin cuerpo.
  if (respuesta.status === 429) {
    throw new CuentaRechazadaError('demasiados-intentos', 'Hiciste demasiados intentos. Vuelve a intentarlo en una hora.')
  }
  throw new Error(`la API respondió ${respuesta.status} en ${ruta}`)
}

export function crearApiCuentas(): ApiCuentas {
  return {
    crear: (registro) => enviar('/api/cuentas', registro),
    confirmar: (correo, codigo) => enviar('/api/cuentas/confirmacion', { correo, codigo }),
    reenviarCodigo: (correo) => enviar('/api/cuentas/codigo', { correo }),
  }
}
