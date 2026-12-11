<script setup lang="ts">
import { computed } from 'vue'

import BaseCampo from '../../ui/BaseCampo.vue'
import type { Contacto } from '../dominio/viajeros'
import CampoDocumento from './CampoDocumento.vue'

const { errores } = defineProps<{ errores: Record<string, string> }>()
const contacto = defineModel<Contacto>('contacto', { required: true })
const factura = defineModel<boolean>('factura', { required: true })
const ruc = defineModel<string>('ruc', { required: true })
const razonConfirmada = defineModel<boolean>('razonConfirmada', { required: true })

const rucCompleto = computed(() => /^\d{11}$/.test(ruc.value.trim()))
</script>

<template>
  <fieldset class="grid gap-4 rounded-2xl border border-noche/10 bg-white p-5 sm:p-6">
    <legend class="sr-only">
      Contacto de quien compra y comprobante
    </legend>
    <div>
      <p class="text-lg font-medium tracking-tight">
        ¿A dónde enviamos el boleto?
      </p>
      <p class="text-sm text-noche/65">
        Son los datos de quien compra, aunque no viaje. Con tu documento y el código de reserva
        encuentras la compra sin crear una cuenta.
      </p>
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <BaseCampo
        v-model="contacto.correo"
        type="email"
        etiqueta="Correo"
        name="contacto.correo"
        :error="errores['contacto.correo']"
        autocomplete="email"
      />
      <BaseCampo
        v-model="contacto.celular"
        type="tel"
        etiqueta="Celular"
        name="contacto.celular"
        :error="errores['contacto.celular']"
        inputmode="numeric"
        maxlength="9"
        autocomplete="tel-national"
      />
      <CampoDocumento
        v-model:tipo="contacto.tipoDocumento"
        v-model:numero="contacto.numeroDocumento"
        campo="contacto"
        :error="errores['contacto.numeroDocumento']"
      />
    </div>
    <div
      class="flex flex-wrap gap-2"
      role="radiogroup"
      aria-label="Comprobante"
    >
      <label
        v-for="opcion in [
          { valor: false, texto: 'Boleta', test: 'boleta' },
          { valor: true, texto: 'Factura', test: 'factura' },
        ]"
        :key="opcion.test"
        class="inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-full border px-5 text-sm font-medium transition"
        :class="factura === opcion.valor ? 'border-noche bg-noche text-arena' : 'border-noche/15 text-noche/70'"
      >
        <input
          v-model="factura"
          type="radio"
          class="sr-only"
          :value="opcion.valor"
          :data-test="opcion.test"
        >
        {{ opcion.texto }}
      </label>
    </div>
    <template v-if="factura">
      <BaseCampo
        v-model="ruc"
        etiqueta="RUC"
        name="ruc"
        :error="errores.ruc"
        inputmode="numeric"
        maxlength="11"
        autocomplete="off"
      />
      <label
        v-if="rucCompleto"
        class="flex items-start gap-3 rounded-xl bg-arena px-4 py-3 text-sm"
      >
        <input
          v-model="razonConfirmada"
          type="checkbox"
          class="mt-0.5 size-5 accent-noche"
          data-test="confirmar-razon-social"
        >
        <span>
          La razón social es <strong class="font-semibold">Empresa de Ejemplo S.A.C.</strong>
          <span class="block text-xs text-noche/60">Dato de ejemplo: todavía no se consulta a SUNAT.</span>
        </span>
      </label>
    </template>
  </fieldset>
</template>
