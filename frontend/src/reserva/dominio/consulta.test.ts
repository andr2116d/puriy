import { describe, expect, it } from 'vitest'

import { consultaVacia, formatearSalida, normalizarConsulta, revisarConsulta, type Consulta } from './consulta'

const valida = (): Consulta => ({ codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' })

describe('consulta de una compra', () => {
  it('no marca nada cuando está completa', () => {
    expect(revisarConsulta(valida())).toEqual({})
  })

  it('acepta el código en minúsculas y con espacios', () => {
    expect(revisarConsulta({ ...valida(), codigo: ' k7q2mp ' })).toEqual({})
  })

  it.each<[string, Partial<Consulta>, string, string]>([
    ['un código corto', { codigo: 'K7Q2' }, 'codigo', 'El código de reserva tiene 6 letras o números.'],
    ['un código con símbolos', { codigo: 'K7Q-MP' }, 'codigo', 'El código de reserva tiene 6 letras o números.'],
    ['sin documento', { numeroDocumento: '' }, 'numeroDocumento', 'El DNI debe tener 8 dígitos.'],
    ['un carné corto', { tipoDocumento: 'CE', numeroDocumento: '1234' }, 'numeroDocumento', 'El carné de extranjería debe tener de 9 a 12 letras o números.'],
  ])('avisa %s', (_caso, cambio, campo, mensaje) => {
    expect(revisarConsulta({ ...valida(), ...cambio })).toEqual({ [campo]: mensaje })
  })

  it('envía el código y el documento en mayúsculas y sin espacios', () => {
    expect(normalizarConsulta({ codigo: ' k7q2mp', tipoDocumento: 'PAS', numeroDocumento: 'ab1234 ' })).toEqual({
      codigo: 'K7Q2MP',
      tipoDocumento: 'PAS',
      numeroDocumento: 'AB1234',
    })
  })

  it('empieza vacía con DNI', () => {
    expect(consultaVacia()).toEqual({ codigo: '', tipoDocumento: 'DNI', numeroDocumento: '' })
  })

  it('muestra la salida con la fecha y la hora de Lima', () => {
    expect(formatearSalida(new Date('2027-01-11T01:30:00Z'))).toEqual({ dia: 'domingo, 10 de enero de 2027', hora: '20:30' })
  })
})
