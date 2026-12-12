export const motivosDeRechazo = [
  'codigo-invalido',
  'boleto-no-existe',
  'otra-salida',
  'boleto-anulado',
  'boleto-usado',
  'embarque-cerrado',
] as const

export type MotivoDeRechazo = (typeof motivosDeRechazo)[number]

export function esMotivoDeRechazo(valor: unknown): valor is MotivoDeRechazo {
  return motivosDeRechazo.some((motivo) => motivo === valor)
}

// El boleto no embarca por un motivo que la pantalla conoce; el mensaje lo decide la pantalla.
export class EmbarqueRechazadoError extends Error {
  override name = 'EmbarqueRechazadoError'

  constructor(readonly motivo: MotivoDeRechazo) {
    super(motivo)
  }
}
