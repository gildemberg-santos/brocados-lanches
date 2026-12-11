import { createPinia } from 'pinia'
import { createApp } from 'vue'

import App from './App.vue'
import { initSentry } from './features/monitoring/sentry'
import { installNotificationSoundUnlock } from './features/orders/notificationSound'
import { installPwaListeners } from './features/pwa/install'
import router from './router'
import { registerServiceWorker } from './services/push'
import './styles/main.css'

const app = createApp(App)
initSentry(app)
app.use(createPinia()).use(router).mount('#app')

void registerServiceWorker()
installNotificationSoundUnlock()
installPwaListeners()
