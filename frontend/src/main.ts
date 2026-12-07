import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import { crearRuteador } from './router'

createApp(App).use(createPinia()).use(crearRuteador()).mount('#app')
