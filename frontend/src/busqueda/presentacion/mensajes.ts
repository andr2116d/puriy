import type { MotivoRechazo } from '../dominio/busqueda'

export const mensajeDeRechazo: Record<MotivoRechazo, string> = {
  'falta-ciudad': 'Elige el origen y el destino.',
  'misma-ciudad': 'El origen y el destino deben ser distintos.',
  'fecha-invalida': 'La fecha no es válida.',
  'fecha-pasada': 'Elige una fecha desde hoy.',
  'fecha-lejana': 'Elige una fecha dentro de los próximos 90 días.',
  'regreso-antes': 'El regreso no puede ser antes de la ida.',
  'regreso-lejano': 'Elige un regreso dentro de los próximos 90 días.',
}
