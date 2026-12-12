import { describe, expect, it } from 'vitest'

import { documentoTapado, esMenor, mismoDocumento, nombreCompleto, personaVacia, revisarViajeros, type Viajeros } from './viajeros'

const hoy = '2027-01-10'
const valido = (): Viajeros => ({
  pasajeros: [{ ...personaVacia(), numeroDocumento: '45678912', nombres: 'Ana', apellidos: 'Quispe', fechaNacimiento: '1990-03-02' }],
  contacto: { correo: 'ana@correo.test', celular: '987654321', tipoDocumento: 'DNI', numeroDocumento: '45678912' },
  factura: false,
  ruc: '',
})

describe('datos de los viajeros', () => {
  it('no marca nada cuando están completos', () => {
    expect(revisarViajeros(valido(), hoy)).toEqual({})
  })

  it.each<[string, (v: Viajeros) => void, string, string]>([
    ['un DNI corto', (v) => (v.pasajeros[0]!.numeroDocumento = '4567'), 'pasajeros.0.numeroDocumento', 'El DNI debe tener 8 dígitos.'],
    ['un carné corto', (v) => (v.pasajeros[0]!.tipoDocumento = 'CE'), 'pasajeros.0.numeroDocumento', 'El carné de extranjería debe tener de 9 a 12 letras o números.'],
    ['sin nombres', (v) => (v.pasajeros[0]!.nombres = ' '), 'pasajeros.0.nombres', 'Escribe los nombres.'],
    ['sin fecha', (v) => (v.pasajeros[0]!.fechaNacimiento = ''), 'pasajeros.0.fechaNacimiento', 'Revisa la fecha de nacimiento.'],
    ['un correo sin arroba', (v) => (v.contacto.correo = 'ana'), 'contacto.correo', 'Revisa el correo.'],
    ['un celular que no empieza con 9', (v) => (v.contacto.celular = '123456789'), 'contacto.celular', 'El celular debe tener 9 dígitos y empezar con 9.'],
    ['sin el documento de quien compra', (v) => (v.contacto.numeroDocumento = ''), 'contacto.numeroDocumento', 'El DNI debe tener 8 dígitos.'],
    ['un pasaporte corto de quien compra', (v) => Object.assign(v.contacto, { tipoDocumento: 'PAS', numeroDocumento: 'AB12' }), 'contacto.numeroDocumento', 'El pasaporte debe tener de 6 a 12 letras o números.'],
    ['un RUC de 10 dígitos', (v) => Object.assign(v, { factura: true, ruc: '2012345678' }), 'ruc', 'El RUC tiene 11 dígitos.'],
  ])('avisa %s', (_caso, cambiar, campo, mensaje) => {
    const viajeros = valido()
    cambiar(viajeros)

    expect(revisarViajeros(viajeros, hoy)).toEqual({ [campo]: mensaje })
  })

  it('acepta que quien compra también viaje', () => {
    const viajeros = valido()
    viajeros.contacto.numeroDocumento = ' 45678912 '

    expect(revisarViajeros(viajeros, hoy)).toEqual({})
  })

  it('avisa el documento que se repite en la compra', () => {
    const viajeros = valido()
    viajeros.pasajeros.push({ ...viajeros.pasajeros[0]! })

    expect(revisarViajeros(viajeros, hoy)).toEqual({ 'pasajeros.1.numeroDocumento': 'Esta persona ya tiene un asiento en este viaje.' })
  })

  it.each([
    ['2012-01-10', true],
    ['2009-01-11', true],
    ['2009-01-10', false],
    ['', false],
  ])('quien nació el %s es menor: %s', (nacimiento, menor) => {
    expect(esMenor(nacimiento, hoy)).toBe(menor)
  })

  it('nombra a la persona y tapa su documento menos los últimos 4', () => {
    const ana = valido().pasajeros[0]!

    expect(nombreCompleto(ana)).toBe('Ana Quispe')
    expect(documentoTapado(ana)).toBe('DNI •••• 8912')
  })

  it('reconoce el mismo documento aunque se escriba distinto, y no el mismo número de otro tipo', () => {
    const carne = { ...personaVacia(), tipoDocumento: 'CE' as const, numeroDocumento: 'AB1234567' }

    expect(mismoDocumento(carne, { ...carne, numeroDocumento: ' ab1234567 ' })).toBe(true)
    expect(mismoDocumento(carne, { ...carne, tipoDocumento: 'PAS' })).toBe(false)
  })
})
