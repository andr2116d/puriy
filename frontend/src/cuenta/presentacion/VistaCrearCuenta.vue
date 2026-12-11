<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import MarcoAcceso from '@/acceso/presentacion/MarcoAcceso.vue'
import { useEnvio } from '@/acceso/presentacion/useEnvio'
import { CuentaRechazadaError } from '../dominio/errores'
import type { CampoRegistro, Registro } from '../dominio/registro'
import ConfirmarCorreo from './ConfirmarCorreo.vue'
import CrearCuentaFormulario from './CrearCuentaFormulario.vue'
import { useCuentas } from './llaveCuentas'

const cuentas = useCuentas()
const ruta = useRoute()
const ruteador = useRouter()
const { enviando, error, ejecutar } = useEnvio()

// Quien llega desde el inicio de sesión con una cuenta sin confirmar entra directo a poner el código.
const desdeInicio = typeof ruta.query.correo === 'string' ? ruta.query.correo : ''
const correo = ref(desdeInicio)
// La contraseña solo se guarda mientras dura esta pantalla, para entrar al confirmar.
let contrasena = ''
const rechazados = ref<Partial<Record<CampoRegistro, string>>>({})
const aviso = ref('')

const pideCodigo = computed(() => correo.value !== '')
const titulo = computed(() => (pideCodigo.value ? 'Confirma tu correo' : 'Crear cuenta'))
const descripcion = computed(() =>
  pideCodigo.value
    ? 'Con el correo confirmado puedes comprar con tu cuenta y ver tus viajes.'
    : 'Guarda tus datos para comprar más rápido y ver todos tus viajes en un solo lugar.',
)

function mostrarRechazo(causa: unknown) {
  if (!(causa instanceof CuentaRechazadaError)) return
  rechazados.value = causa.campos
  error.value = Object.keys(causa.campos).length > 0 ? '' : causa.message
  if (causa.codigo === 'documento-registrado') rechazados.value = { numeroDocumento: causa.message }
  if (causa.codigo === 'correo-registrado') rechazados.value = { correo: causa.message }
}

function crear(registro: Registro) {
  rechazados.value = {}
  return ejecutar(async () => {
    correo.value = await cuentas.crear(registro)
    contrasena = registro.contrasena
  }, mostrarRechazo)
}

function confirmar(codigo: string) {
  aviso.value = ''
  return ejecutar(
    async () => {
      const dentro = await cuentas.confirmar(correo.value, codigo, contrasena)
      contrasena = ''
      await ruteador.replace(dentro ? { name: 'mis-viajes' } : { name: 'iniciar-sesion', query: { confirmada: correo.value } })
    },
    (causa) => {
      mostrarRechazo(causa)
      // Si otra cuenta confirmó primero el mismo documento, hay que volver a los datos.
      if (causa instanceof CuentaRechazadaError && causa.codigo === 'documento-registrado') correo.value = ''
    },
  )
}

function reenviar() {
  return ejecutar(async () => {
    await cuentas.reenviarCodigo(correo.value)
    aviso.value = 'Te enviamos un código nuevo. El anterior ya no sirve.'
  }, mostrarRechazo)
}
</script>

<template>
  <MarcoAcceso
    eyebrow="TU PRÓXIMO VIAJE EMPIEZA AQUÍ"
    :titulo="titulo"
    :descripcion="descripcion"
  >
    <ConfirmarCorreo
      v-if="pideCodigo"
      :correo="correo"
      :enviando="enviando"
      :error="error"
      :aviso="aviso"
      :recien-enviado="!desdeInicio || aviso !== ''"
      @confirmar="confirmar"
      @reenviar="reenviar"
    />
    <CrearCuentaFormulario
      v-else
      :enviando="enviando"
      :error="error"
      :rechazados="rechazados"
      @enviar="crear"
    />
  </MarcoAcceso>
</template>
