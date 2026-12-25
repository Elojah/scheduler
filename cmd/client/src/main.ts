import { createApp } from 'vue'
import PrimeVue from 'primevue/config'
import Aura from '@primeuix/themes/aura'
import './index.css'
import App from '@/App.vue'

createApp(App)
  // Under Tailwind's utilities: index.css orders the layers.
  .use(PrimeVue, { theme: { preset: Aura, options: { darkModeSelector: 'system', cssLayer: { name: 'primevue', order: 'theme, base, primevue' } } } })
  .mount('#app')
