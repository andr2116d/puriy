export const mediosDeCaja = ['efectivo', 'tarjeta', 'yape'] as const

// Medio es lo que el agente recibe en la terminal; en línea es lo que cobra la pasarela.
export type MedioDeCaja = (typeof mediosDeCaja)[number]
export type Medio = MedioDeCaja | 'en_linea'
export type Canal = 'terminal' | 'telefono'
export type EstadoEnlace = 'pendiente' | 'pagado' | 'en_revision' | 'vencido'

export const nombreDeMedio: Record<Medio, string> = {
  efectivo: 'Efectivo',
  tarjeta: 'Tarjeta en el POS',
  yape: 'Yape',
  en_linea: 'Enlaces de pago',
}

export const nombreDeCanal: Record<Canal, string> = { terminal: 'En la terminal', telefono: 'Por teléfono' }

export interface Terminal {
  id: number
  nombre: string
  ciudad: string
}

export interface VentaDeCaja {
  codigo: string
  canal: Canal
  medio: Medio
  montoCentimos: number
  hechaEn: Date
  anulada: boolean
}

// direccion solo viene mientras el enlace se puede pagar.
export interface EnlaceDeCaja {
  estado: EstadoEnlace
  montoCentimos: number
  segundosRestantes: number
  codigo?: string
  direccion?: string
}

// DevolucionDeCaja es el efectivo que salió por una venta anulada de otro turno.
export interface DevolucionDeCaja {
  codigo: string
  montoCentimos: number
  hechaEn: Date
}

export interface Caja {
  terminal: Terminal
  inicialCentimos: number
  abiertaEn: Date
  vendido: Record<Medio, number>
  ventas: VentaDeCaja[]
  enlaces: EnlaceDeCaja[]
  devoluciones: DevolucionDeCaja[]
}

export interface CuentaDeCierre {
  medio: MedioDeCaja
  vendidoCentimos: number
  devueltoCentimos: number
  esperadoCentimos: number
  contadoCentimos: number
  diferenciaCentimos: number
}

export interface Cierre {
  cerradaEn: Date
  diferenciaCentimos: number
  cuentas: CuentaDeCierre[]
}

// EnlaceMandado es el enlace recién creado, que el agente puede copiar si el correo no salió.
export interface EnlaceMandado {
  direccion: string
  segundosRestantes: number
  correoEnviado: boolean
}

export type Contado = Record<MedioDeCaja, number>

// aCentimos lee un monto escrito a mano, como 120 o 120,50. Devuelve null si no es un monto, para no
// adivinar cuánto dinero quiso decir el agente.
export function aCentimos(texto: string): number | null {
  const partes = /^(\d{1,6})(?:[.,](\d{1,2}))?$/.exec(texto.trim())
  if (!partes) return null
  return Number(partes[1]) * 100 + Number((partes[2] ?? '').padEnd(2, '0'))
}

export interface MontoRecibido {
  vueltoCentimos: number
  error: string
}

// revisarMonto compara lo que recibió el agente con lo que cuesta. En efectivo puede sobrar y se
// devuelve; en el POS y en Yape tiene que ser justo, porque ahí no hay vuelto.
export function revisarMonto(medio: MedioDeCaja, escrito: string, totalCentimos: number): MontoRecibido {
  const centimos = aCentimos(escrito)
  if (centimos === null) return { vueltoCentimos: 0, error: 'Escribe el monto, como 100 o 100.50.' }
  if (medio !== 'efectivo' && centimos !== totalCentimos) return { vueltoCentimos: 0, error: 'El monto tiene que ser igual al total.' }
  if (centimos < totalCentimos) return { vueltoCentimos: 0, error: 'Lo que te entregó no alcanza para el total.' }
  return { vueltoCentimos: centimos - totalCentimos, error: '' }
}

export function hayEnlacesPorPagar({ enlaces }: Caja): boolean {
  return enlaces.some(({ estado }) => estado === 'pendiente' || estado === 'en_revision')
}
