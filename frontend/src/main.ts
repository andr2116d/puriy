import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { CognitoIdentityProviderClient } from '@aws-sdk/client-cognito-identity-provider'

import App from './App.vue'
import { crearAcceso } from './acceso/aplicacion/acceso'
import { crearAlmacenNavegador } from './acceso/infraestructura/almacenNavegador'
import { crearApiAcceso } from './acceso/infraestructura/apiAcceso'
import { crearProveedorCognito } from './acceso/infraestructura/proveedorCognito'
import { llaveAcceso } from './acceso/presentacion/llaveAcceso'
import { crearProgramacion } from './programacion/aplicacion/programacion'
import { crearApiProgramacion } from './programacion/infraestructura/apiProgramacion'
import { llaveProgramacion } from './programacion/presentacion/llaveProgramacion'
import { cargarConfiguracion } from './configuracion'
import { crearRuteador } from './router'

const { cognito } = await cargarConfiguracion()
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

const programacion = crearProgramacion({ api: crearApiProgramacion(), sesiones: acceso })

createApp(App)
  .provide(llaveAcceso, acceso)
  .provide(llaveProgramacion, programacion)
  .use(createPinia())
  .use(crearRuteador({ acceso }))
  .mount('#app')
