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
import { useSesionStore } from './sesionStore'
import { useEnvio } from './useEnvio'

const acceso = useAcceso()
const ruta = useRoute()
const ruteador = useRouter()
const sesion = useSesionStore()

const { enviando, error, ejecutar } = useEnvio()
const desafio = ref<DesafioPendiente | null>(null)

const pideCodigo = computed(() => desafio.value !== null)
const titulo = computed(() => (pideCodigo.value ? 'Ingresa tu código' : 'Iniciar sesión'))
const descripcion = computed(() =>
  pideCodigo.value
    ? 'Por seguridad, el personal confirma su ingreso con el código de su aplicación autenticadora.'
    : 'Entra con tu correo para ver tus viajes o tu panel de trabajo.',
)

function intentar(paso: () => Promise<ResultadoInicio>) {
  return ejecutar(
    async () => {
      const resultado = await paso()
      if (resultado.tipo === 'pideCodigo') {
        desafio.value = resultado.desafio
        return
      }
      sesion.rol = resultado.rol
      await ruteador.replace(destinoSeguro(ruta.query.volver) ?? { name: panelDe(resultado.rol) })
    },
    (causa) => {
      if (causa instanceof CodigoVencidoError) desafio.value = null
    },
  )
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
