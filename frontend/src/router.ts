import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'

import type { Acceso } from './acceso/aplicacion/acceso'
import { rutaInicioSesion } from './acceso/dominio/destino'
import { panelDe, type Rol } from './acceso/dominio/rol'
import { useSesionStore } from './acceso/presentacion/sesionStore'

declare module 'vue-router' {
  interface RouteMeta {
    roles?: Rol[]
  }
}

interface OpcionesRuteador {
  acceso: Acceso
  historial?: RouterHistory
}

const VistaPanelPersonal = () => import('./acceso/presentacion/VistaPanelPersonal.vue')

export function crearRuteador({ acceso, historial = createWebHistory(import.meta.env.BASE_URL) }: OpcionesRuteador) {
  const ruteador = createRouter({
    history: historial,
    routes: [
      {
        path: '/',
        name: 'inicio',
        component: () => import('./busqueda/presentacion/VistaInicio.vue'),
      },
      {
        path: '/viajes',
        name: 'viajes',
        component: () => import('./busqueda/presentacion/VistaViajes.vue'),
      },
      {
        path: '/viajes/:salida(\\d+)',
        name: 'viaje',
        component: () => import('./busqueda/presentacion/VistaViaje.vue'),
      },
      {
        path: '/viajes/:salida(\\d+)/asientos',
        name: 'asientos',
        component: () => import('./busqueda/presentacion/VistaAsientos.vue'),
      },
      {
        path: '/viajes/:salida(\\d+)/pasajeros',
        name: 'pasajeros',
        component: () => import('./reserva/presentacion/VistaPasajeros.vue'),
      },
      {
        path: '/viajes/:salida(\\d+)/pago',
        name: 'pago',
        component: () => import('./reserva/presentacion/VistaPago.vue'),
      },
      {
        path: '/viajes/:salida(\\d+)/cobro',
        name: 'cobro',
        component: () => import('./venta/presentacion/VistaCobro.vue'),
        meta: { roles: ['agente-ventas'] },
      },
      {
        path: '/pagar/:compra',
        name: 'enlace-de-pago',
        component: () => import('./reserva/presentacion/VistaEnlace.vue'),
      },
      {
        path: '/mis-compras',
        name: 'mis-compras',
        component: () => import('./reserva/presentacion/VistaMisCompras.vue'),
      },
      {
        path: rutaInicioSesion,
        name: 'iniciar-sesion',
        component: () => import('./acceso/presentacion/VistaInicioSesion.vue'),
      },
      {
        path: '/crear-cuenta',
        name: 'crear-cuenta',
        component: () => import('./cuenta/presentacion/VistaCrearCuenta.vue'),
      },
      {
        path: '/terminos',
        name: 'terminos',
        component: () => import('./cuenta/presentacion/VistaTerminos.vue'),
      },
      {
        path: '/recuperar-acceso',
        name: 'recuperar-acceso',
        component: () => import('./acceso/presentacion/VistaRecuperarAcceso.vue'),
      },
      {
        path: '/mis-viajes',
        name: 'mis-viajes',
        component: () => import('./viajes/presentacion/VistaMisViajes.vue'),
        meta: { roles: ['pasajero'] },
      },
      {
        path: '/venta-terminal',
        name: 'venta-terminal',
        component: () => import('./venta/presentacion/VistaVentaTerminal.vue'),
        meta: { roles: ['agente-ventas'] },
      },
      {
        path: '/embarque',
        name: 'embarque',
        component: () => import('./embarque/presentacion/VistaEmbarque.vue'),
        meta: { roles: ['agente-embarque'] },
      },
      {
        path: '/resumen',
        name: 'resumen',
        component: VistaPanelPersonal,
        props: { panel: 'resumen' },
        meta: { roles: ['supervisor', 'administracion'] },
      },
      {
        path: '/anulaciones',
        name: 'anulaciones',
        component: () => import('./anulacion/presentacion/VistaAnulaciones.vue'),
        meta: { roles: ['supervisor'] },
      },
      {
        path: '/programacion',
        name: 'programacion',
        component: () => import('./programacion/presentacion/VistaProgramacion.vue'),
        meta: { roles: ['administracion'] },
      },
      {
        path: '/:pathMatch(.*)*',
        name: 'no-encontrada',
        component: () => import('./VistaNoEncontrada.vue'),
      },
    ],
  })

  // Estas guardas solo ordenan la navegación: quien decide el permiso de verdad es la API.
  ruteador.beforeEach(async (destino) => {
    const sesion = await acceso.sesionVigente()
    useSesionStore().rol = sesion?.rol ?? null

    if (destino.name === 'iniciar-sesion' || destino.name === 'crear-cuenta') {
      return sesion ? { name: panelDe(sesion.rol) } : undefined
    }
    // Quien vende en la terminal sigue los mismos pasos que un pasajero, pero no paga: cobra.
    if (destino.name === 'pago' && sesion?.rol === 'agente-ventas') {
      return { name: 'cobro', params: destino.params, query: destino.query, replace: true }
    }
    const roles = destino.meta.roles
    if (!roles) return
    if (!sesion) return { name: 'iniciar-sesion', query: { volver: destino.fullPath } }
    if (!roles.includes(sesion.rol)) return { name: panelDe(sesion.rol) }
  })

  return ruteador
}
