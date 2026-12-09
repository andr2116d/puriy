<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'

import { ciudadesQueCoinciden } from '../dominio/ciudad'

const ciudad = defineModel<string>({ required: true })
const { etiqueta, ciudades } = defineProps<{
  etiqueta: string
  ciudades: string[]
}>()

const id = useId()
const idLista = `${id}-lista`
const texto = ref(ciudad.value)
const abierta = ref(false)
const activa = ref(-1)

const opciones = computed(() => ciudadesQueCoinciden(ciudades, texto.value))
const idActiva = computed(() => (abierta.value && activa.value >= 0 ? `${id}-opcion-${activa.value}` : undefined))
const sinCoincidencias = computed(() => abierta.value && texto.value.trim() !== '' && opciones.value.length === 0)

watch(ciudad, (nueva) => {
  texto.value = nueva
})

function escribir() {
  abierta.value = true
  activa.value = -1
}

function elegir(opcion: string) {
  ciudad.value = opcion
  texto.value = opcion
  abierta.value = false
}

function mover(paso: number) {
  abierta.value = true
  const total = opciones.value.length
  if (total === 0) return
  activa.value = (activa.value + paso + total) % total
}

function confirmar(evento: KeyboardEvent) {
  // Sin una opción marcada con las flechas, Enter toma la primera sugerencia de lo escrito.
  const escrito = texto.value.trim() !== ''
  const opcion = activa.value >= 0 ? opciones.value[activa.value] : escrito ? opciones.value[0] : undefined
  if (!abierta.value || !opcion) return
  evento.preventDefault()
  elegir(opcion)
}

// Solo vale una ciudad de la lista: si lo escrito no es una, se vuelve a la que estaba elegida.
function salir() {
  abierta.value = false
  const exacta = opciones.value.length === 1 && texto.value.trim() !== '' ? opciones.value[0] : undefined
  if (exacta) elegir(exacta)
  else texto.value = ciudad.value
}
</script>

<template>
  <div class="relative min-w-0">
    <label
      :for="id"
      class="block text-xs font-medium text-noche/65"
    >{{ etiqueta }}</label>
    <input
      :id="id"
      v-model="texto"
      type="text"
      role="combobox"
      autocomplete="off"
      spellcheck="false"
      aria-autocomplete="list"
      :aria-expanded="abierta"
      :aria-controls="idLista"
      :aria-activedescendant="idActiva"
      class="mt-1 w-full truncate bg-transparent text-lg font-medium tracking-tight text-noche outline-none placeholder:text-noche/35"
      placeholder="Escribe una ciudad"
      @input="escribir"
      @focus="abierta = true"
      @blur="salir"
      @keydown.down.prevent="mover(1)"
      @keydown.up.prevent="mover(-1)"
      @keydown.enter="confirmar"
      @keydown.esc="abierta = false"
    >
    <ul
      v-show="abierta && opciones.length > 0"
      :id="idLista"
      role="listbox"
      :aria-label="etiqueta"
      class="lista-ciudades absolute inset-x-0 top-full z-30 mt-3 max-h-72 overflow-auto rounded-lg border border-noche/10 bg-white p-1.5 shadow-xl shadow-noche/10"
    >
      <li
        v-for="(opcion, indice) in opciones"
        :id="`${id}-opcion-${indice}`"
        :key="opcion"
        role="option"
        :aria-selected="indice === activa"
        class="flex min-h-11 cursor-pointer items-center gap-3 rounded-md px-3 text-base text-noche transition-colors aria-selected:bg-arena hover:bg-arena"
        @mousedown.prevent="elegir(opcion)"
      >
        <span
          class="size-1.5 rounded-full bg-amanecer"
          aria-hidden="true"
        />
        {{ opcion }}
      </li>
    </ul>
    <p
      v-if="sinCoincidencias"
      class="absolute inset-x-0 top-full z-30 mt-3 rounded-lg border border-noche/10 bg-white px-4 py-3 text-sm text-noche/70 shadow-xl shadow-noche/10"
      role="status"
    >
      No tenemos terminal en esa ciudad.
    </p>
  </div>
</template>

<style scoped>
.lista-ciudades {
  animation: aparecer 0.18s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes aparecer {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
}
</style>
