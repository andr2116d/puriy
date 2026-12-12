import { describe, expect, it, vi } from 'vitest'

import type { Persona } from '../dominio/viajeros'
import { crearPasajeros, type ApiPasajeros } from './pasajeros'

const ana: Persona = { tipoDocumento: 'DNI', numeroDocumento: '45678912', nombres: 'Ana', apellidos: 'Torres', fechaNacimiento: '1990-03-02' }

const apiFalsa = () => ({ misPasajeros: vi.fn<ApiPasajeros['misPasajeros']>(async () => [ana]) })

describe('crearPasajeros', () => {
  it('lee los pasajeros frecuentes con el token de la sesión', async () => {
    const api = apiFalsa()

    expect(await crearPasajeros({ api, sesiones: { sesionVigente: async () => ({ acceso: 'token-1' }) } }).frecuentes()).toEqual([ana])
    expect(api.misPasajeros).toHaveBeenCalledWith('token-1')
  })

  it('sin sesión no pide nada', async () => {
    const api = apiFalsa()

    expect(await crearPasajeros({ api, sesiones: { sesionVigente: async () => null } }).frecuentes()).toEqual([])
    expect(api.misPasajeros).not.toHaveBeenCalled()
  })
})
