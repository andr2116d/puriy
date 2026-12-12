<script setup lang="ts">
import { computed } from 'vue'

import BaseCampo from '../../ui/BaseCampo.vue'
import { documentoTapado, esMenor, mismoDocumento, nombreCompleto, type Persona } from '../dominio/viajeros'
import CampoDocumento from './CampoDocumento.vue'

const { numero, asiento, campo, errores, hoy, frecuentes = [] } = defineProps<{
  numero: number
  asiento: number
  // El comienzo del nombre de cada campo, como pasajeros.0
  campo: string
  errores: Record<string, string>
  hoy: string
  // Las personas con las que suele viajar quien compra y que todavía no tienen asiento en este tramo.
  frecuentes?: Persona[]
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
    <div
      v-if="frecuentes.length > 0"
      class="grid gap-2"
    >
      <p
        :id="`frecuentes-${campo}-${asiento}`"
        class="text-xs font-medium tracking-wide text-noche/80"
      >
        Completar con un pasajero frecuente
      </p>
      <div
        role="group"
        :aria-labelledby="`frecuentes-${campo}-${asiento}`"
        class="-mx-5 flex gap-2 overflow-x-auto px-5 pt-1 pb-3 [scrollbar-width:thin] sm:mx-0 sm:flex-wrap sm:px-0 sm:pb-1"
      >
        <button
          v-for="frecuente in frecuentes"
          :key="`${frecuente.tipoDocumento}-${frecuente.numeroDocumento}`"
          type="button"
          data-test="pasajero-frecuente"
          :aria-pressed="mismoDocumento(frecuente, persona)"
          class="grid min-h-11 shrink-0 rounded-xl border px-4 py-2 text-left transition active:scale-[0.98]"
          :class="
            mismoDocumento(frecuente, persona)
              ? 'border-amanecer bg-amanecer/15'
              : 'border-noche/15 bg-white hover:border-noche/40'
          "
          @click="persona = { ...frecuente }"
        >
          <span class="text-sm font-semibold text-noche">{{ nombreCompleto(frecuente) }}</span>
          <span class="text-xs text-noche/65 tabular-nums">{{ documentoTapado(frecuente) }}</span>
        </button>
      </div>
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <CampoDocumento
        v-model:tipo="persona.tipoDocumento"
        v-model:numero="persona.numeroDocumento"
        :campo="campo"
        :error="error('numeroDocumento')"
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
