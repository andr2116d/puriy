<script setup lang="ts">
import BaseCampo from '../../ui/BaseCampo.vue'
import { documentos, type TipoDocumento } from '@/persona/dominio/persona'

const { campo, error = '' } = defineProps<{
  // El comienzo del nombre de cada campo, como pasajeros.0 o contacto
  campo: string
  error?: string
}>()
const tipo = defineModel<TipoDocumento>('tipo', { required: true })
const numero = defineModel<string>('numero', { required: true })
</script>

<template>
  <label class="grid gap-2">
    <span class="text-xs font-medium tracking-wide text-noche/80">Tipo de documento</span>
    <select
      v-model="tipo"
      :name="`${campo}.tipoDocumento`"
      class="h-12 rounded-md border border-noche/15 bg-white px-3 text-base transition-colors hover:border-noche/30 focus:border-amanecer"
    >
      <option
        v-for="(documento, clave) in documentos"
        :key="clave"
        :value="clave"
      >{{ documento.nombre }}</option>
    </select>
  </label>
  <BaseCampo
    v-model="numero"
    etiqueta="Número de documento"
    :name="`${campo}.numeroDocumento`"
    :error="error"
    :inputmode="tipo === 'DNI' ? 'numeric' : 'text'"
    maxlength="12"
    autocomplete="off"
  />
</template>
