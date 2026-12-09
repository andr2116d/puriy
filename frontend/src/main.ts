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
import { crearRuteador } from './router'

const entorno = import.meta.env
const cliente = new CognitoIdentityProviderClient({
  region: entorno.VITE_COGNITO_REGION,
  endpoint: entorno.VITE_COGNITO_ENDPOINT || undefined,
})
const ahora = () => Date.now()

const acceso = crearAcceso({
  proveedores: {
    pasajeros: crearProveedorCognito({ cliente, clienteId: entorno.VITE_COGNITO_CLIENTE_PASAJEROS, ahora }),
    personal: crearProveedorCognito({ cliente, clienteId: entorno.VITE_COGNITO_CLIENTE_PERSONAL, ahora }),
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
