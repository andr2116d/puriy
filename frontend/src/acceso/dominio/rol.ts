const panelesPorRol = {
  pasajero: 'mis-viajes',
  'agente-ventas': 'venta-terminal',
  'agente-embarque': 'embarque',
  supervisor: 'resumen',
  administracion: 'resumen',
} as const

export type Rol = keyof typeof panelesPorRol
export type Panel = (typeof panelesPorRol)[Rol]

export function esRol(valor: unknown): valor is Rol {
  return typeof valor === 'string' && Object.hasOwn(panelesPorRol, valor)
}

export function panelDe(rol: Rol): Panel {
  return panelesPorRol[rol]
}
