import { ref } from 'vue'
import { defineStore } from 'pinia'

import type { Rol } from '../dominio/rol'

export const useSesionStore = defineStore('sesion', () => {
  const rol = ref<Rol | null>(null)
  return { rol }
})
