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
