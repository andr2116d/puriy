import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'
import type { Cuentas } from '../aplicacion/cuentas'
import { CuentaRechazadaError } from '../dominio/errores'
import { llaveCuentas } from './llaveCuentas'
import type { Resumen } from '../../viajes/aplicacion/resumen'
import type { Viajes } from '../../viajes/aplicacion/viajes'
import { llavePasajeros } from '../../reserva/presentacion/llavePasajeros'
import { llaveResumen } from '../../viajes/presentacion/llaveResumen'
import { llaveViajes } from '../../viajes/presentacion/llaveViajes'

const sesionDeAna = { acceso: 'a', renovacion: 'r', venceEn: 0, grupo: 'pasajeros', rol: 'pasajero' } as const

async function montar(ruta = '/crear-cuenta', conSesion = false) {
  // Confirmar con la contraseña a mano abre la sesión, como lo hace el caso de uso real.
  let sesion: Awaited<ReturnType<Acceso['sesionVigente']>> = conSesion ? sesionDeAna : null
  const acceso = { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => sesion) }
  const cuentas = {
    crear: vi.fn<Cuentas['crear']>(async (r) => r.correo.trim().toLowerCase()),
    confirmar: vi.fn<Cuentas['confirmar']>(async (_correo, _codigo, contrasena) => {
      if (!contrasena) return false
      sesion = sesionDeAna
      return true
    }),
    reenviarCodigo: vi.fn<Cuentas['reenviarCodigo']>(async () => {}),
  }
  const ruteador = crearRuteador({ acceso: acceso as unknown as Acceso, historial: createMemoryHistory() })
  await ruteador.push(ruta)
  const app = mount(App, {
      global: {
      plugins: [ruteador],
      provide: {
        [llaveAcceso as symbol]: acceso,
        [llaveCuentas as symbol]: cuentas,
        [llaveViajes as symbol]: { misViajes: async () => ({ viajes: [], hayMas: false }) } as unknown as Viajes,
        [llavePasajeros as symbol]: { frecuentes: async () => [] },
        [llaveResumen as symbol]: {
          miResumen: async () => ({ viajes: 0, totalCentimos: 0, rutaFrecuente: null, tipoMasUsado: null }),
        } as unknown as Resumen,
      },
    },
  })
  await flushPromises()
  return { app, cuentas, ruteador }
}

type Montada = Awaited<ReturnType<typeof montar>>['app']

async function llenar(app: Montada, campos: Record<string, string>) {
  for (const [campo, valor] of Object.entries(campos)) {
    await app.find(`[data-test="${campo}"]`).setValue(valor)
  }
}

const datosDeAna = {
  nombres: 'Ana María',
  apellidos: 'Quispe Rojas',
  'numero-documento': '45678912',
  celular: '987654321',
  correo: 'ana@correo.pe',
  contrasena: 'viajes2026',
}

async function crearCuentaDeAna(app: Montada) {
  await llenar(app, datosDeAna)
  await app.find('[data-test="terminos"]').setValue(true)
  await app.find('form').trigger('submit')
  await flushPromises()
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaCrearCuenta', () => {
  it('avisa junto al campo mientras se escribe un DNI corto', async () => {
    const { app } = await montar()

    await llenar(app, { 'numero-documento': '4567' })

    expect(app.text()).toContain('El DNI debe tener 8 dígitos.')
    expect(app.text()).not.toContain('Revisa el correo.')
  })

  it('cambia el mensaje del documento según su tipo', async () => {
    const { app } = await montar()

    await app.find('[data-test="tipo-documento"]').setValue('CE')
    await llenar(app, { 'numero-documento': '1234' })

    expect(app.text()).toContain('El carné de extranjería debe tener de 9 a 12 letras o números.')
  })

  it('no envía sin aceptar los términos', async () => {
    const { app, cuentas } = await montar()
    await llenar(app, datosDeAna)

    await app.find('form').trigger('submit')
    await flushPromises()

    expect(cuentas.crear).not.toHaveBeenCalled()
    expect(app.text()).toContain('Acepta los términos y la política de privacidad.')
  })

  it('crea la cuenta, pide el código y entra a Mis viajes al confirmarlo', async () => {
    const { app, cuentas, ruteador } = await montar()

    await crearCuentaDeAna(app)
    expect(cuentas.crear).toHaveBeenCalledWith(expect.objectContaining({ correo: 'ana@correo.pe', terminos: '2026-12' }))
    expect(app.text()).toContain('Te enviamos un código de 6 dígitos a ana@correo.pe')

    await llenar(app, { codigo: '000007' })
    await app.find('form').trigger('submit')
    await flushPromises()

    expect(cuentas.confirmar).toHaveBeenCalledWith('ana@correo.pe', '000007', 'viajes2026')
    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('mis-viajes'))
  })

  it('marca el documento que ya tiene cuenta junto a su campo', async () => {
    const { app, cuentas } = await montar()
    cuentas.crear.mockRejectedValueOnce(new CuentaRechazadaError('documento-registrado', 'Ya existe una cuenta con este documento.'))

    await crearCuentaDeAna(app)

    expect(app.find('[data-test="numero-documento"]').attributes('aria-invalid')).toBe('true')
    expect(app.text()).toContain('Ya existe una cuenta con este documento.')
  })

  it('muestra el aviso de demasiados intentos', async () => {
    const { app, cuentas } = await montar()
    cuentas.crear.mockRejectedValueOnce(
      new CuentaRechazadaError('demasiados-intentos', 'Hiciste demasiados intentos. Vuelve a intentarlo en una hora.'),
    )

    await crearCuentaDeAna(app)

    expect(app.find('[role="alert"]').text()).toBe('Hiciste demasiados intentos. Vuelve a intentarlo en una hora.')
  })

  it('manda otro código cuando se pide', async () => {
    const { app, cuentas } = await montar()
    await crearCuentaDeAna(app)

    await app.find('[data-test="reenviar"]').trigger('click')
    await flushPromises()

    expect(cuentas.reenviarCodigo).toHaveBeenCalledWith('ana@correo.pe')
    expect(app.text()).toContain('Te enviamos un código nuevo.')
  })

  it('desde el inicio de sesión pide el código y luego manda a iniciar sesión', async () => {
    const { app, cuentas, ruteador } = await montar('/crear-cuenta?correo=ana@correo.pe')
    expect(app.text()).toContain('o pide otro si ya pasaron 15 minutos')

    await llenar(app, { codigo: '000007' })
    await app.find('form').trigger('submit')
    await flushPromises()

    expect(cuentas.confirmar).toHaveBeenCalledWith('ana@correo.pe', '000007', '')
    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion'))
  })

  it('con una sesión abierta va directo a su panel', async () => {
    const { ruteador } = await montar('/crear-cuenta', true)

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('mis-viajes'))
  })
})
