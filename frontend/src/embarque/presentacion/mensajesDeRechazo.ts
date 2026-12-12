import type { MotivoDeRechazo } from '../dominio/errores'

export const mensajesDeRechazo: Record<MotivoDeRechazo, string> = {
  'codigo-invalido': 'El código no es de un boleto de Puriy o está incompleto. Vuelve a escanearlo.',
  'boleto-no-existe': 'No encontramos ese boleto.',
  'otra-salida': 'Este boleto es de otra salida.',
  'boleto-anulado': 'Este boleto fue anulado.',
  'boleto-usado': 'Este boleto ya se usó.',
  'embarque-cerrado': 'El embarque de esta salida ya se cerró.',
}
