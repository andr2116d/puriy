import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { CognitoIdentityProviderClient } from '@aws-sdk/client-cognito-identity-provider'

import App from './App.vue'
import { crearAcceso } from './acceso/aplicacion/acceso'
import { crearAlmacenNavegador } from './acceso/infraestructura/almacenNavegador'
import { crearApiAcceso } from './acceso/infraestructura/apiAcceso'
import { crearProveedorCognito } from './acceso/infraestructura/proveedorCognito'
import { llaveAcceso } from './acceso/presentacion/llaveAcceso'
import { crearBusqueda } from './busqueda/aplicacion/busqueda'
import { crearApiBusqueda } from './busqueda/infraestructura/apiBusqueda'
import { llaveBusqueda } from './busqueda/presentacion/llaveBusqueda'
import { crearConsultas } from './reserva/aplicacion/consultas'
import { crearEnlaces } from './reserva/aplicacion/enlace'
import { crearPasajeros } from './reserva/aplicacion/pasajeros'
import { crearReserva } from './reserva/aplicacion/reserva'
import { crearAlmacenCompra } from './reserva/infraestructura/almacenCompra'
import { crearApiPasajeros } from './reserva/infraestructura/apiPasajeros'
import { crearApiReserva } from './reserva/infraestructura/apiReserva'
import { crearAvisosAppSync } from './reserva/infraestructura/avisosAppSync'
import { llaveConsultas } from './reserva/presentacion/llaveConsultas'
import { llaveEnlaces } from './reserva/presentacion/llaveEnlaces'
import { llavePasajeros } from './reserva/presentacion/llavePasajeros'
import { llaveReserva } from './reserva/presentacion/llaveReserva'
import { crearAnulaciones } from './anulacion/aplicacion/anulaciones'
import { crearApiAnulaciones } from './anulacion/infraestructura/apiAnulaciones'
import { llaveAnulaciones } from './anulacion/presentacion/llaveAnulaciones'
import { crearEmbarque } from './embarque/aplicacion/embarque'
import { crearApiEmbarque } from './embarque/infraestructura/apiEmbarque'
import { llaveEmbarque } from './embarque/presentacion/llaveEmbarque'
import { crearProgramacion } from './programacion/aplicacion/programacion'
import { crearApiProgramacion } from './programacion/infraestructura/apiProgramacion'
import { llaveProgramacion } from './programacion/presentacion/llaveProgramacion'
import { cargarDesafio } from './compartido/desafioWaf'
import { cargarConfiguracion } from './configuracion'
import { crearRuteador } from './router'
import { crearCuentas } from './cuenta/aplicacion/cuentas'
import { crearApiCuentas } from './cuenta/infraestructura/apiCuentas'
import { llaveCuentas } from './cuenta/presentacion/llaveCuentas'
import { crearVenta } from './venta/aplicacion/venta'
import { crearApiVenta } from './venta/infraestructura/apiVenta'
import { llaveVenta } from './venta/presentacion/llaveVenta'
import { crearResumen } from './viajes/aplicacion/resumen'
import { crearViajes } from './viajes/aplicacion/viajes'
import { crearApiResumen } from './viajes/infraestructura/apiResumen'
import { crearApiViajes } from './viajes/infraestructura/apiViajes'
import { llaveResumen } from './viajes/presentacion/llaveResumen'
import { llaveViajes } from './viajes/presentacion/llaveViajes'

const { cognito, tiempoReal, desafio } = await cargarConfiguracion()
if (desafio) cargarDesafio(desafio)
const cliente = new CognitoIdentityProviderClient({ region: cognito.region, endpoint: cognito.endpoint })
const ahora = () => Date.now()

const acceso = crearAcceso({
  proveedores: {
    pasajeros: crearProveedorCognito({ cliente, clienteId: cognito.clientePasajeros, ahora }),
    personal: crearProveedorCognito({ cliente, clienteId: cognito.clientePersonal, ahora }),
  },
  api: crearApiAcceso(),
  almacen: crearAlmacenNavegador(localStorage),
  ahora,
})

const cuentas = crearCuentas({ api: crearApiCuentas(), sesiones: acceso })
const viajes = crearViajes({ api: crearApiViajes(), sesiones: acceso })
const resumen = crearResumen({ api: crearApiResumen(), sesiones: acceso })
const embarque = crearEmbarque({ api: crearApiEmbarque(), sesiones: acceso })
const programacion = crearProgramacion({ api: crearApiProgramacion(), sesiones: acceso })
const busqueda = crearBusqueda({ api: crearApiBusqueda(), ahora: () => new Date() })
const apiReserva = crearApiReserva()
const reserva = crearReserva({
  api: apiReserva,
  almacen: crearAlmacenCompra(localStorage, () => crypto.randomUUID()),
  sesiones: acceso,
  ...(tiempoReal ? { avisos: crearAvisosAppSync(tiempoReal) } : {}),
})

const venta = crearVenta({ api: crearApiVenta(), sesiones: acceso, reserva })
const anulaciones = crearAnulaciones({ api: crearApiAnulaciones(), sesiones: acceso })
const pasajeros = crearPasajeros({ api: crearApiPasajeros(), sesiones: acceso })
const consultas = crearConsultas({ api: apiReserva })
const enlaces = crearEnlaces({ api: apiReserva })

createApp(App)
  .provide(llaveAcceso, acceso)
  .provide(llaveProgramacion, programacion)
  .provide(llaveBusqueda, busqueda)
  .provide(llaveReserva, reserva)
  .provide(llaveConsultas, consultas)
  .provide(llaveVenta, venta)
  .provide(llaveAnulaciones, anulaciones)
  .provide(llaveEnlaces, enlaces)
  .provide(llavePasajeros, pasajeros)
  .provide(llaveCuentas, cuentas)
  .provide(llaveViajes, viajes)
  .provide(llaveResumen, resumen)
  .provide(llaveEmbarque, embarque)
  .use(createPinia())
  .use(crearRuteador({ acceso }))
  .mount('#app')
