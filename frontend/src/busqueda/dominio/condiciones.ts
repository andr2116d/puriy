import { equipajeIncluido } from './servicio'

// Textos fijos que el pasajero lee antes de pagar. Son los mismos para todas las rutas: cuando la
// empresa los quiera cambiar por bus o por ruta, pasan a la base.

export interface Prohibido {
  nombre: string
  detalle: string
}

export const equipaje = {
  ...equipajeIncluido,
  prohibidos: [
    { nombre: 'Inflamables', detalle: 'Gasolina, gas, pinturas o fuegos artificiales.' },
    { nombre: 'Armas', detalle: 'De fuego o blancas.' },
    { nombre: 'Animales sin jaula', detalle: 'Una mascota viaja solo en su jaula.' },
    { nombre: 'Perecibles', detalle: 'Alimentos que se malogran en el viaje.' },
  ] satisfies Prohibido[],
  exceso: 'El exceso se paga en la terminal según el peso, antes de embarcar.',
} as const

export const asientosPreferenciales = {
  para: ['Personas con discapacidad', 'Mujeres embarazadas', 'Adultos mayores'],
  donde: 'Están marcados en el mapa de asientos, en el siguiente paso.',
  confirmacion: 'El personal los confirma en el embarque.',
} as const

// Resumen de la postergación y el endoso (HU22) para leer antes de pagar.
export const postergacion = {
  titulo: 'Postergar o cambiar de nombre',
  puntos: [
    'Puedes postergar tu pasaje hasta 24 horas antes de la salida, desde tu panel o en una terminal.',
    'Eliges otra salida de la misma ruta dentro de los siguientes 90 días.',
    'Si la nueva tarifa es mayor, pagas la diferencia; si es menor, la diferencia queda anotada en la nueva venta.',
    'Con el mismo plazo de 24 horas puedes pasar el pasaje a otro nombre.',
    'Si la empresa cancela o cambia la salida, postergar es sin costo y puedes pedir la devolución completa.',
  ],
} as const

// Resumen de la anulación (HU20) para leer antes de pagar.
export const anulacion = {
  titulo: 'Anular',
  puntos: [
    'Solo un supervisor de Puriy puede anular un pasaje.',
    'Un pasaje que ya embarcó no se puede anular.',
    'La devolución sigue la política de Puriy.',
  ],
} as const
