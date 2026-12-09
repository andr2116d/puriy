<script setup lang="ts">
const { mensaje } = defineProps<{ mensaje: string }>()
</script>

<template>
  <p
    v-if="mensaje"
    role="alert"
    class="rounded-md border border-quemado/25 bg-amanecer/10 px-4 py-3 text-sm text-quemado"
  >
    {{ mensaje }}
  </p>
</template>
