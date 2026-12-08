import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import { crearRuteador } from '../../router'
import type { Acceso, DesafioPendiente } from '../aplicacion/acceso'
import { CodigoInvalidoError } from '../dominio/errores'
import { llaveAcceso } from './llaveAcceso'

const desafio: DesafioPendiente = { grupo: 'personal', sesion: 's', usuario: 'u' }

async function montar() {
  const acceso = {
    sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => null),
    enviarCodigoRecuperacion: vi.fn<Acceso['enviarCodigoRecuperacion']>(async () => {}),
    cambiarContrasena: vi.fn<Acceso['cambiarContrasena']>(async (correo, codigo) => {
      if (codigo !== '111111') throw new CodigoInvalidoError()
      return correo === 'sofia@puriy.pe' ? { tipo: 'pideCodigo', desafio } : { tipo: 'listo' }
    }),
    cerrarOtrasSesiones: vi.fn<Acceso['cerrarOtrasSesiones']>(async () => {}),
  }
  const ruteador = crearRuteador({ acceso: acceso as unknown as Acceso, historial: createMemoryHistory() })
  await ruteador.push('/recuperar-acceso')
  const app = mount(App, { global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso } } })
  await flushPromises()
  return { app, acceso }
}

type App = Awaited<ReturnType<typeof montar>>['app']

async function enviar(app: App, campos: Record<string, string>) {
  for (const [campo, valor] of Object.entries(campos)) {
    await app.find(`[data-test="${campo}"]`).setValue(valor)
  }
  await app.find('form').trigger('submit')
  await flushPromises()
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaRecuperarAcceso', () => {
  it('pide el código sin decir si el correo tiene cuenta', async () => {
    const { app, acceso } = await montar()

    await enviar(app, { correo: 'ana@correo.pe' })

    expect(acceso.enviarCodigoRecuperacion).toHaveBeenCalledWith('ana@correo.pe')
    expect(app.text()).toContain('Si ana@correo.pe tiene una cuenta, te enviamos un código.')
  })

  it('cambia la contraseña y avisa que cerró las demás sesiones', async () => {
    const { app, acceso } = await montar()
    await enviar(app, { correo: 'ana@correo.pe' })

    await enviar(app, { 'codigo-correo': '111111', 'contrasena-nueva': 'NuevoViaje1' })

    expect(acceso.cambiarContrasena).toHaveBeenCalledWith('ana@correo.pe', '111111', 'NuevoViaje1')
    expect(app.text()).toContain('Cerramos tus sesiones abiertas')
  })

  it('pide el código del autenticador al personal antes de cerrar sus sesiones', async () => {
    const { app, acceso } = await montar()
    await enviar(app, { correo: 'sofia@puriy.pe' })
    await enviar(app, { 'codigo-correo': '111111', 'contrasena-nueva': 'NuevoTurno1' })

    await enviar(app, { codigo: '482913' })

    expect(acceso.cerrarOtrasSesiones).toHaveBeenCalledWith(desafio, '482913')
    expect(app.text()).toContain('Cerramos tus sesiones abiertas')
  })

  it('avisa si el código del correo no coincide', async () => {
    const { app } = await montar()
    await enviar(app, { correo: 'ana@correo.pe' })

    await enviar(app, { 'codigo-correo': '999999', 'contrasena-nueva': 'NuevoViaje1' })

    expect(app.find('[role="alert"]').text()).toContain('El código no coincide')
  })
})
