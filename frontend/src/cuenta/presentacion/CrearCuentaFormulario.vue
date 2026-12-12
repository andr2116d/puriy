<script setup lang="ts">
import { computed, reactive, ref } from 'vue'

import MensajeError from '@/acceso/presentacion/MensajeError.vue'
import { documentos } from '@/persona/dominio/persona'
import BaseBoton from '@/ui/BaseBoton.vue'
import BaseCampo from '@/ui/BaseCampo.vue'
import { registroVacio, revisarRegistro, versionTerminos, type CampoRegistro, type Registro } from '../dominio/registro'

const { enviando, error, rechazados = {} } = defineProps<{
  enviando: boolean
  error: string
  // Lo que la API marcó en el último envío, como un documento que ya tiene cuenta.
  rechazados?: Partial<Record<CampoRegistro, string>>
}>()
const emit = defineEmits<{ enviar: [registro: Registro] }>()

const registro = reactive(registroVacio())
const tocados = reactive(new Set<CampoRegistro>())
const intento = ref(false)
const muestraContrasena = ref(false)

const aceptaTerminos = computed({
  get: () => registro.terminos === versionTerminos,
  set: (acepta: boolean) => (registro.terminos = acepta ? versionTerminos : ''),
})

// Cada campo se revisa mientras se escribe, pero solo avisa después de tocarlo, para no llenar de
// errores un formulario vacío.
const revision = computed(() => revisarRegistro(registro))
function errorDe(campo: CampoRegistro): string {
  if (rechazados[campo]) return rechazados[campo]
  return intento.value || tocados.has(campo) ? (revision.value[campo] ?? '') : ''
}

function tocar(campo: CampoRegistro) {
  tocados.add(campo)
}

function enviar() {
  intento.value = true
  if (Object.keys(revision.value).length > 0) return
  emit('enviar', { ...registro })
}
</script>

<template>
  <form
    class="grid gap-5"
    novalidate
    @submit.prevent="enviar"
  >
    <div class="grid gap-4 sm:grid-cols-2">
      <BaseCampo
        v-model="registro.nombres"
        etiqueta="Nombres"
        data-test="nombres"
        :error="errorDe('nombres')"
        maxlength="50"
        autocomplete="given-name"
        @input="tocar('nombres')"
      />
      <BaseCampo
        v-model="registro.apellidos"
        etiqueta="Apellidos"
        data-test="apellidos"
        :error="errorDe('apellidos')"
        maxlength="50"
        autocomplete="family-name"
        @input="tocar('apellidos')"
      />
      <label class="grid gap-2">
        <span class="text-xs font-medium tracking-wide text-noche/80">Tipo de documento</span>
        <select
          v-model="registro.tipoDocumento"
          data-test="tipo-documento"
          class="h-12 rounded-md border border-noche/15 bg-white px-3 text-base"
        >
          <option
            v-for="(documento, tipo) in documentos"
            :key="tipo"
            :value="tipo"
          >{{ documento.nombre }}</option>
        </select>
      </label>
      <BaseCampo
        v-model="registro.numeroDocumento"
        etiqueta="Número de documento"
        data-test="numero-documento"
        :error="errorDe('numeroDocumento')"
        :inputmode="registro.tipoDocumento === 'DNI' ? 'numeric' : 'text'"
        maxlength="12"
        autocomplete="off"
        @input="tocar('numeroDocumento')"
      />
      <BaseCampo
        v-model="registro.celular"
        etiqueta="Celular"
        data-test="celular"
        :error="errorDe('celular')"
        type="tel"
        inputmode="numeric"
        maxlength="9"
        autocomplete="tel-national"
        @input="tocar('celular')"
      />
      <BaseCampo
        v-model="registro.correo"
        etiqueta="Correo"
        data-test="correo"
        :error="errorDe('correo')"
        type="email"
        autocomplete="email"
        @input="tocar('correo')"
      />
    </div>
    <BaseCampo
      v-model="registro.contrasena"
      etiqueta="Contraseña"
      data-test="contrasena"
      ayuda="De 8 a 64 caracteres, con al menos una letra y un número."
      :error="errorDe('contrasena')"
      :type="muestraContrasena ? 'text' : 'password'"
      maxlength="64"
      autocomplete="new-password"
      @input="tocar('contrasena')"
    >
      <template #accion>
        <button
          type="button"
          class="rounded px-3 py-2 text-xs font-medium text-noche/70 hover:text-noche"
          :aria-pressed="muestraContrasena"
          @click="muestraContrasena = !muestraContrasena"
        >
          {{ muestraContrasena ? 'Ocultar' : 'Mostrar' }}
        </button>
      </template>
    </BaseCampo>
    <div class="grid gap-2">
      <label class="flex items-start gap-3 text-sm leading-relaxed text-noche/80">
        <input
          v-model="aceptaTerminos"
          data-test="terminos"
          type="checkbox"
          class="mt-1 size-4 accent-amanecer"
          :aria-invalid="errorDe('terminos') ? true : undefined"
        >
        <span>
          Acepto los
          <RouterLink
            :to="{ name: 'terminos' }"
            target="_blank"
            class="font-medium text-quemado underline-offset-4 hover:underline"
          >términos y la política de privacidad</RouterLink>.
        </span>
      </label>
      <p
        v-if="errorDe('terminos')"
        class="text-xs font-medium text-quemado"
      >
        {{ errorDe('terminos') }}
      </p>
    </div>
    <MensajeError :mensaje="error" />
    <BaseBoton
      tipo="submit"
      :cargando="enviando"
    >
      Crear cuenta
    </BaseBoton>
    <p class="text-center text-sm text-noche/70">
      ¿Ya tienes cuenta?
      <RouterLink
        :to="{ name: 'iniciar-sesion' }"
        class="font-medium text-quemado underline-offset-4 hover:underline"
      >
        Inicia sesión
      </RouterLink>
    </p>
  </form>
</template>
