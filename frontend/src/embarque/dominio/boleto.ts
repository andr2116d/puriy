// El QR del boleto lleva la venta y el asiento separados por dos puntos, y después de un punto la
// firma. Leer el asiento no dice si el boleto vale: eso lo decide la API al verificar la firma.
export function asientoDelBoleto(codigo: string): number | undefined {
  const [identificador, firma] = codigo.trim().split('.')
  if (!identificador || !firma) return undefined
  const separador = identificador.lastIndexOf(':')
  if (separador < 1) return undefined
  const asiento = Number(identificador.slice(separador + 1))
  return Number.isInteger(asiento) && asiento >= 1 ? asiento : undefined
}
