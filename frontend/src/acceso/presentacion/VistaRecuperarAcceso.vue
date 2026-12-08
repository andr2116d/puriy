<script setup lang="ts">
import { computed, ref } from 'vue'

import type { DesafioPendiente } from '../aplicacion/acceso'
import CodigoAutenticador from './CodigoAutenticador.vue'
import MarcoAcceso from './MarcoAcceso.vue'
import RecuperarAccesoCambio from './RecuperarAccesoCambio.vue'
import RecuperarAccesoCorreo from './RecuperarAccesoCorreo.vue'
import { useAcceso } from './llaveAcceso'
import { useEnvio } from './useEnvio'

type Paso = 'correo' | 'cambio' | 'autenticador' | 'listo'

const acceso = useAcceso()
const { enviando, error, ejecutar } = useEnvio()

const paso = ref<Paso>('correo')
const correo = ref('')
const desafio = ref<DesafioPendiente | null>(null)

const titulo = computed(() => (paso.value === 'listo' ? 'Listo, ya puedes entrar' : 'Recupera tu acceso'))
const descripcion = computed(() =>
  paso.value === 'autenticador'
    ? 'Para cerrar las sesiones que dejaste abiertas, escribe el código de tu aplicación autenticadora.'
    : 'Te enviamos un código a tu correo para que elijas una contraseña nueva.',
)

function enviarCodigo(valor: string) {
  return ejecutar(async () => {
    await acceso.enviarCodigoRecuperacion(valor)
    correo.value = valor
    paso.value = 'cambio'
  })
}

function cambiar(codigo: string, nueva: string) {
  return ejecutar(async () => {
    const resultado = await acceso.cambiarContrasena(correo.value, codigo, nueva)
    if (resultado.tipo === 'pideCodigo') {
      desafio.value = resultado.desafio
      paso.value = 'autenticador'
      return
    }
    paso.value = 'listo'
  })
}

function confirmarAutenticador(codigo: string) {
  const pendiente = desafio.value
  if (!pendiente) return
  return ejecutar(async () => {
    await acceso.cerrarOtrasSesiones(pendiente, codigo)
    paso.value = 'listo'
  })
}
</script>

<template>
  <MarcoAcceso
    eyebrow="OLVIDÉ MI CONTRASEÑA"
    :titulo="titulo"
    :descripcion="descripcion"
  >
    <RecuperarAccesoCorreo
      v-if="paso === 'correo'"
      :enviando="enviando"
      :error="error"
      @enviar="enviarCodigo"
    />
    <RecuperarAccesoCambio
      v-else-if="paso === 'cambio'"
      :correo="correo"
      :enviando="enviando"
      :error="error"
      @cambiar="cambiar"
    />
    <CodigoAutenticador
      v-else-if="paso === 'autenticador'"
      :enviando="enviando"
      :error="error"
      @confirmar="confirmarAutenticador"
      @volver="paso = 'correo'"
    />
    <div
      v-else
      class="grid gap-6"
    >
      <p class="rounded-md bg-noche/5 px-4 py-3 text-sm text-noche/80">
        Cambiamos tu contraseña. Cerramos tus sesiones abiertas en otros equipos para cuidar tu cuenta.
      </p>
      <RouterLink
        :to="{ name: 'iniciar-sesion' }"
        class="inline-flex min-h-12 items-center justify-center rounded-md bg-amanecer px-6 text-sm font-semibold text-noche hover:bg-ambar"
      >
        Iniciar sesión
      </RouterLink>
    </div>
  </MarcoAcceso>
</template>
