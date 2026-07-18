import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import { useWorkContextStore } from './stores/workContext'
import './styles/responsive.css'
import './styles/page.css'
import './styles/buttons.css'
import './styles/safe-label.css'
import './styles/themes/power-blue.css'
import './styles/themes/cyber-neon.css'
import './styles/themes/aurora.css'
import './styles/themes/sunset-gold.css'
import './styles/themes/crimson.css'
import './styles/themes/royal-purple.css'
import './styles/themes/cosmic.css'
import './styles/themes/steel.css'
import './styles/themes/jade.css'
import './styles/themes/sakura.css'
import './styles/themes/dusk.css'

async function bootstrap() {
  const app = createApp(App)
  const pinia = createPinia()
  app.use(pinia)
  app.use(router)

  const auth = useAuthStore()
  await auth.bootstrap()
  await useWorkContextStore().reconcile()
  await router.isReady()
  app.mount('#app')
}

bootstrap()
