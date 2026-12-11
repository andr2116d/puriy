<script setup lang="ts">
import { computed } from 'vue'

import BaseCampo from '../../ui/BaseCampo.vue'
import { documentos } from '@/persona/dominio/persona'
import { esMenor, type Persona } from '../dominio/viajeros'

const { numero, asiento, campo, errores, hoy } = defineProps<{
  numero: number
  asiento: number
  // El comienzo del nombre de cada campo, como pasajeros.0
  campo: string
  errores: Record<string, string>
  hoy: string
}>()
const persona = defineModel<Persona>({ required: true })

const menor = computed(() => esMenor(persona.value.fechaNacimiento, hoy))
const error = (nombre: keyof Persona) => errores[`${campo}.${nombre}`] ?? ''
</script>

<template>
  <fieldset class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <legend class="sr-only">
      Pasajero {{ numero }}, asiento {{ asiento }}
    </legend>
    <div
      class="flex items-center justify-between"
      aria-hidden="true"
    >
      <p class="text-lg font-medium tracking-tight">
        Pasajero {{ numero }}
      </p>
      <p class="rounded-full bg-amanecer/15 px-3 py-1 text-xs font-semibold text-quemado">
        Asiento {{ asiento }}
      </p>
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <label class="grid gap-2">
        <span class="text-xs font-medium tracking-wide text-noche/80">Tipo de documento</span>
        <select
          v-model="persona.tipoDocumento"
          :name="`${campo}.tipoDocumento`"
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
        v-model="persona.numeroDocumento"
        etiqueta="Número de documento"
        :name="`${campo}.numeroDocumento`"
        :error="error('numeroDocumento')"
        :inputmode="persona.tipoDocumento === 'DNI' ? 'numeric' : 'text'"
        maxlength="12"
        autocomplete="off"
      />
      <BaseCampo
        v-model="persona.nombres"
        etiqueta="Nombres"
        :name="`${campo}.nombres`"
        :error="error('nombres')"
        maxlength="50"
        :autocomplete="`section-pasajero${numero} given-name`"
      />
      <BaseCampo
        v-model="persona.apellidos"
        etiqueta="Apellidos"
        :name="`${campo}.apellidos`"
        :error="error('apellidos')"
        maxlength="50"
        :autocomplete="`section-pasajero${numero} family-name`"
      />
      <BaseCampo
        v-model="persona.fechaNacimiento"
        type="date"
        etiqueta="Fecha de nacimiento"
        :name="`${campo}.fechaNacimiento`"
        :error="error('fechaNacimiento')"
        min="1900-01-01"
        :max="hoy"
      />
    </div>
    <p
      v-if="menor"
      class="rounded-xl bg-ambar/20 px-4 py-3 text-sm text-noche/85"
      role="status"
    >
      Es menor de edad: lleva su DNI. Si no viaja con sus padres, o viaja con uno solo, en el embarque se revisa la
      autorización notarial.
    </p>
  </fieldset>
</template>
