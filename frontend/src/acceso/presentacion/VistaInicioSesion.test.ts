import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import { crearRuteador } from '../../router'
import type { Acceso, DesafioPendiente, ResultadoInicio } from '../aplicacion/acceso'
import { CodigoInvalidoError, CorreoSinConfirmarError, CredencialesInvalidasError } from '../dominio/errores'
import type { Rol } from '../dominio/rol'
import type { Sesion } from '../dominio/sesion'
import type { Cuentas } from '../../cuenta/aplicacion/cuentas'
import { llaveCuentas } from '../../cuenta/presentacion/llaveCuentas'
import { llaveAcceso } from './llaveAcceso'
import type { Viajes } from '../../viajes/aplicacion/viajes'
import { llaveViajes } from '../../viajes/presentacion/llaveViajes'
import type { Resumen } from '../../viajes/aplicacion/resumen'
import { llavePasajeros } from '../../reserva/presentacion/llavePasajeros'
import { llaveResumen } from '../../viajes/presentacion/llaveResumen'

const desafio: DesafioPendiente = { grupo: 'personal', sesion: 's', usuario: 'u' }

function accesoFalso() {
  let sesion: Sesion | null = null
  const entrar = (rol: Rol): ResultadoInicio => {
    sesion = { grupo: 'pasajeros', rol, acceso: 'a', renovacion: 'r', venceEn: 0 }
    return { tipo: 'dentro', rol }
  }
  const iniciarSesion = vi.fn<Acceso['iniciarSesion']>(async (correo, contrasena) => {
    if (correo === 'ana@correo.pe' && contrasena === 'Viaje2026') return entrar('pasajero')
    if (correo === 'sofia@puriy.pe' && contrasena === 'Turno2026') return { tipo: 'pideCodigo', desafio }
    if (correo === 'luis@correo.pe') throw new CorreoSinConfirmarError()
    throw new CredencialesInvalidasError()
  })
  const confirmarCodigo = vi.fn<Acceso['confirmarCodigo']>(async (_desafio, codigo) => {
    if (codigo !== '482913') throw new CodigoInvalidoError()
    return entrar('supervisor')
  })
  const acceso = {
    iniciarSesion,
    confirmarCodigo,
    sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => sesion),
    abrirPanel: vi.fn<Acceso['abrirPanel']>(async () => 'Panel'),
  } as unknown as Acceso
  return { acceso, iniciarSesion }
}

async function montarEn(ruta: string) {
  const { acceso, iniciarSesion } = accesoFalso()
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push(ruta)
  // Quien no confirmó su correo pasa a la pantalla de la cuenta, que necesita sus casos de uso.
  const cuentas = {
    crear: vi.fn<Cuentas['crear']>(),
    confirmar: vi.fn<Cuentas['confirmar']>(),
    reenviarCodigo: vi.fn<Cuentas['reenviarCodigo']>(),
  }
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
    }, })
  await flushPromises()
  return { app, ruteador, iniciarSesion }
}

async function ingresar(app: Awaited<ReturnType<typeof montarEn>>['app'], correo: string, contrasena: string) {
  await app.find('[data-test="correo"]').setValue(correo)
  await app.find('[data-test="contrasena"]').setValue(contrasena)
  await app.find('form').trigger('submit')
  await flushPromises()
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaInicioSesion', () => {
  it('lleva a confirmar el correo a quien todavía no lo confirma', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion')

    await ingresar(app, 'luis@correo.pe', 'Viaje2026')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('crear-cuenta'))
    expect(ruteador.currentRoute.value.query.correo).toBe('luis@correo.pe')
  })

  it('avisa que el correo quedó confirmado', async () => {
    const { app } = await montarEn('/iniciar-sesion?confirmada=ana@correo.pe')

    expect(app.find('[role="status"]').text()).toBe('Confirmamos ana@correo.pe. Inicia sesión para ver tus viajes.')
  })

  it('ofrece crear una cuenta', async () => {
    const { app } = await montarEn('/iniciar-sesion')

    expect(app.find('a[href="/crear-cuenta"]').text()).toBe('Crear cuenta')
  })

  it('lleva a la pasajera a Mis viajes', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion')

    await ingresar(app, 'ana@correo.pe', 'Viaje2026')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('mis-viajes'))
  })

  it.each([
    ['un correo desconocido', 'nadie@correo.pe', 'Viaje2026'],
    ['una contraseña mala', 'ana@correo.pe', 'otra'],
  ])('muestra el mismo mensaje con %s', async (_caso, correo, contrasena) => {
    const { app, ruteador } = await montarEn('/iniciar-sesion')

    await ingresar(app, correo, contrasena)

    expect(app.find('[role="alert"]').text()).toBe('Correo o contraseña incorrectos.')
    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
  })

  it('deja al personal en la pantalla del código hasta escribirlo', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion')

    await ingresar(app, 'sofia@puriy.pe', 'Turno2026')

    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
    expect(app.find('[data-test="codigo"]').exists()).toBe(true)
    expect(app.find('[data-test="contrasena"]').exists()).toBe(false)
  })

  it('abre el panel del personal con el código correcto', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion')
    await ingresar(app, 'sofia@puriy.pe', 'Turno2026')

    await app.find('[data-test="codigo"]').setValue('482913')
    await app.find('form').trigger('submit')
    await flushPromises()

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('resumen'))
  })

  it('avisa si el código no coincide y sigue pidiéndolo', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion')
    await ingresar(app, 'sofia@puriy.pe', 'Turno2026')

    await app.find('[data-test="codigo"]').setValue('000000')
    await app.find('form').trigger('submit')
    await flushPromises()

    expect(app.find('[role="alert"]').text()).toContain('El código no coincide')
    expect(ruteador.currentRoute.value.name).toBe('iniciar-sesion')
  })

  it('vuelve a la dirección completa donde estaba', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion?volver=%2Fcompra%2FK7Q2MP%3Fpaso%3Dasientos')

    await ingresar(app, 'ana@correo.pe', 'Viaje2026')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.fullPath).toBe('/compra/K7Q2MP?paso=asientos'))
  })

  it('ignora una vuelta a otro sitio y va al panel', async () => {
    const { app, ruteador } = await montarEn('/iniciar-sesion?volver=%2F%2Fmalo.example')

    await ingresar(app, 'ana@correo.pe', 'Viaje2026')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('mis-viajes'))
  })

  it('no envía dos veces si se pulsa mientras espera', async () => {
    const { app, iniciarSesion } = await montarEn('/iniciar-sesion')
    await app.find('[data-test="correo"]').setValue('ana@correo.pe')
    await app.find('[data-test="contrasena"]').setValue('Viaje2026')

    await app.find('form').trigger('submit')
    await app.find('form').trigger('submit')
    await flushPromises()

    expect(iniciarSesion).toHaveBeenCalledTimes(1)
  })
})
