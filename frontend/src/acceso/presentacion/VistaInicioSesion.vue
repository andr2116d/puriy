<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import type { DesafioPendiente, ResultadoInicio } from '../aplicacion/acceso'
import { destinoSeguro } from '../dominio/destino'
import { CodigoVencidoError } from '../dominio/errores'
import { panelDe } from '../dominio/rol'
import CodigoAutenticador from './CodigoAutenticador.vue'
import InicioSesionFormulario from './InicioSesionFormulario.vue'
import MarcoAcceso from './MarcoAcceso.vue'
import { useAcceso } from './llaveAcceso'
import { mensajeDeError } from './mensajes'
import { useSesionStore } from './sesionStore'

const acceso = useAcceso()
const ruta = useRoute()
const ruteador = useRouter()
const sesion = useSesionStore()

const desafio = ref<DesafioPendiente | null>(null)
const enviando = ref(false)
const error = ref('')

const pideCodigo = computed(() => desafio.value !== null)
const titulo = computed(() => (pideCodigo.value ? 'Ingresa tu código' : 'Iniciar sesión'))
const descripcion = computed(() =>
  pideCodigo.value
    ? 'Por seguridad, el personal confirma su ingreso con el código de su aplicación autenticadora.'
    : 'Entra con tu correo para ver tus viajes o tu panel de trabajo.',
)

async function intentar(paso: () => Promise<ResultadoInicio>) {
  if (enviando.value) return
  enviando.value = true
  error.value = ''
  try {
    const resultado = await paso()
    if (resultado.tipo === 'pideCodigo') {
      desafio.value = resultado.desafio
      return
    }
    sesion.rol = resultado.rol
    await ruteador.replace(destinoSeguro(ruta.query.volver) ?? { name: panelDe(resultado.rol) })
  } catch (causa) {
    error.value = mensajeDeError(causa)
    if (causa instanceof CodigoVencidoError) desafio.value = null
  } finally {
    enviando.value = false
  }
}

function iniciar(correo: string, contrasena: string) {
  return intentar(() => acceso.iniciarSesion(correo, contrasena))
}

function confirmar(codigo: string) {
  const pendiente = desafio.value
  if (pendiente) return intentar(() => acceso.confirmarCodigo(pendiente, codigo))
}

function usarOtraCuenta() {
  desafio.value = null
  error.value = ''
}
</script>

<template>
  <MarcoAcceso
    eyebrow="BIENVENIDA A BORDO"
    :titulo="titulo"
    :descripcion="descripcion"
  >
    <CodigoAutenticador
      v-if="pideCodigo"
      :enviando="enviando"
      :error="error"
      @confirmar="confirmar"
      @volver="usarOtraCuenta"
    />
    <InicioSesionFormulario
      v-else
      :enviando="enviando"
      :error="error"
      @enviar="iniciar"
    />
  </MarcoAcceso>
</template>
